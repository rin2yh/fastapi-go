//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p26"
	"math"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, z, l, S, al, T, bk, am, bl, an, bm, n, ao, c, bn, bo int32
	var U, bp, V, o, bq, d, ap, aq, W, f, A, br, ar, as, at, au int32
	var B, X, C, bs, av, aw, ax, ay, D, Y, E, bt, az, aA, aB, aC int32
	var t, aD, aE, aF, bu, aG, p, bv, aH, bw, aI, q, bx, aJ, aK, Z int32
	var aL, F, aa, aM, aN, aO, aP, by, bz, aQ, ab, aR, aS, u, bA, bB int32
	var ac, bC, ad, r, bD, s, aT, aU, aV, aW, i, G, aX, aY, j, bE int32
	var aZ, bF, bG, bH, v, bI, H, ae, bJ, bK, a0, bL, g, bM, b, a1 int32
	var bN, I, af, ag, a2, J, a3, bO, bP, w, bQ, a4, a5, K, L, a6 int32
	var a7, N, bR, bS, a8, a9, bT, O, ah, e, P, bU, bV, bW, bX, ba int32
	var bb, bc, bd, be, bY, bZ, b0, b1, b2, b3, b4, h, Q, x, y, bf int32
	var bg, b5, b6, ai, aj, bh, bi, bj, k int32
	var R int64
	_, _, _, _, _, _, _, _ = bo, bp, bq, bv, bx, bB, bC, bD
	if l1 == 0 {
		goto t
	}
	ak = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < 1 {
		c = ak
		goto u
	}
	l = 0
	S = l1 + 8
	al = z
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	switch bk + -20 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	n = l + 1
b:
	ao = al + -1
	if ao != 0 {
		l = n
		S = S + 4
		al = ao
		goto v
	}
	c = n
u:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto y
	}
	bo = Fn4493(m)
	a = m.M
	d = 0
d:
	if d == 0 {
		k = ak
		goto a
	}
	if z < 1 {
		goto l
	}
	ap = 8
	aq = 0
	W = aq
	f = aq
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1+ap+W<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	switch br + -20 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+ap+f<<2))) = A
	t = f + 1
c:
	aD = W + 1
	if aD == z {
		goto l
	}
	W = aD
	f = t
	goto z
a:
	return k
l:
	if 1 <= c {
		goto C
	}
	u = 0
D:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(u) < 1073741825 {
		goto E
	}
	bB = Fn4493(m)
	a = m.M
	s = 0
e:
	if s == 0 {
		goto f
	}
	if c < 1 {
		goto f
	}
	aT = 8
	aU = d + aT
	aV = 0
	aW = l0 + 20
	i = aV
	G = aV
F:
	aX = i << 2
	aY = aU + aX
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if bE != 22 {
		ai = i
		aj = j
		goto g
	}
	aZ = i + 1
	if c <= aZ {
		x = i
		y = j
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aU+aZ<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 22 {
		x = i
		y = j
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	v = 0
	bI = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if ae == bI {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))) = bK + -1
	g = ae
H:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 127
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(g+32))) = uint8(bM)
	b = g
I:
	if b == 0 {
		k = v
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bN == 22 {
		goto J
	}
	O = j
	ah = i
m:
	e = Fn3264(m, b)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if bU != 0 {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = 1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1]))) = b
L:
	if e == 0 {
		k = v
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	ba = Fn1701(m, bX, e)
	a = m.M
	if ba < 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if -1 < ba {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		k = v
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		k = v
		goto a
	}
	Fn2323(m, e)
	a = m.M
	return 0
t:
	aE = 0
	aF = l0 + 20
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 12
	p = Fn5197(m, bu, aG)
	a = m.M
	if p != 0 {
		goto N
	}
	bv = Fn4493(m)
	a = m.M
	aH = 0
O:
	if aH == 0 {
		k = aE
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aF)))
	aI = 12
	q = Fn5197(m, bw, aI)
	a = m.M
	if q != 0 {
		goto P
	}
	bx = Fn4493(m)
	a = m.M
	aJ = 0
Q:
	return aJ
x:
	an = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if an != 0 {
		goto R
	}
	n = 0 + l
	goto b
w:
	am = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if am == 0 {
		n = 0 + l
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	n = bl + l
	goto b
R:
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	n = bm + l
	goto b
y:
	if c != 0 {
		goto S
	}
	U = 0
T:
	if !(uint32(U) < 4294967284) {
		bp = Fn4493(m)
		a = m.M
		d = 0
		goto d
	}
	V = U + 12
	o = Fn5197(m, bn, V)
	a = m.M
	if o != 0 {
		goto U
	}
	bq = Fn4493(m)
	a = m.M
	d = 0
	goto d
S:
	U = c<<2 + -4
	goto T
U:
	if V == 0 {
		goto V
	}
	base.MemoryFill(m, o, int32(0), V)
V:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = o + 8
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	d = o
	goto d
W:
	D = 8
	Y = as
	E = 0
X:
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bt <= E {
		aC = E
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+D)))
	if az == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d+f<<2+D))) = az
	aA = E + 1
	aB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aB == 0 {
		aC = aA
		goto n
	}
	D = D + 4
	Y = aB
	E = aA
	goto X
A:
	at = A + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		t = f
		goto c
	}
	B = 8
	X = au
	C = 0
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if bs <= C {
		ay = C
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(X+B)))
	if av != 0 {
		goto aa
	}
	return 0
B:
	ar = A + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		t = f
		goto c
	}
	goto W
o:
	t = f + ay
	goto c
ab:
	ay = aw
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(d+f<<2+B))) = av
	aw = C + 1
	ax = *(*int32)(unsafe.Add(a, uint32(at)))
	if ax != 0 {
		B = B + 4
		X = ax
		C = aw
		goto Z
	}
	goto ab
n:
	t = f + aC
	goto c
Y:
	return 0
N:
	base.MemoryFill(m, p, int32(0), aG)
	*(*int32)(unsafe.Add(a, uint32(p+4))) = p + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	aH = p
	goto O
P:
	base.MemoryFill(m, q, int32(0), aI)
	*(*int32)(unsafe.Add(a, uint32(q+4))) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aJ = q
	goto Q
C:
	aK = 0
	Z = d + 8
	aL = c
	F = aK
	aa = aK
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 22 {
		goto ad
	}
	aO = 4
	aP = *(*int32)(unsafe.Add(a, uint32(aM+aO)))
	by = *(*int32)(unsafe.Add(a, uint32(aP+aO)))
	if by != 19646544 {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if bz == 0 {
		ab = F
		aR = aa
		goto af
	}
ae:
	if aa != 0 {
		aQ = F
		goto ag
	}
ad:
	aQ = F + 1
ag:
	ab = aQ
	aR = base.B2i32(aN == 22)
af:
	aS = aL + -1
	if aS != 0 {
		Z = Z + 4
		aL = aS
		F = ab
		aa = aR
		goto ac
	}
	u = ab
	goto D
f:
	k = s
	goto a
E:
	if u != 0 {
		goto ah
	}
	ac = 0
ai:
	if !(uint32(ac) < 4294967284) {
		bC = Fn4493(m)
		a = m.M
		s = 0
		goto e
	}
	ad = ac + 12
	r = Fn5197(m, bA, ad)
	a = m.M
	if r != 0 {
		goto aj
	}
	bD = Fn4493(m)
	a = m.M
	s = 0
	goto e
ah:
	ac = u<<2 + -4
	goto ai
aj:
	if ad == 0 {
		goto ak
	}
	base.MemoryFill(m, r, int32(0), ad)
ak:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	s = r
	goto e
p:
	bj = bh + 1
	if bj < c {
		i = bj
		G = bi
		goto F
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(s+aT+G<<2))) = aj
	bh = ai
	bi = G + 1
	goto p
h:
	bf = 4
	bg = *(*int32)(unsafe.Add(a, uint32(y+bf)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bg+bf)))
	if b5 != 19646544 {
		ai = x
		aj = y
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if b6 == 0 {
		bh = x
		bi = G
		goto p
	}
	ai = x
	aj = y
	goto g
G:
	a0 = Fn2579(m, 36)
	a = m.M
	if a0 != 0 {
		g = a0
		goto H
	}
	bL = Fn4493(m)
	a = m.M
	b = bL
	goto I
J:
	I = a1
	af = i
	ag = d + 12 + aX
al:
	a2 = 4
	J = *(*int32)(unsafe.Add(a, uint32(I+a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(J+a2)))
	if a3 != 19646544 {
		goto am
	}
	bO = Fn3254(m, b, J)
	a = m.M
	K = bO
j:
	if K == 0 {
		goto an
	}
	if b == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto k
	}
	Fn2323(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if bR != 0 {
		goto ao
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = 1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1]))) = b
ap:
	return 0
aq:
	O = I
	ah = c
	goto m
an:
	if c+-1 == af {
		goto aq
	}
	a8 = af + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bT != 22 {
		O = I
		ah = a8
		goto m
	}
	I = a9
	af = a8
	ag = ag + 4
	goto al
am:
	if a3 == 19610276 {
		bP = Fn1829(m, b, J, 10, 0)
		a = m.M
		K = bP
		goto j
	}
	w = Fn2333(m, J)
	a = m.M
	if w == 0 {
		K = -1
		goto j
	}
	bQ = Fn3254(m, b, w)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	Fn2323(m, w)
	a = m.M
r:
	K = bQ
	goto j
q:
	goto ap
ao:
	Fn2582(m, b)
	a = m.M
	goto q
K:
	Fn2582(m, b)
	a = m.M
	goto L
M:
	bY = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(O+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e != 0 {
		goto ar
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b4, 16791637)
	a = m.M
	Q = b3
s:
	if Q == 0 {
		k = v
		goto a
	}
	x = ah + -1
	y = Q
	goto h
ar:
	h = Fn5197(m, b2, 36)
	a = m.M
	if h == 0 {
		Q = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	*(*int32)(unsafe.Add(a, uint32(h+32))) = b1
	*(*int32)(unsafe.Add(a, uint32(h+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bZ
	*(*int32)(unsafe.Add(a, uint32(h+20))) = bY
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	Q = h
	goto s
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ab, a8, v, J, d, K, ac, w, ad, a9, ae, ba, af, L, ag, bb int32
	var ah, bc, ai, x, N, O, aj, ak, al, bd, am, be, an, s, t, h int32
	var ao, ap, bf, y, aq, bg, bh, bi, bj, bk, z, bl, ar, bm, as, bn int32
	var bo, P, bp, Q, l, bq, k, at, au, av, aw, R, ax, n, e, br int32
	var A, bs, bt, bu, bv, ay, bw, az, aA, bx, by, o, bz, b, bA, bB int32
	var bC, bD, bE, bF, B, bG, C, bH, aB, D, bI, S, p, aC, aD, aE int32
	var aF, T, aG, aH, aI, U, aJ, aK, bJ, u, aL, V, aM, aN, bK, aO int32
	var aP, f, bL, bM, bN, aQ, aR, aS, aT, aU, aV, bO, bP, bQ, bR, bS int32
	var bT, bU, i, q, aW, aX, bV, bW, W, E, aY, g, bX, bY, X, bZ int32
	var Y, r, b0, j, aZ, a0, F, a1, G, a2, H, b1, a3, b2, Z, b3 int32
	var a4, b4, aa, a5, a6, I, b5, a7, c int32
	_, _, _, _, _, _, _, _, _ = bk, bo, bp, bq, bw, bL, bY, bZ, b0
	ab = 0
	a8 = m.G0
	v = a8 - 16
	m.G0 = v
	if l2 != 0 {
		goto n
	}
	J = 0
	s = J
	t = J
	h = J
d:
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	bf = m.G0
	y = bf - 16
	m.G0 = y
	aq = *(*int32)(unsafe.Add(a, uint32(ap+ao)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if bg&8 != 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn4454(m, bj, 16920993, y)
	a = m.M
	z = bi
p:
	m.G0 = y + 16
	if z == 0 {
		c = ab
		goto a
	}
	bl = Fn9537(m, z, 16957046)
	a = m.M
	ar = z + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bm != 0 {
		goto q
	}
	as = 0
r:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(h) < 1073741825 {
		goto s
	}
	bo = Fn4493(m)
	a = m.M
	k = 0
f:
	if k == 0 {
		c = ab
		goto a
	}
	at = 0
	if s == at {
		g = at
		goto t
	}
	au = 8
	av = k + au
	aw = l0 + 20
	R = l2 + au
	ax = t
	n = 0
u:
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	switch br + -20 {
	case 0:
		goto v
	default:
		W = e
	case 2:
		goto w
	}
i:
	*(*int32)(unsafe.Add(a, uint32(av+n<<2))) = W
	E = n + 1
j:
	aY = ax + -1
	if aY != 0 {
		R = R + 4
		ax = aY
		n = E
		goto u
	}
	g = E
t:
	if g != h {
		goto x
	}
	c = k
a:
	m.G0 = v + 16
	return c
n:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(1 <= d) {
		s = 0
		t = d
		h = d
		goto d
	}
	if d == 1 {
		O = d
		aj = 0
		goto k
	}
	K = d
	ac = 0
	w = l2 + 12
y:
	ad = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a9 != 20 {
		L = K
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ae != 0 {
		goto A
	}
	af = -1
B:
	L = af + K
z:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bb != 20 {
		x = L
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ah != 0 {
		goto D
	}
	ai = -1
E:
	x = ai + L
C:
	N = ac + 2
	if d&2147483646 != N {
		K = x
		ac = N
		w = w + 8
		goto y
	}
	if d&1 != 0 {
		O = x
		aj = N
		goto k
	}
	s = 1
	t = d
	h = x
	goto d
k:
	ak = 1
	al = *(*int32)(unsafe.Add(a, uint32(l2+8+aj<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bd != 20 {
		s = ak
		t = d
		h = O
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if am != 0 {
		goto F
	}
	an = -1
G:
	s = ak
	t = d
	h = an + O
	goto d
A:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ba + -1
	goto B
D:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bc + -1
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	an = be + -1
	goto G
o:
	z = ap + 16
	goto p
q:
	as = ar
	goto r
s:
	if h != 0 {
		goto H
	}
	P = 0
I:
	if !(uint32(P) < 4294967284) {
		bp = Fn4493(m)
		a = m.M
		k = 0
		goto f
	}
	Q = P + 12
	l = Fn5197(m, bn, Q)
	a = m.M
	if l != 0 {
		goto J
	}
	bq = Fn4493(m)
	a = m.M
	k = 0
	goto f
H:
	P = h<<2 + -4
	goto I
J:
	if Q == 0 {
		goto K
	}
	base.MemoryFill(m, l, int32(0), Q)
K:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	k = l
	goto f
w:
	o = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b = Fn3380(m, bz, o)
	a = m.M
	if b == 0 {
		c = o
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bA + -123 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
e:
	if b&3 == 0 {
		p = b
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF != 0 {
		goto N
	}
	aL = b - b
O:
	V = aL
l:
	if as != 0 {
		aP = 1
		goto P
	}
	aM = 92
	aN = Fn9533(m, b, aM)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bK == aM {
		goto Q
	}
	aO = 0
R:
	aP = base.B2i32(aO == 0)
P:
	f = Fn440(m, l0, aP, b, V, l3)
	a = m.M
	if f != 0 {
		goto S
	}
	bL = Fn91(m, l0, e)
	a = m.M
	c = o
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if A == 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if bs == 2 {
		goto U
	}
T:
	bt = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	if l4 != 0 {
		goto V
	}
	ay = 16933873
W:
	bw = Fn4454(m, bv, ay, v)
	a = m.M
	c = bu
	goto a
U:
	az = 2
	aA = av + n<<(uint(az)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = by
	E = n + az
	goto j
V:
	ay = 16933803
	goto W
M:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bD != 125 {
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bE != 0 {
		goto e
	}
	V = 1
	goto l
L:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bB != 123 {
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bC != 0 {
		goto e
	}
	V = 1
	goto l
c:
	aL = u - b
	goto O
b:
	aC = p + -5
	aD = p + -4
X:
	aE = 4
	aF = aC + aE
	T = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = T
		goto X
	}
	aI = aF
	U = T
Y:
	aJ = 1
	aK = aI + aJ
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bJ != 0 {
		aI = aK
		U = U + aJ
		goto Y
	}
	u = aK
	goto c
N:
	B = b + 1
	if B&3 == 0 {
		p = B
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bG == 0 {
		u = B
		goto c
	}
	C = b + 2
	if C&3 == 0 {
		p = C
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bH == 0 {
		u = C
		goto c
	}
	aB = 3
	D = b + aB
	if D&aB == 0 {
		p = D
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI == 0 {
		u = D
		goto c
	}
	S = b + 4
	if S&3 != 0 {
		u = S
		goto c
	}
	p = S
	goto b
Q:
	aO = aN
	goto R
S:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	aQ = Fn1701(m, bN, f)
	a = m.M
	if aQ < 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	if -1 < aQ {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		c = o
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		c = o
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = o
	goto a
Z:
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f != 0 {
		goto aa
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bU, 16791637)
	a = m.M
	q = bT
m:
	if q == 0 {
		c = aV
		goto a
	}
	aW = 4
	aX = *(*int32)(unsafe.Add(a, uint32(q+aW)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX+aW)))
	if bV != 19646544 {
		W = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if bW == 0 {
		E = n
		goto j
	}
	W = q
	goto i
aa:
	i = Fn5197(m, bS, 36)
	a = m.M
	if i == 0 {
		q = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	*(*int32)(unsafe.Add(a, uint32(i+32))) = bR
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bQ
	*(*int32)(unsafe.Add(a, uint32(i+24))) = bP
	*(*int32)(unsafe.Add(a, uint32(i+20))) = bO
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(i+4))) = f
	q = i
	goto m
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto ab
	}
	bY = Fn4493(m)
	a = m.M
	j = 0
h:
	if j == 0 {
		c = 0
		goto a
	}
	if g < 1 {
		c = j
		goto a
	}
	aZ = g & 3
	if uint32(g) < 4 {
		a5 = 0
		goto ac
	}
	a0 = 0
	F = a0
	a1 = a0
ad:
	G = j + F
	a2 = 8
	H = k + F
	b1 = *(*int32)(unsafe.Add(a, uint32(H+a2)))
	*(*int32)(unsafe.Add(a, uint32(G+a2))) = b1
	a3 = 12
	b2 = *(*int32)(unsafe.Add(a, uint32(H+a3)))
	*(*int32)(unsafe.Add(a, uint32(G+a3))) = b2
	Z = 16
	b3 = *(*int32)(unsafe.Add(a, uint32(H+Z)))
	*(*int32)(unsafe.Add(a, uint32(G+Z))) = b3
	a4 = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(H+a4)))
	*(*int32)(unsafe.Add(a, uint32(G+a4))) = b4
	aa = a1 + 4
	if g&2147483644 != aa {
		F = F + Z
		a1 = aa
		goto ad
	}
	if aZ == 0 {
		c = j
		goto a
	}
	a5 = aa
ac:
	a6 = aZ
	I = a5<<2 + 8
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(k+I)))
	*(*int32)(unsafe.Add(a, uint32(j+I))) = b5
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		I = I + 4
		goto ae
	}
	c = j
	goto a
ab:
	if g != 0 {
		goto af
	}
	X = 0
ag:
	if !(uint32(X) < 4294967284) {
		bZ = Fn4493(m)
		a = m.M
		j = 0
		goto h
	}
	Y = X + 12
	r = Fn5197(m, bX, Y)
	a = m.M
	if r != 0 {
		goto ah
	}
	b0 = Fn4493(m)
	a = m.M
	j = 0
	goto h
af:
	X = g<<2 + -4
	goto ag
ah:
	if Y == 0 {
		goto ai
	}
	base.MemoryFill(m, r, int32(0), Y)
ai:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	j = r
	goto h
}
func Fn237(m *base.Module, l0 int32) int32 {
	a := m.M
	var b9, i, ar, as, s, E, at, au, ca, av, aw, ax, ay, cb, az, aA int32
	var cc, cd, ce, aB, cf, cg, aC, t, ch, aD, ci, cj, aE, K, aF, ck int32
	var h, k, aG, aH, cl, cm, aI, u, cn, aJ, co, l, aK, cp, aL, cq int32
	var aM, cr, aN, cs, ct, aO, cu, L, F, c, N, aP, v, G, aQ, aR int32
	var cv, aS, aT, aU, aV, cw, n, cx, j, cy, cz, cA, cB, aW, H, I int32
	var O, aX, cC, cD, cE, P, cF, aY, cG, aZ, a0, a1, cH, cI, cJ, Q int32
	var cK, o, cL, cM, a2, a3, cN, cO, a4, cP, cQ, cR, cS, a5, w, R int32
	var S, cT, T, a6, U, a7, a8, x, a9, ba, cU, cV, cW, cX, cY, cZ int32
	var c0, d, p, c1, bb, c2, bc, c3, bd, c4, V, be, W, X, c5, Y int32
	var bf, Z, bg, bh, y, c6, bi, c7, c8, J, c9, da, db, dc, e, z int32
	var dd, bj, de, bk, df, bl, dg, aa, bm, dh, di, dj, ab, dk, bn, dl int32
	var bo, bp, ac, dm, bq, br, dn, do, dp, ad, dq, bs, dr, bt, bu, ae int32
	var af, ds, ag, bv, ah, bw, bx, A, dt, du, by, dv, dw, bz, bA, dx int32
	var dy, dz, f, B, dA, bB, dB, bC, dC, bD, dD, ai, bE, dE, dF, dG int32
	var aj, dH, bF, dI, bG, bH, ak, bI, dJ, dK, dL, al, dM, bJ, dN, bK int32
	var bL, am, an, dO, ao, bM, ap, bN, bO, C, bP, dP, dQ, dR, dS, dT int32
	var dU, dV, g, bQ, q, dW, bR, dX, bS, dY, bT, dZ, bU, b, bV, bW int32
	var d0, bX, bY, d1, d2, bZ, D, d3, b0, d4, r, b1, d5, b2, d6, b3 int32
	var d7, b4, d8, d9, b5, ea, aq, b6, eb, ec, ed, b7, b8 int32
	b9 = m.G0
	i = b9 - 16
	m.G0 = i
	ar = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as == 4000 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto D
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	az = 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if aA != cc {
		aB = aA
		goto E
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = ce
E:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aB<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if aC == 0 {
		goto k
	}
	t = aC
G:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if ch != 1144 {
		goto H
	}
	aD = 8
	ci = *(*int32)(unsafe.Add(a, uint32(t+aD)))
	*(*int32)(unsafe.Add(a, uint32(l0+aD))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(i+az))) = cj
	K = 1
l:
	if K == 0 {
		goto I
	}
	aF = l0 + 88
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck + -1
m:
	ec = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = ec
J:
	m.G0 = i + 16
	return b8
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cb = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cb, 16891482)
	a = m.M
	goto j
D:
	E = m.G0
	at = *(*int32)(unsafe.Add(a, uint32(s+788)))
	au = 8192
	if uint32(at+au) < uint32(E) {
		ay = 0
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if ca != 0 {
		aw = 1
		ax = at
		goto L
	}
	Fn4007(m, s)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aw = base.B2i32(uint32(E) <= uint32(av+au))
	ax = av
L:
	ay = aw & base.B2i32(uint32(ax+-16384) <= uint32(E))
K:
	m.G0 = E
	if ay == 0 {
		goto j
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = b7 + -1
	b8 = 0
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ed = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	b7 = ed + -1
	goto n
I:
	h = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = 1144
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	if aI == 0 {
		goto M
	}
	u = aI
N:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if cn == aG {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aJ != 0 {
		u = aJ
		goto N
	}
M:
	co = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, co, 16)
	a = m.M
	if l != 0 {
		goto P
	}
	L = -1
o:
	if L != 0 {
		goto p
	}
	F = l0 + 88
	c = l0 + 60
	N = k
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aP + 1
	if aP == 4000 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		goto R
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = -1
	goto l
k:
	K = 0
	goto l
H:
	aE = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aE != 0 {
		t = aE
		goto G
	}
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bV + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto m
p:
	b6 = l0 + 88
	eb = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = eb + -1
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = aH
	aO = 8
	cu = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	*(*int32)(unsafe.Add(a, uint32(u+aO))) = cu
	L = 0
	goto o
P:
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(l+aK))) = aH
	cp = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	aL = cp + k<<2
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = 28
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aM)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cr
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aN = 8
	cs = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	*(*int32)(unsafe.Add(a, uint32(l+aN))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(ct+aM))) = l
	L = 0
	goto o
s:
	n = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx != 0 {
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != cy {
		goto S
	}
	cz = Fn64(m, l0)
	a = m.M
	if cz < 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != 0 {
		b = n
		goto a
	}
S:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(cB+j<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	I = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	O = Fn237(m, l0)
	a = m.M
	if O == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aX != cC {
		P = aX
		goto T
	}
	cD = Fn64(m, l0)
	a = m.M
	if cD < 0 {
		goto U
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cE
T:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(cF+P<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cG != 23 {
		aZ = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aZ = aY
V:
	a0 = aZ
W:
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a1 != cH {
		Q = a1
		goto X
	}
	cI = Fn64(m, l0)
	a = m.M
	if cI < 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = cJ
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(cK+Q<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if cL != 1 {
		a5 = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	cM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a2 = Fn793(m, cM)
	a = m.M
	if a2 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
e:
	if w == 0 {
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S+-1 < R {
		x = R
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = S<<2 + cT + -4
	a6 = S
aa:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a7+-4) < 3 {
		goto ab
	}
	if a7 != 0 {
		x = U
		goto u
	}
ab:
	a8 = a6 + -1
	if 0 < a8 {
		T = T + -4
		a6 = a8
		goto aa
	}
	x = U
u:
	if x == 0 {
		b = R
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ba = 20
	cU = *(*int32)(unsafe.Add(a, uint32(x+ba)))
	cV = *(*int32)(unsafe.Add(a, uint32(x+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	if O != 0 {
		goto ac
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cY, 16889630)
	a = m.M
	p = cX
f:
	if p == 0 {
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c1 == 0 {
		b = p
		goto a
	}
ad:
	bb = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = *(*int32)(unsafe.Add(a, uint32(c2+88)))
	if bc == bb {
		bd = bb
		goto ae
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = c3
ae:
	if bd == 0 {
		b = p
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cw, 16891482)
	a = m.M
	goto s
R:
	G = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(G) {
		aV = 0
		goto af
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if cv != 0 {
		aT = 1
		aU = aQ
		goto ag
	}
	Fn4007(m, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aT = base.B2i32(uint32(G) <= uint32(aS+aR))
	aU = aS
ag:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(G))
af:
	m.G0 = G
	if aV == 0 {
		goto s
	}
	goto q
a:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d0 != 0 {
		b7 = bW
		goto n
	}
	if b == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX <= N {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	bY = 1144
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+k<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	if bZ == 0 {
		goto ah
	}
	D = bZ
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d3 == bY {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b0 != 0 {
		D = b0
		goto ai
	}
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn5197(m, d4, 16)
	a = m.M
	if r != 0 {
		goto ak
	}
	aq = -1
v:
	if aq == 0 {
		N = bX
		goto Q
	}
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4 != 0 {
		b = n
		goto a
	}
	V = Fn237(m, l0)
	a = m.M
	if V == 0 {
		goto w
	}
	be = Fn226(m, l0)
	a = m.M
	if be == 0 {
		goto w
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < W {
		y = W
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = X<<2 + c5 + -4
	bf = X
al:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bg+-4) < 3 {
		goto am
	}
	if bg != 0 {
		y = Z
		goto x
	}
am:
	bh = bf + -1
	if 0 < bh {
		Y = Y + -4
		bf = bh
		goto al
	}
	y = Z
x:
	if y == 0 {
		b = W
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	bi = 20
	c7 = *(*int32)(unsafe.Add(a, uint32(y+bi)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	J = Fn3888(m, 1, c8)
	a = m.M
	if J == 0 {
		goto an
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = be
an:
	if J != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
ao:
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V != 0 {
		goto ap
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dc, 16868927)
	a = m.M
	z = db
y:
	if z == 0 {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if dd == 0 {
		b = z
		goto a
	}
aq:
	bj = 0
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if bk == bj {
		bl = bj
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	bl = df
ar:
	if bl != 0 {
		goto b
	}
	b = z
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a0 = 0
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto e
t:
	w = a5
	goto e
Z:
	a3 = Fn75(m, l0, a2)
	a = m.M
	if a3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a4 = 20
	cP = *(*int32)(unsafe.Add(a, uint32(o+a4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+a4)))
	cS = Fn3795(m, a3, 1, cN, cO, cP, cQ, cR)
	a = m.M
	a5 = cS
	goto t
ac:
	if a9 == 0 {
		cZ = 0
		c0 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, c0, 16889591)
		a = m.M
		p = cZ
		goto f
	}
	d = Fn5197(m, cW, 36)
	a = m.M
	if d == 0 {
		p = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	*(*int32)(unsafe.Add(a, uint32(d+32))) = cV
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cU
	*(*int32)(unsafe.Add(a, uint32(d+24))) = H
	*(*int32)(unsafe.Add(a, uint32(d+20))) = I
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(d+4))) = O
	p = d
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg != 0 {
		b = n
		goto a
	}
	aa = Fn237(m, l0)
	a = m.M
	if aa == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bm != dh {
		ab = bm
		goto as
	}
	di = Fn64(m, l0)
	a = m.M
	if di < 0 {
		goto at
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = dj
as:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(dk+ab<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dl != 7 {
		bo = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	bo = bn
au:
	bp = bo
av:
	if bp == 0 {
		goto g
	}
	ac = Fn238(m, l0)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm != 0 {
		goto z
	}
	bq = 8
	br = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if br != dn {
		ad = br
		goto aw
	}
	do = Fn64(m, l0)
	a = m.M
	if do < 0 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = dp
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(dq+ad<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != bq {
		bt = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad + 1
	bt = bs
ay:
	bu = bt
az:
	if bu == 0 {
		goto g
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af+-1 < ae {
		A = ae
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = af<<2 + ds + -4
	bv = af
aA:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(bw+-4) < 3 {
		goto aB
	}
	if bw != 0 {
		A = ah
		goto A
	}
aB:
	bx = bv + -1
	if 0 < bx {
		ag = ag + -4
		bv = bx
		goto aA
	}
	A = ah
A:
	if A == 0 {
		b = ae
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A+24)))
	du = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if ac != 0 {
		goto aC
	}
	by = 0
	bz = by
	bA = by
aD:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aa != 0 {
		goto aE
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dz, 16868927)
	a = m.M
	B = dy
B:
	if B == 0 {
		goto aF
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA == 0 {
		b = B
		goto a
	}
aF:
	bB = 0
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = *(*int32)(unsafe.Add(a, uint32(dB+88)))
	if bC == bB {
		bD = bB
		goto aG
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = dC
aG:
	if bD != 0 {
		goto b
	}
	b = B
	goto a
ap:
	e = Fn5197(m, da, 36)
	a = m.M
	if e == 0 {
		z = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(e+32))) = c6
	*(*int32)(unsafe.Add(a, uint32(e+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = H
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = J
	*(*int32)(unsafe.Add(a, uint32(e+4))) = V
	z = e
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD != 0 {
		b = n
		goto a
	}
	ai = Fn237(m, l0)
	a = m.M
	if ai == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bE != dE {
		aj = bE
		goto aH
	}
	dF = Fn64(m, l0)
	a = m.M
	if dF < 0 {
		goto aI
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = dG
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(dH+aj<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dI != 9 {
		bG = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	bG = bF
aJ:
	bH = bG
aK:
	if bH == 0 {
		goto c
	}
	ak = Fn239(m, l0)
	a = m.M
	if ak == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bI != dJ {
		al = bI
		goto aL
	}
	dK = Fn64(m, l0)
	a = m.M
	if dK < 0 {
		goto aM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = dL
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM+al<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dN != 10 {
		bK = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	bK = bJ
aN:
	bL = bK
aO:
	if bL == 0 {
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an+-1 < am {
		C = am
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = an<<2 + dO + -4
	bM = an
aP:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bN+-4) < 3 {
		goto aQ
	}
	if bN != 0 {
		C = ap
		goto C
	}
aQ:
	bO = bM + -1
	if 0 < bO {
		ao = ao + -4
		bM = bO
		goto aP
	}
	C = ap
C:
	if C == 0 {
		b = am
		goto a
	}
	bP = 20
	dP = *(*int32)(unsafe.Add(a, uint32(C+bP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0+bP)))
	if ai != 0 {
		goto aR
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dT, 16786829)
	a = m.M
	q = dS
h:
	if q == 0 {
		goto aS
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if dW == 0 {
		b = q
		goto a
	}
aS:
	bR = 0
	dX = *(*int32)(unsafe.Add(a, _consts[6]))
	bS = *(*int32)(unsafe.Add(a, uint32(dX+88)))
	if bS == bR {
		bT = bR
		goto aT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bT = dY
aT:
	if bT != 0 {
		goto b
	}
	b = q
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = 0
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = 0
	goto az
aC:
	dv = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dw = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bz = dw
	bA = dv
	goto aD
aE:
	f = Fn5197(m, dx, 36)
	a = m.M
	if f == 0 {
		B = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	*(*int32)(unsafe.Add(a, uint32(f+32))) = dt
	*(*int32)(unsafe.Add(a, uint32(f+28))) = du
	*(*int32)(unsafe.Add(a, uint32(f+24))) = H
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bA
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bz
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aa
	B = f
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ != 0 {
		b = n
		goto a
	}
	bU = Fn240(m, l0)
	a = m.M
	if bU != 0 {
		b = bU
		goto a
	}
	goto z
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = 0
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = 0
	goto aO
aR:
	if ak == 0 {
		dU = 0
		dV = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, dV, 16786869)
		a = m.M
		q = dU
		goto h
	}
	g = Fn5197(m, dR, 36)
	a = m.M
	if g == 0 {
		q = 0
		goto h
	}
	bQ = 24
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	*(*int32)(unsafe.Add(a, uint32(g+32))) = dQ
	*(*int32)(unsafe.Add(a, uint32(g+28))) = dP
	*(*int32)(unsafe.Add(a, uint32(g+bQ))) = H
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ai
	q = g
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = b
	b5 = 8
	ea = *(*int32)(unsafe.Add(a, uint32(l0+b5)))
	*(*int32)(unsafe.Add(a, uint32(D+b5))) = ea
	aq = 0
	goto v
ak:
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(r+b1))) = b
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+b1)))
	b2 = d5 + k<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = 28
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+b3)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = d7
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	b4 = 8
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+b4)))
	*(*int32)(unsafe.Add(a, uint32(r+b4))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(d9+b3))) = r
	aq = 0
	goto v
}
func Fn239(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, ac, k, w, ad, ae, bN, af, ag, ah, ai, bO, l, bP, x, bQ int32
	var bR, bS, bT, aj, bU, bV, K, ak, bW, bX, al, bY, am, bZ, an, b0 int32
	var ao, ap, n, y, aq, ar, b1, as, at, au, av, b2, b3, aw, ax, b4 int32
	var b5, b6, ay, az, aA, b7, aB, o, aC, b8, aD, aE, p, z, aF, aG int32
	var b9, aH, aI, aJ, aK, ca, cb, aL, A, cc, cd, ce, aM, aN, aO, cf int32
	var cg, ch, L, ci, aP, cj, aQ, aR, aS, aT, ck, cl, cm, aU, aV, aW int32
	var cn, aX, B, aY, co, aZ, q, a0, r, N, s, cp, a1, cq, a2, cr int32
	var a3, a4, t, a5, a6, a7, a8, cs, ct, cu, O, cv, a9, cw, ba, bb int32
	var bc, bd, be, cx, cy, cz, bf, bg, bh, cA, bi, C, bj, cB, c, D int32
	var f, cC, cD, P, cE, Q, h, cF, d, bk, bl, g, bm, E, F, cG int32
	var G, cH, cI, cJ, cK, bn, cL, cM, bo, cN, R, bp, H, bq, br, cO int32
	var cP, bs, I, cQ, cR, S, cS, cT, cU, i, cV, T, bt, j, U, V int32
	var bu, cW, bv, cX, cY, cZ, c0, c1, bw, bx, by, c2, bz, c3, c4, u int32
	var c5, bA, bB, c6, c7, c8, W, c9, da, db, dc, X, Y, dd, Z, bC int32
	var aa, bD, bE, v, bF, de, df, dg, e, bG, J, dh, bH, di, bI, dj int32
	var bJ, dk, dl, dm, dn, bK, do, bL, dp, b, bM, dq int32
	_, _, _, _, _, _ = cd, cD, cE, cF, dl, dn
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		goto A
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != bQ {
		goto j
	}
	bR = Fn64(m, l0)
	a = m.M
	if -1 < bR {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
a:
	bM = l0 + 88
	dq = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dq + -1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bO, 16891482)
	a = m.M
	goto i
A:
	w = m.G0
	ad = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ae = 8192
	if uint32(ad+ae) < uint32(w) {
		ai = 0
		goto C
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bN != 0 {
		ag = 1
		ah = ad
		goto D
	}
	Fn4007(m, k)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ag = base.B2i32(uint32(w) <= uint32(af+ae))
	ah = af
D:
	ai = ag & base.B2i32(uint32(ah+-16384) <= uint32(w))
C:
	m.G0 = w
	if ai == 0 {
		goto i
	}
	goto h
j:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bT+x<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	bV = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	K = Fn246(m, l0)
	a = m.M
	if K == 0 {
		goto k
	}
	ak = 0
	bW = Fn68(m, ak, 5, l0, 12)
	a = m.M
	if bW == ak {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		goto E
	}
	b = K
	goto a
B:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		b = l
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		b = l
		goto a
	}
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 0 {
		goto F
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	al = 0
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	am = *(*int32)(unsafe.Add(a, uint32(bY+88)))
	if am == al {
		an = al
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bZ
G:
	if an == 0 {
		b = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto d
	}
	aw = l0 + 88
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + 1
	if ax == 4000 {
		goto H
	}
	b4 = Fn5331(m)
	a = m.M
	b5 = Fn4006(m, b4, 1)
	a = m.M
	if b5 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 != 0 {
		goto n
	}
	ay = l0 + 8
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn246(m, l0)
	a = m.M
	if aA != 0 {
		o = aA
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		goto n
	}
	aB = Fn241(m, l0)
	a = m.M
	if aB != 0 {
		o = aB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az
n:
	o = 0
o:
	aC = l0 + 88
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8 + -1
	if o == 0 {
		goto d
	}
	aD = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if aE == 4000 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto J
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b2, 16891482)
	a = m.M
	goto m
F:
	y = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ar = 8192
	if uint32(aq+ar) < uint32(y) {
		av = 0
		goto K
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if b1 != 0 {
		at = 1
		au = aq
		goto L
	}
	Fn4007(m, n)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(n+788)))
	at = base.B2i32(uint32(y) <= uint32(as+ar))
	au = as
L:
	av = at & base.B2i32(uint32(au+-16384) <= uint32(y))
K:
	m.G0 = y
	if av == 0 {
		goto m
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
	goto a
d:
	bL = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dp + -1
	goto e
q:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2579(m, 4)
	a = m.M
	if A != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = Fn1228(m, cc)
	a = m.M
b:
	bK = l0 + 88
	do = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = do + -1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ca, 16891482)
	a = m.M
	goto q
J:
	z = m.G0
	aF = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aG = 8192
	if uint32(aF+aG) < uint32(z) {
		aK = 0
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if b9 != 0 {
		aI = 1
		aJ = aF
		goto O
	}
	Fn4007(m, p)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aI = base.B2i32(uint32(z) <= uint32(aH+aG))
	aJ = aH
O:
	aK = aI & base.B2i32(uint32(aJ+-16384) <= uint32(z))
N:
	m.G0 = z
	if aK == 0 {
		goto q
	}
	goto p
M:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce != 0 {
		goto b
	}
	aM = 0
	aN = 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	if aO != cf {
		L = aO
		goto P
	}
	cg = Fn64(m, l0)
	a = m.M
	if cg < 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = ch
P:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(ci+L<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cj != aN {
		aQ = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aQ = aP
R:
	aR = aQ
S:
	if aR == 0 {
		c = aM
		D = aL
		f = A
		goto c
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto T
	}
	ck = Fn5331(m)
	a = m.M
	cl = Fn4006(m, ck, 1)
	a = m.M
	if cl == 0 {
		goto U
	}
T:
	Fn95(m, l0)
	a = m.M
U:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		goto r
	}
	aU = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn246(m, l0)
	a = m.M
	if aW != 0 {
		B = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	cn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cn != 0 {
		goto r
	}
	aX = Fn241(m, l0)
	a = m.M
	if aX != 0 {
		B = aX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aV
r:
	B = 0
s:
	aY = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = co + -1
	if B == 0 {
		c = aM
		D = aL
		f = A
		goto c
	}
	aZ = 0
	q = A
	a0 = B
	r = aZ
	N = aZ
	s = 1
V:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cp == 0 {
		goto t
	}
	a1 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq+88)))
	if a2 == a1 {
		a3 = a1
		goto W
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = cr
W:
	if a3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, q)
	a = m.M
	goto b
X:
	Fn2582(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	dn = Fn1228(m, dm)
	a = m.M
	goto b
Y:
	Fn2582(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dk = *(*int32)(unsafe.Add(a, _consts[6]))
	dl = Fn1228(m, dk)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	cC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto Z
	}
	cD = Fn4493(m)
	a = m.M
	d = 0
f:
	if d == 0 {
		goto X
	}
	if c < 1 {
		goto u
	}
	bk = c & 3
	if uint32(c) < 4 {
		bp = 0
		goto aa
	}
	bl = 0
	g = bl
	bm = bl
ab:
	E = 4
	F = d + E
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	G = f + g
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(cG+g))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(G+E)))
	*(*int32)(unsafe.Add(a, uint32(cI+g+E))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	bn = 8
	cL = *(*int32)(unsafe.Add(a, uint32(G+bn)))
	*(*int32)(unsafe.Add(a, uint32(cK+g+bn))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	bo = 12
	cN = *(*int32)(unsafe.Add(a, uint32(G+bo)))
	*(*int32)(unsafe.Add(a, uint32(cM+g+bo))) = cN
	R = bm + E
	if c&2147483644 != R {
		g = g + 16
		bm = R
		goto ab
	}
	if bk == 0 {
		goto u
	}
	bp = R
aa:
	H = bp << 2
	bq = bk
ac:
	br = 4
	cO = *(*int32)(unsafe.Add(a, uint32(d+br)))
	cP = *(*int32)(unsafe.Add(a, uint32(f+H)))
	*(*int32)(unsafe.Add(a, uint32(cO+H))) = cP
	bs = bq + -1
	if bs != 0 {
		H = H + br
		bq = bs
		goto ac
	}
u:
	Fn2582(m, f)
	a = m.M
	I = l0 + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ + -1
	if d != 0 {
		goto ad
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = Fn3888(m, 1, cR)
	a = m.M
	if S != 0 {
		goto ae
	}
	u = 0
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c5 + -1
	if u == 0 {
		goto e
	}
	bA = 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	if bB != c6 {
		W = bB
		goto af
	}
	c7 = Fn64(m, l0)
	a = m.M
	if c7 < 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = c8
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+W<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db != bA {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
v:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dc != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y+-1 < X {
		v = X
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = Y<<2 + dd + -4
	bC = Y
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bD+-4) < 3 {
		goto ai
	}
	if bD != 0 {
		v = aa
		goto w
	}
ai:
	bE = bC + -1
	if 0 < bE {
		Z = Z + -4
		bC = bE
		goto ah
	}
	v = aa
w:
	if v == 0 {
		b = X
		goto a
	}
	bF = 20
	de = *(*int32)(unsafe.Add(a, uint32(v+bF)))
	df = *(*int32)(unsafe.Add(a, uint32(v+24)))
	dg = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	e = Fn5197(m, dg, 36)
	a = m.M
	if e != 0 {
		goto aj
	}
	J = 0
ak:
	if J == 0 {
		goto al
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh == 0 {
		b = J
		goto a
	}
al:
	bH = 0
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = *(*int32)(unsafe.Add(a, uint32(di+88)))
	if bI == bH {
		bJ = bH
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = dj
am:
	if bJ == 0 {
		b = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = 0
	goto S
an:
	c = r + 1
	D = a6
	f = t
	goto c
ao:
	c = r + 1
	D = a6
	f = t
	goto c
t:
	if r != s {
		t = q
		a5 = s
		goto ap
	}
	a4 = Fn2581(m, q, s<<3)
	a = m.M
	if a4 == 0 {
		goto Y
	}
	t = a4
	a5 = s << 1
ap:
	*(*int32)(unsafe.Add(a, uint32(t+N))) = a0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	if a8 != cs {
		O = a8
		goto aq
	}
	ct = Fn64(m, l0)
	a = m.M
	if ct < 0 {
		goto ar
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = cu
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cv+O<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cw != a7 {
		ba = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	ba = a9
as:
	bb = ba
at:
	if bb == 0 {
		goto ao
	}
	bc = 1
	bd = l0 + 88
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + bc
	if be == 4000 {
		goto au
	}
	cx = Fn5331(m)
	a = m.M
	cy = Fn4006(m, cx, 1)
	a = m.M
	if cy == 0 {
		goto av
	}
au:
	Fn95(m, l0)
	a = m.M
av:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cz != 0 {
		goto x
	}
	bf = l0 + 8
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn246(m, l0)
	a = m.M
	if bh != 0 {
		C = bh
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cA != 0 {
		goto x
	}
	bi = Fn241(m, l0)
	a = m.M
	if bi != 0 {
		C = bi
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bg
x:
	C = 0
y:
	bj = l0 + 88
	cB = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cB + -1
	if C == 0 {
		goto an
	}
	q = t
	a0 = C
	r = r + bc
	N = N + 4
	s = a5
	goto V
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = 0
	goto at
Z:
	if c != 0 {
		goto aw
	}
	P = 0
ax:
	if !(uint32(P) < 4294967284) {
		cE = Fn4493(m)
		a = m.M
		d = 0
		goto f
	}
	Q = P + 12
	h = Fn5197(m, cC, Q)
	a = m.M
	if h != 0 {
		goto ay
	}
	cF = Fn4493(m)
	a = m.M
	d = 0
	goto f
aw:
	P = c<<2 + -4
	goto ax
ay:
	if Q == 0 {
		goto az
	}
	base.MemoryFill(m, h, int32(0), Q)
az:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	d = h
	goto f
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3888(m, cT+1, cU)
	a = m.M
	if i != 0 {
		goto aA
	}
	u = 0
	goto g
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = o
	u = S
	goto g
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = o
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T < 2 {
		goto z
	}
	if T == 2 {
		bx = 1
		goto aB
	}
	bt = T + -1
	j = 4
	U = 0
aC:
	V = 4
	bu = i + V
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = d + V
	cX = *(*int32)(unsafe.Add(a, uint32(bv)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(cW+j))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+j)))
	*(*int32)(unsafe.Add(a, uint32(cZ+j+V))) = c1
	bw = U + 2
	if bt&-2 != bw {
		j = j + 8
		U = bw
		goto aC
	}
	if bt&1 == 0 {
		goto z
	}
	bx = U + 3
aB:
	by = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(i+by)))
	bz = bx << 2
	c3 = *(*int32)(unsafe.Add(a, uint32(d+by)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+bz+-4)))
	*(*int32)(unsafe.Add(a, uint32(c2+bz))) = c4
z:
	u = i
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto v
aj:
	bG = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	*(*int32)(unsafe.Add(a, uint32(e+32))) = df
	*(*int32)(unsafe.Add(a, uint32(e+bG))) = de
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bV
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+4))) = u
	J = e
	goto ak
}
func Fn319(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, e, u, L, N, by, O, P, Q, R, bz, d, bA, S, c int32
	var bB, bC, bD, w, bE, T, bF, U, V, bG, f, bH, W, bI, X, bJ int32
	var Y, bK, Z, bL, bM, bN, x, bO, aa, bP, ab, ac, bQ, g, bR, ad int32
	var bS, ae, bT, af, bU, ag, bV, bW, bX, y, bY, ah, bZ, ai, aj, b0 int32
	var h, b1, ak, b2, al, b3, am, b4, an, b5, b6, b7, z, b8, ao, b9 int32
	var ap, aq, ar, as, ca, v, cb, i, cc, cd, ce, cf, j, cg, at, ch int32
	var au, ci, av, cj, aw, ck, cl, cm, A, cn, ax, co, ay, az, cp, k int32
	var cq, aA, cr, aB, cs, aC, ct, aD, cu, cv, cw, B, cx, aE, cy, aF int32
	var aG, cz, l, cA, aH, cB, aI, cC, aJ, cD, aK, cE, cF, cG, C, cH int32
	var aL, cI, aM, aN, cJ, n, cK, aO, cL, aP, cM, aQ, cN, aR, cO, cP int32
	var cQ, D, cR, aS, cS, aT, aU, cT, o, cU, aV, cV, aW, cW, aX, cX int32
	var aY, cY, cZ, c0, E, c1, aZ, c2, a0, a1, c3, p, c4, a2, c5, a3 int32
	var c6, a4, c7, a5, c8, c9, da, F, db, a6, dc, a7, a8, dd, q, de int32
	var a9, df, ba, dg, bb, dh, bc, di, dj, dk, G, dl, bd, dm, be, bf int32
	var dn, r, do, bg, dp, bh, dq, bi, dr, bj, ds, dt, du, H, dv, bk int32
	var dw, bl, bm, dx, s, dy, bn, dz, bo, dA, bp, dB, bq, dC, dD, dE int32
	var I, dF, br, dG, bs, bt, dH, t, dI, bu, dJ, bv, dK, bw, b, bx int32
	var dL int32
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		b = d
		goto a
	}
	S = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bB {
		w = c
		goto f
	}
	bC = Fn64(m, l0)
	a = m.M
	if bC < 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bD
f:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(bE+w<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if bF != 36 {
		U = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	U = T
h:
	V = U
i:
	if V == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, bG, 4)
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
k:
	if f == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH == 0 {
		b = f
		goto a
	}
l:
	W = 0
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	X = *(*int32)(unsafe.Add(a, uint32(bI+88)))
	if X == W {
		Y = W
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = bJ
m:
	if Y == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	bx = l0 + 88
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dL + -1
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bz, 16891482)
	a = m.M
	goto c
e:
	u = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(u) {
		R = 0
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if by != 0 {
		P = 1
		Q = L
		goto o
	}
	Fn4007(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(u) <= uint32(O+N))
	Q = O
o:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(u))
n:
	m.G0 = u
	if R == 0 {
		goto c
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		b = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != bL {
		x = Z
		goto p
	}
	bM = Fn64(m, l0)
	a = m.M
	if bM < 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bN
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bO+x<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bP != 37 {
		ab = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	ab = aa
r:
	ac = ab
s:
	if ac == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, bQ, 4)
	a = m.M
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
u:
	if g == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		b = g
		goto a
	}
v:
	ad = 0
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if ae == ad {
		af = ad
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bT
w:
	if af == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU != 0 {
		b = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bV {
		y = ag
		goto x
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bX
x:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bY+y<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bZ != 38 {
		ai = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	ai = ah
z:
	aj = ai
A:
	if aj == 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, b0, 4)
	a = m.M
	if h == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
C:
	if h == 0 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b1 == 0 {
		b = h
		goto a
	}
D:
	ak = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if al == ak {
		am = ak
		goto E
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = b3
E:
	if am == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto s
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b4 != 0 {
		b = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if an != b5 {
		z = an
		goto F
	}
	b6 = Fn64(m, l0)
	a = m.M
	if b6 < 0 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b7
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(b8+z<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b9 != 50 {
		ap = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ap = ao
H:
	aq = ap
I:
	if aq == 0 {
		goto J
	}
	ar = 5
	as = 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn5197(m, ca, as)
	a = m.M
	if v == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as
K:
	cb = m.G0
	i = cb - 16
	m.G0 = i
	if v != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
d:
	m.G0 = i + 16
	if j == 0 {
		goto M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg == 0 {
		b = j
		goto a
	}
M:
	at = 0
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	au = *(*int32)(unsafe.Add(a, uint32(ch+88)))
	if au == at {
		av = at
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = ci
N:
	if av == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto A
J:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		b = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != ck {
		A = aw
		goto O
	}
	cl = Fn64(m, l0)
	a = m.M
	if cl < 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cm
O:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(cn+A<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(ax)))
	if co != 39 {
		ay = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	ay = ax
Q:
	az = ay
R:
	if az == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, cp, 4)
	a = m.M
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
T:
	if k == 0 {
		goto U
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		b = k
		goto a
	}
U:
	aA = 0
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = *(*int32)(unsafe.Add(a, uint32(cr+88)))
	if aB == aA {
		aC = aA
		goto V
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = cs
V:
	if aC == 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto I
L:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if ar <= cc {
		j = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 16813696
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = Fn88(m, l0, ce, cd, 16842889, i)
	a = m.M
	j = cf
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	ct = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ct != 0 {
		b = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD != cu {
		B = aD
		goto W
	}
	cv = Fn64(m, l0)
	a = m.M
	if cv < 0 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cw
W:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(cx+B<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cy != 40 {
		aF = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aF = aE
Y:
	aG = aF
Z:
	if aG == 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, cz, 4)
	a = m.M
	if l == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
ab:
	if l == 0 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cA == 0 {
		b = l
		goto a
	}
ac:
	aH = 0
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if aI == aH {
		aJ = aH
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = cC
ad:
	if aJ == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = 0
	goto R
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cD != 0 {
		b = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != cE {
		C = aK
		goto ae
	}
	cF = Fn64(m, l0)
	a = m.M
	if cF < 0 {
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = cG
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cH+C<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cI != 41 {
		aM = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	aM = aL
ag:
	aN = aM
ah:
	if aN == 0 {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn5197(m, cJ, 4)
	a = m.M
	if n == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 12
aj:
	if n == 0 {
		goto ak
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK == 0 {
		b = n
		goto a
	}
ak:
	aO = 0
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = *(*int32)(unsafe.Add(a, uint32(cL+88)))
	if aP == aO {
		aQ = aO
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = cM
al:
	if aQ == 0 {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cN != 0 {
		b = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aR != cO {
		D = aR
		goto am
	}
	cP = Fn64(m, l0)
	a = m.M
	if cP < 0 {
		goto an
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cQ
am:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cR+D<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cS != 42 {
		aT = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aT = aS
ao:
	aU = aT
ap:
	if aU == 0 {
		goto aq
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn5197(m, cT, 4)
	a = m.M
	if o == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 10
ar:
	if o == 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU == 0 {
		b = o
		goto a
	}
as:
	aV = 0
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = *(*int32)(unsafe.Add(a, uint32(cV+88)))
	if aW == aV {
		aX = aV
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = cW
at:
	if aX == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cX != 0 {
		b = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aY != cY {
		E = aY
		goto au
	}
	cZ = Fn64(m, l0)
	a = m.M
	if cZ < 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = c0
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c1+E<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c2 != 43 {
		a0 = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	a0 = aZ
aw:
	a1 = a0
ax:
	if a1 == 0 {
		goto ay
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn5197(m, c3, 4)
	a = m.M
	if p == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 11
az:
	if p == 0 {
		goto aA
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 == 0 {
		b = p
		goto a
	}
aA:
	a2 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5+88)))
	if a3 == a2 {
		a4 = a2
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = c6
aB:
	if a4 == 0 {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = 0
	goto ap
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c7 != 0 {
		b = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a5 != c8 {
		F = a5
		goto aC
	}
	c9 = Fn64(m, l0)
	a = m.M
	if c9 < 0 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = da
aC:
	db = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(db+F<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dc != 44 {
		a7 = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	a7 = a6
aE:
	a8 = a7
aF:
	if a8 == 0 {
		goto aG
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn5197(m, dd, 4)
	a = m.M
	if q == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
aH:
	if q == 0 {
		goto aI
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if de == 0 {
		b = q
		goto a
	}
aI:
	a9 = 0
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = *(*int32)(unsafe.Add(a, uint32(df+88)))
	if ba == a9 {
		bb = a9
		goto aJ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = dg
aJ:
	if bb == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = 0
	goto ax
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh != 0 {
		b = d
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	di = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bc != di {
		G = bc
		goto aK
	}
	dj = Fn64(m, l0)
	a = m.M
	if dj < 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = dk
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dm != 45 {
		be = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	be = bd
aM:
	bf = be
aN:
	if bf == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn5197(m, dn, 4)
	a = m.M
	if r == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 9
aP:
	if r == 0 {
		goto aQ
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if do == 0 {
		b = r
		goto a
	}
aQ:
	bg = 0
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bh == bg {
		bi = bg
		goto aR
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = dq
aR:
	if bi == 0 {
		b = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a8 = 0
	goto aF
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dr != 0 {
		b = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != ds {
		H = bj
		goto aS
	}
	dt = Fn64(m, l0)
	a = m.M
	if dt < 0 {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = du
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dw != 46 {
		bl = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bl = bk
aU:
	bm = bl
aV:
	if bm == 0 {
		goto aW
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn5197(m, dx, 4)
	a = m.M
	if s == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
aX:
	if s == 0 {
		goto aY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy == 0 {
		b = s
		goto a
	}
aY:
	bn = 0
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = *(*int32)(unsafe.Add(a, uint32(dz+88)))
	if bo == bn {
		bp = bn
		goto aZ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	bp = dA
aZ:
	if bp == 0 {
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = 0
	goto aN
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	dB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dB != 0 {
		b = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bq != dC {
		I = bq
		goto a0
	}
	dD = Fn64(m, l0)
	a = m.M
	if dD < 0 {
		goto a1
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dE
a0:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(dF+I<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(br)))
	if dG != 48 {
		bs = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bs = br
a2:
	bt = bs
a3:
	if bt == 0 {
		goto a4
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn5197(m, dH, 4)
	a = m.M
	if t == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 13
a5:
	if t == 0 {
		goto a6
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dI == 0 {
		b = t
		goto a
	}
a6:
	bu = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bv == bu {
		bw = bu
		goto a7
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = dK
a7:
	if bw == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aV
a4:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	b = d
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = 0
	goto a3
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, U, bk, v, V, i, ap, aq, ar, as, bl, bm, w, bn, bo, bp int32
	var j, at, bq, au, br, av, x, n, y, z, W, X, A, Y, Z, aw int32
	var aa, B, ab, ac, ad, C, ax, ae, ay, az, af, e, o, aA, aB, bs int32
	var aC, D, E, aD, ag, aE, aF, ah, aG, aH, ai, p, q, aI, aJ, F int32
	var G, aK, aL, aM, aN, aO, aP, aQ, H, r, f, s, I, J, K, d int32
	var bt, bu, b, L, bv, bw, bx, by, g, aR, bz, aS, aT, aU, h, aV int32
	var aW, aX, t, aY, bA, k, aj, aZ, N, O, u, a0, a1, a2, a3, bB int32
	var a4, ak, al, am, a5, bC, bD, a6, an, P, a7, a8, ao, a9, ba, bb int32
	var bc, l, Q, bd, R, be, S, bf, T, bg, bh, bi, c int32
	bj = m.G0
	U = bj - 16
	m.G0 = U
	if l3 == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = bk
e:
	i = 0
	ap = Fn4625(m, l1, l2, i, l3, 19573724, i, 1, i, i, U+12)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = ap
	ar = V
m:
	as = 0
	if l2 == as-ar {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bm = m.G0
	w = bm - 16
	m.G0 = w
	bn = Fn1789(m, bl, w+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bo == 0 {
		j = bn
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bp, 16788227)
	a = m.M
	j = -1
o:
	m.G0 = w + 16
	if j != -1 {
		goto p
	}
	at = 0
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	au = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if au == at {
		av = at
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = br
q:
	if av == 0 {
		goto r
	}
	c = 0
a:
	m.G0 = U + 16
	return c
l:
	v = 0
	if l1 == v {
		V = v
		goto e
	}
	if uint32(l2) < 2 {
		aq = l1
		ar = v
		goto m
	}
	V = v
	goto e
s:
	a6 = aZ & 3
	if a6 != 0 {
		goto t
	}
	bb = k
	bc = t
u:
	if uint32(k-aj) <= 4294967292 {
		goto v
	}
	c = b
	goto a
b:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bD, 16876216)
	a = m.M
	c = bC
	goto a
c:
	if r^2147483647 < s {
		goto b
	}
	d = r + s
	if -1 < d {
		goto w
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bu, 16883941)
	a = m.M
	c = bt
	goto a
f:
	aQ = 0
	H = aL
	r = aQ
	f = aM
	s = aQ
	I = aN
	J = aO
	K = aP
	goto c
g:
	aH = 0
	ai = ah
	p = aH
	q = aH
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aI != 9 {
		goto y
	}
	F = p
	G = q
h:
	aK = ai + 1
	if aK != ag {
		ai = aK
		p = F
		q = G
		goto x
	}
	H = ag
	r = F
	f = aE
	s = G
	I = aF
	J = ah
	K = aG
	goto c
i:
	az = 0
	af = ae
	e = az
	o = az
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aA == 9 {
		goto A
	}
	if e == 2147483647 {
		goto b
	}
	aB = e + 1
	switch aA + -10 {
	case 0, 3:
		goto B
	default:
		D = aB
		E = o
	}
j:
	aD = af + 1
	if aD != ad {
		af = aD
		e = D
		o = E
		goto z
	}
	H = ad
	r = D
	f = C
	s = E
	I = ax
	J = ae
	K = ay
	goto c
C:
	if j < 1 {
		ag = z
		aE = j
		aF = x
		ah = n
		aG = y
		goto g
	}
	ad = z
	C = j
	ax = x
	ae = n
	ay = y
	goto i
r:
	aw = -1
	aa = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = B + ab
	if uint32(ac) <= uint32(B) {
		aL = ac
		aM = aw
		aN = aa
		aO = B
		aP = ab
		goto f
	}
	ag = ac
	aE = aw
	aF = aa
	ah = B
	aG = ab
	goto g
n:
	W = 8
	X = l0 + 20
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = A + Y
	if uint32(A) < uint32(Z) {
		ad = Z
		C = W
		ax = X
		ae = A
		ay = Y
		goto i
	}
	H = Z
	r = 0
	f = W
	s = as
	I = X
	J = A
	K = Y
	goto c
p:
	x = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = n + y
	if uint32(n) < uint32(z) {
		goto C
	}
	aL = z
	aM = j
	aN = x
	aO = n
	aP = y
	goto f
A:
	bs = base.I32_rem_s(e, C)
	aC = C - bs
	if aC^2147483647 < e {
		goto b
	}
	D = aC + e
	E = o
	goto j
B:
	if 2147483646-e < o {
		goto b
	}
	D = 0
	E = aB + o
	goto j
y:
	if p == 2147483647 {
		goto b
	}
	aJ = p + 1
	switch aI + -10 {
	case 0, 3:
	default:
		F = aJ
		G = q
		goto h
	}
	if 2147483646-p < q {
		goto b
	}
	F = 0
	G = aJ + q
	goto h
w:
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	if -1 < d {
		goto D
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bw, 16883995)
	a = m.M
	h = bv
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		c = L
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		c = L
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = L
	goto a
D:
	if d == 0 {
		h = 19690960
		goto d
	}
	if !(uint32(d) < 2147483631) {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, by, 16905618)
		a = m.M
		h = bx
		goto d
	}
	g = Fn2589(m, d+17)
	a = m.M
	if g == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aR {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aR + 1
G:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(bz)
	aT = g
H:
	aU = aT
I:
	h = aU
	goto d
F:
	aS = Fn4493(m)
	a = m.M
	if aS != 0 {
		aT = aS
		goto H
	}
	aU = 0
	goto I
E:
	aX = 16
	t = h + aX
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = t
	aY = 8
	bA = *(*int32)(unsafe.Add(a, uint32(h+aY)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bA
	*(*int32)(unsafe.Add(a, uint32(b+aY))) = d
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(uint32(k) < uint32(H)) {
		c = b
		goto a
	}
	aj = J + K
	aZ = aj - k
	if f < 1 {
		goto s
	}
	N = k
	O = 0
	u = t
	a0 = aZ
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a1 == 9 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a1)
	a2 = 1
	a3 = u + a2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch bB + -10 {
	case 0, 3:
		goto L
	default:
		al = O + a2
		am = a3
	}
k:
	a5 = a0 + -1
	if a5 != 0 {
		N = N + 1
		O = al
		u = am
		a0 = a5
		goto J
	}
	c = b
	goto a
K:
	a4 = base.I32_rem_s(O, f)
	ak = f - a4
	if ak == 0 {
		goto M
	}
	base.MemoryFill(m, u, int32(32), ak)
M:
	al = ak + O
	am = u + f - a4
	goto k
L:
	al = 0
	am = a3
	goto k
t:
	an = k
	P = t
	a7 = a6
N:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a8 == 9 {
		ao = P
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a8)
	ao = P + 1
O:
	a9 = an + 1
	ba = a7 + -1
	if ba != 0 {
		an = a9
		P = ao
		a7 = ba
		goto N
	}
	bb = a9
	bc = ao
	goto u
v:
	l = bb
	Q = bc
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bd == 9 {
		R = Q
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bd)
	R = Q + 1
Q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if be == 9 {
		S = R
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(be)
	S = R + 1
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if bf == 9 {
		T = S
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bf)
	T = S + 1
S:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if bg == 9 {
		bh = T
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bg)
	bh = T + 1
T:
	bi = l + 4
	if bi != aj {
		l = bi
		Q = bh
		goto P
	}
	c = b
	goto a
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, az, l, aA, aB, aC, n, K, aD, aE, ag, aF, g, ah, o, aG int32
	var aH, ai, f, p, aI, aJ, q, i, h, b, r, aj, aK, c, L, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, N, ak, al, O, s, am, P int32
	var an, t, aV, j, k, Q, aW, ao, aX, ap, aq, aY, R, u, S, T int32
	var U, v, ar, w, x, aZ, a0, V, y, W, X, Y, z, as, A, B int32
	var a1, Z, C, aa, ab, ac, D, at, E, F, a2, a3, G, au, av, aw int32
	var H, a4, a5, a6, a7, ad, a8, a9, ax, d, e, ba, ay, I, bb, bc int32
	var ae, bd, J int32
	_, _, _ = aF, a0, a3
	af = 0
	az = m.G0
	l = az - 32
	m.G0 = l
	if -1 < l1 {
		goto p
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aB, 16984571)
	a = m.M
	f = aA
i:
	if f == 0 {
		J = af
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if p == 0 {
		q = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aI == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+20)))
	q = aJ
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	i = l0 + l1
	if uint32(i) <= uint32(l0) {
		ay = q
		I = p
		goto r
	}
	h = l0
	b = q
s:
	r = h + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 92 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
u:
	d = r
	e = b + 1
a:
	if uint32(d) < uint32(i) {
		h = d
		b = e
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+256)))
	ay = e
	I = ba
r:
	if I == 0 {
		ae = f
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if bb == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I+20)))
	ae = bc
k:
	bd = Fn776(m, f, ay-ae)
	a = m.M
	J = bd
c:
	m.G0 = l + 32
	return J
p:
	aC = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if K == aC {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = aE + -1
	g = K
x:
	*(*int32)(unsafe.Add(a, uint32(g+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+264))) = af
	*(*int64)(unsafe.Add(a, uint32(g+256))) = 0
	if l1 == 0 {
		ai = g
		goto y
	}
	if uint32(l1) < 257 {
		goto l
	}
	ah = Fn770(m, 0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+256))) = ah
	if ah != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if aG != 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))) = g
m:
	ai = 0
y:
	f = ai
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(g+260))) = l1
	f = g
	goto i
w:
	ag = Fn2579(m, 272)
	a = m.M
	if ag != 0 {
		g = ag
		goto x
	}
	aF = Fn4493(m)
	a = m.M
	goto m
z:
	Fn2582(m, g)
	a = m.M
	goto m
q:
	q = p + 16
	goto j
t:
	if r != i {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aK, 16878077)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if G == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	if av != 0 {
		goto d
	}
	Fn2323(m, G)
	a = m.M
d:
	aw = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	if a4 != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))) = f
	J = aw
	goto c
o:
	if uint32(i) <= uint32(c) {
		d = c
		e = ad
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[13]))))
	if a9&16 != 0 {
		goto C
	}
	ax = c
D:
	d = ax
	e = ad
	goto a
B:
	Fn2582(m, f)
	a = m.M
	J = aw
	goto c
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 != -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
F:
	a7 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	goto u
A:
	c = h + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch L + -10 {
	case 0:
		d = c
		e = b
		goto a
	default:
		goto E
	case 24:
		goto G
	case 29:
		goto H
	case 38, 39, 40, 41, 42, 43, 44, 45:
		goto I
	case 82:
		goto J
	case 87:
		goto K
	case 88:
		goto L
	case 92:
		goto M
	case 100:
		goto N
	case 104:
		goto O
	case 106:
		goto P
	case 108:
		goto Q
	case 110:
	}
	Q = h + 3
	if uint32(i) <= uint32(Q) {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[14]))))
	if 15 < uint32(ao) {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[14]))))
	if 15 < uint32(ap&255) {
		goto e
	}
	aq = 4
	aY = ap | ao<<(uint(aq)%32)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	d = h + aq
	e = b + 1
	goto a
I:
	N = L + -48
	if uint32(i) <= uint32(c) {
		j = c
		k = N
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak&248 != 48 {
		j = c
		k = N
		goto b
	}
	al = 3
	O = N<<(uint(al)%32) + ak + -48
	s = h + al
	if uint32(i) <= uint32(s) {
		j = s
		k = O
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am&248 != 48 {
		j = s
		k = O
		goto b
	}
	P = h + 4
	an = O<<3 + am
	t = an + -48
	if uint32(an) < 304 {
		j = P
		k = t
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aV != -1 {
		j = P
		k = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	j = P
	k = t
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	d = j
	e = b + 1
	goto a
K:
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	d = c
	e = b + 1
	goto a
Q:
	aT = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	d = c
	e = b + 1
	goto a
O:
	aS = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aS)
	d = c
	e = b + 1
	goto a
N:
	aR = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	d = c
	e = b + 1
	goto a
P:
	aQ = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aQ)
	d = c
	e = b + 1
	goto a
M:
	aP = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aP)
	d = c
	e = b + 1
	goto a
L:
	aO = 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	d = c
	e = b + 1
	goto a
G:
	aN = 34
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	d = c
	e = b + 1
	goto a
H:
	aM = 39
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	d = c
	e = b + 1
	goto a
J:
	aL = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	d = c
	e = b + 1
	goto a
e:
	if l2 == 0 {
		goto R
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if u == 0 {
		w = R
		x = u
		goto f
	}
	if u != R&255 {
		w = R
		x = u
		goto f
	}
	S = l2 + 1
	T = 16795052
S:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if v == 0 {
		w = U
		x = v
		goto f
	}
	ar = 1
	if v == U&255 {
		S = S + ar
		T = T + ar
		goto S
	}
	w = U
	x = v
f:
	if x-w&255 != 0 {
		goto T
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l))) = h - l0
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = Fn4454(m, aZ, 16915282, l)
	a = m.M
	goto n
T:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		A = V
		B = y
		goto g
	}
	if y != V&255 {
		A = V
		B = y
		goto g
	}
	W = l2 + 1
	X = 16913576
U:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if z == 0 {
		A = Y
		B = z
		goto g
	}
	as = 1
	if z == Y&255 {
		W = W + as
		X = X + as
		goto U
	}
	A = Y
	B = z
g:
	if B-A&255 == 0 {
		a1 = 63
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
		ad = b + 1
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if C == 0 {
		E = Z
		F = C
		goto h
	}
	if C != Z&255 {
		E = Z
		F = C
		goto h
	}
	aa = l2 + 1
	ab = 16892376
V:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D == 0 {
		E = ac
		F = D
		goto h
	}
	at = 1
	if D == ac&255 {
		aa = aa + at
		ab = ab + at
		goto V
	}
	E = ac
	F = D
h:
	if F-E&255 == 0 {
		ad = b
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l2
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = Fn4454(m, a2, 16823826, l+16)
	a = m.M
	goto n
C:
	ax = Q
	goto D
v:
	ae = I + 16
	goto k
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, l, U, bT, ay, V, W, bU, z, bV, az, bW, v, aA, aB, w int32
	var A, aC, aD, aE, X, aF, bX, bY, aG, aH, bZ, x, b0, b1, b2, b3 int32
	var b4, n, B, y, Y, aI, aJ, Z, C, aa, ab, aK, aL, aM, ac, aN int32
	var b5, aO, ad, ae, j, b6, s, af, b7, b8, b9, ca, aP, aQ, t, cb int32
	var aR, cc, aS, ag, aT, aU, cd, o, aV, aW, p, aX, aY, D, ah, E int32
	var ai, aj, aZ, a0, a1, ak, a2, ce, a3, al, am, an, a4, a5, a6, a7 int32
	var cf, cg, ch, F, ao, a8, G, H, ci, cj, a9, q, ba, bb, bc, bd int32
	var ap, be, ck, bf, cl, g, bg, bh, I, J, cm, cn, bi, r, bj, bk int32
	var bl, bm, aq, bn, co, bo, cp, ar, b, as, bp, cq, cr, u, bq, br int32
	var cs, e, ct, K, cu, cv, cw, cx, cy, bs, cz, bt, cA, cB, bu, cC int32
	var cD, h, cE, cF, bv, cG, bw, at, cH, cI, au, L, bx, N, by, bz int32
	var bA, i, cJ, cK, bB, cL, bC, av, cM, cN, aw, O, bD, bE, bF, P int32
	var bG, cO, Q, R, bH, ax, bI, bJ, k, c, f, bK, bL, bM, bN, S int32
	var bO, bP, T, bQ, bR, d int32
	_, _, _ = cc, cy, cC
	bS = m.G0
	l = bS - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	switch l1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
k:
	aY = 4
	D = l4 + aY
	ah = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if ah == E {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if ai != 0 {
		goto H
	}
	aj = ah
I:
	if aj != E {
		goto J
	}
	am = 1
s:
	if am != 0 {
		goto r
	}
	an = 0
	if l3 == an {
		d = an
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	d = an
a:
	m.G0 = l + 16
	return d
d:
	if 0 <= p {
		goto L
	}
	d = -1
	goto a
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if Z == C {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if aa != 0 {
		goto M
	}
	ab = Z
N:
	if ab != C {
		goto O
	}
	ae = 1
t:
	if ae != 0 {
		goto k
	}
	j = Fn1785(m, l0)
	a = m.M
	if j != 0 {
		goto P
	}
	d = -1
	goto a
F:
	y = Fn903(m, l2, l0)
	a = m.M
	if y != 0 {
		goto Q
	}
	d = -1
	goto a
E:
	U = 0
	if l0 == U {
		n = U
		goto b
	}
	if l2 == 0 {
		n = U
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bT+84)))
	if ay&67108864 == 0 {
		goto R
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	bU = Fn4006(m, W, 2)
	a = m.M
	if bU == V {
		goto S
	}
	z = W + 88
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	bW = *(*int32)(unsafe.Add(a, _consts[19]))
	v = Fn3310(m, 16900528)
	a = m.M
	if v == az {
		goto l
	}
	Fn4458(m, W, bW, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	Fn2323(m, v)
	a = m.M
l:
	w = 0
	Fn4471(m, 16900479, w)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if A == w {
		n = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		n = w
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		n = w
		goto b
	}
	Fn2323(m, A)
	a = m.M
	B = 0
m:
	p = B
	goto d
b:
	B = n
	goto m
R:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if bZ&64 != 0 {
		goto T
	}
	x = l0
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+84)))
	if -1 < b1 {
		goto g
	}
	if -1 < ay {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if b2&1073741824 == 0 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if b3&64 == 0 {
		goto g
	}
	b4 = Fn2866(m, x, l2)
	a = m.M
	B = b4
	goto m
S:
	aE = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aE < 1 {
		n = V
		goto b
	}
	X = l2 + 16
	aF = aE
V:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	bY = Fn4470(m, l0, bX)
	a = m.M
	if bY != 0 {
		goto W
	}
	aG = aF + -1
	if aG == 0 {
		n = V
		goto b
	}
	X = X + 4
	aF = aG
	goto V
W:
	B = 1
	goto m
g:
	n = base.B2i32(x == l2)
	goto b
T:
	x = aH
	goto U
Q:
	Y = Fn2345(m, y)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		p = Y
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		p = Y
		goto d
	}
	Fn2323(m, y)
	a = m.M
	p = Y
	goto d
n:
	ae = ad
	goto t
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if aM < 1 {
		ad = aL
		goto n
	}
	ac = aa + 16
	aN = aM
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 == C {
		goto Y
	}
	aO = aN + -1
	if aO == 0 {
		ad = aL
		goto n
	}
	ac = ac + 4
	aN = aO
	goto X
Z:
	ad = base.B2i32(C == 19638760)
	goto n
O:
	aK = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if aK != 0 {
		ab = aK
		goto N
	}
	goto Z
Y:
	ae = 1
	goto t
P:
	b6 = m.G0
	s = b6 - 16
	m.G0 = s
	af = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if af == 19634640 {
		goto h
	}
	if af == 19635216 {
		goto h
	}
	b7 = Fn2866(m, af, 19634640)
	a = m.M
	if b7 != 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	b9 = Fn2866(m, b8, 19635216)
	a = m.M
	if b9 != 0 {
		goto h
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	o = -1
f:
	m.G0 = s + 16
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		p = o
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		p = o
		goto d
	}
	Fn2323(m, j)
	a = m.M
	p = o
	goto d
h:
	ca = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ca != 19646544 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aP != -1 {
		aU = aP
		goto u
	}
aa:
	aQ = Fn2347(m, j)
	a = m.M
	if aQ != -1 {
		aU = aQ
		goto u
	}
	t = Fn4477(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	if cb == aR {
		goto ab
	}
	Fn4456(m, t)
	a = m.M
	o = -1
	goto f
u:
	cd = Fn2663(m, l2, j, aU, s+12)
	a = m.M
	o = cd
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	cc = Fn4454(m, aR, 17017394, s)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		o = -1
		goto f
	}
	ag = -1
	aT = aS + ag
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		o = ag
		goto f
	}
	Fn2323(m, t)
	a = m.M
	o = ag
	goto f
L:
	if p == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l0
	d = 0
	goto a
r:
	a5 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	a7 = 4
	cf = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if cg&a7 != 0 {
		goto ad
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	F = -1
ae:
	if F < 0 {
		d = a5
		goto a
	}
	ao = 0
	a8 = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	if H == a8 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))) = cj + -1
	Fn2386(m, H)
	a = m.M
	q = H
ag:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ap = q + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = ap
	be = q + -4
	ck = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | ck&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ao
	bf = ba + 3824
	cl = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cl + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap
	g = q
ah:
	if g == 0 {
		d = a5
		goto a
	}
	if l3 == 0 {
		b = ao
		goto v
	}
	bg = 0
	bh = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	if J == bh {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20]))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21]))) = cn + -1
	Fn2386(m, J)
	a = m.M
	r = J
aj:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+3836)))
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aq = r + -8
	*(*int32)(unsafe.Add(a, uint32(bm))) = aq
	bn = r + -4
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm | co&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = bg
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bg
	bo = bj + 3824
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl))) = aq
	ar = r
ak:
	if ar != 0 {
		b = ar
		goto v
	}
	k = 1
	c = -1
	f = 0
c:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto w
	}
	Fn2323(m, g)
	a = m.M
w:
	if f == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
o:
	if k == 0 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto p
	}
	Fn2323(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		d = c
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		d = c
		goto a
	}
	Fn2323(m, T)
	a = m.M
	d = c
	goto a
q:
	am = al
	goto s
H:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if a1 < 1 {
		al = a0
		goto q
	}
	ak = ai + 16
	a2 = a1
al:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ce == E {
		goto am
	}
	a3 = a2 + -1
	if a3 == 0 {
		al = a0
		goto q
	}
	ak = ak + 4
	a2 = a3
	goto al
an:
	al = base.B2i32(E == 19638760)
	goto q
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj+128)))
	if aZ != 0 {
		aj = aZ
		goto I
	}
	goto an
am:
	am = 1
	goto s
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	F = ch
	goto ae
ao:
	g = a8
	goto ah
af:
	a9 = Fn4588(m, 19608672)
	a = m.M
	if a9 == 0 {
		goto ao
	}
	q = a9
	goto ag
v:
	if F == 0 {
		goto x
	}
	as = 16
	bp = F
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+as)))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = *(*int32)(unsafe.Add(a, uint32(u+788)))
	if uint32(bq) <= uint32(l) {
		goto y
	}
	if uint32(l) < uint32(bq+-16384) {
		goto y
	}
	br = 16885377
	cs = m.G0
	e = cs - 112
	m.G0 = e
	ct = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if uint32(e) < uint32(ct) {
		goto aq
	}
	K = u + 44
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	if cu != 0 {
		bt = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	cv = *(*int32)(unsafe.Add(a, uint32(u+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = br
	cw = base.I32_div_s(cv-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cw
	cx = *(*int32)(unsafe.Add(a, _consts[19]))
	cy = Fn4459(m, u, cx, 16832682, e+16)
	a = m.M
	bs = -1
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cz + bs
	bt = bs
ar:
	m.G0 = e + 112
	if bt != 0 {
		goto e
	}
y:
	cD = Fn1194(m, cr, l1, l2, l3, l+8)
	a = m.M
	if cD < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+84)))
	if cF&33554432 == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
as:
	cG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bw = g + 8
	at = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cG <= at {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = at + 1
	cH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(cH+at<<2))) = h
	au = 0
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < au {
		goto au
	}
	if 1073741823 < L {
		goto B
	}
	bx = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto B
	}
	Fn2323(m, h)
	a = m.M
B:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto e
	}
	bJ = N
av:
	Fn2323(m, bJ)
	a = m.M
e:
	k = 1
	c = -1
	f = b
	goto c
aw:
	ar = bh
	goto ak
ai:
	bi = Fn4588(m, 19608672)
	a = m.M
	if bi == 0 {
		goto aw
	}
	r = bi
	goto aj
x:
	P = Fn1265(m, l0, g, l4)
	a = m.M
	bG = int32(uint32(P) >> 31)
	if P < 0 {
		k = bG
		c = P
		f = b
		goto c
	}
	if l3 == 0 {
		k = bG
		c = P
		f = b
		goto c
	}
	cO = Fn1265(m, l0, b, D)
	a = m.M
	if cO <= -1 {
		goto ax
	}
	k = 0
	c = 0
	f = b
	goto c
aq:
	cA = *(*int32)(unsafe.Add(a, uint32(u+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	cB = base.I32_div_s(cA-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	bu = e + 32
	cC = Fn9512(m, bu, 80, 16832638, e)
	a = m.M
	Fn5245(m, 16868904, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if i == 0 {
		goto j
	}
	if i == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+84)))
	if cK&33554432 == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bC = b + 8
	av = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cL <= av {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = av + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cM+av<<2))) = i
	aw = 0
D:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if -1 < aw {
		goto aA
	}
	if 1073741823 < O {
		goto e
	}
	bD = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD == 0 {
		bJ = i
		goto av
	}
	goto e
z:
	Fn4503(m, 16937432, 569)
	a = m.M
	au = -1
	goto A
at:
	cI = Fn1700(m, g, h)
	a = m.M
	au = cI
	goto A
au:
	if 1073741823 < L {
		goto i
	}
	bA = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
	goto i
j:
	bF = bp + -1
	if bF != 0 {
		as = as + 4
		bp = bF
		goto ap
	}
	goto x
C:
	Fn4503(m, 16937432, 569)
	a = m.M
	aw = -1
	goto D
az:
	cN = Fn1700(m, b, i)
	a = m.M
	aw = cN
	goto D
aA:
	if 1073741823 < O {
		goto j
	}
	bE = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
	goto j
ax:
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R == 0 {
		k = Q
		c = -1
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if !(bH <= 1073741823) {
		k = Q
		c = -1
		f = b
		goto c
	}
	ax = -1
	bI = bH + ax
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		k = Q
		c = ax
		f = b
		goto c
	}
	Fn2323(m, R)
	a = m.M
	k = Q
	c = ax
	f = b
	goto c
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aF, b, aG, k, L, aH, aI, c, N, aJ, aK, p, q, aL, aM int32
	var O, P, t, l, Q, R, S, T, U, u, V, aN, W, aO, n, X int32
	var v, d, aP, Y, Z, w, x, aa, ab, ac, e, aQ, aR, ad, aS, aT int32
	var y, f, aU, aV, aW, ae, r, s, af, aX, z, ag, aY, A, ah, ai int32
	var B, aj, aZ, ak, C, al, am, D, an, ao, o, a0, ap, aq, ar, as int32
	var E, at, au, av, g, a1, a2, F, aw, a3, a4, G, ax, H, ay, a5 int32
	var a6, az, I, aA, a7, a8, J, aB, aC, a9, K, h, aD, aE, i int32
	j = 0
	aF = m.G0
	b = aF - 16
	m.G0 = b
	aG = Fn2340(m, l0, 19702536, b+12)
	a = m.M
	if aG < j {
		i = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	L = 4
	aH = *(*int32)(unsafe.Add(a, uint32(k+L)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&L == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c != 0 {
		goto m
	}
	n = 19731580
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n == 0 {
		goto n
	}
	if c < 1 {
		goto d
	}
	if N < 1 {
		goto o
	}
	X = 0
	v = X
	d = X
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(aP+v<<2+16)))
	Z = N
	w = l1 + 16
	x = l2
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == Y {
		goto r
	}
	ab = 4
	ac = Z + -1
	if ac != 0 {
		Z = ac
		w = w + ab
		x = x + ab
		goto q
	}
	o = Y
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
s:
	*(*int32)(unsafe.Add(a, uint32(a0+d<<2+16))) = o
	aq = d + 1
t:
	ar = v + 1
	if ar != c {
		v = ar
		d = aq
		goto p
	}
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = Fn506(m, l0, a7)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto g
	}
	Fn2323(m, J)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = a8
	h = a9
h:
	if h == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	i = K
a:
	m.G0 = b + 16
	return i
o:
	if c == 1 {
		ay = 0
		goto u
	}
	av = 0
	g = 20
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a2+g+-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= aw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
w:
	*(*int32)(unsafe.Add(a, uint32(a1+g+-4))) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a4+g)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
x:
	*(*int32)(unsafe.Add(a, uint32(a3+g))) = G
	H = av + 2
	if c&2147483646 != H {
		av = H
		g = g + 8
		goto v
	}
	if c&1 == 0 {
		goto d
	}
	ay = H
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = ay << 2
	I = *(*int32)(unsafe.Add(a, uint32(a6+az+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
y:
	*(*int32)(unsafe.Add(a, uint32(a5+az+16))) = I
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		i = j
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		i = j
		goto a
	}
	Fn2323(m, E)
	a = m.M
	i = j
	goto a
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		K = l0
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
	K = l0
	h = k
	goto h
m:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		n = 0
		goto c
	}
	if 20 < uint32(c) {
		goto z
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aK + c<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	if q == aJ {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))) = aM + -1
	Fn2386(m, q)
	a = m.M
	t = q
A:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	l = t
B:
	Q = c << 2
	if Q == 0 {
		goto C
	}
	base.MemoryFill(m, l+16, int32(0), Q)
C:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	u = l + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	V = l + -4
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aN&3
	W = R + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	n = l
	goto c
j:
	n = 0
	goto c
D:
	P = Fn4493(m)
	a = m.M
	if P != 0 {
		l = P
		goto B
	}
	goto j
i:
	O = Fn4590(m, 19637168, c)
	a = m.M
	if O != 0 {
		t = O
		goto A
	}
	goto j
z:
	if 536870907 < uint32(c) {
		goto D
	}
	goto i
r:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+108)))
	if aR == 0 {
		o = e
		goto f
	}
	ad = 4
	aS = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&ad == 0 {
		o = e
		goto f
	}
	y = 8
	f = *(*int32)(unsafe.Add(a, uint32(e+y)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+y)))
	aW = Fn2818(m, b+y, f+aV+-1)
	a = m.M
	if aW != 0 {
		goto E
	}
	if f < 1 {
		goto k
	}
	if f == 1 {
		aj = 0
		goto F
	}
	ae = 20
	r = e + ae
	s = d<<2 + ae
	af = 0
G:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(aX+s+-4))) = z
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aY+s))) = A
	ai = 8
	B = af + 2
	if f&2147483646 != B {
		r = r + ai
		s = s + ai
		af = B
		goto G
	}
	if f&1 == 0 {
		goto k
	}
	aj = B
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aj << 2
	C = *(*int32)(unsafe.Add(a, uint32(e+16+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(aZ+d<<2+ak+16))) = C
k:
	am = f + d
	if 0 <= am {
		aq = am
		goto t
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
	i = 0
	goto a
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, P, aQ, ab, ac, ad, aR, t, aS, aT, aU, aV, aW, aX, Q int32
	var u, l, ae, af, R, ag, ah, ai, aj, h, aY, ak, i, al, aZ, am int32
	var an, ao, a0, a1, a2, a3, ap, n, aq, ar, e, as, a4, at, a5, au int32
	var a6, v, S, a7, a8, w, a9, ba, av, o, bb, x, T, bc, bd, y int32
	var be, bf, aw, p, j, bg, bh, bi, ax, U, ay, bj, bk, k, q, bl int32
	var az, bm, bn, z, bo, bp, bq, aA, br, bs, bt, bu, A, V, bv, bw int32
	var B, bx, by, aB, r, C, W, D, E, bz, aC, bA, bB, F, X, bC int32
	var bD, G, bE, bF, aD, s, c int32
	var bG, f, g, H, I, aE, J, aF, aG, Y, K, L, N, aH, O, aI float64
	var aJ, Z, d, aK, aL, bH, bI, aa, bJ, aM float64
	var aN, aO int64
	_, _, _ = bh, bk, bp
	aP = m.G0
	b = aP - 144
	m.G0 = b
	if uint32(l2) < 2 {
		goto r
	}
	P = 0
	aQ = Fn4626(m, 16943250, l2, P, 1)
	a = m.M
	if aQ == P {
		c = P
		goto a
	}
r:
	if 0 < l2 {
		goto s
	}
	bG = Fn1450(m, l0)
	a = m.M
	g = bG
t:
	aN = base.I64_reinterpret_f64(g)
	ac = base.I32_wrap_i64(int64(uint64(aN)>>52)) & 2047
	if 1074 < uint32(ac) {
		aG = g
		goto e
	}
	if 1021 < uint32(ac) {
		goto u
	}
	Y = base.F64_mul(g, float64(0))
v:
	if base.F64_ne(base.F64_abs(base.F64_sub(g, Y)), float64(0.5)) != 0 {
		d = Y
		goto w
	}
	K = base.F64_mul(g, float64(0.5))
	aO = base.I64_reinterpret_f64(K)
	ad = base.I32_wrap_i64(int64(uint64(aO)>>52)) & 2047
	if 1074 < uint32(ad) {
		aJ = K
		goto f
	}
	if 1021 < uint32(ad) {
		goto x
	}
	Z = base.F64_mul(K, float64(0))
y:
	d = base.F64_add(Z, Z)
w:
	aR = m.G0
	t = aR - 16
	m.G0 = t
	aK = base.F64_abs(d)
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aS = Fn1784(m, base.I32_trunc_sat_f64_s(d))
	a = m.M
	h = aS
b:
	m.G0 = t + 16
	c = h
a:
	m.G0 = b + 144
	return c
A:
	aY = m.G0
	ak = aY - 16
	m.G0 = ak
	i = Fn509(m, ab)
	a = m.M
	if i != 0 {
		goto B
	}
	e = -1
c:
	m.G0 = ak + 16
	if e != -1 {
		goto C
	}
	as = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	at = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if at == as {
		au = as
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = a5
D:
	if au != 0 {
		c = 0
		goto a
	}
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto g
	}
E:
	bB = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	if X == bB {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25]))) = bD + -1
	s = X
h:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = f
	c = s
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1450(m, l0)
	a = m.M
	if ab != 19619644 {
		goto A
	}
	g = f
	goto t
e:
	Y = aG
	goto v
u:
	H = base.F64_abs(g)
	I = base.F64_sub(base.F64_add(base.F64_add(H, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), H)
	if base.F64_gt(I, float64(0.5)) == 0 {
		goto G
	}
	J = base.F64_add(base.F64_add(H, I), float64(-1))
i:
	if aN < 0 {
		goto H
	}
	aF = J
I:
	aG = aF
	goto e
G:
	aE = base.F64_add(H, I)
	if base.F64_le(I, float64(-0.5)) == 0 {
		J = aE
		goto i
	}
	J = base.F64_add(aE, float64(1))
	goto i
H:
	aF = base.F64_neg(J)
	goto I
f:
	Z = aJ
	goto y
x:
	L = base.F64_abs(K)
	N = base.F64_sub(base.F64_add(base.F64_add(L, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), L)
	if base.F64_gt(N, float64(0.5)) == 0 {
		goto J
	}
	O = base.F64_add(base.F64_add(L, N), float64(-1))
j:
	if aO < 0 {
		goto K
	}
	aI = O
L:
	aJ = aI
	goto f
J:
	aH = base.F64_add(L, N)
	if base.F64_le(N, float64(-0.5)) == 0 {
		O = aH
		goto j
	}
	O = base.F64_add(aH, float64(1))
	goto j
K:
	aI = base.F64_neg(O)
	goto L
z:
	if base.F64_ne(aK, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, aU, 16845627)
		a = m.M
		h = aT
		goto b
	}
	if base.F64_eq(d, d) == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, aW, 16845668)
		a = m.M
		h = aV
		goto b
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto M
	}
	aL = d
N:
	bH = Fn9435(m, aL, t+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Q = aX + -1
	u = base.I32_div_s(Q, int32(30))
	l = Fn1781(m, u+1)
	a = m.M
	if l != 0 {
		goto O
	}
	h = 0
	goto b
M:
	aL = base.F64_neg(d)
	goto N
O:
	if Q < -29 {
		goto P
	}
	ae = 2
	bI = Fn9437(m, bH, Q-u*30+1)
	a = m.M
	aa = bI
	af = u + ae
	R = u<<(uint(ae)%32) + l + 12
Q:
	ag = base.I32_trunc_sat_f64_u(aa)
	*(*int32)(unsafe.Add(a, uint32(R))) = ag
	bJ = Fn9437(m, base.F64_sub(aa, base.F64_convert_i32_u(ag)), 30)
	a = m.M
	ah = af + -1
	if 1 < ah {
		aa = bJ
		af = ah
		R = R + -4
		goto Q
	}
P:
	if base.F64_lt(d, float64(0)) == 0 {
		h = l
		goto b
	}
	ai = l + 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2 - aj&3 | aj&-8
	h = l
	goto b
g:
	j = Fn5812(m, f, 3, e, b+28, b+24, b+140)
	a = m.M
	if j != 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = Fn1228(m, bg)
	a = m.M
	c = 0
	goto a
C:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto E
	}
	if e < 324 {
		goto S
	}
	a6 = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if S == a6 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))) = a8 + -1
	o = S
k:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = f
	c = o
	goto a
B:
	al = Fn1792(m, i)
	a = m.M
	if al != -1 {
		n = al
		goto l
	}
	aZ = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if an == aZ {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if ao == 0 {
		goto d
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = Fn4470(m, ao, a1)
	a = m.M
	if a2 == a0 {
		goto d
	}
	Fn4460(m, am)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3&3 == 2 {
		goto U
	}
	ap = 2147483647
V:
	n = ap
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		e = n
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		e = n
		goto c
	}
	Fn2323(m, i)
	a = m.M
	e = n
	goto c
d:
	n = -1
	goto l
U:
	ap = -2147483648
	goto V
S:
	if -309 < e {
		goto g
	}
	bb = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if T == bb {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))) = bd + -1
	p = T
m:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_copysign(float64(0), f)
	c = p
	goto a
T:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		a9 = *(*int32)(unsafe.Add(a, _consts[6]))
		ba = Fn1228(m, a9)
		a = m.M
		c = ba
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19603868
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < av {
		o = w
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = av + 1
	o = w
	goto k
W:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		be = *(*int32)(unsafe.Add(a, _consts[6]))
		bf = Fn1228(m, be)
		a = m.M
		c = bf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19603868
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aw {
		p = y
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aw + 1
	p = y
	goto m
R:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ax = bi - j
	U = ax + 8
	if 101 <= U {
		goto X
	}
	k = b + 32
	q = 100
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bl != 0 {
		goto Z
	}
	az = 17038680
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm - ax
	bn = m.G0
	z = bn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	if 2147483646 < uint32(q) {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bp = Fn9516(m, k, q, 16933209, bo)
	a = m.M
	if q == 0 {
		goto ac
	}
ab:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+q+-1))) = uint8(bq)
ac:
	m.G0 = z + 16
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = aA
	aM = Fn5800(m, k, aA)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[27]))
	if br != 68 {
		goto n
	}
	if base.F64_ge(base.F64_abs(aM), float64(1)) == 0 {
		goto n
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bt, 16788357)
	a = m.M
	C = bs
o:
	if k == b+32 {
		W = C
		goto p
	}
	Fn2582(m, k)
	a = m.M
	W = C
p:
	D = j + -4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j+4))) = int32(1) << (uint(E) % 32)
	if E < 8 {
		goto ad
	}
	Fn2582(m, D)
	a = m.M
ae:
	c = W
	goto a
X:
	ay = Fn2579(m, U)
	a = m.M
	if ay != 0 {
		k = ay
		q = U
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = Fn1228(m, bj)
	a = m.M
	W = 0
	goto p
Z:
	az = 17003085
	goto aa
n:
	bu = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if V == bu {
		goto af
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))) = bw + -1
	r = V
q:
	Fn2386(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = aM
	C = r
	goto o
af:
	B = Fn2589(m, 16)
	a = m.M
	if B == 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[6]))
		by = Fn1228(m, bx)
		a = m.M
		C = by
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19603868
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aB {
		r = B
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aB + 1
	r = B
	goto q
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bz + E<<2
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[28]))) = D
	goto ae
F:
	G = Fn2589(m, 16)
	a = m.M
	if G == 0 {
		bE = *(*int32)(unsafe.Add(a, _consts[6]))
		bF = Fn1228(m, bE)
		a = m.M
		c = bF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19603868
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aD {
		s = G
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aD + 1
	s = G
	goto h
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, f, J, p, K, L, N, O, P, aT, Q, aU, R, S, l, T int32
	var w, U, V, W, aV, aW, X, aX, Y, Z, aa, x, ab, q, n, aY int32
	var ac, ad, h, aZ, a0, o, r, ae, a1, a2, a3, i, a4, a5, a6, a7 int32
	var a8, a9, ba, s, af, ag, c, ah, ai, aj, bb, bc, bd, ak, al, be int32
	var t, bf, bg, u, bh, bi, am, an, bj, ao, ap, y, aq, ar, z, bk int32
	var e, bl, bm, bn, as, A, B, at, bo, au, av, bp, bq, aw, ax, C int32
	var ay, az, br, bs, bt, g, aA, aB, d, aC, D, aD, v, E, F, bu int32
	var aE, aF, bv, bw, aG, aH, bx, G, aI, aJ, by, bz, j, aK, aL, aM int32
	var H, aN, aO, aP, k, bA, I, aQ, aR, b int32
	_ = a9
	aS = m.G0
	f = aS - 16
	m.G0 = f
	J = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	L = int32(uint32(K) >> 3)
	if L != 1 {
		goto f
	}
	if p&-8 != 8 {
		goto f
	}
	N = 12
	O = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (p^K)&3 != 0 {
		goto q
	}
	aT = base.I32_div_s(P, O)
	R = aT
r:
	S = -1
	l = Fn1784(m, R)
	a = m.M
	if l == 0 {
		b = S
		goto a
	}
	if l3 == 0 {
		goto g
	}
	T = 12
	w = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	V = 8
	W = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if (W^aV)&3 != 0 {
		goto s
	}
	aW = base.I32_rem_s(U, w)
	Y = aW
t:
	Z = Fn1784(m, Y*(1-W&3))
	a = m.M
	if Z != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		b = S
		goto a
	}
	x = -1
	ab = aa + x
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		b = x
		goto a
	}
	Fn2323(m, l)
	a = m.M
	b = x
a:
	m.G0 = f + 16
	return b
f:
	if uint32(p) < 2408 {
		goto h
	}
	if L-int32(uint32(p)>>3) < 151 {
		goto h
	}
	q = -1
	n = Fn3310(m, 16876086)
	a = m.M
	if n != 0 {
		goto v
	}
	h = 0
w:
	if h == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aZ = 0
	a0 = m.G0
	o = a0 - 16
	m.G0 = o
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if h == aZ {
		goto x
	}
	i = Fn2348(m, h, 16919796)
	a = m.M
	if i != 0 {
		goto y
	}
	c = 0
b:
	m.G0 = o + 16
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	if c == 0 {
		b = q
		goto a
	}
	aj = 4
	bb = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&aj == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd == 2 {
		goto A
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, be, 17021062)
	a = m.M
	b = q
	goto a
q:
	Q = -1
	aU = base.I32_div_s(P+Q, O)
	R = aU ^ Q
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	b = 0
	goto a
s:
	X = -1
	aX = base.I32_rem_s(U+X, w)
	Y = w + (aX ^ X)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	goto g
h:
	z = -1
	bk = Fn1855(m, l0, l1, f+12, f+8)
	a = m.M
	if bk < 0 {
		b = z
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	switch bl & 3 {
	case 0:
		goto B
	default:
		k = e
	case 2:
		goto C
	}
e:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA
	if l3 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	b = 0
	goto a
v:
	aY = Fn4799(m, n)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	h = aY
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if ae == 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if a1 != 0 {
		c = 0
		goto b
	}
E:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, r, a3, 16896653)
	a = m.M
	c = a2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	a4 = Fn2373(m, i)
	a = m.M
	if a4 != 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = Fn4459(m, r, a8, 16904163, o)
	a = m.M
	s = a7
G:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		c = s
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		c = s
		goto b
	}
	Fn2323(m, i)
	a = m.M
	c = s
	goto b
F:
	ba = Fn910(m, r, i, 16963338, f)
	a = m.M
	s = ba
	goto G
A:
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&1 == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&1 != 0 {
		goto I
	}
H:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bj, 17021019)
	a = m.M
	b = q
	goto a
I:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l3 == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
K:
	y = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		b = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		b = y
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = y
	goto a
m:
	as = 8
	A = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	B = *(*int32)(unsafe.Add(a, uint32(e+as)))
	if 15 < uint32(A|B) {
		goto M
	}
	at = 12
	bo = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	au = 1
	av = 3
	bp = *(*int32)(unsafe.Add(a, uint32(e+at)))
	bq = Fn1835(m, base.I64_extend_i32_s(bo*(au-A&av))+base.I64_extend_i32_s(bp*(au-B&av)))
	a = m.M
	g = bq
c:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		b = z
		goto a
	}
	D = -1
	aD = aC + D
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b = D
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = D
	goto a
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bn&3 != 2 {
		k = e
		goto e
	}
	goto m
C:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if bm&3 == 0 {
		goto m
	}
	k = e
	goto e
M:
	aw = 3
	ax = A & aw
	if B&aw != 2 {
		goto O
	}
	if ax != 2 {
		goto P
	}
	C = Fn1858(m, e, l1)
	a = m.M
	if C != 0 {
		goto Q
	}
	g = 0
	goto c
O:
	if ax != 2 {
		goto R
	}
	bs = Fn1857(m, e, l1)
	a = m.M
	g = bs
	goto c
P:
	br = Fn1857(m, l1, e)
	a = m.M
	g = br
	goto c
Q:
	ay = C + 8
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 2 - az&3 | az&-8
	g = C
	goto c
R:
	bt = Fn1858(m, e, l1)
	a = m.M
	g = bt
	goto c
N:
	v = 19674576
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(E|F) {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aE = 1
	aF = 3
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	bw = Fn1835(m, base.I64_extend_i32_s(bu*(aE-F&aF))-base.I64_extend_i32_s(bv*(aE-E&aF)))
	a = m.M
	j = bw
d:
	if j != 0 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		b = z
		goto a
	}
	H = -1
	aN = aM + H
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		b = H
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = H
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	k = g
	goto e
S:
	aG = 3
	aH = E & aG
	if F&aG != 2 {
		goto U
	}
	if aH != 2 {
		goto V
	}
	bx = Fn1857(m, v, d)
	a = m.M
	j = bx
	goto d
U:
	if aH != 2 {
		goto W
	}
	by = Fn1858(m, d, v)
	a = m.M
	j = by
	goto d
V:
	G = Fn1858(m, d, v)
	a = m.M
	if G == 0 {
		j = 0
		goto d
	}
	aI = G + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 2 - aJ&3 | aJ&-8
	j = G
	goto d
W:
	bz = Fn1857(m, d, v)
	a = m.M
	j = bz
	goto d
D:
	I = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		b = I
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		b = I
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = I
	goto a
}
func Fn2493(m *base.Module) {
	a := m.M
	var bC, bD, d, aa, ab, bE, ac, p, q, ad, ae, bF, bG, af, ag, bH int32
	var r, ah, bI, bJ, bK, bL, s, bM, bN, bO, t, ai, aj, ak, al, am int32
	var bP, u, v, an, ao, ap, aq, ar, bQ, w, x, as, at, au, av, aw int32
	var bR, ax, bS, bT, bU, bV, y, ay, az, aA, aB, aC, bW, z, A, aD int32
	var aE, aF, aG, aH, bX, B, C, aI, aJ, aK, aL, aM, bY, aN, bZ, aO int32
	var b0, aP, D, E, aQ, aR, b1, b2, aS, aT, b3, F, aU, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, G, aV, aW, aX, aY, aZ, ce, H, I int32
	var a0, a1, a2, a3, a4, cf, J, K, a5, a6, a7, a8, a9, cg, ba, ch int32
	var bb, ci, bc, L, N, bd, be, cj, ck, bf, bg, cl, O, bh, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, bi, cv, cw, cx, c, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, bj, cJ, cK, i, bk, P, cL, g, cM int32
	var cN, cO, cP, cQ, bl, Q, cR, R, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var bm, c0, c1, e, bn, c2, c3, bo, j, h, bp, S, bq, br, c4, c5 int32
	var c6, bs, T, c7, c8, bt, c9, da, U, V, W, bu, db, b, f, X int32
	var dc, bv, dd, de, bw int32
	var df, Y, dg, k, l, bx, dh, di, Z, dj, n, o, by, dk, dl, dm int64
	var dn, do, dp, bz, dq, dr, ds, bA, dt, du, dv, bB, dw, dx, dy, dz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bE, bF, bG, bH, bI, bL, bN, bS, bU, bZ, b0, b1, b2, b3, b7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b8, b9, cc, ch, ci, cj, ck, cl, cp, cq, cr, cw, cQ, cZ, c3, c6
	bC = 0
	bD = m.G0
	d = bD - 48
	m.G0 = d
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19624704
	Fn2464(m, 17032651, d+32)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[32]))
	if ab == aa {
		goto a
	}
	if ab == 19624704 {
		goto a
	}
	bE = 19930064
	ac = 10000
	p = 0
j:
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if q != 0 {
		goto k
	}
	ad = 1
l:
	*(*int32)(unsafe.Add(a, _consts[33])) = ad
	if q == 0 {
		goto m
	}
	ae = p + -1
	if uint32(p) < 2 {
		goto n
	}
	bF = Fn9168(m)
	a = m.M
o:
	if uint32(ae) < 100 {
		goto p
	}
	af = 100
q:
	ag = ac + -1
	if ag != 0 {
		ac = ag
		p = af
		goto j
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
m:
	bH = 0
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	if r != 0 {
		goto r
	}
	ah = 19624704
s:
	*(*int32)(unsafe.Add(a, _consts[32])) = ah
	if r != 0 {
		goto t
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = 19624768
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bJ) <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
t:
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bK
a:
	bL = 0
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(s)
	bM = *(*int32)(unsafe.Add(a, _consts[38]))
	if bM != 0 {
		goto u
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	*(*int32)(unsafe.Add(a, _consts[39])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[40]))
	t = bO
v:
	if 0 < t {
		aj = t
		goto w
	}
	Fn2448(m, 19624796)
	a = m.M
	ai = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = ai
	aj = ai
w:
	ak = (16 - aj) << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[41])))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[41]))) = am
	bP = *(*int32)(unsafe.Add(a, _consts[40]))
	u = bP + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = u
	if al == am {
		t = u
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = al
	v = u
x:
	if 0 < v {
		ao = v
		goto y
	}
	Fn2448(m, 19624796)
	a = m.M
	an = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = an
	ao = an
y:
	ap = (16 - ao) << 2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41]))) = ar
	bQ = *(*int32)(unsafe.Add(a, _consts[40]))
	w = bQ + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = w
	if aq == ar {
		v = w
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = aq
	x = w
z:
	if 0 < x {
		at = x
		goto A
	}
	Fn2448(m, 19624796)
	a = m.M
	as = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = as
	at = as
A:
	au = (16 - at) << 2
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41]))) = aw
	bR = *(*int32)(unsafe.Add(a, _consts[40]))
	ax = bR + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = ax
	if av == aw {
		x = ax
		goto z
	}
	bS = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = av
u:
	bT = *(*int32)(unsafe.Add(a, _consts[38]))
	if bT != 0 {
		goto B
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	*(*int32)(unsafe.Add(a, _consts[39])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[40]))
	y = bV
C:
	if 0 < y {
		az = y
		goto D
	}
	Fn2448(m, 19624796)
	a = m.M
	ay = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = ay
	az = ay
D:
	aA = (16 - az) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[41])))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[41]))) = aC
	bW = *(*int32)(unsafe.Add(a, _consts[40]))
	z = bW + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = z
	if aB == aC {
		y = z
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aB
	A = z
E:
	if 0 < A {
		aE = A
		goto F
	}
	Fn2448(m, 19624796)
	a = m.M
	aD = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = aD
	aE = aD
F:
	aF = (16 - aE) << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41]))) = aH
	bX = *(*int32)(unsafe.Add(a, _consts[40]))
	B = bX + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = B
	if aG == aH {
		A = B
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = aG
	C = B
G:
	if 0 < C {
		aJ = C
		goto H
	}
	Fn2448(m, 19624796)
	a = m.M
	aI = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = aI
	aJ = aI
H:
	aK = (16 - aJ) << 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41]))) = aM
	bY = *(*int32)(unsafe.Add(a, _consts[40]))
	aN = bY + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = aN
	if aL == aM {
		C = aN
		goto G
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = aL
B:
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	if aO == 1 {
		goto b
	}
	if aO == 19624704 {
		goto b
	}
	b0 = 19927864
	aP = 10000
	D = 0
I:
	E = *(*int32)(unsafe.Add(a, _consts[46]))
	if E != 0 {
		goto J
	}
	aQ = 1
K:
	*(*int32)(unsafe.Add(a, _consts[46])) = aQ
	if E == 0 {
		goto L
	}
	aR = D + -1
	if uint32(D) < 2 {
		goto M
	}
	b1 = Fn9168(m)
	a = m.M
N:
	if uint32(aR) < 100 {
		goto O
	}
	aS = 100
P:
	aT = aP + -1
	if aT != 0 {
		aP = aT
		D = aS
		goto I
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
L:
	b3 = 0
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	if F != 0 {
		goto Q
	}
	aU = 19624704
R:
	*(*int32)(unsafe.Add(a, _consts[45])) = aU
	if F != 0 {
		goto S
	}
	Fn2493(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(b4) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
S:
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = b5
b:
	b6 = Fn2494(m)
	a = m.M
	if b6 != 0 {
		goto T
	}
	b7 = 0
	df = *(*int64)(unsafe.Add(a, _consts[47]))
	Y = df + 1
	*(*int64)(unsafe.Add(a, _consts[47])) = Y
	dg = *(*int64)(unsafe.Add(a, _consts[48]))
	k = dg
U:
	if Y <= k {
		goto V
	}
	b8 = 0
	l = *(*int64)(unsafe.Add(a, _consts[48]))
	if l == k {
		goto W
	}
	bx = l
X:
	*(*int64)(unsafe.Add(a, _consts[48])) = bx
	if l != k {
		k = l
		goto U
	}
V:
	b9 = 0
	dh = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = dh + 1
	ca = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ca + 1
T:
	cb = *(*int32)(unsafe.Add(a, _consts[38]))
	if cb != 0 {
		goto Y
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	*(*int32)(unsafe.Add(a, _consts[39])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[40]))
	G = cd
Z:
	if 0 < G {
		aW = G
		goto aa
	}
	Fn2448(m, 19624796)
	a = m.M
	aV = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = aV
	aW = aV
aa:
	aX = (16 - aW) << 2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[41])))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[41]))) = aZ
	ce = *(*int32)(unsafe.Add(a, _consts[40]))
	H = ce + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = H
	if aY == aZ {
		G = H
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aY
	I = H
ab:
	if 0 < I {
		a1 = I
		goto ac
	}
	Fn2448(m, 19624796)
	a = m.M
	a0 = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = a0
	a1 = a0
ac:
	a2 = (16 - a1) << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41]))) = a4
	cf = *(*int32)(unsafe.Add(a, _consts[40]))
	J = cf + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = J
	if a3 == a4 {
		I = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = a3
	K = J
ad:
	if 0 < K {
		a6 = K
		goto ae
	}
	Fn2448(m, 19624796)
	a = m.M
	a5 = 16
	*(*int32)(unsafe.Add(a, _consts[40])) = a5
	a6 = a5
ae:
	a7 = (16 - a6) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41])))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41]))) = a9
	cg = *(*int32)(unsafe.Add(a, _consts[40]))
	ba = cg + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = ba
	if a8 == a9 {
		K = ba
		goto ad
	}
	ch = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = a8
Y:
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	if bb == 1 {
		goto c
	}
	if bb == 19624704 {
		goto c
	}
	ci = 19927864
	bc = 10000
	L = 0
af:
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	if N != 0 {
		goto ag
	}
	bd = 1
ah:
	*(*int32)(unsafe.Add(a, _consts[46])) = bd
	if N == 0 {
		goto ai
	}
	be = L + -1
	if uint32(L) < 2 {
		goto aj
	}
	cj = Fn9168(m)
	a = m.M
ak:
	if uint32(be) < 100 {
		goto al
	}
	bf = 100
am:
	bg = bc + -1
	if bg != 0 {
		bc = bg
		L = bf
		goto af
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
ai:
	cl = 0
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if O != 0 {
		goto an
	}
	bh = 19624704
ao:
	*(*int32)(unsafe.Add(a, _consts[45])) = bh
	if O != 0 {
		goto ap
	}
	Fn2493(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(cm) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = cn
c:
	co = Fn2494(m)
	a = m.M
	if co != 0 {
		goto aq
	}
	cp = 0
	di = *(*int64)(unsafe.Add(a, _consts[47]))
	Z = di + 1
	*(*int64)(unsafe.Add(a, _consts[47])) = Z
	dj = *(*int64)(unsafe.Add(a, _consts[48]))
	n = dj
ar:
	if Z <= n {
		goto as
	}
	cq = 0
	o = *(*int64)(unsafe.Add(a, _consts[48]))
	if o == n {
		goto at
	}
	by = o
au:
	*(*int64)(unsafe.Add(a, _consts[48])) = by
	if o != n {
		n = o
		goto ar
	}
as:
	cr = 0
	dk = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = dk + 1
	cs = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cs + 1
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[34]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	bi = cu + 480
	if bi == 19620544 {
		goto av
	}
	base.MemoryFill(m, bi, int32(0), int32(4160))
av:
	cv = 0
	base.MemoryFill(m, int32(19620544), cv, int32(4160))
	dl = *(*int64)(unsafe.Add(a, _consts[51]))
	if dl != 0 {
		goto aw
	}
	cw = 0
	cx = m.G0
	c = cx - 16
	m.G0 = c
	dm = *(*int64)(unsafe.Add(a, _consts[52]))
	if dm != 0 {
		goto ax
	}
	cy = Fn9177(m, 19551284, c)
	a = m.M
	if cy != 0 {
		goto ay
	}
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = base.I32_div_s(cz, int32(1000000))
	bz = dn*1000 + base.I64_extend_i32_s(cA)
az:
	cB = Fn9177(m, 19551284, c)
	a = m.M
	if cB != 0 {
		goto aA
	}
	dq = *(*int64)(unsafe.Add(a, uint32(c)))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = base.I32_div_s(cC, int32(1000000))
	bA = dq*1000 + base.I64_extend_i32_s(cD)
aB:
	*(*int64)(unsafe.Add(a, _consts[52])) = bA - bz
ax:
	cE = Fn9177(m, 19551284, c)
	a = m.M
	if cE != 0 {
		goto aC
	}
	dt = *(*int64)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = base.I32_div_s(cF, int32(1000000))
	bB = dt*1000 + base.I64_extend_i32_s(cG)
aD:
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, _consts[51])) = bB
aw:
	cH = *(*int32)(unsafe.Add(a, _consts[53]))
	if cH != 0 {
		goto aE
	}
	Fn2428(m, 19626540)
	a = m.M
aE:
	cI = 0
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	if bj == cI {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[53]))
	if cJ != 0 {
		i = bj
		goto aF
	}
	Fn2428(m, 19626540)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[54]))
	i = cK
aF:
	bk = 0
	if bk < i {
		goto aG
	}
	P = bk
aH:
	cL = *(*int32)(unsafe.Add(a, _consts[55]))
	if cL != 0 {
		goto aI
	}
	Fn2428(m, 19626560)
	a = m.M
aI:
	if P < 131072 {
		goto aJ
	}
	g = 131072
aK:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[56]))
	if cN < cM {
		goto aL
	}
	if i < 1 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, _consts[57]))
	if cO != 0 {
		goto aM
	}
	cP = *(*int32)(unsafe.Add(a, _consts[58]))
	if cP != 0 {
		goto aN
	}
	Fn2428(m, 19626720)
	a = m.M
aN:
	cQ = 0
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bl+-1) < 2147483646 {
		goto aO
	}
	Q = 1
aP:
	*(*int32)(unsafe.Add(a, _consts[57])) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	Fn2464(m, 17033184, d+16)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	cR = m.G0
	R = cR - 16
	m.G0 = R
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	if cS != 0 {
		goto aQ
	}
	Fn2428(m, 19626440)
	a = m.M
aQ:
	cT = *(*int32)(unsafe.Add(a, _consts[61]))
	if cT != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, _consts[62]))
	if cU != 0 {
		goto aR
	}
	Fn2428(m, 19626400)
	a = m.M
aR:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[63]))
	if cW == cV {
		goto h
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[64]))
	if cY < cX {
		goto g
	}
	cZ = 0
	bm = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = bm + 1
	c0 = *(*int32)(unsafe.Add(a, _consts[64]))
	if c0 < bm {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	Fn2429(m, 17032128, 17033284, d)
	a = m.M
h:
	m.G0 = R + 16
d:
	c7 = *(*int32)(unsafe.Add(a, _consts[66]))
	if c7 != 0 {
		goto aS
	}
	Fn2428(m, 19626580)
	a = m.M
aS:
	c8 = 0
	bt = *(*int32)(unsafe.Add(a, _consts[67]))
	if bt == c8 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if c9 != 0 {
		U = bt
		goto aT
	}
	Fn2428(m, 19626580)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[67]))
	U = da
aT:
	if U < 1 {
		goto i
	}
	V = U << 10
	W = 1
	bu = 0
	db = m.G0
	b = db - 112
	m.G0 = b
	if uint32(V) < 2147483647 {
		goto aU
	}
	f = V
aV:
	if -1 < f {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn2427(m, 61, 17037106, b)
	a = m.M
e:
	m.G0 = b + 112
i:
	m.G0 = d + 48
	return
k:
	ad = q
	goto l
n:
	bG = Fn9187(m, 0)
	a = m.M
	goto o
p:
	af = ae
	goto q
r:
	ah = r
	goto s
J:
	aQ = E
	goto K
M:
	b2 = Fn9187(m, 0)
	a = m.M
	goto N
O:
	aS = aR
	goto P
Q:
	aU = F
	goto R
W:
	bx = Y
	goto X
ag:
	bd = N
	goto ah
aj:
	ck = Fn9187(m, 0)
	a = m.M
	goto ak
al:
	bf = be
	goto am
an:
	bh = O
	goto ao
at:
	by = Z
	goto au
ay:
	do = Fn8697(m)
	a = m.M
	dp = base.I64_div_s(do, int64(1000000))
	bz = dp
	goto az
aA:
	dr = Fn8697(m)
	a = m.M
	ds = base.I64_div_s(dr, int64(1000000))
	bA = ds
	goto aB
aC:
	du = Fn8697(m)
	a = m.M
	dv = base.I64_div_s(du, int64(1000000))
	bB = dv
	goto aD
aG:
	P = i
	goto aH
aJ:
	g = P
	goto aK
aL:
	c1 = m.G0
	e = c1 - 48
	m.G0 = e
	if g != 0 {
		goto aX
	}
f:
	m.G0 = e + 48
	goto d
aO:
	Q = bl
	goto aP
aX:
	bn = *(*int32)(unsafe.Add(a, _consts[57]))
	if bn != 0 {
		h = bn
		goto aY
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c2 != 0 {
		goto aZ
	}
	Fn2428(m, 19626720)
	a = m.M
aZ:
	c3 = 0
	bo = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bo+-1) < 2147483646 {
		goto a0
	}
	j = 1
a1:
	*(*int32)(unsafe.Add(a, _consts[57])) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	Fn2464(m, 17033184, e+32)
	a = m.M
	h = j
aY:
	if !(1 <= h) {
		goto f
	}
	bp = base.I32_div_u_s(g, h)
	S = 0
a2:
	bq = bp + base.B2i32(uint32(S) < uint32(g-bp*h))
	if bq != 0 {
		goto a3
	}
	br = S + 1
	if h != br {
		S = br
		goto a2
	}
	goto f
a0:
	j = bo
	goto a1
a3:
	c4 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c4 != 0 {
		goto a4
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c5 != 0 {
		goto a5
	}
	Fn2428(m, 19626720)
	a = m.M
a5:
	c6 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bs+-1) < 2147483646 {
		goto a6
	}
	T = 1
a7:
	*(*int32)(unsafe.Add(a, _consts[57])) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	Fn2464(m, 17033184, e+16)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	Fn2466(m, 17033284, e)
	a = m.M
	goto f
a6:
	T = bs
	goto a7
aW:
	X = Fn2462(m, f, 4194304, W, W, b+92)
	a = m.M
	if X == 0 {
		goto e
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	dd = Fn2474(m, X, f, bv, -1, bu, b+72, bu)
	a = m.M
	if dd != 0 {
		goto a8
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	dy = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dz
	Fn2455(m, X, f, W, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(f+1023) >> 10)
	Fn2464(m, 17032617, b+32)
	a = m.M
	goto e
aU:
	f = (V + 4194303) & -4194304
	goto aV
a8:
	if bv != 0 {
		goto a9
	}
	bw = 17038680
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(f+1023) >> 10)
	Fn2464(m, 17033447, b+16)
	a = m.M
	goto e
a9:
	bw = 17007319
	goto ba
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, j, ad, ae, bk, bl, bm, bn, bo, bp, bq, b, br, bs, c, k int32
	var bt, af, bu, bv, bw, bx, ag, ah, by, ai, aj, bz, ak, al, bA, E int32
	var am, an, r, ao, F, ap, aq, G, ar, bB, bC, as, bD, bE, at, au int32
	var av, aw, ax, H, s, I, J, t, K, u, ay, az, bF, aA, bG, bH int32
	var aB, g, aC, L, aD, aE, h, i, aF, N, bI, aG, aH, aI, aJ, bJ int32
	var bK, l, O, aK, aL, aM, aN, aO, v, d, aP, P, aQ, aR, aS, aT int32
	var Q, aU, bL, aV, bM, bN, aW, aX, bO, bP, aY, bQ, aZ, R, n, a0 int32
	var bR, f, a1, a2, a3, a4, w, bS, o, p, a5, a6, a7, a8, a9, S int32
	var T, q, ba, U, V, bb, bc, W, e, bd, be, bf, bT int32
	var x, bU, X, bV, y, z, bg, bW, bX, Y, bY, bZ, b0, Z, b1, A int64
	var B, bh, b2, b3, aa, b4, b5, b6, ab, b7, C, D, bi, b8, b9, ac int64
	var ca, cb int64
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = bj + 20
	if uint32(l3) < 2097153 {
		goto k
	}
	ad = 4194304
	if uint32(ad) < uint32(l3) {
		goto l
	}
	ae = ad
m:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bl = Fn2524(m, l2, ae, bk, j)
	a = m.M
	b = bl
a:
	if b == 0 {
		goto e
	}
	if l1 == 0 {
		goto n
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if br&4 == 0 {
		c = l2
		goto o
	}
n:
	bs = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c = bs
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+193))))
	af = b + 28
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+195))))
	bw = bu&254 | bv
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(bt)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+194))))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(bx)
	ag = -1
	ah = (b + ag) & -4194304
	by = base.I32_div_s(b-ah+-124, int32(60))
	ai = 15
	aj = ah + by<<(uint(ai)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = bz << (uint(ai) % 32)
	if 32767 < uint32(c+ag) {
		r = 0
		goto p
	}
	al = 0
	bA = base.I32_rem_u_s(aj, c)
	E = c - bA
	if uint32(ak) < uint32(E+c) {
		goto q
	}
	am = E
r:
	if uint32(c) <= uint32(E) {
		goto s
	}
	an = am
t:
	r = an
p:
	if uint32(c) < 4 {
		F = r
		goto f
	}
	if 64 < uint32(c) {
		goto u
	}
	F = r + c*3
f:
	ap = (F + 15) & -16
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aj + ap
	if c&(c+-1) != 0 {
		goto v
	}
	aq = base.I32_ctz(c)
w:
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(aq)
	G = base.I32_div_u_s(ak-ap, c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(G)
	ar = b + 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	as = 1
	bD = bB&254 | int32(uint32(bC)>>(uint(as)%32))&as
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bE != 0 {
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	if uint32(G&65535) <= uint32(at) {
		goto b
	}
	au = (G - at) & 65535
	if 4095 < uint32(c) {
		H = 4
		goto x
	}
	av = base.I32_div_u_s(int32(4096), c&65535)
	aw = 4
	if uint32(aw) < uint32(av) {
		goto y
	}
	ax = aw
z:
	H = ax
x:
	if uint32(H) < uint32(au) {
		goto A
	}
	s = au
B:
	I = *(*int32)(unsafe.Add(a, uint32(b+36)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	t = I + c*J
	K = I + (s+J+-1)*c
	if uint32(K) < uint32(t) {
		goto C
	}
	u = 0
D:
	*(*int32)(unsafe.Add(a, uint32(t+u))) = I + c*(J+1) + u
	ay = u + c
	if uint32(t+ay) <= uint32(K) {
		u = ay
		goto D
	}
C:
	az = b + 16
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	*(*int32)(unsafe.Add(a, uint32(az))) = t
	aA = b + 10
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bH = bG + s
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bH)
	aB = s * c
	if aB == 0 {
		goto b
	}
	x = base.I64_extend_i32_u(aB)
	g = k + 576
	if uint32(g) < 19620544 {
		goto g
	}
	if 19624704 <= uint32(g) {
		goto g
	}
	aC = k + 592
	bU = *(*int64)(unsafe.Add(a, uint32(aC)))
	X = bU + x
	*(*int64)(unsafe.Add(a, uint32(aC))) = X
	L = k + 584
	bV = *(*int64)(unsafe.Add(a, uint32(L)))
	y = bV
E:
	if X <= y {
		goto F
	}
	z = *(*int64)(unsafe.Add(a, uint32(L)))
	if z == y {
		goto G
	}
	bg = z
H:
	*(*int64)(unsafe.Add(a, uint32(L))) = bg
	if z != y {
		y = z
		goto E
	}
F:
	bW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bW + x
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h + 488
	if uint32(i) < 19620544 {
		goto h
	}
	if 19624704 <= uint32(i) {
		goto h
	}
	aF = h + 504
	b0 = *(*int64)(unsafe.Add(a, uint32(aF)))
	Z = b0 + 1
	*(*int64)(unsafe.Add(a, uint32(aF))) = Z
	N = h + 496
	b1 = *(*int64)(unsafe.Add(a, uint32(N)))
	A = b1
I:
	if Z <= A {
		goto J
	}
	B = *(*int64)(unsafe.Add(a, uint32(N)))
	if B == A {
		goto K
	}
	bh = B
L:
	*(*int64)(unsafe.Add(a, uint32(N))) = bh
	if B != A {
		A = B
		goto I
	}
J:
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b2 + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = bI
M:
	aJ = 73
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if bJ&4 != 0 {
		v = aJ
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	l = bK + 3
	O = int32(uint32(l) >> 2)
	if 19 < uint32(l) {
		goto N
	}
	aK = 1
	if 7 < uint32(l) {
		goto O
	}
	aL = aK
P:
	v = aL
d:
	d = aI + 2864 + v*24
	if uint32(d) < 19620544 {
		goto i
	}
	if 19624704 <= uint32(d) {
		goto i
	}
	aP = d + 16
	b6 = *(*int64)(unsafe.Add(a, uint32(aP)))
	ab = b6 + 1
	*(*int64)(unsafe.Add(a, uint32(aP))) = ab
	P = d + 8
	b7 = *(*int64)(unsafe.Add(a, uint32(P)))
	C = b7
Q:
	if ab <= C {
		goto R
	}
	D = *(*int64)(unsafe.Add(a, uint32(P)))
	if D == C {
		goto S
	}
	bi = D
T:
	*(*int64)(unsafe.Add(a, uint32(P))) = bi
	if D != C {
		C = D
		goto Q
	}
R:
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b8 + 1
U:
	if l1 == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = base.B2i32(aS == 32776)
	Q = b + 14
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aT == aU&1 {
		aY = aU
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aV = bL + 176
	bM = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	aW = bM * bN
	if aS == 32776 {
		goto W
	}
	aX = 0 - aW
X:
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aY = bP
V:
	bQ = aY&254 | aT
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bQ)
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aZ
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	if R == aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R+52))) = b
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 512 < uint32(n) {
		goto c
	}
	a0 = n + 3
	bR = *(*int32)(unsafe.Add(a, uint32(l0+a0&-4+196)))
	if bR == b {
		goto c
	}
	f = int32(uint32(a0) >> 2)
	if uint32(n) < 5 {
		q = 0
		goto aa
	}
	if 16 < uint32(n) {
		goto ab
	}
	a4 = (f + 1) & 14
ac:
	w = l1 + -12
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = bS + 3
	p = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto ae
	}
	a5 = 1
	if 7 < uint32(o) {
		goto af
	}
	a6 = a5
ag:
	S = a6
j:
	if uint32(w) <= uint32(l0+712) {
		goto ah
	}
	if a4 == S {
		w = w + -12
		goto ad
	}
ah:
	if uint32(p) < uint32(f) {
		goto ai
	}
	T = f
aj:
	if uint32(f) < uint32(T) {
		goto c
	}
	q = T
aa:
	ba = f - q
	U = (ba + 1) & 7
	if U == 0 {
		W = q
		goto ak
	}
	V = q<<2 + l0 + 196
	bb = U
al:
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	bc = bb + -1
	if bc != 0 {
		V = V + 4
		bb = bc
		goto al
	}
	W = q + U
ak:
	if uint32(ba) < 7 {
		goto c
	}
	e = l0 + W<<2
	bd = f - W + 1
am:
	*(*int32)(unsafe.Add(a, uint32(e+224))) = b
	*(*int32)(unsafe.Add(a, uint32(e+220))) = b
	*(*int32)(unsafe.Add(a, uint32(e+216))) = b
	*(*int32)(unsafe.Add(a, uint32(e+212))) = b
	*(*int32)(unsafe.Add(a, uint32(e+208))) = b
	*(*int32)(unsafe.Add(a, uint32(e+204))) = b
	*(*int32)(unsafe.Add(a, uint32(e+200))) = b
	*(*int32)(unsafe.Add(a, uint32(e+196))) = b
	be = bd + -8
	if be != 0 {
		e = e + 32
		bd = be
		goto am
	}
c:
	bf = l0 + 164
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
e:
	return b
k:
	if 4096 < uint32(l2) {
		goto an
	}
	bm = Fn2525(m, l0, l2, l2, j)
	a = m.M
	b = bm
	goto a
l:
	ae = l3
	goto m
an:
	if !(32768 < uint32(l2)) {
		bn = Fn2525(m, l0, 262144, l2, j)
		a = m.M
		b = bn
		goto a
	}
	if !(2097152 < uint32(l2)) {
		bo = Fn2525(m, l0, l2, l2, j)
		a = m.M
		b = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bq = Fn2524(m, l2, l3, bp, j)
	a = m.M
	b = bq
	goto a
q:
	am = al
	goto r
s:
	an = al
	goto t
u:
	if uint32(c) < 513 {
		goto ao
	}
	ao = 0
ap:
	F = r + ao
	goto f
ao:
	ao = c
	goto ap
v:
	aq = 0
	goto w
y:
	ax = av
	goto z
A:
	s = H
	goto B
g:
	aD = k + 592
	bX = *(*int64)(unsafe.Add(a, uint32(aD)))
	Y = bX + x
	*(*int64)(unsafe.Add(a, uint32(aD))) = Y
	aE = k + 584
	bY = *(*int64)(unsafe.Add(a, uint32(aE)))
	if Y <= bY {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = Y
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bZ + x
	goto b
G:
	bg = X
	goto H
h:
	aG = h + 504
	b3 = *(*int64)(unsafe.Add(a, uint32(aG)))
	aa = b3 + 1
	*(*int64)(unsafe.Add(a, uint32(aG))) = aa
	aH = h + 496
	b4 = *(*int64)(unsafe.Add(a, uint32(aH)))
	if aa <= b4 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = aa
ar:
	b5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b5 + 1
	aI = h
	goto M
K:
	bh = Z
	goto L
N:
	if 32771 < uint32(l) {
		v = aJ
		goto d
	}
	if uint32(l) < 68 {
		goto as
	}
	aM = O
at:
	aN = aM + -1
	aO = base.I32_clz(aN)
	v = int32(uint32(aN)>>(uint(29-aO)%32))&3 - aO<<2 + 121
	goto d
O:
	aL = (O + aK) & 14
	goto P
as:
	aM = (O + 3) & 60
	goto at
i:
	aQ = d + 16
	b9 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	ac = b9 + 1
	*(*int64)(unsafe.Add(a, uint32(aQ))) = ac
	aR = d + 8
	ca = *(*int64)(unsafe.Add(a, uint32(aR)))
	if ac <= ca {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(aR))) = ac
au:
	cb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cb + 1
	goto U
S:
	bi = ab
	goto T
W:
	aX = aW
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	goto Z
ab:
	if uint32(n) < 65 {
		goto av
	}
	a1 = f
aw:
	a2 = a1 + -1
	a3 = base.I32_clz(a2)
	a4 = int32(uint32(a2)>>(uint(29-a3)%32))&3 - a3<<2 + 121
	goto ac
av:
	a1 = (f + 3) & 60
	goto aw
ae:
	if uint32(o) <= 32771 {
		goto ax
	}
	S = 73
	goto j
af:
	a6 = (p + a5) & 14
	goto ag
ax:
	if uint32(o) < 68 {
		goto ay
	}
	a7 = p
az:
	a8 = a7 + -1
	a9 = base.I32_clz(a8)
	S = int32(uint32(a8)>>(uint(29-a9)%32))&3 - a9<<2 + 121
	goto j
ay:
	a7 = (p + 3) & 60
	goto az
ai:
	T = p + 1
	goto aj
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, T, l, n, U, V, a2, j, u, W, a3, X, v, w, Y int32
	var Z, aa, x, ab, a4, ac, y, ad, a5, d, a6, a7, ae, a8, a9, z int32
	var af, A, ag, s, ah, ai, aj, ak, B, C, al, am, D, an, ao, E int32
	var F, e, ap, ba, aq, ar, as, f, at, au, bb, bc, av, aw, o, bd int32
	var ax, p, q, ay, az, be, k, G, aA, bf, aB, H, I, aC, aD, aE int32
	var J, aF, bg, aG, K, aH, bh, g, bi, bj, aI, bk, bl, L, aJ, N int32
	var aK, t, aL, aM, aN, aO, O, P, aP, aQ, Q, aR, aS, R, S, h int32
	var aT, bm, aU, aV, aW, i, aX, aY, bn, bo, aZ, a0, r, bp, c int32
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	if l2 != 19619644 {
		goto p
	}
	T = 4
	l = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	if l == n {
		j = 0
		goto l
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if V == U {
		j = U
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	j = base.B2i32(a2 == 1188)
l:
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	W = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if W != 0 {
		goto q
	}
	o = j
f:
	if o != 0 {
		goto r
	}
	c = 19620436
a:
	m.G0 = b + 16
	return c
p:
	ax = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	if p == q {
		k = 0
		goto m
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if az == ay {
		k = ay
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(az+20)))
	k = base.B2i32(be == 1188)
m:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if aA != 0 {
		goto s
	}
	r = k
g:
	if r != 0 {
		goto t
	}
	c = 19620436
	goto a
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if a3 != 1188 {
		o = j
		goto f
	}
	X = 0
	if j == X {
		f = X
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if v != 0 {
		goto u
	}
	w = n
v:
	if w == l {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if Y != 0 {
		w = Y
		goto v
	}
	if l == 19638760 {
		goto h
	}
	f = j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	at = Fn3079(m, u, 19702632, b+4, 2)
	a = m.M
	if at != 19620436 {
		c = at
		goto a
	}
	au = 4
	bb = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if bb == bc {
		c = 19620436
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < av {
		o = f
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = aw
	if aw != 0 {
		o = f
		goto f
	}
	Fn2323(m, 19620436)
	a = m.M
	o = f
	goto f
h:
	y = 0
	ad = 19703224
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	a6 = Fn2340(m, n, ad, d+8)
	a = m.M
	if y <= a6 {
		goto w
	}
	e = -1
b:
	m.G0 = d + 16
	if e < 0 {
		c = y
		goto a
	}
	if e == 0 {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	ap = Fn3079(m, u, 19703224, b+4, 2)
	a = m.M
	if ap != 19620436 {
		c = ap
		goto a
	}
	ba = 0
	aq = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aq {
		f = ba
		goto d
	}
	ar = 0
	as = aq + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = as
	if as != 0 {
		f = ar
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	f = ar
	goto d
u:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aa < Z {
		f = Z
		goto d
	}
	x = v + 16
	ab = aa
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a4 == l {
		goto h
	}
	ac = ab + -1
	if ac != 0 {
		x = x + 4
		ab = ac
		goto x
	}
	f = j
	goto d
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 == 0 {
		e = y
		goto b
	}
	ae = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = Fn2340(m, a8, ad, d+12)
	a = m.M
	if ae < a9 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		e = ae
		goto b
	}
	A = -1
	ag = af + A
	*(*int32)(unsafe.Add(a, uint32(z))) = ag
	if ag == 0 {
		E = z
		F = A
		goto i
	}
	e = A
	goto b
i:
	Fn2323(m, E)
	a = m.M
	e = F
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= 1073741823 {
		goto A
	}
	e = 1
	goto b
z:
	B = Fn2344(m, ah, s, 3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	if am != 0 {
		goto n
	}
	Fn2323(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		e = B
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		e = B
		goto b
	}
	E = D
	F = B
	goto i
A:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	ak = 1
	if aj == 0 {
		E = s
		F = ak
		goto i
	}
	e = ak
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	bd = Fn3079(m, u, 19703224, b+4, 2)
	a = m.M
	c = bd
	goto a
s:
	bf = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	if bf != 1188 {
		r = k
		goto g
	}
	aB = 0
	if k == aB {
		i = aB
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if H != 0 {
		goto B
	}
	I = q
C:
	if I == p {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if aC != 0 {
		I = aC
		goto C
	}
	if p == 19638760 {
		goto j
	}
	i = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	aX = Fn3079(m, G, 19702632, b+4, 3)
	a = m.M
	if aX != 19620436 {
		c = aX
		goto a
	}
	aY = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l1+aY)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if bn == bo {
		c = 19620436
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aZ {
		r = i
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = a0
	if a0 != 0 {
		r = i
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
	r = i
	goto g
j:
	K = 0
	aH = 19703224
	bh = m.G0
	g = bh - 16
	m.G0 = g
	bi = Fn2340(m, q, aH, g+8)
	a = m.M
	if K <= bi {
		goto D
	}
	h = -1
c:
	m.G0 = g + 16
	if h < 0 {
		c = K
		goto a
	}
	if h == 0 {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	aT = Fn3079(m, G, 19703224, b+4, 3)
	a = m.M
	if aT != 19620436 {
		c = aT
		goto a
	}
	bm = 0
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aU {
		i = bm
		goto e
	}
	aV = 0
	aW = aU + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = aW
	if aW != 0 {
		i = aV
		goto e
	}
	Fn2323(m, 19620436)
	a = m.M
	i = aV
	goto e
B:
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aE < aD {
		i = aD
		goto e
	}
	J = H + 16
	aF = aE
E:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if bg == p {
		goto j
	}
	aG = aF + -1
	if aG != 0 {
		J = J + 4
		aF = aG
		goto E
	}
	i = k
	goto e
D:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bj == 0 {
		h = K
		goto c
	}
	aI = -1
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = Fn2340(m, bk, aH, g+12)
	a = m.M
	if aI < bl {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		h = aI
		goto c
	}
	N = -1
	aK = aJ + N
	*(*int32)(unsafe.Add(a, uint32(L))) = aK
	if aK == 0 {
		R = L
		S = N
		goto k
	}
	h = N
	goto c
k:
	Fn2323(m, R)
	a = m.M
	h = S
	goto c
F:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL != 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if aM <= 1073741823 {
		goto H
	}
	h = 1
	goto c
G:
	O = Fn2344(m, aL, t, 3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	if aQ != 0 {
		goto o
	}
	Fn2323(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		h = O
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		h = O
		goto c
	}
	R = Q
	S = O
	goto k
H:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	aO = 1
	if aN == 0 {
		R = t
		S = aO
		goto k
	}
	h = aO
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	bp = Fn3079(m, G, 19703224, b+4, 3)
	a = m.M
	c = bp
	goto a
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, bo, b, f, ak, i, bp, bq, al, br, am, bs, an, ao, bt, bu int32
	var bv, g, bw, ap, aq, bx, by, r, z, bz, d, T, ar, bA, s, A int32
	var t, as, at, au, av, U, j, aw, V, B, ax, ay, az, aA, W, X int32
	var bB, aB, aC, aD, C, Y, Z, bC, aE, aF, aa, h, ab, bD, aG, bE int32
	var aH, bF, aI, bG, aJ, k, D, u, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, bH, aT, aU, bI, aV, bJ, ac, bK, bL, bM, l, E, o, F, ad int32
	var G, v, bN, bO, ae, af, aW, aX, aY, bP, bQ, bR, bS, bT, bU, bV int32
	var aZ, ag, p, w, a0, bW, bX, bY, H, q, n, bZ, b0, a1, a2, a3 int32
	var b1, a4, b2, a5, b3, b4, b5, b6, x, I, J, K, b7, L, a6, a7 int32
	var N, a8, a9, ah, c, ai, ba, bb, b8, bc, b9, ca, bd, be, bf, bg int32
	var cb, O, bh, P, bi, bj, Q, bk, bl, y, R, bm, bn, e int32
	var S int64
	aj = 0
	bo = m.G0
	b = bo - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	f = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	switch l1 {
	case 0:
		e = 19697544
		goto a
	case 1:
		goto u
	default:
	}
	if l1 != 0 {
		goto v
	}
	r = 19697544
d:
	z = r
w:
	if z != 0 {
		goto x
	}
	e = 0
a:
	m.G0 = b + 64
	return e
o:
	if T&32 == 0 {
		goto y
	}
	if T&64 != 0 {
		goto z
	}
	ar = 28
A:
	s = d + ar
B:
	if (s|l0)&3 != 0 {
		goto C
	}
	if uint32(l0+4) <= uint32(f) {
		goto D
	}
	U = s
	j = l0
p:
	if uint32(f) <= uint32(j) {
		W = j
		goto q
	}
	aw = f - j
	V = U
	B = j
	ax = aw
E:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if ay < 0 {
		W = B
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ay)
	az = 1
	aA = ax + -1
	if aA != 0 {
		V = V + az
		B = B + az
		ax = aA
		goto E
	}
	W = j + aw
q:
	D = W - l0
F:
	if D == l1 {
		e = d
		goto a
	}
	u = b + 8
	S = 0
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL&64 != 0 {
		aQ = 127
		goto G
	}
	aM = 2
	aN = int32(uint32(aL)>>(uint(aM)%32)) & 7
	if aN == aM {
		goto H
	}
	aO = 1114111
I:
	if aN == 1 {
		goto J
	}
	aP = aO
K:
	aQ = aP
G:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aR&32 == 0 {
		goto L
	}
	if aR&64 != 0 {
		goto M
	}
	aS = 28
N:
	aT = d + aS
O:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aT
	aU = 16
	bI = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+aU))) = int32(uint32(bI)>>2) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = bJ + D
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(bK) <= uint32(ac) {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = ac
	E = bL
	o = bM
	F = 0
Q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	G = base.I32_extend8_s(ad)
	if G < 0 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch E + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+v<<2))) = ad
	ae = l
	af = v
r:
	aW = 1
	aX = ae + aW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + aW
	x = aX
	I = E
	J = o
	K = F
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(x) < uint32(b7) {
		l = x
		E = I
		o = J
		F = K
		goto Q
	}
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2323(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if N == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		goto h
	}
	Fn2323(m, N)
	a = m.M
h:
	ah = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ai != 0 {
		goto U
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	b8 = Fn3290(m)
	a = m.M
	O = b8
j:
	e = O
	goto a
u:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if -1 < ak {
		goto V
	}
	i = Fn2589(m, 22)
	a = m.M
	if i != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = Fn1228(m, bp)
	a = m.M
	z = bq
	goto w
V:
	e = ak*24 + 19724404
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19646544
	al = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = al + 1
X:
	Fn2386(m, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i+8))) = -4294967295
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(i+21))) = uint8(br)
	am = i + 16
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bs&-256 | 100
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	d = i
	T = an
	goto o
v:
	ao = 1
	if !(-1 < l1) {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bu, 16782917)
		a = m.M
		r = bt
		goto d
	}
	if !(uint32(l1) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ao))%32)))) {
		bv = Fn4493(m)
		a = m.M
		r = bv
		goto d
	}
	g = Fn2589(m, 20+ao*(l1+1))
	a = m.M
	if g == 0 {
		bw = Fn4493(m)
		a = m.M
		r = bw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19646544
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = ap + 1
Y:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l1
	aq = g + 16
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx&-256 | 4 | 64 | 32
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(g+20+l1))) = uint8(by)
	r = g
	goto d
x:
	bz = *(*int32)(unsafe.Add(a, uint32(z+16)))
	d = z
	T = bz
	goto o
y:
	bA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	s = bA
	goto B
z:
	ar = 20
	goto A
C:
	X = f - l0
	if X < 4 {
		h = l0
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = bB & -2139062144
	if aB == 0 {
		goto Z
	}
	k = int32(uint32(base.I32_ctz(aB)+-7) >> 3)
e:
	if k == 0 {
		goto aa
	}
	base.MemoryCopy(m, s, l0, k)
aa:
	D = k
	goto F
D:
	A = s
	t = l0
ab:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if as&-2139062144 == 0 {
		goto ac
	}
	U = A
	j = t
	goto p
ad:
	U = au
	j = av
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	at = 4
	au = A + at
	av = t + at
	if uint32(t+8) <= uint32(f) {
		A = au
		t = av
		goto ab
	}
	goto ad
k:
	ab = 0
	switch f - h {
	case 0:
		k = X
		goto e
	case 1:
		aI = ab
		goto ae
	case 2:
		aH = ab
		goto af
	case 3:
		aG = ab
		goto ag
	default:
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	aG = bD << 24
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aH = bE<<16 | aG
af:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aI = bF<<8 | aH
ae:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aJ = (aI | bG) & -2139062144
	if aJ == 0 {
		k = X
		goto e
	}
	k = h - l0 + int32(uint32(base.I32_ctz(aJ)+-7)>>3)
	goto e
Z:
	aC = -4
	aD = f + aC
	C = (l0 + 4) & aC
	if uint32(aD) < uint32(C) {
		h = C
		goto k
	}
	Y = C
	Z = C - l0
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aE = bC & -2139062144
	if aE == 0 {
		goto ai
	}
	k = int32(uint32(base.I32_ctz(aE)+-7)>>3) + Z
	goto e
aj:
	h = aa
	goto k
ai:
	aF = 4
	aa = Y + aF
	if uint32(aa) <= uint32(aD) {
		Y = aa
		Z = Z + aF
		goto ah
	}
	goto aj
H:
	aO = 65535
	goto I
J:
	aP = 255
	goto K
L:
	bH = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aT = bH
	goto O
M:
	aS = 20
	goto N
s:
	bh = b + 8
	P = *(*int32)(unsafe.Add(a, uint32(bh)))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto l
	}
	Fn2323(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto m
	}
	Fn2323(m, Q)
	a = m.M
m:
	y = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R == y {
		e = y
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		e = y
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		e = y
		goto a
	}
	Fn2323(m, R)
	a = m.M
	e = y
	goto a
R:
	if F != 0 {
		w = F
		goto ak
	}
	aY = 1
	if l2 == 0 {
		ag = aY
		goto n
	}
	bP = Fn9534(m, l2, 16795051)
	a = m.M
	if bP == 0 {
		ag = aY
		goto n
	}
	bQ = Fn9534(m, l2, 16895008)
	a = m.M
	if bQ != 0 {
		goto al
	}
	p = 2
b:
	w = p
ak:
	switch w + -2 {
	case 0, 1:
		goto am
	case 2:
		goto an
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = l - b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 1
	b3 = Fn3347(m, l2, b+48, 16873669, 17018452, b+56, b+52, b+4, b, b+44, b+60, b+8)
	a = m.M
	if b3 != 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = b4
	I = b6
	J = b5
	K = w
	goto f
T:
	*(*uint16)(unsafe.Add(a, uint32(o+v<<1))) = uint16(G)
	ae = l
	af = v
	goto r
S:
	*(*uint8)(unsafe.Add(a, uint32(o+v))) = uint8(G)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = bN
	af = bO
	goto r
n:
	p = ag
	goto b
al:
	bR = Fn9534(m, l2, 16913575)
	a = m.M
	if bR == 0 {
		p = 3
		goto b
	}
	bS = Fn9534(m, l2, 16892375)
	a = m.M
	if bS == 0 {
		p = 4
		goto b
	}
	bT = Fn9534(m, l2, 16913536)
	a = m.M
	if bT == 0 {
		p = 5
		goto b
	}
	bU = Fn9534(m, l2, 16806747)
	a = m.M
	if bU == 0 {
		p = 6
		goto b
	}
	bV = Fn9534(m, l2, 16913553)
	a = m.M
	if bV != 0 {
		goto ao
	}
	aZ = 7
ap:
	ag = aZ
	goto n
ao:
	aZ = 8
	goto ap
an:
	a4 = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	x = a4
	I = E
	J = o
	K = 4
	goto f
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 1 < a0 {
		H = a0
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, _consts[70]))
	bX = Fn3247(m, b+8, 0, bW)
	a = m.M
	if bX < 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = bY
aq:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 3 {
		goto ar
	}
	switch H + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+q<<2))) = 65533
c:
	a2 = 1
	a3 = l + a2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1 + a2
	x = a3
	I = H
	J = n
	K = w
	goto f
ar:
	a1 = ad | 56320
	switch H + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+q<<2))) = a1
	goto c
at:
	b0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(n+q<<1))) = uint16(b0)
	goto c
as:
	bZ = 253
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(bZ)
	goto c
av:
	*(*uint16)(unsafe.Add(a, uint32(n+q<<1))) = uint16(a1)
	goto c
au:
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(G)
	goto c
U:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+41))))
	if b9 != bc {
		O = c
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ca != ai {
		goto aw
	}
	bg = c
ax:
	cb = Fn3295(m, bg)
	a = m.M
	O = cb
	goto j
aw:
	bd = Fn3296(m, c, ai)
	a = m.M
	if bd != 0 {
		bg = bd
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto t
	}
	Fn2323(m, c)
	a = m.M
t:
	O = 0
	goto j
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, g, d, h, F, W, o, G, H, p, X, q, I, J, r, Y int32
	var s, K, L, N, t, Z, O, i, e, f, aa, v, z, ab, P, Q int32
	var R, A, B, w, j, k, x, S, ac, T, C, a, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, y, l, D, E, aS, U, V, c int32
	n = l0 + l1<<1
	if l1 < 41 {
		l = l0
		goto d
	}
	g = l2 & 255
	if g == 0 {
		l = l0
		goto d
	}
	d = l0
i:
	h = n - d
	F = 0
	if d&3 == F {
		goto g
	}
	if h == 0 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if W != g&255 {
		goto j
	}
	j = d
	k = h
c:
	x = j
	S = k
k:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ac != g&255 {
		goto l
	}
	C = x
m:
	if C != 0 {
		goto n
	}
	return -1
a:
	return (c - l0) >> 1
o:
	c = a + 80
	goto a
p:
	c = a + 78
	goto a
q:
	c = a + 76
	goto a
r:
	c = a + 74
	goto a
s:
	c = a + 72
	goto a
t:
	c = a + 70
	goto a
u:
	c = a + 68
	goto a
v:
	c = a + 66
	goto a
w:
	c = a + 64
	goto a
x:
	c = a + 62
	goto a
y:
	c = a + 60
	goto a
z:
	c = a + 58
	goto a
A:
	c = a + 56
	goto a
B:
	c = a + 54
	goto a
C:
	c = a + 52
	goto a
D:
	c = a + 50
	goto a
E:
	c = a + 48
	goto a
F:
	c = a + 46
	goto a
G:
	c = a + 44
	goto a
H:
	c = a + 42
	goto a
I:
	c = a + 40
	goto a
J:
	c = a + 38
	goto a
K:
	c = a + 36
	goto a
L:
	c = a + 34
	goto a
M:
	c = a + 32
	goto a
N:
	c = a + 30
	goto a
O:
	c = a + 28
	goto a
P:
	c = a + 26
	goto a
Q:
	c = a + 24
	goto a
R:
	c = a + 22
	goto a
S:
	c = a + 20
	goto a
T:
	c = a + 18
	goto a
U:
	c = a + 16
	goto a
V:
	c = a + 14
	goto a
W:
	c = a + 12
	goto a
X:
	c = a + 10
	goto a
Y:
	c = a + 8
	goto a
Z:
	c = a + 6
	goto a
aa:
	c = a + 4
	goto a
d:
	if uint32(n) <= uint32(l) {
		goto e
	}
	D = l - l0
	E = l
ab:
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if aS != l2 {
		goto ac
	}
	return D >> 1
ad:
	l = y
	goto d
n:
	a = C & -2
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	if ad != l2 {
		goto ae
	}
	return (a - l0) >> 1
f:
	C = 0
	goto m
b:
	if i == 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aa == g&255 {
		B = e
		w = f
		goto h
	}
	if uint32(f) < 4 {
		B = e
		w = f
		goto h
	}
	v = e
	z = f
af:
	ab = *(*int32)(unsafe.Add(b, uint32(v)))
	P = ab ^ g&255*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		j = v
		k = z
		goto c
	}
	R = v + 4
	A = z + -4
	if 3 < uint32(A) {
		v = R
		z = A
		goto af
	}
	B = R
	w = A
h:
	if w == 0 {
		goto f
	}
	j = B
	k = w
	goto c
g:
	i = base.B2i32(h != F)
	e = d
	f = h
	goto b
j:
	o = h + -1
	G = 0
	H = base.B2i32(o != G)
	p = d + 1
	if p&3 == G {
		i = H
		e = p
		f = o
		goto b
	}
	if o == 0 {
		i = H
		e = p
		f = o
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X == g&255 {
		j = p
		k = o
		goto c
	}
	q = h + -2
	I = 0
	J = base.B2i32(q != I)
	r = d + 2
	if r&3 == I {
		i = J
		e = r
		f = q
		goto b
	}
	if q == 0 {
		i = J
		e = r
		f = q
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Y == g&255 {
		j = r
		k = q
		goto c
	}
	s = h + -3
	K = 0
	L = base.B2i32(s != K)
	N = 3
	t = d + N
	if t&N == K {
		i = L
		e = t
		f = s
		goto b
	}
	if s == 0 {
		i = L
		e = t
		f = s
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if Z == g&255 {
		j = t
		k = s
		goto c
	}
	O = h + -4
	i = base.B2i32(O != 0)
	e = d + 4
	f = O
	goto b
l:
	T = S + -1
	if T != 0 {
		x = x + 1
		S = T
		goto k
	}
	goto f
ae:
	u = a + 2
	if u-d <= 80 {
		goto ag
	}
	y = u
ah:
	if 80 < n-y {
		d = y
		goto i
	}
	goto ad
ag:
	if !(82 <= n-u) {
		l = u
		goto d
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(a+2))))
	if ae == l2 {
		c = u
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(b, uint32(a+4))))
	if af == l2 {
		goto aa
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(a+6))))
	if ag == l2 {
		goto Z
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(a+8))))
	if ah == l2 {
		goto Y
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(a+10))))
	if ai == l2 {
		goto X
	}
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(a+12))))
	if aj == l2 {
		goto W
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(a+14))))
	if ak == l2 {
		goto V
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(a+16))))
	if al == l2 {
		goto U
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(a+18))))
	if am == l2 {
		goto T
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a+20))))
	if an == l2 {
		goto S
	}
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a+22))))
	if ao == l2 {
		goto R
	}
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a+24))))
	if ap == l2 {
		goto Q
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a+26))))
	if aq == l2 {
		goto P
	}
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a+28))))
	if ar == l2 {
		goto O
	}
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a+30))))
	if as == l2 {
		goto N
	}
	at = int32(*(*uint16)(unsafe.Add(b, uint32(a+32))))
	if at == l2 {
		goto M
	}
	au = int32(*(*uint16)(unsafe.Add(b, uint32(a+34))))
	if au == l2 {
		goto L
	}
	av = int32(*(*uint16)(unsafe.Add(b, uint32(a+36))))
	if av == l2 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(a+38))))
	if aw == l2 {
		goto J
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(a+40))))
	if ax == l2 {
		goto I
	}
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(a+42))))
	if ay == l2 {
		goto H
	}
	az = int32(*(*uint16)(unsafe.Add(b, uint32(a+44))))
	if az == l2 {
		goto G
	}
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(a+46))))
	if aA == l2 {
		goto F
	}
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(a+48))))
	if aB == l2 {
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(a+50))))
	if aC == l2 {
		goto D
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(a+52))))
	if aD == l2 {
		goto C
	}
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(a+54))))
	if aE == l2 {
		goto B
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(a+56))))
	if aF == l2 {
		goto A
	}
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(a+58))))
	if aG == l2 {
		goto z
	}
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(a+60))))
	if aH == l2 {
		goto y
	}
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(a+62))))
	if aI == l2 {
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(a+64))))
	if aJ == l2 {
		goto w
	}
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(a+66))))
	if aK == l2 {
		goto v
	}
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(a+68))))
	if aL == l2 {
		goto u
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(a+70))))
	if aM == l2 {
		goto t
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(a+72))))
	if aN == l2 {
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(a+74))))
	if aO == l2 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(a+76))))
	if aP == l2 {
		goto q
	}
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(a+78))))
	if aQ == l2 {
		goto p
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(a+80))))
	if aR == l2 {
		goto o
	}
	y = a + 82
	goto ah
e:
	return -1
ac:
	U = 2
	V = E + U
	if uint32(V) < uint32(n) {
		D = D + U
		E = V
		goto ab
	}
	goto e
	goto e
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cx, b, aK, e, c, cy, cz, cA, s, aL, aM, U, V, aN, cB, aO int32
	var W, aP, aQ, cC, aR, X, aS, aT, cD, aU, t, cE, f, u, aV, cF int32
	var aW, Y, Z, aX, cG, aY, aa, ab, aZ, cH, a0, v, w, a1, cI, d int32
	var cJ, g, a2, x, y, a3, a4, ac, a5, a6, ad, a7, a8, z, a9, ae int32
	var ba, bb, af, bc, A, bd, be, h, ag, B, ah, cK, cL, bf, bg, ai int32
	var cM, i, bh, bi, bj, C, bk, bl, bm, bn, aj, bo, bp, ak, al, bq int32
	var cN, br, bs, j, bt, D, E, bu, bv, am, bw, bx, an, by, bz, F int32
	var bA, ao, bB, bC, ap, bD, G, bE, bF, k, aq, H, ar, cO, cP, bG int32
	var bH, as, cQ, l, bI, bJ, bK, I, bL, bM, bN, bO, at, bP, bQ, au int32
	var av, bR, cR, bS, bT, n, bU, J, K, bV, bW, aw, bX, bY, ax, bZ int32
	var b0, L, b1, ay, b2, b3, az, b4, N, b5, b6, o, aA, O, aB, cS int32
	var cT, b7, b8, aC, cU, p, b9, ca, cb, P, cc, cd, ce, cf, aD, cg int32
	var ch, aE, aF, ci, cV, cj, ck, q, cl, Q, R, cm, cn, aG, co, cp int32
	var aH, cq, cr, S, cs, aI, ct, cu, aJ, cv, T, cw, r int32
	var cW, cX, cY, cZ, c0, c1 int64
	cx = m.G0
	b = cx - 16
	m.G0 = b
	if 1 <= l2 {
		goto o
	}
	r = 0
c:
	m.G0 = b + 16
	return r
o:
	if l5 == 0 {
		goto p
	}
	aK = 0
	e = aK
	c = aK
q:
	switch l0 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
	s = cA
g:
	aL = b + 4
	if s != 931 {
		goto t
	}
	aM = -1
	U = c + aM
	switch l0 + aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if U < 0 {
		goto a
	}
	X = c<<2 + l1 + -4
	aS = c
w:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	cD = Fn3288(m, aT)
	a = m.M
	if cD == 0 {
		t = aT
		goto e
	}
	aU = aS + -1
	if aU < 1 {
		goto a
	}
	X = X + -4
	aS = aU
	goto w
p:
	switch l0 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	b6 = 0
	o = b6
	aA = b6
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1+aA<<2)))
	aB = b + 4
	if 1114111 < uint32(O) {
		b7 = 0
		goto A
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(O)>>6)&67108862)+uint32(_consts[71]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<8|O&127<<1)+uint32(_consts[72]))))
	b7 = cT
A:
	b8 = b7 << 4
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[74]))))
	if cU&64 == 0 {
		goto B
	}
	p = aC >> 24
	if p < 1 {
		goto h
	}
	b9 = p & 3
	ca = aC & 65535 << 2
	if uint32(p) < 4 {
		cg = 0
		goto C
	}
	cb = 0
	P = cb
	cc = cb
D:
	cd = aB + P
	ce = ca + 17119552 + P
	c0 = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = c0
	cf = 8
	c1 = *(*int64)(unsafe.Add(a, uint32(ce+cf)))
	*(*int64)(unsafe.Add(a, uint32(cd+cf))) = c1
	aD = cc + 4
	if p&2147483644 != aD {
		P = P + 16
		cc = aD
		goto D
	}
	if b9 == 0 {
		goto h
	}
	cg = aD
C:
	ch = cg << 2
	aE = ch + ca + 17119552
	aF = aB + ch
	ci = b9
E:
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	cj = 4
	ck = ci + -1
	if ck != 0 {
		aE = aE + cj
		aF = aF + cj
		ci = ck
		goto E
	}
h:
	q = p
F:
	if q < 1 {
		T = o
		goto i
	}
	if q == 1 {
		aI = o
		ct = 0
		goto G
	}
	cl = 0
	Q = l3 + o<<2
	R = b + 4
	cm = cl
H:
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aG) < uint32(cn) {
		goto I
	}
	co = aG
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = co
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if uint32(aH) < uint32(cp) {
		goto K
	}
	cq = aH
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cq
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = aH
	cr = 8
	S = cm + -2
	if cl-q&2147483646 != S {
		Q = Q + cr
		R = R + cr
		cm = S
		goto H
	}
	cs = o - S
	if q&1 == 0 {
		T = cs
		goto i
	}
	aI = cs
	ct = 0 - S
G:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4+ct<<2)))
	if uint32(aJ) < uint32(cu) {
		goto M
	}
	cv = aJ
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cv
	*(*int32)(unsafe.Add(a, uint32(l3+aI<<2))) = aJ
	T = aI + 1
i:
	cw = aA + 1
	if cw != l2 {
		o = T
		aA = cw
		goto z
	}
	r = T
	goto c
s:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	s = cz
	goto g
r:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	s = cy
	goto g
f:
	bd = c + 1
	if bd != l2 {
		e = A
		c = bd
		goto q
	}
	r = A
	goto c
j:
	if g < 1 {
		A = e
		goto f
	}
	if g == 1 {
		ae = e
		ba = 0
		goto O
	}
	a2 = 0
	x = l3 + e<<2
	y = b + 4
	a3 = a2
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ac) < uint32(a4) {
		goto Q
	}
	a5 = ac
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a5
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(ad) < uint32(a6) {
		goto S
	}
	a7 = ad
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7
	*(*int32)(unsafe.Add(a, uint32(x+4))) = ad
	a8 = 8
	z = a3 + -2
	if a2-g&2147483646 != z {
		x = x + a8
		y = y + a8
		a3 = z
		goto P
	}
	a9 = e - z
	if g&1 == 0 {
		A = a9
		goto f
	}
	ae = a9
	ba = 0 - z
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = *(*int32)(unsafe.Add(a, uint32(b+4+ba<<2)))
	if uint32(af) < uint32(bb) {
		goto U
	}
	bc = af
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bc
	*(*int32)(unsafe.Add(a, uint32(l3+ae<<2))) = af
	A = ae + 1
	goto f
t:
	cJ = Fn3283(m, s, aL)
	a = m.M
	g = cJ
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(aL))) = d
	g = 1
	goto j
a:
	d = 963
	goto b
e:
	cE = Fn3287(m, t)
	a = m.M
	if cE == 0 {
		goto a
	}
	f = c + 1
	if l2 <= f {
		v = t
		w = f
		goto d
	}
	switch l0 + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	aa = c<<2 + l1 + 4
	ab = f
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	cH = Fn3288(m, aZ)
	a = m.M
	if cH == 0 {
		v = aZ
		w = ab
		goto d
	}
	a0 = ab + 1
	if l2 == a0 {
		d = 962
		goto b
	}
	aa = aa + 4
	ab = a0
	goto Y
Z:
	W = c<<1 + l1 + -2
	aP = c
aa:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cC = Fn3288(m, aQ)
	a = m.M
	if cC == 0 {
		t = aQ
		goto e
	}
	aR = aP + -1
	if aR < 1 {
		goto a
	}
	W = W + -2
	aP = aR
	goto aa
ab:
	V = c
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+V))))
	cB = Fn3288(m, aN)
	a = m.M
	if cB == 0 {
		t = aN
		goto e
	}
	aO = V + -1
	if aO < 1 {
		goto a
	}
	V = aO
	goto ac
u:
	if U < 0 {
		goto a
	}
	goto ab
v:
	if U < 0 {
		goto a
	}
	goto Z
d:
	a1 = 962
	if w == l2 {
		d = a1
		goto b
	}
	cI = Fn3287(m, v)
	a = m.M
	if cI == 0 {
		d = a1
		goto b
	}
	goto a
X:
	Y = c<<1 + l1 + 2
	Z = f
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	cG = Fn3288(m, aX)
	a = m.M
	if cG == 0 {
		v = aX
		w = Z
		goto d
	}
	aY = Z + 1
	if l2 != aY {
		Y = Y + 2
		Z = aY
		goto ad
	}
	d = 962
	goto b
W:
	u = f
ae:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	cF = Fn3288(m, aV)
	a = m.M
	if cF == 0 {
		v = aV
		w = u
		goto d
	}
	aW = u + 1
	if l2 != aW {
		u = aW
		goto ae
	}
	d = 962
	goto b
Q:
	a5 = a4
	goto R
S:
	a7 = a6
	goto T
U:
	bc = bb
	goto V
y:
	bF = 0
	k = bF
	aq = bF
af:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aq<<1))))
	ar = b + 4
	if 1114111 < uint32(H) {
		bG = 0
		goto ag
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(H)>>6)&67108862)+uint32(_consts[71]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<8|H&127<<1)+uint32(_consts[72]))))
	bG = cP
ag:
	bH = bG << 4
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[73])))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[74]))))
	if cQ&64 == 0 {
		goto ah
	}
	l = as >> 24
	if l < 1 {
		goto k
	}
	bI = l & 3
	bJ = as & 65535 << 2
	if uint32(l) < 4 {
		bP = 0
		goto ai
	}
	bK = 0
	I = bK
	bL = bK
aj:
	bM = ar + I
	bN = bJ + 17119552 + I
	cY = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = cY
	bO = 8
	cZ = *(*int64)(unsafe.Add(a, uint32(bN+bO)))
	*(*int64)(unsafe.Add(a, uint32(bM+bO))) = cZ
	at = bL + 4
	if l&2147483644 != at {
		I = I + 16
		bL = at
		goto aj
	}
	if bI == 0 {
		goto k
	}
	bP = at
ai:
	bQ = bP << 2
	au = bQ + bJ + 17119552
	av = ar + bQ
	bR = bI
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	bS = 4
	bT = bR + -1
	if bT != 0 {
		au = au + bS
		av = av + bS
		bR = bT
		goto ak
	}
k:
	n = l
al:
	if n < 1 {
		N = k
		goto l
	}
	if n == 1 {
		ay = k
		b2 = 0
		goto am
	}
	bU = 0
	J = l3 + k<<2
	K = b + 4
	bV = bU
an:
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aw) < uint32(bW) {
		goto ao
	}
	bX = aw
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bX
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	bY = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(ax) < uint32(bY) {
		goto aq
	}
	bZ = ax
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bZ
	*(*int32)(unsafe.Add(a, uint32(J+4))) = ax
	b0 = 8
	L = bV + -2
	if bU-n&2147483646 != L {
		J = J + b0
		K = K + b0
		bV = L
		goto an
	}
	b1 = k - L
	if n&1 == 0 {
		N = b1
		goto l
	}
	ay = b1
	b2 = 0 - L
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	az = *(*int32)(unsafe.Add(a, uint32(b+4+b2<<2)))
	if uint32(az) < uint32(b3) {
		goto as
	}
	b4 = az
at:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b4
	*(*int32)(unsafe.Add(a, uint32(l3+ay<<2))) = az
	N = ay + 1
l:
	b5 = aq + 1
	if b5 != l2 {
		k = N
		aq = b5
		goto af
	}
	r = N
	goto c
x:
	be = 0
	h = be
	ag = be
au:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	ah = b + 4
	if 1114111 < uint32(B) {
		bf = 0
		goto av
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(B)>>6)&67108862)+uint32(_consts[71]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<8|B&127<<1)+uint32(_consts[72]))))
	bf = cL
av:
	bg = bf << 4
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[74]))))
	if cM&64 == 0 {
		goto aw
	}
	i = ai >> 24
	if i < 1 {
		goto m
	}
	bh = i & 3
	bi = ai & 65535 << 2
	if uint32(i) < 4 {
		bo = 0
		goto ax
	}
	bj = 0
	C = bj
	bk = bj
ay:
	bl = ah + C
	bm = bi + 17119552 + C
	cW = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(bl))) = cW
	bn = 8
	cX = *(*int64)(unsafe.Add(a, uint32(bm+bn)))
	*(*int64)(unsafe.Add(a, uint32(bl+bn))) = cX
	aj = bk + 4
	if i&2147483644 != aj {
		C = C + 16
		bk = aj
		goto ay
	}
	if bh == 0 {
		goto m
	}
	bo = aj
ax:
	bp = bo << 2
	ak = bp + bi + 17119552
	al = ah + bp
	bq = bh
az:
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	br = 4
	bs = bq + -1
	if bs != 0 {
		ak = ak + br
		al = al + br
		bq = bs
		goto az
	}
m:
	j = i
aA:
	if j < 1 {
		G = h
		goto n
	}
	if j == 1 {
		ao = h
		bB = 0
		goto aB
	}
	bt = 0
	D = l3 + h<<2
	E = b + 4
	bu = bt
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(am) < uint32(bv) {
		goto aD
	}
	bw = am
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	bx = *(*int32)(unsafe.Add(a, uint32(l4)))
	an = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if uint32(an) < uint32(bx) {
		goto aF
	}
	by = an
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = by
	*(*int32)(unsafe.Add(a, uint32(D+4))) = an
	bz = 8
	F = bu + -2
	if bt-j&2147483646 != F {
		D = D + bz
		E = E + bz
		bu = F
		goto aC
	}
	bA = h - F
	if j&1 == 0 {
		G = bA
		goto n
	}
	ao = bA
	bB = 0 - F
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+4+bB<<2)))
	if uint32(ap) < uint32(bC) {
		goto aH
	}
	bD = ap
aI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bD
	*(*int32)(unsafe.Add(a, uint32(l3+ao<<2))) = ap
	G = ao + 1
n:
	bE = ag + 1
	if bE != l2 {
		h = G
		ag = bE
		goto au
	}
	r = G
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + B
	j = 1
	goto aA
aD:
	bw = bv
	goto aE
aF:
	by = bx
	goto aG
aH:
	bD = bC
	goto aI
ah:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + H
	n = 1
	goto al
ao:
	bX = bW
	goto ap
aq:
	bZ = bY
	goto ar
as:
	b4 = b3
	goto at
B:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + O
	q = 1
	goto F
I:
	co = cn
	goto J
K:
	cq = cp
	goto L
M:
	cv = cu
	goto N
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, at, c, s, au, av, y, z, aw, A, t, ax, ay, az, aA, aB int32
	var aC, B, h, aD, C, l, n, d, b, o, p, v, D, E, F, aE int32
	var G, aF, H, I, J, K, L, w, N, O, q, P, aG, aH, Q, R int32
	var k, S, T, i, j, e, U, V, W, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, r, ar int32
	var as, x, g int32
	_, _, _ = av, aB, aH
	u = 0
	at = m.G0
	c = at - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	if l3 != 0 {
		goto v
	}
	s = 16864029
w:
	if l1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn4454(m, au, 16984014, c)
	a = m.M
	g = u
a:
	m.G0 = c + 64
	return g
v:
	s = 16782026
	goto w
x:
	if l2 != 0 {
		goto y
	}
	if 1 < l1 {
		goto j
	}
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn591(m, aC)
	a = m.M
	if B != 0 {
		h = B
		goto k
	}
	g = 0
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aD != 19619644 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
A:
	C = 0
	l = l0
	n = l1
	d = C
	b = C
b:
	o = l
	p = n
l:
	if h != 0 {
		goto B
	}
	if p < 1 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	i = o + 4
	j = p + -1
	e = v
D:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if U == 0 {
		goto E
	}
	V = Fn903(m, U, e)
	a = m.M
	if V != 0 {
		f = V
		goto d
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	if b == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	r = 0
	if h == r {
		g = r
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		g = r
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		g = r
		goto a
	}
	x = r
o:
	Fn2323(m, h)
	a = m.M
	g = x
	goto a
j:
	h = 0
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 60
	y = 0
	if l3 != 0 {
		goto F
	}
	z = 19653392
G:
	aw = m.G0
	A = 16
	t = aw - A
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c + 48
	ax = Fn4620(m, l0+l1<<2, y, 0, l2, z, t+12)
	a = m.M
	m.G0 = t + A
	if ax == 0 {
		g = y
		goto a
	}
	if l1 < 2 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ay == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = Fn4454(m, aA, 16804126, c+32)
	a = m.M
	g = az
	goto a
F:
	z = 19653436
	goto G
p:
	if l1 <= 1 {
		goto z
	}
	goto j
H:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
	goto e
q:
	Fn2323(m, ai)
	a = m.M
	l = i
	n = j
	d = ah
	b = ag
	goto b
r:
	ag = b
	ah = d
	ai = f
	goto q
m:
	if b != 0 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		k = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	k = q
s:
	if h == 0 {
		g = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		g = k
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T == 0 {
		x = k
		goto o
	}
	g = k
	goto a
B:
	E = Fn592(m, h)
	a = m.M
	if E != 0 {
		i = o
		j = p
		e = E
		goto D
	}
	F = 0
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if G == F {
		H = F
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aF
K:
	if H == 0 {
		goto m
	}
	if b == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	w = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		g = w
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O == 0 {
		x = w
		goto o
	}
	g = w
	goto a
c:
	k = d
	goto s
I:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = Fn4454(m, aG, 16777999, c+16)
	a = m.M
	goto c
d:
	if b != 0 {
		goto L
	}
	l = i
	n = j
	d = e
	b = f
	goto b
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	f = e
	goto d
L:
	X = Fn2344(m, f, b, l3)
	a = m.M
	if X < 0 {
		goto H
	}
	if X == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		l = i
		n = j
		d = e
		b = f
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		l = i
		n = j
		d = e
		b = f
		goto b
	}
	ag = f
	ah = e
	ai = d
	goto q
M:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto u
	}
	Fn2323(m, e)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		o = i
		p = j
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		o = i
		p = j
		goto l
	}
	goto r
	goto r
}
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, d, w, cd, Z, s, x, aa, aH, ab, aI, ac, y, ad, aJ, N int32
	var aK, ae, aL, aM, ce, aN, t, O, aO, z, A, B, af, cf, e, cg int32
	var ch, ci, cj, ck, cl, cm, cn, aP, co, cp, cq, cr, cs, C, aQ, aR int32
	var ct, aS, ag, b, D, ah, E, aT, aU, cu, cv, cw, cx, cy, aV, aW int32
	var ai, aj, aX, cz, cA, cB, cC, cD, aY, aZ, ak, al, cE, cF, am, f int32
	var F, a0, a1, a2, P, a3, a4, a5, a6, an, a7, a8, n, Q, a9, ao int32
	var ba, cG, bb, G, ap, bc, bd, u, be, cH, cI, aq, g, H, bf, bg int32
	var bh, R, bi, bj, bk, bl, ar, bm, bn, o, as, bo, at, bp, cJ, au int32
	var h, I, bq, br, bs, S, bt, bu, bv, bw, av, bx, by, p, aw, cK int32
	var cL, ax, i, J, bz, bA, bB, T, bC, bD, bE, bF, ay, bG, bH, q int32
	var az, bI, bJ, bK, aA, bL, cM, bM, K, aB, bN, bO, v, bP, cN, aC int32
	var j, L, bQ, bR, bS, U, bT, bU, bV, bW, aD, bX, bY, r, aE, bZ int32
	var b0, b1, aF, V, cO, W, X, b2, b3, Y, b4, b5, aG, b6, b7, b8 int32
	var b9, ca, cb, k, l, c int32
	_, _, _, _ = ck, cr, cy, cD
	cc = m.G0
	d = cc - 48
	m.G0 = d
	if l3 != 0 {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	if -1 < l2 {
		goto o
	}
K:
	w = 0
	cd = Fn4625(m, l1, l2, w, l3, 19653600, w, w, w, 1, d+32)
	a = m.M
	if cd != 0 {
		goto o
	}
	c = w
a:
	m.G0 = d + 48
	return c
b:
	Fn2323(m, k)
	a = m.M
	c = l
	goto a
m:
	aT = 0
	if E == 19619644 {
		aj = aT
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if cu&16 != 0 {
		aj = E
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	cy = Fn4454(m, cx, 16825539, d+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		c = cw
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	ai = 0
	if aW == ai {
		k = b
		l = ai
		goto b
	}
	c = ai
	goto a
j:
	af = 19721980
	cf = m.G0
	e = cf - 32
	m.G0 = e
	cg = *(*int32)(unsafe.Add(a, _consts[75]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+87))))
	if ch&16 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	ck = Fn4454(m, cj, 17030080, e)
	a = m.M
	C = ci
q:
	m.G0 = e + 32
	if C != 0 {
		goto M
	}
	c = 0
	goto a
o:
	z = 19619644
	A = 0
	B = 19619644
	goto j
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = 0
	x = Fn4625(m, l1, l2, s, l3, 19653600, s, s, s, 1, d+32)
	a = m.M
	if x == s {
		c = s
		goto a
	}
	aa = 0
	if Z == 0 {
		aH = 19619644
		z = aH
		A = aa
		B = aH
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != 0 {
		goto N
	}
	ac = Z
	y = 19619644
O:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ad != 0 {
		goto P
	}
	N = 19619644
	aK = ac
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ae != 0 {
		goto R
	}
	aL = 19619644
S:
	aM = 0
	ce = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aN = Fn2345(m, ce)
	a = m.M
	if aN < aM {
		c = aM
		goto a
	}
	t = aL
	O = aN
T:
	if t == 19619644 {
		z = N
		A = O
		B = y
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		b = t
		D = N
		ah = O
		E = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
	b = t
	D = N
	ah = O
	E = y
	goto m
N:
	aI = Z + -1
	if aI != 0 {
		ac = aI
		y = ab
		goto O
	}
	z = 19619644
	A = aa
	B = ab
	goto j
P:
	aJ = ac + -1
	if aJ == 0 {
		z = ad
		A = aa
		B = y
		goto j
	}
	N = ad
	aK = aJ
	goto Q
R:
	if uint32(aK) < 2 {
		t = ae
		O = 0
		goto T
	}
	aL = ae
	goto S
M:
	aQ = 19619644
	if C != aQ {
		b = C
		D = z
		ah = A
		E = B
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < aR {
		c = aQ
		goto a
	}
	ct = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = aS
	ag = 19619644
	if aS == ct {
		k = ag
		l = ag
		goto b
	}
	c = ag
	goto a
L:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(cn+3840)))
	if aP == 0 {
		co = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, co, 16899179)
		a = m.M
		C = cl
		goto q
	}
	cp = Fn1954(m, aP, af, e+28)
	a = m.M
	if cp != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	cq = *(*int32)(unsafe.Add(a, _consts[77]))
	cr = Fn4454(m, cq, 16946412, e+16)
	a = m.M
U:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = cs
	goto q
p:
	if D == 19619644 {
		al = aT
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if cz&16 != 0 {
		al = D
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	cD = Fn4454(m, cC, 16825580, d)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		c = cB
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	ak = 0
	if aZ == ak {
		k = b
		l = ak
		goto b
	}
	c = ak
	goto a
r:
	if l2 < 1 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto V
	}
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cF, 16902401)
	a = m.M
	Q = -1
s:
	if aj == 0 {
		goto W
	}
	if Q != 0 {
		goto l
	}
	if l2 == 1 {
		goto k
	}
	at = l1 + 4
	bp = l2 + -1
X:
	if b != 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cJ, 16902401)
	a = m.M
	aw = -1
t:
	if aw != 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if b != 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cL, 16902401)
	a = m.M
	az = -1
v:
	if az != 0 {
		goto l
	}
	bI = bp + -1
	if bI == 0 {
		goto k
	}
	at = at + 4
	bp = bI
	goto X
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b9 <= 1073741823 {
		goto aa
	}
	c = 0
	goto a
k:
	if al != 0 {
		goto ab
	}
	bL = Fn4469(m)
	a = m.M
	if b != 0 {
		goto ac
	}
	if bL != 0 {
		v = -1
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cM, 16878815)
	a = m.M
	bP = -1
ad:
	bZ = bP
ae:
	if bZ == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 <= 1073741823 {
		goto ag
	}
	c = 0
	goto a
V:
	am = -1
	f = Fn2349(m, b, 19724252)
	a = m.M
	if f == 0 {
		n = am
		goto c
	}
	F = Fn2333(m, cE)
	a = m.M
	if F != 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		n = am
		goto c
	}
	a1 = -1
	a2 = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		n = a1
		goto c
	}
	Fn2323(m, f)
	a = m.M
	Q = -1
	goto s
c:
	Q = n
	goto s
ah:
	P = Fn903(m, f, F)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2323(m, F)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	if P == 0 {
		n = am
		goto c
	}
	an = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		n = an
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	if a8 != 0 {
		n = an
		goto c
	}
	Fn2323(m, P)
	a = m.M
	n = an
	goto c
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ <= 1073741823 {
		goto ai
	}
	c = 0
	goto a
W:
	if Q != 0 {
		goto l
	}
	if l2 == 1 {
		goto k
	}
	a9 = l2 + -1
	ao = l1 + 4
aj:
	ba = Fn4469(m)
	a = m.M
	if b != 0 {
		goto ak
	}
	if ba != 0 {
		u = -1
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, cG, 16878815)
	a = m.M
	be = -1
al:
	if be != 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b != 0 {
		goto am
	}
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cI, 16902401)
	a = m.M
	as = -1
y:
	if as != 0 {
		goto l
	}
	bo = a9 + -1
	if bo == 0 {
		goto k
	}
	a9 = bo
	ao = ao + 4
	goto aj
i:
	be = u
	goto al
ak:
	bb = -1
	if ba != 0 {
		u = bb
		goto i
	}
	G = Fn3310(m, 17032561)
	a = m.M
	if G == 0 {
		u = bb
		goto i
	}
	ap = Fn1423(m, G, b, 1)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		u = ap
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		u = ap
		goto i
	}
	Fn2323(m, G)
	a = m.M
	u = ap
	goto i
am:
	aq = -1
	g = Fn2349(m, b, 19724252)
	a = m.M
	if g == 0 {
		o = aq
		goto d
	}
	H = Fn2333(m, cH)
	a = m.M
	if H != 0 {
		goto an
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		o = aq
		goto d
	}
	bg = -1
	bh = bf + bg
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		o = bg
		goto d
	}
	Fn2323(m, g)
	a = m.M
	as = -1
	goto y
d:
	as = o
	goto y
an:
	R = Fn903(m, g, H)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto z
	}
	Fn2323(m, H)
	a = m.M
z:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto A
	}
	Fn2323(m, g)
	a = m.M
A:
	if R == 0 {
		o = aq
		goto d
	}
	ar = 0
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		o = ar
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		o = ar
		goto d
	}
	Fn2323(m, R)
	a = m.M
	o = ar
	goto d
Y:
	au = -1
	h = Fn2349(m, b, 19724252)
	a = m.M
	if h == 0 {
		p = au
		goto e
	}
	I = Fn2333(m, aj)
	a = m.M
	if I != 0 {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		p = au
		goto e
	}
	br = -1
	bs = bq + br
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		p = br
		goto e
	}
	Fn2323(m, h)
	a = m.M
	aw = -1
	goto t
e:
	aw = p
	goto t
ao:
	S = Fn903(m, h, I)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto B
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto B
	}
	Fn2323(m, I)
	a = m.M
B:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto C
	}
	Fn2323(m, h)
	a = m.M
C:
	if S == 0 {
		p = au
		goto e
	}
	av = 0
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		p = av
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		p = av
		goto e
	}
	Fn2323(m, S)
	a = m.M
	p = av
	goto e
Z:
	ax = -1
	i = Fn2349(m, b, 19724252)
	a = m.M
	if i == 0 {
		q = ax
		goto f
	}
	J = Fn2333(m, cK)
	a = m.M
	if J != 0 {
		goto ap
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		q = ax
		goto f
	}
	bA = -1
	bB = bz + bA
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		q = bA
		goto f
	}
	Fn2323(m, i)
	a = m.M
	az = -1
	goto v
f:
	az = q
	goto v
ap:
	T = Fn903(m, i, J)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto D
	}
	Fn2323(m, J)
	a = m.M
D:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto E
	}
	Fn2323(m, i)
	a = m.M
E:
	if T == 0 {
		q = ax
		goto f
	}
	ay = 0
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		q = ay
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		q = ay
		goto f
	}
	Fn2323(m, T)
	a = m.M
	q = ay
	goto f
ai:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	aA = 0
	if bK == aA {
		k = b
		l = aA
		goto b
	}
	c = aA
	goto a
ab:
	if b != 0 {
		goto aq
	}
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cN, 16902401)
	a = m.M
	aE = -1
F:
	bZ = aE
	goto ae
h:
	bP = v
	goto ad
ac:
	bM = -1
	if bL != 0 {
		v = bM
		goto h
	}
	K = Fn3310(m, 17038673)
	a = m.M
	if K == 0 {
		v = bM
		goto h
	}
	aB = Fn1423(m, K, b, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		v = aB
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		v = aB
		goto h
	}
	Fn2323(m, K)
	a = m.M
	v = aB
	goto h
aq:
	aC = -1
	j = Fn2349(m, b, 19724252)
	a = m.M
	if j == 0 {
		r = aC
		goto g
	}
	L = Fn2333(m, al)
	a = m.M
	if L != 0 {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		r = aC
		goto g
	}
	bR = -1
	bS = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		r = bR
		goto g
	}
	Fn2323(m, j)
	a = m.M
	aE = -1
	goto F
g:
	aE = r
	goto F
ar:
	U = Fn903(m, j, L)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto G
	}
	Fn2323(m, L)
	a = m.M
G:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto H
	}
	Fn2323(m, j)
	a = m.M
H:
	if U == 0 {
		r = aC
		goto g
	}
	aD = 0
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		r = aD
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		r = aD
		goto g
	}
	Fn2323(m, U)
	a = m.M
	r = aD
	goto g
af:
	if ah == 0 {
		goto I
	}
	V = 0
	cO = m.G0
	W = cO - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b
	X = Fn920(m, 19712252, W+12, -2147483647, V)
	a = m.M
	if X != 0 {
		goto as
	}
	Y = -1
n:
	m.G0 = W + 16
	if -1 < Y {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 <= 1073741823 {
		goto at
	}
	c = 0
	goto a
ag:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	aF = 0
	if b1 == aF {
		k = b
		l = aF
		goto b
	}
	c = aF
	goto a
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 <= 1073741823 {
		goto au
	}
	c = 19619644
	goto a
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		Y = V
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		Y = V
		goto n
	}
	Fn2323(m, X)
	a = m.M
	Y = V
	goto n
at:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aG = 0
	if b5 == aG {
		k = b
		l = aG
		goto b
	}
	c = aG
	goto a
au:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = 19619644
	if b7 != 0 {
		c = b8
		goto a
	}
	k = b
	l = b8
	goto b
aa:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	cb = 0
	if ca != 0 {
		c = cb
		goto a
	}
	k = b
	l = cb
	goto b
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, cr, cs, ct, cu, B, w, aG, cv, cw, cx, aH, aI, cy, C, aJ int32
	var cz, aK, W, cA, D, E, cB, cC, aL, h, aM, aN, aO, aP, aQ, X int32
	var aR, cD, aS, cE, f, cF, cG, cH, Y, aT, e, Z, cI, F, G, cJ int32
	var cK, x, cL, aU, H, aV, aW, u, cM, aX, aY, aa, ab, aZ, c, a0 int32
	var a1, cN, ac, ad, cO, cP, cQ, a2, a3, cR, ae, I, a4, a5, a6, a7 int32
	var a8, cS, cT, a9, v, ba, bb, bc, cU, n, bd, cV, be, bf, af, bg int32
	var cW, ag, bh, ah, bi, cX, J, ai, bj, bk, bl, bm, o, cY, bn, cZ int32
	var aj, bo, y, bp, c0, p, bq, c1, br, bs, ak, bt, c2, al, bu, am int32
	var bv, c3, K, an, bw, bx, by, bz, q, c4, bA, c5, bB, bC, z, bD int32
	var c6, r, bE, c7, bF, bG, ao, bH, c8, ap, bI, aq, bJ, c9, L, ar int32
	var bK, bL, bM, bN, s, da, db, bO, bP, dc, dd, bQ, de, N, O, df int32
	var dg, bR, i, bS, bT, bU, bV, bW, as, bX, dh, bY, di, at, dj, P int32
	var Q, dk, dl, bZ, j, b0, b1, b2, b3, b4, au, b5, dm, b6, dn, av int32
	var do, R, S, dp, dq, b7, k, b8, b9, ca, cb, cc, aw, cd, dr, ce int32
	var ds, ax, ay, g, cf, cg, ch, ci, az, cj, dt, ck, du, aA, l, aB int32
	var aC, dv, dw, t, d, A, dx, dy, cl, dz, cm, aD, dA, dB, aE, T int32
	var cn, co, dC, dD, aF, U, cp, cq int32
	var dE, dF, dG, dH, dI, dJ, V int64
	_, _, _ = cs, cL, cM
	b = Fn2580(m, 1, 768)
	a = m.M
	if b == 0 {
		cr = *(*int32)(unsafe.Add(a, _consts[6]))
		cs = Fn1228(m, cr)
		a = m.M
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l2
	if l6 == 0 {
		goto z
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b+760))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b+752))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b+744))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b+736))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b+728))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b+720))) = dJ
A:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cu = m.G0
	B = cu - 16
	m.G0 = B
	w = Fn1809(m, l3)
	a = m.M
	if w != 0 {
		goto B
	}
	C = 0
C:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aJ {
		aK = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = cz
D:
	*(*int32)(unsafe.Add(a, uint32(b+720))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	cA = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	if E == cA {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79]))) = cC + -1
	Fn2386(m, E)
	a = m.M
	h = E
F:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+3836)))
	aP = aO + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	X = h + -8
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	aR = h + -4
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ | cD&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aM
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aM
	aS = aN + 3824
	cE = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cE + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	f = h
G:
	if f == 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&2 != 0 {
		goto H
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	Y = -1
I:
	if Y < 1 {
		goto g
	}
	aT = 0
	e = aT
	Z = aT
J:
	if 1029 < uint32(e+5) {
		goto K
	}
	c = e<<4 + 19674560
f:
	if c != 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 == 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b+736))) = 0
a:
	Fn4239(m, b)
	a = m.M
	return -1
z:
	*(*int32)(unsafe.Add(a, uint32(b+760))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+752))) = 0
	goto A
B:
	aG = 12
	cv = *(*int32)(unsafe.Add(a, uint32(ct+aG)))
	cw = Fn1954(m, cv, w, B+aG)
	a = m.M
	if cw != 0 {
		goto M
	}
	cx = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn4467(m, cx, 16778734)
	a = m.M
M:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto i
	}
	Fn2323(m, w)
	a = m.M
i:
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cy
	goto C
E:
	aL = Fn4588(m, 19611248)
	a = m.M
	if aL != 0 {
		h = aL
		goto F
	}
	Fn1928(m, 19614452)
	a = m.M
	f = 0
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(b+736))) = f
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	a9 = 0
	v = Fn4238(m, cT, 5, 2048, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+740))) = v
	if v == a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+60))))
	if bb&8 == 0 {
		aj = bb
		bo = ba
		y = v
		goto N
	}
	bc = 19699560
	cU = m.G0
	n = cU - 16
	m.G0 = n
	bd = -1
	cV = Fn1954(m, v, bc, n+12)
	a = m.M
	if cV < 0 {
		o = bd
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if be != 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	af = Fn1812(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	if af == 0 {
		o = bd
		goto b
	}
	bg = -1
	cW = Fn1964(m, v, bc, af)
	a = m.M
	if bg < cW {
		J = bf
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		o = bg
		goto b
	}
	ah = -1
	bi = bh + ah
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	if bi == 0 {
		bl = ag
		bm = ah
		goto k
	}
	o = ah
b:
	m.G0 = n + 16
	if o < 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+740)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bn+60))))
	aj = cZ
	bo = bn
	y = cY
N:
	if aj&16 == 0 {
		bB = aj
		bC = bo
		z = y
		goto P
	}
	bp = 19699668
	c0 = m.G0
	p = c0 - 16
	m.G0 = p
	bq = -1
	c1 = Fn1954(m, y, bp, p+12)
	a = m.M
	if c1 < 0 {
		q = bq
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if br != 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ak = Fn1812(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	if ak == 0 {
		q = bq
		goto c
	}
	bt = -1
	c2 = Fn1964(m, y, bp, ak)
	a = m.M
	if bt < c2 {
		K = bs
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		q = bt
		goto c
	}
	am = -1
	bv = bu + am
	*(*int32)(unsafe.Add(a, uint32(al))) = bv
	if bv == 0 {
		by = al
		bz = am
		goto m
	}
	q = am
c:
	m.G0 = p + 16
	if q < 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+740)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bA+60))))
	bB = c5
	bC = bA
	z = c4
P:
	if bB&1024 == 0 {
		bO = bC
		bP = z
		goto R
	}
	bD = 19699776
	c6 = m.G0
	r = c6 - 16
	m.G0 = r
	bE = -1
	c7 = Fn1954(m, z, bD, r+12)
	a = m.M
	if c7 < 0 {
		s = bE
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bF != 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ao = Fn1812(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	if ao == 0 {
		s = bE
		goto d
	}
	bH = -1
	c8 = Fn1964(m, z, bD, ao)
	a = m.M
	if bH < c8 {
		L = bG
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		s = bH
		goto d
	}
	aq = -1
	bJ = bI + aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ
	if bJ == 0 {
		bM = ap
		bN = aq
		goto o
	}
	s = aq
d:
	m.G0 = r + 16
	if s < 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b+740)))
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = db
	bP = da
R:
	dc = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	bQ = Fn4238(m, dc, 4, 64, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+744))) = bQ
	if bQ == 0 {
		goto a
	}
	de = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	if O == de {
		goto T
	}
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79]))) = dg + -1
	Fn2386(m, O)
	a = m.M
	i = O
U:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+3836)))
	bV = bU + 4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	as = i + -8
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	bX = i + -4
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW | dh&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bS
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bS
	bY = bT + 3824
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = di + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV))) = as
	at = i
V:
	*(*int32)(unsafe.Add(a, uint32(b+748))) = at
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+764))) = l4
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	dj = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	if Q == dj {
		goto W
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78]))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79]))) = dl + -1
	Fn2386(m, Q)
	a = m.M
	j = Q
X:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+3836)))
	b3 = b2 + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = j + -8
	*(*int32)(unsafe.Add(a, uint32(b4))) = au
	b5 = j + -4
	dm = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 | dm&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = b0
	b6 = b1 + 3824
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3))) = au
	av = j
Y:
	*(*int32)(unsafe.Add(a, uint32(b+728))) = av
	if av == 0 {
		goto a
	}
	do = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	if S == do {
		goto Z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78]))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79]))) = dq + -1
	Fn2386(m, S)
	a = m.M
	k = S
aa:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+3836)))
	cb = ca + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aw = k + -8
	*(*int32)(unsafe.Add(a, uint32(cc))) = aw
	cd = k + -4
	dr = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc | dr&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = b8
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b8
	ce = b9 + 3824
	ds = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ds + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb))) = aw
	ax = k
ab:
	*(*int32)(unsafe.Add(a, uint32(b+732))) = ax
	if ax == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	if l2 != 1 {
		goto ac
	}
	ay = 0
	g = Fn2863(m, 19634640, ay)
	a = m.M
	if g == ay {
		aA = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g+20))) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+3836)))
	ch = cg + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	az = g + -8
	*(*int32)(unsafe.Add(a, uint32(ci))) = az
	cj = g + -4
	dt = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci | dt&3
	ck = cf + 3824
	du = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch))) = az
	aA = g
ad:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aA
	if aA == 0 {
		goto a
	}
ae:
	l = Fn4588(m, 19659888)
	a = m.M
	if l == 0 {
		goto af
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l+32))) = V
	*(*int64)(unsafe.Add(a, uint32(l+24))) = V
	*(*int64)(unsafe.Add(a, uint32(l+16))) = V
	*(*int64)(unsafe.Add(a, uint32(l+8))) = V
	Fn4583(m, l)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	if l == 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aC == aB {
		aF = l5
		goto p
	}
	if aC != 0 {
		goto ag
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dw, 16840984)
	a = m.M
	d = dv
q:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+84)))
	if dy&33554432 == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(A+16)))
	cm = A + 8
	aD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if dz <= aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = aD + 1
	dA = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(dA+aD<<2))) = d
	aE = 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < aE {
		goto aj
	}
	if 1073741823 < T {
		goto a
	}
	cn = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
H:
	cH = *(*int32)(unsafe.Add(a, uint32(W+8)))
	Y = cH
	goto I
ak:
	if 1073741823 < I {
		goto t
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto t
	}
	Fn2323(m, c)
	a = m.M
t:
	a8 = e + 1
	if Y != a8 {
		e = a8
		Z = Z + 4
		goto J
	}
	goto g
h:
	Fn2323(m, f)
	a = m.M
	goto e
L:
	cN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(cN+Z)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if cO&32 != 0 {
		goto al
	}
	if ad == 19614240 {
		goto am
	}
	cP = Fn2866(m, ad, 19614240)
	a = m.M
	if cP == 0 {
		goto an
	}
am:
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cQ, 16789825)
	a = m.M
	ae = -1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ae {
		goto ak
	}
	if 1073741823 < I {
		goto v
	}
	a4 = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto v
	}
	Fn2323(m, c)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto e
	}
	goto h
K:
	if 2147483646 < uint32(e+1073741823) {
		goto ao
	}
	cI = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	if G == cI {
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = cK + -1
	Fn2386(m, G)
	a = m.M
	H = G
aq:
	aV = e >> 31
	*(*int32)(unsafe.Add(a, uint32(H+12))) = e ^ aV - aV
	aW = 8
	*(*int32)(unsafe.Add(a, uint32(H+aW))) = int32(uint32(e)>>30)&2 | aW
	c = H
	goto f
ao:
	u = Fn2589(m, 20)
	a = m.M
	if u != 0 {
		goto ar
	}
	cM = Fn4493(m)
	a = m.M
	c = 0
	goto f
ap:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		cL = Fn4493(m)
		a = m.M
		c = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19610276
	aU = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aU + 1
as:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	H = x
	goto aq
ar:
	aX = e >> 31
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	aY = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aY + 1
at:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = int32(uint32(e)>>30)&2 | 16
	aa = u + 12
	ab = e ^ aX - aX
au:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab & 1073741823
	aZ = int32(uint32(ab) >> 30)
	if aZ != 0 {
		aa = aa + 4
		ab = aZ
		goto au
	}
	c = u
	goto f
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aw:
	cR = Fn1946(m, f, ac, c)
	a = m.M
	ae = cR
	goto u
an:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ae = -1
	goto u
k:
	Fn2323(m, bl)
	a = m.M
	o = bm
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj <= 1073741823 {
		goto ax
	}
	o = J
	goto b
O:
	cX = Fn1790(m, be)
	a = m.M
	J = cX
	goto j
ax:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk
	if bk != 0 {
		o = J
		goto b
	}
	bl = ai
	bm = J
	goto k
m:
	Fn2323(m, by)
	a = m.M
	q = bz
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if bw <= 1073741823 {
		goto ay
	}
	q = K
	goto c
Q:
	c3 = Fn1790(m, br)
	a = m.M
	K = c3
	goto l
ay:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	if bx != 0 {
		q = K
		goto c
	}
	by = an
	bz = K
	goto m
o:
	Fn2323(m, bM)
	a = m.M
	s = bN
	goto d
n:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bK <= 1073741823 {
		goto az
	}
	s = L
	goto d
S:
	c9 = Fn1790(m, bF)
	a = m.M
	L = c9
	goto n
az:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL
	if bL != 0 {
		s = L
		goto d
	}
	bM = ar
	bN = L
	goto o
T:
	bR = Fn4588(m, 19611248)
	a = m.M
	if bR != 0 {
		i = bR
		goto U
	}
	Fn1928(m, 19614452)
	a = m.M
	at = 0
	goto V
W:
	bZ = Fn4588(m, 19611248)
	a = m.M
	if bZ != 0 {
		j = bZ
		goto X
	}
	Fn1928(m, 19614452)
	a = m.M
	av = 0
	goto Y
Z:
	b7 = Fn4588(m, 19611248)
	a = m.M
	if b7 != 0 {
		k = b7
		goto aa
	}
	Fn1928(m, 19614452)
	a = m.M
	ax = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto ae
w:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = b
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cq
	return 0
x:
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cp + 1
aA:
	cq = U
	goto w
p:
	if aF == 0 {
		cq = aB
		goto w
	}
	U = aF
	goto x
ag:
	t = Fn4588(m, 19576388)
	a = m.M
	if t == 0 {
		d = 0
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(t+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 16792353
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aC
	d = t
	goto q
r:
	Fn4503(m, 16937432, 569)
	a = m.M
	aE = -1
	goto s
ai:
	dB = Fn1700(m, A, d)
	a = m.M
	aE = dB
	goto s
aj:
	if 1073741823 < T {
		goto y
	}
	co = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto y
	}
	Fn2323(m, d)
	a = m.M
y:
	if l5 != 0 {
		U = l5
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	aF = dD
	goto p
}
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, cz, b, cA, cB, au, B, av, cC, q, aw, cD, ax, r, f, cE int32
	var Z, ay, az, s, aA, cF, cG, cH, aB, aC, aD, cI, h, aE, cJ, e int32
	var aF, t, cK, cL, aa, aG, C, aH, aI, aJ, D, aK, aL, aM, cM, cN int32
	var aN, cO, cP, cQ, cR, aO, ab, cS, cT, cU, ac, aP, cV, d, cW, aQ int32
	var aR, cX, cY, i, E, cZ, aS, aT, c0, c1, c2, c3, c4, c5, aU, aV int32
	var c6, ad, aW, ae, aX, aY, c7, aZ, a0, a1, c8, a2, a3, c9, a4, a5 int32
	var a6, da, a7, db, dc, a8, af, dd, de, df, c, a9, F, ba, bb, ag int32
	var bc, G, bd, be, bf, H, bg, bh, bi, dg, dh, bj, di, dj, dk, dl int32
	var bk, dm, dn, I, J, do, dp, bl, j, bm, bn, bo, bp, bq, ah, br int32
	var dq, bs, dr, o, ds, bt, bu, dt, bv, ai, du, dv, dw, dx, dy, dz int32
	var K, dA, bw, aj, dB, dC, dD, dE, ak, dF, bx, al, by, dG, bz, bA int32
	var u, bB, dH, bC, v, g, dI, am, bD, bE, w, bF, dJ, dK, dL, bG int32
	var bH, bI, dM, k, bJ, dN, L, an, bK, N, bL, bM, bN, O, bO, bP int32
	var bQ, dO, dP, bR, dQ, dR, dS, dT, ao, bS, dU, bT, P, bU, bV, bW int32
	var Q, dV, bX, ap, bY, dW, bZ, dX, b0, dY, b1, aq, b2, R, b3, b4 int32
	var b5, S, b6, b7, b8, dZ, d0, b9, d1, d2, d3, d4, d5, d6, ca, ar int32
	var d7, d8, d9, l, n, as, ea, cb, cc, cd, eb, ce, ec, x, cf, ed int32
	var cg, T, ch, ci, cj, U, ck, cl, cm, cn, co, y, cp, ee, cq, cr int32
	var z, cs, ct, cu, cv int32
	var A, cw, ef, V, eg, eh, W, ei, ej, cx, ek, X, Y, el, cy, at int64
	_, _, _, _, _, _, _, _ = cR, c0, df, dl, dw, dT, d4, d9
	p = 0
	cz = m.G0
	b = cz - 80
	m.G0 = b
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	if l1 == p {
		B = p
		goto Q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cB != 0 {
		goto R
	}
	au = 0
S:
	B = au
Q:
	av = *(*int32)(unsafe.Add(a, uint32(cA+88)))
	if av == 0 {
		e = p
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if cC == 0 {
		e = p
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aw = b + 16
	if B != 0 {
		goto T
	}
	r = 0
U:
	f = Fn4461(m, q)
	a = m.M
	if r == 0 {
		goto x
	}
	if f == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if cE != -4 {
		goto y
	}
	Z = 0
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		h = Z
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		h = Z
		goto b
	}
	Fn2323(m, f)
	a = m.M
	h = Z
b:
	if r == 0 {
		goto z
	}
	if h != 0 {
		goto z
	}
	aE = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aE
	ef = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = ef
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ
z:
	e = h
w:
	if l2 == 0 {
		goto V
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == aF {
		goto W
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cK != cL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aG = l0 + 24
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto i
	}
	Fn2323(m, C)
	a = m.M
i:
	aJ = l0 + 28
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
j:
	aM = l0 + 20
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cM == 0 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	Fn5284(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
Y:
	aN = l0 + 8
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cO == cP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn5277(m, aa)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	cR = Fn5332(m, cQ)
	a = m.M
	Fn5312(m, aa)
	a = m.M
Z:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	l = t
	n = e
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as != 0 {
		goto aa
	}
	cb = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = cb
	cc = as
	cd = n
ac:
	if cc != 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eb != 0 {
		goto A
	}
	ce = 0
	ec = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ec == ce {
		cv = ce
		goto ad
	}
A:
	x = Fn4418(m, b+16, cd)
	a = m.M
	if x != 0 {
		goto ae
	}
	if l2 == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cf == 0 {
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = 1
	if uint32(cg) < uint32(ed+cg) {
		goto c
	}
af:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto k
	}
	Fn2323(m, T)
	a = m.M
k:
	cj = l2 + 4
	U = *(*int32)(unsafe.Add(a, uint32(cj)))
	if U == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto l
	}
	Fn2323(m, U)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -8
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
c:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = co
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if y == co {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cp == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ee == 0 {
		goto B
	}
	Fn2578(m, cp)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if cq == 0 {
		goto ah
	}
	Fn2578(m, cq)
	a = m.M
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if cr == 0 {
		goto ai
	}
	Fn2578(m, cr)
	a = m.M
ai:
	z = b + 36
	cs = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if cs == 0 {
		goto aj
	}
	Fn2578(m, cs)
	a = m.M
aj:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(z))) = cy
	ct = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if ct == 0 {
		goto ak
	}
	Fn2578(m, ct)
	a = m.M
ak:
	cu = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if cu == 0 {
		goto al
	}
	Fn2578(m, cu)
	a = m.M
al:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(z))) = at
	cv = -1
ad:
	m.G0 = b + 80
	return cv
R:
	au = l1
	goto S
T:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if cD == -1 {
		goto am
	}
	ax = B
an:
	r = ax
	goto U
am:
	ax = 0
	goto an
y:
	s = Fn4399(m, b+36, f)
	a = m.M
	if s == 0 {
		goto ao
	}
	aA = b + 24
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	cG = Fn4473(m, q, cF)
	a = m.M
	if cG != 0 {
		goto ap
	}
	cw = 4294967294
aq:
	*(*int64)(unsafe.Add(a, uint32(aA))) = cw
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aA
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cH
	Fn4479(m)
	a = m.M
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto C
	}
	Fn2323(m, f)
	a = m.M
C:
	aD = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if aD == 0 {
		h = s
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if cI == 0 {
		h = s
		goto b
	}
	Fn4471(m, s, 0)
	a = m.M
	h = s
	goto b
x:
	if f != 0 {
		goto y
	}
	h = 0
	goto b
ap:
	cw = 4294967293
	goto aq
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d6 != 0 {
		goto as
	}
	Fn4421(m, c)
	a = m.M
f:
	l = o
	n = e
	goto a
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b2 = l0 + 24
	R = *(*int32)(unsafe.Add(a, uint32(b2)))
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto m
	}
	Fn2323(m, R)
	a = m.M
m:
	b5 = l0 + 28
	S = *(*int32)(unsafe.Add(a, uint32(b5)))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto n
	}
	Fn2323(m, S)
	a = m.M
n:
	b8 = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dZ == 0 {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	Fn5284(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
at:
	b9 = l0 + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d1 == d2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn5277(m, aq)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	d4 = Fn5332(m, d3)
	a = m.M
	Fn5312(m, aq)
	a = m.M
au:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = d5
	cd = e
	goto ac
X:
	aO = 0
	if t == aO {
		goto av
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ab == 19614240 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if cS&536870912 != 0 {
		goto o
	}
	cT = Fn2866(m, ab, 19614240)
	a = m.M
	if cT != 0 {
		goto o
	}
av:
	Fn4503(m, 16937485, 4611)
	a = m.M
	ac = -1
aw:
	if ac < 0 {
		goto D
	}
	if ac == 0 {
		c = aO
		goto E
	}
	aP = l0 + 28
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	d = Fn4411(m, cV)
	a = m.M
	if d == 0 {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 1
	aR = b + 64
	cX = Fn5331(m)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY < aQ {
		goto F
	}
	i = d + 16
	E = 0
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	aS = Fn2029(m, cW, cZ)
	a = m.M
	if aS == 0 {
		goto ay
	}
	aT = Fn2576(m, 1, 24)
	a = m.M
	if aT != 0 {
		goto az
	}
	c0 = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
G:
	aU = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	if aU != -5524 {
		goto aA
	}
	Fn4479(m)
	a = m.M
aB:
	Fn4471(m, 16838379, 0)
	a = m.M
H:
	if E != 0 {
		goto aC
	}
	a5 = -1
aD:
	if -1 < a5 {
		c = d
		goto E
	}
	a6 = -9
	da = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if da == a6 {
		goto aE
	}
	a7 = -7
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	db = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	eg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eg
	dc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dc != 0 {
		goto aG
	}
	Fn4421(m, d)
	a = m.M
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dC != 0 {
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dD != 0 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dE == 0 {
		goto aH
	}
I:
	ak = 0
	dF = m.G0
	bx = 16
	al = dF - bx
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ak
	Fn4472(m, 16806148, ak, ak)
	a = m.M
	m.G0 = al + bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by == 0 {
		L = e
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dG == 0 {
		L = e
		goto p
	}
	Fn2578(m, by)
	a = m.M
	L = e
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bK = l0 + 24
	N = *(*int32)(unsafe.Add(a, uint32(bK)))
	if N == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto q
	}
	Fn2323(m, N)
	a = m.M
q:
	bN = l0 + 28
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto r
	}
	Fn2323(m, O)
	a = m.M
r:
	bQ = l0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dO == 0 {
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an+8)))
	Fn5284(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
aI:
	bR = l0 + 8
	dQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dQ == dR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn5277(m, an)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(bR)))
	dT = Fn5332(m, dS)
	a = m.M
	Fn5312(m, an)
	a = m.M
aJ:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	l = 0
	n = L
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967289
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	ao = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	if ao != -5524 {
		goto aL
	}
	bS = 0
	dU = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = dU + 88
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	if P == bS {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto g
	}
	Fn2323(m, P)
	a = m.M
g:
	Q = 0
	dV = m.G0
	bX = 16
	ap = dV - bX
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = Q
	Fn4472(m, 16838379, Q, Q)
	a = m.M
	m.G0 = ap + bX
	l = Q
	n = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -7
	dB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ej
	goto e
o:
	cU = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ac = cU
	goto aw
E:
	a9 = l0 + 28
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto s
	}
	Fn2323(m, F)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bc = l0 + 24
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto t
	}
	Fn2323(m, G)
	a = m.M
t:
	bf = l0 + 28
	H = *(*int32)(unsafe.Add(a, uint32(bf)))
	if H == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto u
	}
	Fn2323(m, H)
	a = m.M
u:
	bi = l0 + 20
	dg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dg == 0 {
		goto aM
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	Fn5284(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
aM:
	bj = l0 + 8
	di = *(*int32)(unsafe.Add(a, uint32(bj)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if di == dj {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn5277(m, ag)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	dl = Fn5332(m, dk)
	a = m.M
	Fn5312(m, ag)
	a = m.M
aN:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	bk = 0
	if c == bk {
		l = bk
		n = e
		goto a
	}
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	if J == dm {
		goto aO
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79]))) = dp + -1
	Fn2386(m, J)
	a = m.M
	j = J
aP:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3836)))
	bp = bo + 4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = j + -8
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = j + -4
	dq = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq | dq&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bm
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bm
	bs = bn + 3824
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp))) = ah
	o = j
aQ:
	if o == 0 {
		goto v
	}
	ds = Fn4415(m, c, o)
	a = m.M
	if -1 < ds {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto v
	}
	Fn2323(m, o)
	a = m.M
v:
	dt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dt != 0 {
		goto aR
	}
	Fn4421(m, c)
	a = m.M
h:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dx != 0 {
		goto J
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dy != 0 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dz == 0 {
		goto aK
	}
J:
	K = 0
	dA = m.G0
	bw = 16
	aj = dA - bw
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = K
	Fn4472(m, 16806148, K, K)
	a = m.M
	m.G0 = aj + bw
	l = K
	n = e
	goto a
K:
	a5 = a4
	goto aD
F:
	a4 = 0
	goto K
L:
	a0 = 8
	a1 = d + a0
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c8 + a2
	a3 = E + a2
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 < c9 {
		i = i + a0
		E = a3
		goto ax
	}
	goto F
ay:
	c5 = Fn4469(m)
	a = m.M
	if c5 == 0 {
		goto L
	}
	goto G
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	c1 = Fn5331(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	c3 = Fn4384(m, c1, aS, aQ, c2)
	a = m.M
	if -1 < c3 {
		goto L
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2578(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto G
aS:
	c6 = Fn4474(m, aV)
	a = m.M
	if c6 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4294967287
	goto H
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[82])))
	if aV != 0 {
		goto aS
	}
	goto aB
aC:
	ad = d + 12
	aW = E
aT:
	Fn4422(m, ad)
	a = m.M
	ae = -1
	aX = 8
	aY = d + aX
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c7 + ae
	aZ = aW + ae
	if aZ != 0 {
		ad = ad + aX
		aW = aZ
		goto aT
	}
	a4 = ae
	goto K
aE:
	a7 = a6
	goto aF
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a8 == 0 {
		Fn4421(m, d)
		a = m.M
		goto e
	}
	eh = *(*int64)(unsafe.Add(a, uint32(a8+8)))
	af = Fn5304(m, eh)
	a = m.M
	dd = Fn5303(m)
	a = m.M
	if af == dd {
		Fn4421(m, d)
		a = m.M
		goto e
	}
	de = Fn5303(m)
	a = m.M
	if af == de {
		Fn4421(m, d)
		a = m.M
		goto e
	}
	df = Fn4660(m, af, 1762, d, 0)
	a = m.M
	goto e
aO:
	bl = Fn4588(m, 19611248)
	a = m.M
	if bl != 0 {
		j = bl
		goto aP
	}
	Fn1928(m, 19614452)
	a = m.M
	o = 0
	goto aQ
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		Fn4421(m, c)
		a = m.M
		goto h
	}
	ei = *(*int64)(unsafe.Add(a, uint32(bv+8)))
	ai = Fn5304(m, ei)
	a = m.M
	du = Fn5303(m)
	a = m.M
	if ai == du {
		Fn4421(m, c)
		a = m.M
		goto h
	}
	dv = Fn5303(m)
	a = m.M
	if ai == dv {
		Fn4421(m, c)
		a = m.M
		goto h
	}
	dw = Fn4660(m, ai, 1762, c, 0)
	a = m.M
	goto h
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if bz != 0 {
		goto aU
	}
	bA = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = b + 16
	if b != 0 {
		goto aW
	}
	v = 0
aX:
	g = Fn4461(m, u)
	a = m.M
	if v == 0 {
		goto M
	}
	if g == 0 {
		goto M
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if dI != -4 {
		goto N
	}
	am = 0
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		k = am
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		k = am
		goto d
	}
	Fn2323(m, g)
	a = m.M
	k = am
d:
	if v == 0 {
		goto O
	}
	if k != 0 {
		goto O
	}
	bJ = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bJ
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = ek
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
O:
	L = k
	goto p
aU:
	bA = bz
	goto aV
aW:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if dH == -1 {
		goto aY
	}
	bC = b
aZ:
	v = bC
	goto aX
aY:
	bC = 0
	goto aZ
N:
	w = Fn4399(m, b+36, g)
	a = m.M
	if w == 0 {
		goto a0
	}
	bF = b + 24
	dJ = *(*int32)(unsafe.Add(a, _consts[7]))
	dK = Fn4473(m, u, dJ)
	a = m.M
	if dK != 0 {
		goto a1
	}
	cx = 4294967294
a2:
	*(*int64)(unsafe.Add(a, uint32(bF))) = cx
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bF
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dL
	Fn4479(m)
	a = m.M
a0:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto P
	}
	Fn2323(m, g)
	a = m.M
P:
	bI = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if bI == 0 {
		k = w
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if dM == 0 {
		k = w
		goto d
	}
	Fn4471(m, w, 0)
	a = m.M
	k = w
	goto d
M:
	if g != 0 {
		goto N
	}
	k = 0
	goto d
a1:
	cx = 4294967293
	goto a2
a3:
	bY = 0
	dW = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW+88)))
	if bZ == bY {
		b0 = bY
		goto a4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	b0 = dX
a4:
	dY = Fn4470(m, b0, bW)
	a = m.M
	if dY != 0 {
		goto a5
	}
	l = 0
	n = e
	goto a
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	if bW != 0 {
		goto a3
	}
	goto g
a5:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967287
	l = b1
	n = e
	goto a
as:
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ca == 0 {
		Fn4421(m, c)
		a = m.M
		goto f
	}
	el = *(*int64)(unsafe.Add(a, uint32(ca+8)))
	ar = Fn5304(m, el)
	a = m.M
	d7 = Fn5303(m)
	a = m.M
	if ar == d7 {
		Fn4421(m, c)
		a = m.M
		goto f
	}
	d8 = Fn5303(m)
	a = m.M
	if ar == d8 {
		Fn4421(m, c)
		a = m.M
		goto f
	}
	d9 = Fn4660(m, ar, 1762, c, 0)
	a = m.M
	goto f
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	cb = ea
	goto ab
ae:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = x
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto c
	}
	Fn2323(m, x)
	a = m.M
	goto c
}
func Fn4430(m *base.Module, l0 int32) {
	a := m.M
	var r, O, P, i, b, s, Q, t, R, S, u, j, c, v, T, w int32
	var U, V, x, k, d, y, W, z, X, Y, A, l, e, B, Z, C int32
	var aa, ab, D, n, f, E, ac, F, ad, ae, G, o, g, H, af, I int32
	var ag, ah, J, p, h, K, ai, L, aj, ak, N, q int32
	r = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	b = Fn2575(m, 28)
	a = m.M
	if b == 0 {
		goto i
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1763
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if Q&2 == s {
		goto b
	}
	t = Fn3633(m, 19649256, i, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if t != 0 {
		goto b
	}
	Fn2578(m, b)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	S = Fn9480(m, R)
	a = m.M
	Fn5228(m, S, 1, 16938966, 16879223, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	u = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	c = Fn2575(m, 28)
	a = m.M
	if c == 0 {
		goto k
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1764
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19610276
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if T&2 == v {
		goto c
	}
	w = Fn3633(m, 19649256, 19610276, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if w != 0 {
		goto c
	}
	Fn2578(m, c)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	V = Fn9480(m, U)
	a = m.M
	Fn5228(m, V, 1, 16938966, 16878953, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	d = Fn2575(m, 28)
	a = m.M
	if d == 0 {
		goto m
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1765
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19575216
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if W&2 == y {
		goto d
	}
	z = Fn3633(m, 19649256, 19575216, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if z != 0 {
		goto d
	}
	Fn2578(m, d)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	Y = Fn9480(m, X)
	a = m.M
	Fn5228(m, Y, 1, 16938966, 16879061, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	e = Fn2575(m, 28)
	a = m.M
	if e == 0 {
		goto o
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1766
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 19646544
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if Z&2 == B {
		goto e
	}
	C = Fn3633(m, 19649256, 19646544, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	if C != 0 {
		goto e
	}
	Fn2578(m, e)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	ab = Fn9480(m, aa)
	a = m.M
	Fn5228(m, ab, 1, 16938966, 16879116, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	f = Fn2575(m, 28)
	a = m.M
	if f == 0 {
		goto q
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1767
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 19571784
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ac&2 == E {
		goto f
	}
	F = Fn3633(m, 19649256, 19571784, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	if F != 0 {
		goto f
	}
	Fn2578(m, f)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, _consts[84]))
	ae = Fn9480(m, ad)
	a = m.M
	Fn5228(m, ae, 1, 16938966, 16879169, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	g = Fn2575(m, 28)
	a = m.M
	if g == 0 {
		goto s
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1768
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19603868
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if af&2 == H {
		goto g
	}
	I = Fn3633(m, 19649256, 19603868, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	if I != 0 {
		goto g
	}
	Fn2578(m, g)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	ah = Fn9480(m, ag)
	a = m.M
	Fn5228(m, ah, 1, 16938966, 16879006, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	h = Fn2575(m, 28)
	a = m.M
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1769
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19637168
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if ai&2 == K {
		goto h
	}
	L = Fn3633(m, 19649256, 19637168, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	if L != 0 {
		goto h
	}
	Fn2578(m, h)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, _consts[84]))
	ak = Fn9480(m, aj)
	a = m.M
	Fn5228(m, ak, 1, 16938966, 16879277, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	if q == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	goto a
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var be, d, bf, bg, bh, S, bi, T, bj, G, U, q, V, W, k, X int32
	var Y, Z, aa, bk, bl, ab, ac, ad, ae, r, af, ag, ah, l, s, H int32
	var ai, aj, bm, t, ak, al, am, an, bn, h, ao, bo, bp, I, ap, aq int32
	var u, ar, as, at, bq, i, au, br, bs, av, aw, ax, c, bt, J, b int32
	var ay, K, az, L, n, aA, aB, N, O, P, v, Q, f, R, aC, aD int32
	var aE, aF, w, aG, aH, aI, x, aJ, aK, e, aL, aM, aN, y, o, aO int32
	var aP, z, aQ, aR, aS, aT, aU, aV, bu, A, aW, bv, B, aX, aY, aZ int32
	var p, a0, bw, j, a1, bx, by, C, a2, a3, g, a4, a5, bz, D, a6 int32
	var bA, bB, bC, bD, E, a7, a8, a9, ba, bb, F, bc, bd int32
	_ = bD
	be = m.G0
	d = be - 48
	m.G0 = d
	if l1 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+84)))
	if -1 < bg {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if bh&64 != 0 {
		goto r
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	S = 0
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	T = d + 32
	bj = m.G0
	G = bj - 16
	m.G0 = G
	U = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = T
	if q == S {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	k = Fn3324(m, 16806795, T)
	a = m.M
	if k == 0 {
		goto g
	}
	Fn4458(m, l0, bi, k)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	m.G0 = G + 16
a:
	m.G0 = d + 48
	return
r:
	if l2 == 0 {
		goto s
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if bk&64 == Z {
		ac = Z
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn617(m, bl, aa, l1)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = ab
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
B:
	if ac == 0 {
		goto s
	}
	c = l2
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	J = bt
C:
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	if b != 0 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ay != 0 {
		J = ay
		goto C
	}
b:
	aT = 0
	aU = c + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if bu&64 == aT {
		B = aV
		aX = aT
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if A == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
t:
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	B = bv
	aX = A
E:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
F:
	Fn4452(m, l0, B, c, aX)
	a = m.M
	goto a
d:
	if l2 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2323(m, l2)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	bz = m.G0
	D = bz - 16
	m.G0 = D
	a6 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if bA&64 != 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	bD = Fn4454(m, bC, 17026190, D)
	a = m.M
e:
	m.G0 = D + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	bb = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	if F == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto a
	}
	Fn2323(m, F)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	a0 = d + 16
	bw = m.G0
	j = bw - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a0
	a1 = j + 12
	Fn3245(m, a1)
	a = m.M
	bx = Fn3325(m, a1, 16956778, a0)
	a = m.M
	if -1 < bx {
		goto H
	}
	Fn3249(m, j+12)
	a = m.M
	C = 0
I:
	m.G0 = j + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		g = C
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		g = C
		goto d
	}
	Fn2323(m, p)
	a = m.M
	g = C
	goto d
s:
	ae = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if r == af {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, r)
	a = m.M
j:
	l = Fn4453(m, l1, l2)
	a = m.M
	if l != 0 {
		goto J
	}
	s = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	aj = Fn2334(m, l2)
	a = m.M
	if aj == ai {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aZ = bm
	p = aj
	goto u
J:
	if l2 == 0 {
		c = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aw {
		c = l
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	if ax != 0 {
		c = l
		goto c
	}
	Fn2323(m, l2)
	a = m.M
	c = l
	goto c
K:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if t == ak {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	an = 0
	bn = m.G0
	h = bn - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	ao = h + 12
	Fn3245(m, ao)
	a = m.M
	bo = Fn3325(m, ao, 16978976, an)
	a = m.M
	if -1 < bo {
		goto L
	}
	Fn3249(m, h+12)
	a = m.M
	I = 0
M:
	m.G0 = h + 48
	ap = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if I != 0 {
		aZ = ap
		p = I
		goto u
	}
	aq = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if u == ar {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto l
	}
	Fn2323(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	bq = m.G0
	i = bq - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	au = i + 12
	Fn3245(m, au)
	a = m.M
	br = Fn3325(m, au, 16832503, d)
	a = m.M
	if -1 < br {
		goto N
	}
	Fn3249(m, i+12)
	a = m.M
	av = 0
O:
	m.G0 = i + 48
	g = av
	goto d
L:
	bp = Fn3264(m, h+12)
	a = m.M
	I = bp
	goto M
N:
	bs = Fn3264(m, i+12)
	a = m.M
	av = bs
	goto O
D:
	if b == 19619644 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		L = K
		goto P
	}
	az = K + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	L = az
P:
	if b == c {
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
v:
	if n == 0 {
		goto m
	}
	N = b
	P = 1
	Q = b
	R = n
	aB = N
	O = P
	v = Q
	f = R
R:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto w
	}
	Fn2323(m, f)
	a = m.M
w:
	if f != c {
		goto S
	}
	aE = 0
	aF = aB + 24
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	if w == aE {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto n
	}
	Fn2323(m, w)
	a = m.M
n:
	aI = c + 24
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b
	if x == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto o
	}
	Fn2323(m, x)
	a = m.M
o:
	goto b
Q:
	if 1073741823 < L {
		goto b
	}
	aS = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
m:
	aP = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b
	if z == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto p
	}
	Fn2323(m, z)
	a = m.M
p:
	goto b
S:
	if f == v {
		goto m
	}
	if O&1 != 0 {
		y = v
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if e == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		y = e
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		y = e
		goto q
	}
	Fn2323(m, e)
	a = m.M
	y = e
q:
	o = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if o == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
y:
	if o != 0 {
		N = f
		P = O ^ 1
		Q = y
		R = o
		aB = N
		O = P
		v = Q
		f = R
		goto R
	}
	goto m
H:
	by = Fn3264(m, j+12)
	a = m.M
	C = by
	goto I
G:
	E = Fn1242(m, H, g)
	a = m.M
	if E == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto e
	}
	Fn2323(m, E)
	a = m.M
	goto e
}
func Fn4530(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, C, T, aC, aD, U, V, W, i, aE, aF, t, aG, aH, aI, aJ int32
	var X, Y, aK, aL, Z, aa, D, u, ab, v, ac, ad, aM, aN, ae, af int32
	var b, E, c, F, d, h, ag, ah, e, o, G, ai, aO, H, I, aj int32
	var aP, aQ, aR, aS, ak, al, w, am, aT, aU, an, aV, ao, ap, aW, aq int32
	var aX, aY, J, x, aZ, ar, K, L, as, a0, at, au, av, j, k, l int32
	var N, a1, y, q, z, a2, aw, a3, a4, f, g, O, P, ax, A, a5 int32
	var ay, Q, az, a6, a7, p, n, aA, R, a8, a9, aB, ba, bb, r, s int32
	var B int32
	_, _, _, _ = aF, aH, aJ, a7
	if l0 != 0 {
		goto k
	}
	W = 0
l:
	i = Fn2579(m, W)
	a = m.M
	if i != 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = Fn1228(m, aE)
	a = m.M
	return -1
k:
	S = 0
	C = l0
n:
	T = C + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aD = aC & 253
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aD)
	U = S + 4
	V = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if V != 0 {
		S = U
		C = V
		goto n
	}
	W = U
	goto l
m:
	t = Fn2579(m, 96)
	a = m.M
	if t == 0 {
		aG = *(*int32)(unsafe.Add(a, _consts[6]))
		aH = Fn1228(m, aG)
		a = m.M
		Fn2582(m, i)
		a = m.M
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		aJ = Fn1228(m, aI)
		a = m.M
		return -1
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	*(*int32)(unsafe.Add(a, uint32(t+92))) = X
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	Y = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aL = aK | 2
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aL)
	Z = i + 4
	if uint32(Z) <= uint32(i) {
		goto o
	}
	aa = Z
p:
	D = aa + -4
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = u + 8
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = u + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 1 {
		p = v
		n = D
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v+92)))
	aN = *(*int32)(unsafe.Add(a, uint32(v+aM<<2)))
	ae = 0
	af = u + 12
	b = v
	E = ae
	c = D
	F = ad
	d = aN
	h = -1
	ag = ae
q:
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ah + E
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(o+-266) < 4294967293 {
		goto r
	}
	G = e + 24
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai+48))))
	if aO&2 != 0 {
		ak = o
		al = c
		w = ai
		goto s
	}
	H = Fn2579(m, 96)
	a = m.M
	if H == 0 {
		goto f
	}
	base.MemoryCopy(m, H, b, int32(96))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	aj = I + 48
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aQ = aP | 2
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(I+8))) = H
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = aS
	al = c + 4
	w = aR
s:
	switch ak + -263 {
	case 0, 2:
		goto t
	default:
	}
u:
	an = b + 92
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aV + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+ao<<2))) = w
	j = al
	k = w
	l = h
a:
	f = b
	g = j
	O = k
	P = l
g:
	ax = ag + 1
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ax < A {
		b = f
		E = E + 32
		c = g
		F = A
		d = O
		h = P
		ag = ax
		goto q
	}
	if A < 1 {
		p = f
		n = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ay = a5 + A<<5 + -32
	if ay == 0 {
		p = f
		n = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Q + -74
	if 30 < uint32(az) {
		goto h
	}
	if int32(1)<<(uint(az)%32)&1610612743 == 0 {
		goto h
	}
	r = f
	s = g
e:
	if r == 0 {
		B = s
		goto i
	}
	Fn2582(m, r)
	a = m.M
	B = s
i:
	if uint32(i) < uint32(B) {
		aa = B
		goto p
	}
o:
	Fn2582(m, i)
	a = m.M
	return 0
b:
	aA = u + 16
	R = *(*int32)(unsafe.Add(a, uint32(aA)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+48))))
	if a8&2 != 0 {
		r = p
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(R+8))) = p
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = a9 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bb = ba | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bb)
	B = n + 4
	goto i
h:
	switch Q + -257 {
	case 0, 3:
		r = f
		s = g
		goto e
	case 1, 2:
		p = f
		n = g
		goto b
	default:
	}
	if Q == 33 {
		r = f
		s = g
		goto e
	}
	p = f
	n = g
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = Fn1228(m, a6)
	a = m.M
	Fn2582(m, i)
	a = m.M
	Fn2582(m, b)
	a = m.M
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(q+8))) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = a2 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a4 = a3 | 2
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(a4)
	f = y
	g = c + 4
	O = d
	P = h
	goto g
d:
	N = Fn2579(m, 96)
	a = m.M
	if N == 0 {
		goto f
	}
	base.MemoryCopy(m, N, b, int32(96))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	y = b
	q = a1
	z = N
	goto c
j:
	switch L + -257 {
	case 0, 3:
		y = K
		q = x
		z = b
		goto c
	case 1, 2:
		goto d
	default:
	}
	if L != 33 {
		goto d
	}
	y = K
	q = x
	z = b
	goto c
r:
	if o != 262 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	ap = b + 92
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	aX = *(*int32)(unsafe.Add(a, uint32(b+aq<<2)))
	j = c
	k = aX
	l = h
	goto a
t:
	am = w + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aU = aT | 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aU)
	goto u
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[91]))))
	if aY&8 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	J = e + 24
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+48))))
	if aZ&2 != 0 {
		j = c
		k = d
		l = h
		goto a
	}
	if F < 1 {
		goto d
	}
	ar = ah + F<<5 + -32
	if ar == 0 {
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = L + -74
	if 30 < uint32(as) {
		goto j
	}
	if int32(1)<<(uint(as)%32)&1610612743 == 0 {
		goto j
	}
	y = K
	q = x
	z = b
	goto c
w:
	switch o + -119 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto y
	case 9:
		goto z
	default:
	}
	if o == 32 {
		goto A
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	j = c
	k = d
	l = h
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	j = c
	k = d
	l = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	at = e + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	switch au {
	case 0, 4:
		f = b
		g = c
		O = d
		P = h
		goto g
	default:
	}
	av = -1
	if h != 1 {
		j = c
		k = d
		l = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = au | 8
	j = c
	k = d
	l = av
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	j = c
	k = d
	l = a0
	goto a
}
func Fn5277(m *base.Module, l0 int32) {
	a := m.M
	var r, ap, aq, s, ar, as, at, au, av, t, aw, ax, u, b, v, w int32
	var x, c, y, z, A, d, B, C, D, e, E, F, G, f, H, I int32
	var J, g, K, L, N, h, O, P, q, i, Q, R, ay, az, aA, S int32
	var aB, T, aC, U, aD, V, aE, W, j, X, Y, Z, k, aa, ab, ac int32
	var l, ad, ae, af, n, ag, ah, ai, o, aj, ak, al, p, am, an, ao int32
	var aF int32
	_, _, _ = au, ax, aA
	r = l0 + 16
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap | 32
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	if s == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		if ar == as {
		} else {
			at = *(*int32)(unsafe.Add(a, _consts[84]))
			au = Fn9501(m, 17034720, 55, 1, at)
			a = m.M
		}
		av = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		if av == 0 {
		} else {
			t = 1
			aw = *(*int32)(unsafe.Add(a, _consts[84]))
			ax = Fn9501(m, 17033019, 58, t, aw)
			a = m.M
			Fn5378(m, l0, t)
			a = m.M
		}
	}
	u = l0 + 200
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	x = l0 + 204
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	A = l0 + 804
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = C
			if C != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	D = l0 + 808
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	G = l0 + 96
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	J = l0 + 104
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			if L != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	N = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	q = l0 + 176
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	if s == 0 {
	} else {
		ay = *(*int32)(unsafe.Add(a, uint32(l0+92)))
		if ay == q {
		} else {
			az = *(*int32)(unsafe.Add(a, _consts[84]))
			aA = Fn9501(m, 17033940, 59, 1, az)
			a = m.M
		}
	}
	S = l0 + 72
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		aC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93]))) = aC + -1
	}
	U = l0 + 76
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if aD == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		aE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94]))) = aE + -1
	}
	W = l0 + 80
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Y
			if Y != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	Z = l0 + 84
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ab
			if ab != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	ac = l0 + 128
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ae
			if ae != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	af = l0 + 132
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ah
			if ah != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	ai = l0 + 136
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ak
			if ak != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	al = l0 + 836
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(al))) = 0
		am = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = an
			if an != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	Fn2587(m, l0)
	a = m.M
	ao = l0 + 16
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF | 64
	return
}
func Fn5541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aF, b, H, aG, d, f, I, aH, k, J, aI, aJ, aK, aL, aM int32
	var v, aN, aO, K, aP, aQ, l, aR, L, w, N, aS, aT, O, aU, g int32
	var P, Q, R, S, T, x, U, aV, V, aW, W, aX, y, aY, aZ, a0 int32
	var X, a1, a2, n, a3, Y, z, a4, a5, Z, a6, o, a7, aa, A, a8 int32
	var a9, ab, ba, p, bb, bc, bd, be, ac, h, bf, j, bg, bh, bi, bj int32
	var bk, bl, ad, bm, bn, bo, ae, bp, bq, af, br, bs, q, bt, ag, B int32
	var bu, bv, ah, bw, C, ai, bx, r, aj, ak, al, by, s, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, am, an, ao, t, bI, ap, D, aq, bJ, bK int32
	var ar, bL, as, bM, i, at, au, av, aw, ax, E, ay, bN, az, bO, aA int32
	var bP, F, bQ, bR, bS, aB, bT, bU, u, bV, aC, G, aD, bW, bX, aE int32
	var bY, bZ, b0, c int32
	var b1, b2, b3, b4, b5, b6, b7, b8 int64
	_, _ = aL, aP
	e = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	H = 16861844
	aG = m.G0
	d = aG - 112
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(I) <= uint32(d) {
		v = e
		goto f
	}
	if uint32(d) < uint32(I+-16384) {
		v = e
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(d) < uint32(aH) {
		goto k
	}
	k = f + 44
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aJ = base.I32_div_s(aI-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = Fn4459(m, f, aK, 16832682, d+16)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + -1
l:
	v = base.B2i32(J == 0)
f:
	m.G0 = d + 112
	if v != 0 {
		c = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aQ + -1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
b:
	c = 1
a:
	m.G0 = b + 64
	return c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	aO = base.I32_div_s(aN-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	K = d + 32
	aP = Fn9512(m, K, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b0 = Fn5529(m, l0, bZ)
	a = m.M
	if b0 == 0 {
		c = e
		goto a
	}
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if bV < 1 {
		goto b
	}
	aC = 0
	G = u + 8
	aD = aC
t:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = Fn5541(m, l0, bW)
	a = m.M
	if bX == 0 {
		c = aC
		goto a
	}
	aE = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY <= aE {
		goto b
	}
	G = G + 4
	aD = aE
	goto t
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if as == 0 {
		goto u
	}
	bM = Fn5541(m, l0, as)
	a = m.M
	if bM == 0 {
		c = e
		goto a
	}
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	ax = 16942755
	E = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ay&64 == E {
		F = E
		goto g
	}
	bN = Fn9540(m, ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bN != az {
		F = E
		goto g
	}
	if ay&32 == 0 {
		goto v
	}
	aA = i + 20
w:
	bP = Fn9530(m, aA, ax, az)
	a = m.M
	F = base.B2i32(bP == 0)
g:
	if F == 0 {
		goto x
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bR, 16942714)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = 1
	Fn4518(m, bS, at, av+aB, au, aw+aB)
	a = m.M
	c = bQ
	goto a
p:
	br = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bs = Fn5529(m, l0, br)
	a = m.M
	if bs == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt < 1 {
		goto c
	}
	ag = 0
	B = q + 8
y:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = Fn5541(m, l0, bu)
	a = m.M
	if bv == 0 {
		goto z
	}
	ah = ag + 1
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if bw <= ah {
		goto c
	}
	ag = ah
	B = B + 4
	goto y
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 < 1 {
		goto d
	}
	Y = 0
	z = n + 8
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = Fn5529(m, l0, a4)
	a = m.M
	if a5 == 0 {
		goto B
	}
	Z = Y + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 <= Z {
		goto d
	}
	Y = Z
	z = z + 4
	goto A
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	T = 16942755
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if U&64 == x {
		y = x
		goto h
	}
	aV = Fn9540(m, T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV != V {
		y = x
		goto h
	}
	if U&32 == 0 {
		goto C
	}
	W = g + 20
D:
	aX = Fn9530(m, W, T, V)
	a = m.M
	y = base.B2i32(aX == 0)
h:
	if y == 0 {
		goto E
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aZ, 16942714)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 1
	Fn4518(m, a0, P, R+X, Q, S+X)
	a = m.M
	c = aY
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR < 1 {
		goto b
	}
	L = 0
	w = l + 8
	N = L
F:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = Fn5541(m, l0, aS)
	a = m.M
	if aT == 0 {
		c = L
		goto a
	}
	O = N + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if aU <= O {
		goto b
	}
	w = w + 4
	N = O
	goto F
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	a2 = Fn5532(m, l0, g, 2, a1, b)
	a = m.M
	if a2 != 0 {
		goto b
	}
	c = e
	goto a
C:
	aW = *(*int32)(unsafe.Add(a, uint32(g+28)))
	W = aW
	goto D
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a7 < 1 {
		goto e
	}
	aa = 0
	A = o + 8
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	a9 = Fn5541(m, l0, a8)
	a = m.M
	if a9 == 0 {
		goto H
	}
	ab = aa + 1
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if ba <= ab {
		goto e
	}
	aa = ab
	A = A + 4
	goto G
B:
	c = 0
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if p == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	be = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	ac = 16
	h = b + ac
	bf = m.G0
	j = bf - ac
	m.G0 = j
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(0) {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b6
	bq = Fn5532(m, l0, p, 2, bp, j)
	a = m.M
	af = bq
K:
	m.G0 = j + 16
	if af != 0 {
		goto b
	}
	c = e
	goto a
H:
	c = 0
	goto a
j:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bn, ad)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = 1
	Fn4521(m, bo, bj, bh+ae, bi, bg+ae)
	a = m.M
	af = bm
	goto K
J:
	bl = Fn3447(m, p, 16942755)
	a = m.M
	if bl == 0 {
		goto i
	}
	ad = 16942741
	goto j
I:
	bk = Fn3447(m, p, 16942755)
	a = m.M
	if bk == 0 {
		goto i
	}
	ad = 16942714
	goto j
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ai = l1 + 16
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if C != 0 {
		goto L
	}
	ao = 1
M:
	if ao == 0 {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI < 1 {
		goto b
	}
	ap = 0
	D = t + 8
	aq = ap
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = Fn5541(m, l0, bJ)
	a = m.M
	if bK == 0 {
		c = ap
		goto a
	}
	ar = aq + 1
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL <= ar {
		goto b
	}
	D = D + 4
	aq = ar
	goto N
z:
	c = 0
	goto a
L:
	r = 8
	aj = -1
O:
	ak = 1
	al = aj + ak
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if by <= al {
		an = ak
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(bx+r)))
	bz = *(*int32)(unsafe.Add(a, uint32(s+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(s+20)))
	bD = *(*int32)(unsafe.Add(a, uint32(C+r)))
	bE = Fn3447(m, bD, 16942755)
	a = m.M
	if bE == 0 {
		r = r + 4
		aj = al
		goto O
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bG, 16942714)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	Fn4521(m, bH, bC, bA+am, bB, bz+am)
	a = m.M
	an = bF
P:
	ao = an
	goto M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	bU = Fn5532(m, l0, i, 2, bT, b+32)
	a = m.M
	if bU != 0 {
		goto b
	}
	c = e
	goto a
v:
	bO = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aA = bO
	goto w
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bd, c, p, be, bf, bg, ad, y, bh, P, bi, d, F, bj, bk int32
	var bl, e, ae, bm, bn, af, bo, z, bp, G, H, bq, br, ag, j, ah int32
	var Q, ai, aj, ak, I, bs, bt, R, al, am, an, ao, ap, aq, S, ar int32
	var bu, as, bv, q, at, au, J, h, bw, av, K, aw, bx, by, bz, bA int32
	var ax, bB, bC, ay, bD, k, bE, r, az, bF, aA, b, bG, aB, T, U int32
	var aC, aD, A, aE, bH, aF, bI, bJ, aG, bK, V, s, bL, f, L, bM int32
	var W, aH, bN, bO, bP, aI, aJ, X, aK, bQ, bR, l, aL, aM, bS, bT int32
	var aN, bU, bV, aO, bW, Y, t, bX, g, N, bY, Z, aP, bZ, b0, b1 int32
	var aQ, aR, aa, aS, b2, b3, n, ab, B, aT, aU, aV, aW, aX, u, aY int32
	var b4, aZ, b5, C, a0, a1, ac, a2, a3, v, w, a4, a5, x, o, a6 int32
	var a7, a8, O, a9, ba, D, bb, bc, i int32
	_, _, _, _, _, _, _, _ = bN, bO, bQ, bR, bZ, b0, b2, b3
	E = 0
	bd = m.G0
	c = bd - 16
	m.G0 = c
	if l0 == E {
		i = E
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		i = E
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+3720)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
	if bf != 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	if bg == 0 {
		i = E
		goto a
	}
v:
	ad = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	if l2 == 0 {
		goto l
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bh == 0 {
		goto l
	}
	P = 0
	bi = m.G0
	d = bi - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	F = Fn5126(m, l2, P)
	a = m.M
	if F < P {
		e = P
		goto e
	}
	if F != 0 {
		goto w
	}
	e = 19619644
e:
	m.G0 = d + 16
	if e == 0 {
		goto f
	}
	ae = 4
	bm = *(*int32)(unsafe.Add(a, uint32(e+ae)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&ae == 0 {
		goto x
	}
	h = e
m:
	bw = *(*int32)(unsafe.Add(a, uint32(p+3720)))
	av = bw + 5868
y:
	K = *(*int32)(unsafe.Add(a, uint32(av)))
	if K == 0 {
		goto z
	}
	aw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(K+8)))
	by = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, bx)
	a = m.M
	if aw <= bz {
		av = K
		goto y
	}
	x = aw
	o = -1
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto n
	}
	Fn2323(m, h)
	a = m.M
n:
	if x == 0 {
		D = o
		goto o
	}
	a8 = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	if O == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto g
	}
	Fn2323(m, O)
	a = m.M
g:
	i = o
a:
	m.G0 = c + 16
	return i
o:
	if y == 0 {
		i = D
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		i = D
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		i = D
		goto a
	}
	Fn2323(m, y)
	a = m.M
	i = D
	goto a
f:
	D = -1
	goto o
h:
	if J == 0 {
		goto f
	}
	h = J
	goto m
l:
	J = 19731580
	goto h
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	if F == 1 {
		bk = Fn5127(m, d+8, d+4)
		a = m.M
		e = bk
		goto e
	}
	bl = Fn5128(m, d+8, d+4, 0, F)
	a = m.M
	e = bl
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	af = 1
	bo = m.G0
	z = bo - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	bp = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	if H == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98]))) = br + -1
	Fn2386(m, H)
	a = m.M
	j = H
B:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	ah = af
	Q = j + 16
	ai = 0
C:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj + 4
	ak = 1
	I = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&ak != 0 {
		R = ak
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	R = int32(uint32(bt&64) >> 6)
D:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
E:
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	am = ah + -1
	if am != 0 {
		ah = am
		Q = Q + 4
		ai = R
		goto C
	}
	if R == 0 {
		q = j
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	S = j + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = S
	ar = j + -4
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bu&3
	as = an + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = S
	q = j
p:
	m.G0 = z + 16
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		J = q
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		J = q
		goto h
	}
	Fn2323(m, e)
	a = m.M
	if q == 0 {
		goto f
	}
	h = q
	goto m
F:
	q = 0
	goto p
A:
	ag = Fn4590(m, 19637168, af)
	a = m.M
	if ag != 0 {
		j = ag
		goto B
	}
	goto F
z:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	if bA == 0 {
		x = 1
		o = 0
		goto d
	}
	ax = Fn9540(m, l1)
	a = m.M
	if -1 < ax {
		goto G
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bC, 16876201)
	a = m.M
	k = bB
H:
	if k == 0 {
		x = 0
		o = -1
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	r = Fn591(m, bE)
	a = m.M
	if r != 0 {
		goto I
	}
	v = 0
	w = -1
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		x = v
		o = w
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		x = v
		o = w
		goto d
	}
	Fn2323(m, k)
	a = m.M
	x = v
	o = w
	goto d
G:
	ay = 0
	bD = Fn3308(m, l1, ax, 1, ay, ay)
	a = m.M
	k = bD
	goto H
I:
	az = l0 + 48
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
	aA = Fn592(m, r)
	a = m.M
	if aA == 0 {
		goto J
	}
	b = aA
K:
	bG = Fn2340(m, b, 19699492, c+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		A = bG
		goto j
	}
	T = Fn2345(m, aB)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		A = T
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	if aD != 0 {
		A = T
		goto j
	}
	Fn2323(m, U)
	a = m.M
	A = T
j:
	if A < 0 {
		u = b
		goto q
	}
	if A == 0 {
		goto L
	}
	aE = l0 + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aF+85))))
	if bI&8 == 0 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+bJ)))
	if aG != 0 {
		goto N
	}
M:
	bK = Fn889(m, l0, b, c+4, 2, 0)
	a = m.M
	aL = bK
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	aM = l0 + 48
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bS + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = bT
P:
	if B == 0 {
		u = b
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, B)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto s
	}
	Fn2323(m, b)
	a = m.M
s:
	aX = Fn592(m, r)
	a = m.M
	if aX != 0 {
		b = aX
		goto K
	}
J:
	u = 0
q:
	aY = l0 + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b4 + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aZ != 0 {
		goto Q
	}
	C = 1
R:
	if u == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto k
	}
	Fn2323(m, u)
	a = m.M
k:
	ac = C + -1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		v = C
		w = ac
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		v = C
		w = ac
		goto i
	}
	Fn2323(m, r)
	a = m.M
	v = C
	w = ac
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if bU&8 == 0 {
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+bV)))
	if aO != 0 {
		goto T
	}
S:
	bW = Fn889(m, l0, b, c+4, 2, 0)
	a = m.M
	ab = bW
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	B = ab
	goto P
N:
	V = 0
	s = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c+4, 2, V)
	a = m.M
	bL = m.G0
	f = bL - 64
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if s != 0 {
		goto V
	}
	if L == 0 {
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bM != 0 {
		l = 0
		goto b
	}
W:
	W = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	bN = Fn4459(m, l0, aH, 16854222, f+16)
	a = m.M
	l = W
b:
	m.G0 = f + 64
	aL = l
	goto O
V:
	if L == 0 {
		l = s
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bP == 0 {
		l = s
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto t
	}
	Fn2323(m, s)
	a = m.M
t:
	X = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b
	bQ = Fn4489(m, l0, aK, 16794399, f+48)
	a = m.M
	l = X
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	bO = Fn4459(m, l0, aH, 16854176, f)
	a = m.M
	l = W
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	bR = Fn4489(m, l0, aK, 16794356, f+32)
	a = m.M
	l = X
	goto b
T:
	Y = 0
	t = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c+4, 2, Y)
	a = m.M
	bX = m.G0
	g = bX - 64
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if t != 0 {
		goto Z
	}
	if N == 0 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bY != 0 {
		n = 0
		goto c
	}
aa:
	Z = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	bZ = Fn4459(m, l0, aP, 16854222, g+16)
	a = m.M
	n = Z
c:
	m.G0 = g + 64
	ab = n
	goto U
Z:
	if N == 0 {
		n = t
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if b1 == 0 {
		n = t
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto u
	}
	Fn2323(m, t)
	a = m.M
u:
	aa = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b
	b2 = Fn4489(m, l0, aS, 16794399, g+48)
	a = m.M
	n = aa
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	b0 = Fn4459(m, l0, aP, 16854176, g)
	a = m.M
	n = Z
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Y
	b3 = Fn4489(m, l0, aS, 16794356, g+32)
	a = m.M
	n = aa
	goto c
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	C = base.B2i32(b5 == 0)
	goto R
}
func Fn5862(m *base.Module, l0 int32) int32 {
	a := m.M
	var bz, d, F, af, ag, bA, ah, ai, bB, bC, bD, E, e, G, aj, ak int32
	var bE, al, am, f, H, an, ao, bF, ap, aq, g, I, ar, as, bG, at int32
	var au, h, J, av, aw, bH, ax, ay, i, K, az, aA, bI, aB, aC, j int32
	var L, aD, bJ, aE, aF, k, N, aG, bK, aH, aI, l, O, aJ, bL, aK int32
	var aL, n, P, aM, bM, aN, aO, o, Q, aP, bN, aQ, aR, p, R, aS int32
	var bO, aT, aU, q, S, aV, bP, aW, aX, r, T, aY, bQ, aZ, a0, s int32
	var U, a1, bR, a2, a3, t, V, a4, bS, a5, a6, u, W, a7, bT, a8 int32
	var a9, v, X, ba, bU, bb, bc, w, Y, bd, bV, be, bf, x, Z, bg int32
	var bW, bh, bi, y, aa, bj, bX, bk, bl, z, ab, bm, bY, bn, bo, A int32
	var ac, bp, bZ, bq, br, B, ad, bs, b0, bt, bu, C, ae, bv, b1, bw int32
	var bx, b2, b3, c, b4, b5, b, b6, b7, by, D int32
	_, _ = b3, b5
	bz = m.G0
	d = bz - 112
	m.G0 = d
	F = Fn9311(m, l0)
	a = m.M
	af = Fn9540(m, F)
	a = m.M
	if uint32(af) < 100 {
		goto d
	}
	ag = 99
	base.MemoryCopy(m, d, F, ag)
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(d+ag))) = uint8(bA)
	ai = 68
e:
	if ai == 68 {
		goto f
	}
	bB = Fn9540(m, d)
	a = m.M
	bC = Fn3293(m, 16895008)
	a = m.M
	bD = Fn3371(m, d, bB, bC, 1)
	a = m.M
	D = bD
c:
	m.G0 = d + 112
	return D
f:
	E = 0
	e = Fn2581(m, E, 200)
	a = m.M
	if e == E {
		c = E
		goto a
	}
	G = Fn9311(m, l0)
	a = m.M
	aj = Fn9540(m, G)
	a = m.M
	if uint32(aj) < 200 {
		goto g
	}
	ak = 199
	base.MemoryCopy(m, e, G, ak)
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(bE)
	am = 68
h:
	if am != 68 {
		b = e
		goto b
	}
	f = Fn2581(m, e, 400)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	H = Fn9311(m, l0)
	a = m.M
	an = Fn9540(m, H)
	a = m.M
	if uint32(an) < 400 {
		goto i
	}
	ao = 399
	base.MemoryCopy(m, f, H, ao)
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ao))) = uint8(bF)
	aq = 68
j:
	if aq == 68 {
		goto k
	}
	b = f
b:
	b6 = Fn9540(m, b)
	a = m.M
	b7 = Fn3293(m, 16895008)
	a = m.M
	by = Fn3371(m, b, b6, b7, 1)
	a = m.M
	if b == d {
		D = by
		goto c
	}
	Fn2582(m, b)
	a = m.M
	D = by
	goto c
l:
	ai = 0
	goto e
d:
	ah = af + 1
	if ah == 0 {
		goto m
	}
	base.MemoryCopy(m, d, F, ah)
m:
	goto l
a:
	Fn2582(m, c)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b5 = Fn1228(m, b4)
	a = m.M
	D = E
	goto c
n:
	am = 0
	goto h
g:
	al = aj + 1
	if al == 0 {
		goto o
	}
	base.MemoryCopy(m, e, G, al)
o:
	goto n
k:
	g = Fn2581(m, f, 800)
	a = m.M
	if g == 0 {
		c = f
		goto a
	}
	I = Fn9311(m, l0)
	a = m.M
	ar = Fn9540(m, I)
	a = m.M
	if uint32(ar) < 800 {
		goto p
	}
	as = 799
	base.MemoryCopy(m, g, I, as)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+as))) = uint8(bG)
	au = 68
q:
	if au != 68 {
		b = g
		goto b
	}
	h = Fn2581(m, g, 1600)
	a = m.M
	if h == 0 {
		c = g
		goto a
	}
	J = Fn9311(m, l0)
	a = m.M
	av = Fn9540(m, J)
	a = m.M
	if uint32(av) < 1600 {
		goto r
	}
	aw = 1599
	base.MemoryCopy(m, h, J, aw)
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aw))) = uint8(bH)
	ay = 68
s:
	if ay == 68 {
		goto t
	}
	b = h
	goto b
u:
	aq = 0
	goto j
i:
	ap = an + 1
	if ap == 0 {
		goto v
	}
	base.MemoryCopy(m, f, H, ap)
v:
	goto u
w:
	au = 0
	goto q
p:
	at = ar + 1
	if at == 0 {
		goto x
	}
	base.MemoryCopy(m, g, I, at)
x:
	goto w
t:
	i = Fn2581(m, h, 3200)
	a = m.M
	if i == 0 {
		c = h
		goto a
	}
	K = Fn9311(m, l0)
	a = m.M
	az = Fn9540(m, K)
	a = m.M
	if uint32(az) < 3200 {
		goto y
	}
	aA = 3199
	base.MemoryCopy(m, i, K, aA)
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aA))) = uint8(bI)
	aC = 68
z:
	if aC != 68 {
		b = i
		goto b
	}
	j = Fn2581(m, i, 6400)
	a = m.M
	if j == 0 {
		c = i
		goto a
	}
	L = Fn9311(m, l0)
	a = m.M
	aD = Fn9540(m, L)
	a = m.M
	if uint32(aD) < 6400 {
		goto A
	}
	base.MemoryCopy(m, j, L, int32(6399))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = uint8(bJ)
	aF = 68
B:
	if aF == 68 {
		goto C
	}
	b = j
	goto b
D:
	ay = 0
	goto s
r:
	ax = av + 1
	if ax == 0 {
		goto E
	}
	base.MemoryCopy(m, h, J, ax)
E:
	goto D
F:
	aC = 0
	goto z
y:
	aB = az + 1
	if aB == 0 {
		goto G
	}
	base.MemoryCopy(m, i, K, aB)
G:
	goto F
C:
	k = Fn2581(m, j, 12800)
	a = m.M
	if k == 0 {
		c = j
		goto a
	}
	N = Fn9311(m, l0)
	a = m.M
	aG = Fn9540(m, N)
	a = m.M
	if uint32(aG) < 12800 {
		goto H
	}
	base.MemoryCopy(m, k, N, int32(12799))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = uint8(bK)
	aI = 68
I:
	if aI != 68 {
		b = k
		goto b
	}
	l = Fn2581(m, k, 25600)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
	O = Fn9311(m, l0)
	a = m.M
	aJ = Fn9540(m, O)
	a = m.M
	if uint32(aJ) < 25600 {
		goto J
	}
	base.MemoryCopy(m, l, O, int32(25599))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[101]))) = uint8(bL)
	aL = 68
K:
	if aL == 68 {
		goto L
	}
	b = l
	goto b
M:
	aF = 0
	goto B
A:
	aE = aD + 1
	if aE == 0 {
		goto N
	}
	base.MemoryCopy(m, j, L, aE)
N:
	goto M
O:
	aI = 0
	goto I
H:
	aH = aG + 1
	if aH == 0 {
		goto P
	}
	base.MemoryCopy(m, k, N, aH)
P:
	goto O
L:
	n = Fn2581(m, l, 51200)
	a = m.M
	if n == 0 {
		c = l
		goto a
	}
	P = Fn9311(m, l0)
	a = m.M
	aM = Fn9540(m, P)
	a = m.M
	if uint32(aM) < 51200 {
		goto Q
	}
	base.MemoryCopy(m, n, P, int32(51199))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = uint8(bM)
	aO = 68
R:
	if aO != 68 {
		b = n
		goto b
	}
	o = Fn2581(m, n, 102400)
	a = m.M
	if o == 0 {
		c = n
		goto a
	}
	Q = Fn9311(m, l0)
	a = m.M
	aP = Fn9540(m, Q)
	a = m.M
	if uint32(aP) < 102400 {
		goto S
	}
	base.MemoryCopy(m, o, Q, int32(102399))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[103]))) = uint8(bN)
	aR = 68
T:
	if aR == 68 {
		goto U
	}
	b = o
	goto b
V:
	aL = 0
	goto K
J:
	aK = aJ + 1
	if aK == 0 {
		goto W
	}
	base.MemoryCopy(m, l, O, aK)
W:
	goto V
X:
	aO = 0
	goto R
Q:
	aN = aM + 1
	if aN == 0 {
		goto Y
	}
	base.MemoryCopy(m, n, P, aN)
Y:
	goto X
U:
	p = Fn2581(m, o, 204800)
	a = m.M
	if p == 0 {
		c = o
		goto a
	}
	R = Fn9311(m, l0)
	a = m.M
	aS = Fn9540(m, R)
	a = m.M
	if uint32(aS) < 204800 {
		goto Z
	}
	base.MemoryCopy(m, p, R, int32(204799))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[104]))) = uint8(bO)
	aU = 68
aa:
	if aU != 68 {
		b = p
		goto b
	}
	q = Fn2581(m, p, 409600)
	a = m.M
	if q == 0 {
		c = p
		goto a
	}
	S = Fn9311(m, l0)
	a = m.M
	aV = Fn9540(m, S)
	a = m.M
	if uint32(aV) < 409600 {
		goto ab
	}
	base.MemoryCopy(m, q, S, int32(409599))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))) = uint8(bP)
	aX = 68
ac:
	if aX == 68 {
		goto ad
	}
	b = q
	goto b
ae:
	aR = 0
	goto T
S:
	aQ = aP + 1
	if aQ == 0 {
		goto af
	}
	base.MemoryCopy(m, o, Q, aQ)
af:
	goto ae
ag:
	aU = 0
	goto aa
Z:
	aT = aS + 1
	if aT == 0 {
		goto ah
	}
	base.MemoryCopy(m, p, R, aT)
ah:
	goto ag
ad:
	r = Fn2581(m, q, 819200)
	a = m.M
	if r == 0 {
		c = q
		goto a
	}
	T = Fn9311(m, l0)
	a = m.M
	aY = Fn9540(m, T)
	a = m.M
	if uint32(aY) < 819200 {
		goto ai
	}
	base.MemoryCopy(m, r, T, int32(819199))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = uint8(bQ)
	a0 = 68
aj:
	if a0 != 68 {
		b = r
		goto b
	}
	s = Fn2581(m, r, 1638400)
	a = m.M
	if s == 0 {
		c = r
		goto a
	}
	U = Fn9311(m, l0)
	a = m.M
	a1 = Fn9540(m, U)
	a = m.M
	if uint32(a1) < 1638400 {
		goto ak
	}
	base.MemoryCopy(m, s, U, int32(1638399))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[107]))) = uint8(bR)
	a3 = 68
al:
	if a3 == 68 {
		goto am
	}
	b = s
	goto b
an:
	aX = 0
	goto ac
ab:
	aW = aV + 1
	if aW == 0 {
		goto ao
	}
	base.MemoryCopy(m, q, S, aW)
ao:
	goto an
ap:
	a0 = 0
	goto aj
ai:
	aZ = aY + 1
	if aZ == 0 {
		goto aq
	}
	base.MemoryCopy(m, r, T, aZ)
aq:
	goto ap
am:
	t = Fn2581(m, s, 3276800)
	a = m.M
	if t == 0 {
		c = s
		goto a
	}
	V = Fn9311(m, l0)
	a = m.M
	a4 = Fn9540(m, V)
	a = m.M
	if uint32(a4) < 3276800 {
		goto ar
	}
	base.MemoryCopy(m, t, V, int32(3276799))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[108]))) = uint8(bS)
	a6 = 68
as:
	if a6 != 68 {
		b = t
		goto b
	}
	u = Fn2581(m, t, 6553600)
	a = m.M
	if u == 0 {
		c = t
		goto a
	}
	W = Fn9311(m, l0)
	a = m.M
	a7 = Fn9540(m, W)
	a = m.M
	if uint32(a7) < 6553600 {
		goto at
	}
	base.MemoryCopy(m, u, W, int32(6553599))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[109]))) = uint8(bT)
	a9 = 68
au:
	if a9 == 68 {
		goto av
	}
	b = u
	goto b
aw:
	a3 = 0
	goto al
ak:
	a2 = a1 + 1
	if a2 == 0 {
		goto ax
	}
	base.MemoryCopy(m, s, U, a2)
ax:
	goto aw
ay:
	a6 = 0
	goto as
ar:
	a5 = a4 + 1
	if a5 == 0 {
		goto az
	}
	base.MemoryCopy(m, t, V, a5)
az:
	goto ay
av:
	v = Fn2581(m, u, 13107200)
	a = m.M
	if v == 0 {
		c = u
		goto a
	}
	X = Fn9311(m, l0)
	a = m.M
	ba = Fn9540(m, X)
	a = m.M
	if uint32(ba) < 13107200 {
		goto aA
	}
	base.MemoryCopy(m, v, X, int32(13107199))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[110]))) = uint8(bU)
	bc = 68
aB:
	if bc != 68 {
		b = v
		goto b
	}
	w = Fn2581(m, v, 26214400)
	a = m.M
	if w == 0 {
		c = v
		goto a
	}
	Y = Fn9311(m, l0)
	a = m.M
	bd = Fn9540(m, Y)
	a = m.M
	if uint32(bd) < 26214400 {
		goto aC
	}
	base.MemoryCopy(m, w, Y, int32(26214399))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[111]))) = uint8(bV)
	bf = 68
aD:
	if bf == 68 {
		goto aE
	}
	b = w
	goto b
aF:
	a9 = 0
	goto au
at:
	a8 = a7 + 1
	if a8 == 0 {
		goto aG
	}
	base.MemoryCopy(m, u, W, a8)
aG:
	goto aF
aH:
	bc = 0
	goto aB
aA:
	bb = ba + 1
	if bb == 0 {
		goto aI
	}
	base.MemoryCopy(m, v, X, bb)
aI:
	goto aH
aE:
	x = Fn2581(m, w, 52428800)
	a = m.M
	if x == 0 {
		c = w
		goto a
	}
	Z = Fn9311(m, l0)
	a = m.M
	bg = Fn9540(m, Z)
	a = m.M
	if uint32(bg) < 52428800 {
		goto aJ
	}
	base.MemoryCopy(m, x, Z, int32(52428799))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[112]))) = uint8(bW)
	bi = 68
aK:
	if bi != 68 {
		b = x
		goto b
	}
	y = Fn2581(m, x, 104857600)
	a = m.M
	if y == 0 {
		c = x
		goto a
	}
	aa = Fn9311(m, l0)
	a = m.M
	bj = Fn9540(m, aa)
	a = m.M
	if uint32(bj) < 104857600 {
		goto aL
	}
	base.MemoryCopy(m, y, aa, int32(104857599))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[113]))) = uint8(bX)
	bl = 68
aM:
	if bl == 68 {
		goto aN
	}
	b = y
	goto b
aO:
	bf = 0
	goto aD
aC:
	be = bd + 1
	if be == 0 {
		goto aP
	}
	base.MemoryCopy(m, w, Y, be)
aP:
	goto aO
aQ:
	bi = 0
	goto aK
aJ:
	bh = bg + 1
	if bh == 0 {
		goto aR
	}
	base.MemoryCopy(m, x, Z, bh)
aR:
	goto aQ
aN:
	z = Fn2581(m, y, 209715200)
	a = m.M
	if z == 0 {
		c = y
		goto a
	}
	ab = Fn9311(m, l0)
	a = m.M
	bm = Fn9540(m, ab)
	a = m.M
	if uint32(bm) < 209715200 {
		goto aS
	}
	base.MemoryCopy(m, z, ab, int32(209715199))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[114]))) = uint8(bY)
	bo = 68
aT:
	if bo != 68 {
		b = z
		goto b
	}
	A = Fn2581(m, z, 419430400)
	a = m.M
	if A == 0 {
		c = z
		goto a
	}
	ac = Fn9311(m, l0)
	a = m.M
	bp = Fn9540(m, ac)
	a = m.M
	if uint32(bp) < 419430400 {
		goto aU
	}
	base.MemoryCopy(m, A, ac, int32(419430399))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[115]))) = uint8(bZ)
	br = 68
aV:
	if br == 68 {
		goto aW
	}
	b = A
	goto b
aX:
	bl = 0
	goto aM
aL:
	bk = bj + 1
	if bk == 0 {
		goto aY
	}
	base.MemoryCopy(m, y, aa, bk)
aY:
	goto aX
aZ:
	bo = 0
	goto aT
aS:
	bn = bm + 1
	if bn == 0 {
		goto a0
	}
	base.MemoryCopy(m, z, ab, bn)
a0:
	goto aZ
aW:
	B = Fn2581(m, A, 838860800)
	a = m.M
	if B == 0 {
		c = A
		goto a
	}
	ad = Fn9311(m, l0)
	a = m.M
	bs = Fn9540(m, ad)
	a = m.M
	if uint32(bs) < 838860800 {
		goto a1
	}
	base.MemoryCopy(m, B, ad, int32(838860799))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[116]))) = uint8(b0)
	bu = 68
a2:
	if bu != 68 {
		b = B
		goto b
	}
	C = Fn2581(m, B, 1677721600)
	a = m.M
	if C == 0 {
		c = B
		goto a
	}
	ae = Fn9311(m, l0)
	a = m.M
	bv = Fn9540(m, ae)
	a = m.M
	if uint32(bv) < 1677721600 {
		goto a3
	}
	base.MemoryCopy(m, C, ae, int32(1677721599))
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))) = uint8(b1)
	bx = 68
a4:
	if bx == 68 {
		goto a5
	}
	b = C
	goto b
a6:
	br = 0
	goto aV
aU:
	bq = bp + 1
	if bq == 0 {
		goto a7
	}
	base.MemoryCopy(m, A, ac, bq)
a7:
	goto a6
a8:
	bu = 0
	goto a2
a1:
	bt = bs + 1
	if bt == 0 {
		goto a9
	}
	base.MemoryCopy(m, B, ad, bt)
a9:
	goto a8
a5:
	Fn2582(m, C)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = Fn1228(m, b2)
	a = m.M
	D = 0
	goto c
ba:
	bx = 0
	goto a4
a3:
	bw = bv + 1
	if bw == 0 {
		goto bb
	}
	base.MemoryCopy(m, C, ae, bw)
bb:
	goto ba
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aW, b, aX, ab, ac, n, ad, t, u, aY, aZ, ae, af, ag, a0 int32
	var v, a1, a2, a3, w, ah, a4, ai, a5, aj, J, a6, a7, x, a8, a9 int32
	var ba, K, ak, bb, al, bc, am, y, z, an, bd, be, bf, g, bg, bh int32
	var c, L, bi, bj, ao, ap, aq, ar, o, bk, bl, bm, bn, N, bo, bp int32
	var O, bq, br, bs, as, at, j, bt, au, A, B, bu, av, bv, aw, ax int32
	var p, ay, bw, bx, P, by, Q, az, k, R, bz, bA, aA, aB, S, aC int32
	var T, bB, bC, C, D, aD, aE, f, U, bD, aF, bE, h, aG, E, F int32
	var bF, aH, bG, aI, aJ, q, aK, bH, bI, V, bJ, W, aL, i, X, bK int32
	var bL, aM, aN, Y, bM, aO, bN, aP, r, bO, aQ, bP, aR, bQ, e, Z int32
	var bR, bS, G, bT, bU, bV, bW, aS, aT, bX, bY, bZ, d, H, aU, aV int32
	var I, b0, b1, l, b2 int32
	var s int64
	_, _, _, _, _, _, _, _, _, _, _ = be, bm, bp, br, bt, bD, bS, bU, bV, bX, bZ
	aa = 0
	aW = m.G0
	b = aW - 160
	m.G0 = b
	if l3 == aa {
		ab = aa
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ab = aX
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	ac = l2 + -1
	if l3 != 0 {
		goto l
	}
	if l1 == 0 {
		goto l
	}
	if uint32(ac) < 3 {
		t = l1
		goto x
	}
l:
	n = 0
	ad = Fn4625(m, l1, l2, n, l3, 19853112, 1, 3, n, n, b+92)
	a = m.M
	if ad == n {
		l = n
		goto c
	}
	t = ad
x:
	u = 0
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = Fn524(m, aY, b+48, u)
	a = m.M
	if aZ != 0 {
		l = u
		goto c
	}
	ae = 15
	af = ac + ab
	if af != 0 {
		goto y
	}
	y = ae
	z = -1
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an == 19619052 {
		goto m
	}
	bd = Fn2866(m, an, 19619052)
	a = m.M
	if bd != 0 {
		goto m
	}
	be = Fn4492(m)
	a = m.M
	g = 0
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = Fn774(m, 32768, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	d = 0
a:
	if d == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if H == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	Fn2323(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	if b0 != 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11]))) = d
C:
	l = 0
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 == 0 {
		goto D
	}
	Fn519(m, b+48)
	a = m.M
D:
	m.G0 = b + 160
	return l
y:
	ag = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ag == 0 {
		J = -1
		goto E
	}
	a0 = m.G0
	v = a0 - 16
	m.G0 = v
	a1 = Fn1789(m, ag, v+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a2 == 0 {
		w = a1
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a3, 16788227)
	a = m.M
	w = -1
F:
	m.G0 = v + 16
	if w != -1 {
		goto G
	}
	ah = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ai == ah {
		aj = ah
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a5
H:
	if aj != 0 {
		l = u
		goto c
	}
G:
	if af == 1 {
		y = ae
		z = w
		goto h
	}
	J = w
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a7 = m.G0
	x = a7 - 16
	m.G0 = x
	a8 = Fn1789(m, a6, x+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a9 == 0 {
		K = a8
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ba, 16788227)
	a = m.M
	K = -1
I:
	m.G0 = x + 16
	if K != -1 {
		y = K
		z = J
		goto h
	}
	ak = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if al == ak {
		am = ak
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bc
J:
	if am != 0 {
		l = u
		goto c
	}
	y = -1
	z = J
	goto h
m:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = bf
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if L == 0 {
		ao = c
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L+20)))
	ap = bj
L:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 32768
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 2129
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2130
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	ar = 8
	o = Fn8705(m, b+104, z, ar, y, ar, aq, 16983231, 56)
	a = m.M
	switch o + 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 4:
		goto O
	}
	bm = Fn8706(m, b+104)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == -6 {
		goto P
	}
	N = bn
Q:
	if N != 0 {
		O = N
		goto j
	}
	switch o + 5 {
	case 0:
		O = 16868017
		goto j
	default:
	case 2:
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16939364
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	bp = Fn4454(m, bo, 16834682, b)
	a = m.M
	d = c
	goto a
o:
	ap = ao
	goto L
K:
	ao = L + 16
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bs == 0 {
		goto S
	}
	S = 32768
	aC = 1
T:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn5281(m, T)
	a = m.M
	bB = Fn8711(m, b+104, 4)
	a = m.M
	if T != 0 {
		goto U
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bl = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn4467(m, bl, 16869324)
	a = m.M
	d = c
	goto a
M:
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bk, 16939350)
	a = m.M
	d = c
	goto a
j:
	bq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16939364
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	br = Fn4454(m, bq, 16830555, b+16)
	a = m.M
	d = c
	goto a
P:
	N = 16875404
	goto Q
R:
	O = 16939073
	goto j
k:
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bY, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	bZ = Fn8706(m, b+104)
	a = m.M
	d = c
	goto a
S:
	as = 65536
	at = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if at^2147483647 < as {
		goto V
	}
	j = at + as
	au = 256
	A = c + au
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		av = au
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B+8)))
	av = bu
W:
	if j <= av {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if bv == 0 {
		p = j
		goto X
	}
	aw = base.I32_div_s(j, int32(4))
	if aw^2147483647 < j {
		goto Y
	}
	ax = aw
Z:
	p = ax + j
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if B == 0 {
		goto aa
	}
	if ay == 0 {
		goto ab
	}
	bw = Fn673(m, B, p)
	a = m.M
	if bw == 0 {
		goto e
	}
	k = -1
d:
	if k != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if R == 0 {
		aA = c
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bz == 0 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(R+20)))
	aB = bA
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB + 32768
	S = 98304
	aC = 2
	goto T
ae:
	k = 0
	goto d
V:
	bt = Fn4493(m)
	a = m.M
	k = -1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = j
	goto ae
Y:
	ax = 0
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	P = Fn670(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	if P != 0 {
		goto ag
	}
	k = -1
	goto d
ab:
	bx = Fn816(m, A, p)
	a = m.M
	if bx == 0 {
		goto e
	}
	k = -1
	goto d
q:
	base.MemoryCopy(m, az, c, int32(256))
	goto e
af:
	Q = Fn770(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	if Q != 0 {
		goto ah
	}
	k = -1
	goto d
ag:
	by = *(*int32)(unsafe.Add(a, uint32(P+20)))
	az = by
	goto q
ah:
	az = Q + 16
	goto q
p:
	aB = aA
	goto ad
ac:
	aA = R + 16
	goto p
ai:
	if bB == -2 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC != 0 {
		aP = S
		goto s
	}
	C = S
	D = aC
aj:
	aD = 16
	if uint32(D) < uint32(aD) {
		goto ak
	}
	aE = aD
al:
	f = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[118])))
	if C^2147483647 < f {
		goto k
	}
	if f == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if f < 0 {
		goto am
	}
	if U^2147483647 < f {
		goto an
	}
	h = U + f
ao:
	aG = 256
	E = c + aG
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		aH = aG
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aH = bF
ap:
	if h <= aH {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if bG == 0 {
		q = h
		goto aq
	}
	aI = base.I32_div_s(h, int32(4))
	if aI^2147483647 < h {
		goto ar
	}
	aJ = aI
as:
	q = aJ + h
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if F == 0 {
		goto at
	}
	if aK == 0 {
		goto au
	}
	bH = Fn673(m, F, q)
	a = m.M
	if bH == 0 {
		goto f
	}
	i = -1
b:
	if i != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if X == 0 {
		aM = c
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bK == 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aN = bL
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN + C
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn5281(m, Y)
	a = m.M
	bM = Fn8711(m, b+104, 4)
	a = m.M
	if Y != 0 {
		goto ax
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn5299(m, T)
	a = m.M
	goto ai
r:
	bV = Fn8706(m, b+104)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16939364
	aS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aS != 0 {
		goto ay
	}
	aT = 16890529
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	bX = Fn4454(m, bW, 16830555, b+32)
	a = m.M
	d = c
	goto a
s:
	r = Fn8706(m, b+104)
	a = m.M
	if r != 0 {
		goto aA
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aQ = Fn776(m, c, aP-bO)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto c
	}
	d = 0
	goto a
aB:
	aP = aO
	goto s
ak:
	aE = D
	goto al
t:
	i = 0
	goto b
am:
	aF = U + f
	if -1 < aF {
		h = aF
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bE, 16883831)
	a = m.M
	i = -1
	goto b
an:
	bD = Fn4493(m)
	a = m.M
	i = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = h
	goto t
ar:
	aJ = 0
	goto as
at:
	if aK == 0 {
		goto aC
	}
	V = Fn670(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	if V != 0 {
		goto aD
	}
	i = -1
	goto b
au:
	bI = Fn816(m, E, q)
	a = m.M
	if bI == 0 {
		goto f
	}
	i = -1
	goto b
v:
	base.MemoryCopy(m, aL, c, int32(256))
	goto f
aC:
	W = Fn770(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	if W != 0 {
		goto aE
	}
	i = -1
	goto b
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aL = bJ
	goto v
aE:
	aL = W + 16
	goto v
u:
	aN = aM
	goto aw
av:
	aM = X + 16
	goto u
aF:
	if bM == -2 {
		goto r
	}
	aO = f + C
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		C = aO
		D = D + 1
		goto aj
	}
	goto aB
ax:
	Fn5299(m, Y)
	a = m.M
	goto aF
aA:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aR = 16862897
	bQ = m.G0
	e = bQ - 32
	m.G0 = e
	if r == -6 {
		goto aG
	}
	Z = bP
aH:
	if Z != 0 {
		G = Z
		goto g
	}
	switch r + 5 {
	case 0:
		G = 16868017
		goto g
	default:
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bS = Fn4454(m, bR, 16834682, e)
	a = m.M
aK:
	m.G0 = e + 32
	d = c
	goto a
g:
	bT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	bU = Fn4454(m, bT, 16830555, e+16)
	a = m.M
	goto aK
aG:
	Z = 16875404
	goto aH
aJ:
	G = 16890529
	goto g
aI:
	G = 16939073
	goto g
ay:
	aT = aS
	goto az
n:
	goto C
B:
	Fn2582(m, d)
	a = m.M
	goto n
}
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, bj, ab, z, ac, l, i, t, ad, ae, T, j, af, bk, bl int32
	var bm, n, bn, bo, bp, ag, bq, ah, ai, U, o, br, bs, bt, p, bu int32
	var bv, bw, aj, bx, ak, al, am, an, by, ao, bz, ap, e, f, A, bA int32
	var c, I, bB, g, bC, aq, B, bD, bE, ar, as, bF, at, au, bG, bH int32
	var bI, k, av, bJ, bK, aw, ax, bL, bM, V, ay, J, az, aA, C, aB int32
	var aC, W, bN, D, bO, X, bP, K, E, aD, aE, aF, Y, aG, bQ, bR int32
	var u, aH, aI, L, bS, aJ, aK, bT, F, bU, v, bV, q, bW, bX, aL int32
	var aM, bY, aN, aO, bZ, w, N, aP, aQ, aR, aS, b0, G, b1, x, b2 int32
	var r, b3, b4, aT, aU, b5, aV, aW, b6, y, O, aX, aY, aZ, a0, Z int32
	var b7, s, a1, a2, a3, a4, a5, a6, aa, b8, h, P, b9, ca, cb, Q int32
	var H, a7, a8, a9, ba, R, bb, bc, bd, be, bf, S, bg, bh, d int32
	_, _, _, _, _, _ = bq, bx, bF, bG, bH, bI
	bi = m.G0
	b = bi - 160
	m.G0 = b
	if l3 != 0 {
		goto w
	}
	ab = 0
x:
	if l3 != 0 {
		goto r
	}
	if l1 == 0 {
		goto r
	}
	if uint32(l2+-2) < 3 {
		l = l1
		goto y
	}
r:
	z = 0
	ac = Fn4625(m, l1, l2, z, l3, 19855308, 2, 4, z, z, b+32)
	a = m.M
	if ac == z {
		d = z
		goto a
	}
	l = ac
y:
	i = *(*int32)(unsafe.Add(a, uint32(l+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = ab + l2
	ae = ad + -2
	if ae != 0 {
		goto z
	}
	T = 0
	e = T
	f = T
	A = T
f:
	bA = 0
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	I = 16864270
	bB = m.G0
	g = bB - 64
	m.G0 = g
	if t != 0 {
		goto A
	}
	bC = Fn5303(m)
	a = m.M
	B = bC
B:
	bD = Fn5287(m, B)
	a = m.M
	if bD == 0 {
		goto C
	}
	if A == 0 {
		k = B
		goto b
	}
	bE = Fn5288(m, B)
	a = m.M
	if bE == 5 {
		k = B
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[119]))
	if t != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	bF = Fn4454(m, as, 16841643, g)
	a = m.M
	k = ar
b:
	m.G0 = g + 64
	if k == 0 {
		d = bA
		goto a
	}
	av = 0
	base.MemoryFill(m, b+72, av, int32(88))
	if i != 0 {
		goto E
	}
	aw = 0
F:
	if aw != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ax = 0
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = m.G0
	V = bM - 16
	m.G0 = V
	ay = c + 88
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b
	if J == ax {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	if aA != 0 {
		goto i
	}
	Fn2323(m, J)
	a = m.M
i:
	C = Fn3324(m, 16959564, b)
	a = m.M
	if C == 0 {
		goto j
	}
	Fn4458(m, c, bL, C)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	if aC != 0 {
		goto j
	}
	Fn2323(m, C)
	a = m.M
j:
	m.G0 = V + 16
	d = av
a:
	m.G0 = b + 160
	return d
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ab = bj
	goto x
z:
	j = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if j == 0 {
		U = ae
		goto s
	}
	af = 4
	bk = *(*int32)(unsafe.Add(a, uint32(j+af)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&af != 0 {
		goto H
	}
	bm = m.G0
	n = bm - 16
	m.G0 = n
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 19619644 {
		goto I
	}
	ag = 16896318
J:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17022819
	*(*int32)(unsafe.Add(a, uint32(n))) = 16868890
	bq = Fn4454(m, bn, 16823403, n)
	a = m.M
	m.G0 = n + 16
	d = 0
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if o == 0 {
		al = U
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&32 != 0 {
		goto K
	}
	bt = m.G0
	p = bt - 16
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	if o != 19619644 {
		goto L
	}
	aj = 16896318
M:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 17022801
	*(*int32)(unsafe.Add(a, uint32(p))) = 16868890
	bx = Fn4454(m, bu, 16823403, p)
	a = m.M
	m.G0 = p + 16
	d = 0
	goto a
H:
	ah = ad + -3
	if ah != 0 {
		U = ah
		goto s
	}
	ai = 0
	e = ai
	f = j
	A = ai
	goto f
I:
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	ag = bp
	goto J
t:
	am = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if am == 0 {
		goto N
	}
	an = 0
	by = Fn2345(m, am)
	a = m.M
	if by < an {
		d = an
		goto a
	}
	if al == 1 {
		e = o
		f = j
		A = 0
		goto f
	}
N:
	ao = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l+20)))
	ap = Fn2345(m, bz)
	a = m.M
	if ap < ao {
		d = ao
		goto a
	}
	e = o
	f = j
	A = ap
	goto f
K:
	ak = U + -1
	if ak != 0 {
		al = ak
		goto t
	}
	e = o
	f = j
	A = 0
	goto f
L:
	bv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aj = bw
	goto M
A:
	aq = Fn5305(m, t)
	a = m.M
	if aq != 0 {
		B = aq
		goto B
	}
	k = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	bI = Fn4454(m, as, 16960397, g+16)
	a = m.M
	k = ar
	goto b
C:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[119]))
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
		bG = Fn4454(m, au, 17003731, g+32)
		a = m.M
		k = at
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	bH = Fn4454(m, au, 17003773, g+48)
	a = m.M
	k = at
	goto b
G:
	W = b + 88
	bN = m.G0
	D = bN - 16
	m.G0 = D
	bO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bO == 19605664 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	Fn4373(m, c, 0, D, 16959468, D)
	a = m.M
	u = -1
c:
	m.G0 = D + 16
	if -1 < u {
		goto k
	}
	aH = 0
	aI = c + 88
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	bS = Fn4385(m, c, i, W)
	a = m.M
	if bS < 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aK
	if aK != 0 {
		goto k
	}
	Fn2323(m, L)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if f == 0 {
		goto g
	}
	if f == 19619644 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bT < 1 {
		goto g
	}
	F = b + 112
	switch int32(1) {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, c, bZ, 16853582)
	a = m.M
S:
	w = -1
d:
	N = w
l:
	if -1 < N {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto U
	}
	Fn4376(m, 0, aP)
	a = m.M
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		goto V
	}
	Fn4376(m, 0, aQ)
	a = m.M
V:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		goto W
	}
	d = 0
	goto a
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+64)))
	aw = base.B2i32(bK != 0)
	goto F
P:
	bf = c + 88
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	if S == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	if bh != 0 {
		goto m
	}
	Fn2323(m, S)
	a = m.M
m:
	d = aH
	goto a
O:
	X = -1
	bP = Fn1590(m, c, i)
	a = m.M
	if X < bP {
		goto X
	}
	K = Fn4461(m, c)
	a = m.M
	E = Fn3310(m, 16905030)
	a = m.M
	if E == 0 {
		goto n
	}
	Fn4368(m, c, K, 0, E)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto n
	}
	Fn2323(m, E)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aF {
		u = X
		goto c
	}
	Y = -1
	aG = aF + Y
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	if aG != 0 {
		u = Y
		goto c
	}
	Fn2323(m, K)
	a = m.M
	u = Y
	goto c
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bR = Fn4370(m, c, bQ, W)
	a = m.M
	if bR < 0 {
		u = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 1759
	u = 0
	goto c
g:
	if e == 0 {
		goto h
	}
	if e == 19619644 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 < 1 {
		goto h
	}
	G = b + 136
	switch int32(1) {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, c, b6, 16853582)
	a = m.M
aa:
	y = -1
e:
	O = y
o:
	if -1 < O {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == 0 {
		goto ac
	}
	Fn4376(m, 0, aX)
	a = m.M
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY == 0 {
		goto ad
	}
	Fn4376(m, 0, aY)
	a = m.M
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		goto ae
	}
	d = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
R:
	v = 0
	bV = Fn4382(m, c, f, 1, F)
	a = m.M
	if bV == v {
		w = v
		goto d
	}
	q = Fn4461(m, c)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bW != 19605664 {
		goto u
	}
	bX = Fn4372(m, c, f, F)
	a = m.M
	if bX != 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		w = v
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		w = v
		goto d
	}
	Fn2323(m, q)
	a = m.M
	N = 0
	goto l
Q:
	bU = Fn4382(m, c, f, 0, F)
	a = m.M
	N = bU
	goto l
u:
	bY = Fn4385(m, c, f, F)
	a = m.M
	if bY != 0 {
		goto ag
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		w = v
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		w = v
		goto d
	}
	Fn2323(m, q)
	a = m.M
	N = 0
	goto l
af:
	Fn4460(m, c)
	a = m.M
	goto u
ag:
	Fn4451(m, c, q)
	a = m.M
	goto S
W:
	aS = 0
	Fn4376(m, aS, aR)
	a = m.M
	d = aS
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = 0
	b7 = Fn5954(m, c, k, Z, b+72, Z, b+64)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < b7 {
		goto ah
	}
	if s == 0 {
		H = Z
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 != 0 {
		goto aj
	}
	a2 = 19619644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	if s != 0 {
		goto al
	}
	a3 = 19619644
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = 16963338
	a5 = 16
	a6 = b + a5
	aa = 0
	b8 = m.G0
	h = b8 - a5
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	P = Fn5126(m, a4, aa)
	a = m.M
	if P < aa {
		Q = aa
		goto p
	}
	if P != 0 {
		goto an
	}
	Q = 19619644
p:
	m.G0 = h + 16
	H = Q
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 == 0 {
		goto ao
	}
	Fn4376(m, 0, a7)
	a = m.M
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto ap
	}
	Fn4376(m, 0, a8)
	a = m.M
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a9 == 0 {
		goto aq
	}
	Fn4376(m, 0, a9)
	a = m.M
aq:
	ba = 0
	base.MemoryFill(m, b+72, ba, int32(88))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == ba {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	if bc != 0 {
		goto q
	}
	Fn2323(m, R)
	a = m.M
q:
	if s == 0 {
		d = H
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		d = H
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		d = H
		goto a
	}
	Fn2323(m, s)
	a = m.M
	d = H
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto h
Z:
	x = 0
	b2 = Fn4382(m, c, e, 1, G)
	a = m.M
	if b2 == x {
		y = x
		goto e
	}
	r = Fn4461(m, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b3 != 19605664 {
		goto v
	}
	b4 = Fn4372(m, c, e, G)
	a = m.M
	if b4 != 0 {
		goto ar
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		y = x
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		y = x
		goto e
	}
	Fn2323(m, r)
	a = m.M
	O = 0
	goto o
Y:
	b1 = Fn4382(m, c, e, 0, G)
	a = m.M
	O = b1
	goto o
v:
	b5 = Fn4385(m, c, e, G)
	a = m.M
	if b5 != 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		y = x
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		y = x
		goto e
	}
	Fn2323(m, r)
	a = m.M
	O = 0
	goto o
ar:
	Fn4460(m, c)
	a = m.M
	goto v
as:
	Fn4451(m, c, r)
	a = m.M
	goto aa
ae:
	a0 = 0
	Fn4376(m, a0, aZ)
	a = m.M
	d = a0
	goto a
aj:
	a2 = a1
	goto ak
al:
	a3 = s
	goto am
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b9
	if P == 1 {
		ca = Fn5127(m, h+8, h+4)
		a = m.M
		Q = ca
		goto p
	}
	cb = Fn5128(m, h+8, h+4, 0, P)
	a = m.M
	Q = cb
	goto p
}
func Fn6244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, bn, bo, X, Y, bp, bq, Z, aa, br, C, O, d, bs, D int32
	var bt, bu, bv, ab, ac, bw, ad, ae, af, bx, ag, ah, ai, by, aj, bz int32
	var E, bA, bB, bC, ak, al, bD, am, an, ao, bE, ap, aq, ar, bF, as int32
	var bG, at, au, av, bH, aw, ax, t, bI, F, G, bJ, bK, u, bL, ay int32
	var H, az, k, bM, aA, P, Q, aB, v, aC, bN, aD, bO, aE, aF, w int32
	var bP, I, J, bQ, bR, x, bS, aG, K, aH, l, bT, aI, R, S, aJ int32
	var g, e, n, bU, o, aK, bV, aL, aM, aN, bW, aO, bX, bY, bZ, b0 int32
	var b1, f, aP, aQ, y, aR, aS, aT, aU, T, aV, aW, aX, aY, c, z int32
	var b2, A, aZ, a0, a1, a2, b3, p, a3, b4, a4, a5, b5, a6, b6, b7 int32
	var b8, b9, ca, L, a7, a8, q, a9, ba, r, bb, bc, bd, be, bf, h int32
	var bg, bh, B, bi, cb, bj, i, cc, cd, bk, s, U, ce, bl, bm, N int64
	var V, W int64
	_, _, _, _, _, _ = bL, bM, bS, bT, b1, ca
	j = 0
	b = Fn509(m, l1)
	a = m.M
	if b == j {
		h = j
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bn&3 + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Z = int32(uint32(bq) >> 3)
	if Z != 0 {
		goto w
	}
	bg = 0
x:
	bh = bg + -1
	B = base.I64_div_s(bh, int64(2))
	if bh < 64 {
		goto y
	}
	C = -1
z:
	O = C + 1
	if 0 < int64(uint64(B)>>(uint(base.I64_extend_i32_u(C+7))%64)) {
		C = O
		goto z
	}
	bi = B << 1
	d = Fn1846(m, b, bi+-62)
	a = m.M
	if d == 0 {
		goto a
	}
	bs = m.G0
	D = bs - 16
	m.G0 = D
	if d != 0 {
		goto A
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	i = -1
f:
	m.G0 = D + 16
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if i == -1 {
		goto B
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(i)>>56)))+uint32(_consts[120]))))
	by = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(i)>>41)), ai)
	aj = ai<<7 + by
	cc = base.I64_div_u_s(int64(uint64(i)>>17), base.I64_extend_i32_u(aj))
	aF = aj<<15 + base.I32_wrap_i64(cc)
C:
	bm = int64(uint64(B) >> (uint(base.I64_extend_i32_u(C+2)) % 64))
	w = int32(uint32(aF) >> (uint(31-base.I32_wrap_i64(bm)) % 32))
	if 1024 < uint32(w) {
		goto D
	}
	g = w<<4 + 19674560
c:
	if g == 0 {
		goto a
	}
	if O < 0 {
		c = g
		goto j
	}
	e = g
	N = base.I64_extend_i32_u(O)
	V = bm
E:
	W = int64(uint64(B) >> (uint(N) % 64))
	n = Fn1846(m, b, bi|1-(V+W))
	a = m.M
	if n == 0 {
		r = e
		goto d
	}
	bU = m.G0
	o = bU - 16
	m.G0 = o
	aK = Fn540(m, n, e, 116)
	a = m.M
	if aK != 19620436 {
		f = aK
		goto F
	}
	bV = 0
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = aM
	if aM != 0 {
		goto k
	}
	Fn2323(m, 19620436)
	a = m.M
k:
	aN = 4
	bW = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	aO = 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW+aO)))
	bY = *(*int32)(unsafe.Add(a, uint32(n+aN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bX
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = Fn4454(m, b0, 17025835, o)
	a = m.M
	f = bV
F:
	m.G0 = o + 16
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if f == 0 {
		r = e
		goto d
	}
	y = Fn1848(m, e, W+(V^-1))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	if y != 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		h = j
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		h = j
		goto b
	}
	bf = j
H:
	Fn2323(m, b)
	a = m.M
	h = bf
b:
	return h
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	bp = Fn1784(m, 0)
	a = m.M
	return bp
v:
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bo, 16884570)
	a = m.M
	goto a
w:
	aa = Z + -1
	br = *(*int32)(unsafe.Add(a, uint32(b+aa<<2+12)))
	bg = base.I64_extend_i32_u(aa)*30 + base.I64_extend_i32_u(32-base.I32_clz(br))
	goto x
B:
	aC = 0
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if aD == aC {
		aE = aC
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bO
I:
	if aE != 0 {
		goto a
	}
	aF = -1
	goto C
y:
	bz = m.G0
	E = bz - 16
	m.G0 = E
	if b != 0 {
		goto J
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	s = -1
g:
	m.G0 = E + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	if s != -1 {
		goto K
	}
	ar = 0
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	as = *(*int32)(unsafe.Add(a, uint32(bF+88)))
	if as == ar {
		at = ar
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bG
L:
	if at != 0 {
		h = j
		goto b
	}
K:
	au = 31 - base.I32_wrap_i64(B)
	U = s << (uint(base.I64_extend_i32_u(au<<1)) % 64)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>56)))+uint32(_consts[120]))))
	bH = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(U)>>41)), av)
	aw = av<<7 + bH
	ce = base.I64_div_u_s(int64(uint64(U)>>17), base.I64_extend_i32_u(aw))
	ax = int32(uint32(aw<<15+base.I32_wrap_i64(ce)) >> (uint(au) % 32))
	bl = base.I64_extend_i32_u(ax)
	t = ax - base.B2i32(uint64(s) < uint64(bl*bl))
	if 1024 < uint32(t) {
		goto M
	}
	v = t<<4 + 19674560
e:
	return v
A:
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if bu&1 == 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bv, 16928100)
		a = m.M
		i = -1
		goto f
	}
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	if !(uint32(ab) < uint32(ac&-5)) {
		bw = *(*int32)(unsafe.Add(a, uint32(d+12)))
		i = base.I64_extend_i32_u(bw * (1 - ac&3))
		goto f
	}
	ad = 8
	ae = 1
	af = 0
	bx = Fn1805(m, d, D+ad, ad, ae, af, ae)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bx < af {
		goto N
	}
	bj = cb
O:
	i = bj
	goto f
N:
	bj = -1
	goto O
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+87))))
	if bB&1 == 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bC, 16928100)
		a = m.M
		s = -1
		goto g
	}
	ak = 8
	al = *(*int32)(unsafe.Add(a, uint32(b+ak)))
	if !(uint32(ak) < uint32(al&-5)) {
		bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
		s = base.I64_extend_i32_u(bD * (1 - al&3))
		goto g
	}
	am = 8
	an = 1
	ao = 0
	bE = Fn1805(m, b, E+am, am, an, ao, an)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bE < ao {
		goto P
	}
	bk = cd
Q:
	s = bk
	goto g
P:
	bk = -1
	goto Q
M:
	if 1073741823 < uint32(t) {
		goto R
	}
	bI = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	if G == bI {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = bK + -1
	Fn2386(m, G)
	a = m.M
	H = G
T:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = t
	az = 8
	*(*int32)(unsafe.Add(a, uint32(H+az))) = az
	v = H
	goto e
R:
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto U
	}
	bM = Fn4493(m)
	a = m.M
	v = 0
	goto e
S:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		bL = Fn4493(m)
		a = m.M
		v = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = ay + 1
V:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	H = u
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	aA = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aA + 1
W:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 16
	P = t
	Q = k + 12
X:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P & 1073741823
	aB = int32(uint32(P) >> 30)
	if aB != 0 {
		P = aB
		Q = Q + 4
		goto X
	}
	v = k
	goto e
D:
	if 1073741823 < uint32(w) {
		goto Y
	}
	bP = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	if J == bP {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23]))) = bR + -1
	Fn2386(m, J)
	a = m.M
	K = J
aa:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = w
	aH = 8
	*(*int32)(unsafe.Add(a, uint32(K+aH))) = aH
	g = K
	goto c
Y:
	l = Fn2589(m, 20)
	a = m.M
	if l != 0 {
		goto ab
	}
	bT = Fn4493(m)
	a = m.M
	g = 0
	goto c
Z:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		bS = Fn4493(m)
		a = m.M
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19610276
	aG = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aG + 1
ac:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	K = x
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aI + 1
ad:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 16
	R = w
	S = l + 12
ae:
	*(*int32)(unsafe.Add(a, uint32(S))) = R & 1073741823
	aJ = int32(uint32(R) >> 30)
	if aJ != 0 {
		R = aJ
		S = S + 4
		goto ae
	}
	g = l
	goto c
d:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	goto a
j:
	z = Fn548(m, c, c)
	a = m.M
	if z == 0 {
		r = c
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[121]))
	A = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b, z, 0)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2323(m, z)
	a = m.M
p:
	if A == 0 {
		r = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto q
	}
	Fn2323(m, A)
	a = m.M
q:
	if A == 19571608 {
		goto af
	}
	q = c
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		h = q
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba == 0 {
		bf = q
		goto H
	}
	h = q
	goto b
ag:
	c = T
	goto j
G:
	T = Fn547(m, y, f)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto r
	}
	Fn2323(m, y)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
s:
	if T == 0 {
		goto a
	}
	if base.B2i32(N < 1) == 0 {
		e = T
		N = N + -1
		V = W
		goto E
	}
	goto ag
af:
	b3 = m.G0
	p = b3 - 16
	m.G0 = p
	a3 = Fn540(m, c, 19674576, 4)
	a = m.M
	if a3 != 19620436 {
		L = a3
		goto ah
	}
	b4 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, _consts[68])) = a5
	if a5 != 0 {
		goto t
	}
	Fn2323(m, 19620436)
	a = m.M
t:
	b5 = *(*int32)(unsafe.Add(a, _consts[122]))
	a6 = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+a6)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = Fn4454(m, b9, 17025835, p)
	a = m.M
	L = b4
ah:
	m.G0 = p + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		q = L
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		q = L
		goto h
	}
	Fn2323(m, c)
	a = m.M
	q = L
	goto h
}
func Fn6251(m *base.Module, l0 int32) {
	a := m.M
	var b, v, w, x, c, y, z, A, d, B, C, D, e, E, F, G int32
	var f, H, I, J, g, K, L, N, h, O, P, Q, i, R, S, T int32
	var j, U, V, W, k, X, Y, Z, l, aa, ab, ac, n, ad, ae, af int32
	var o, ag, ah, ai, p, aj, ak, al, q, am, an, ao, r, ap, aq, ar int32
	var s, as, at, au, t, av, aw, ax, u, ay, az int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	x = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	A = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = C
			if C != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	D = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	G = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	J = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			if L != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	N = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	Q = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	T = l0 + 32
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = V
			if V != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	W = l0 + 36
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Y
			if Y != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	Z = l0 + 40
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ab
			if ab != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	ac = l0 + 44
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ae
			if ae != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	af = l0 + 48
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ah
			if ah != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	ai = l0 + 52
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ak
			if ak != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	al = l0 + 56
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(al))) = 0
		am = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = an
			if an != 0 {
			} else {
				Fn2323(m, q)
				a = m.M
			}
		}
	}
	ao = l0 + 60
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ao))) = 0
		ap = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aq
			if aq != 0 {
			} else {
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	ar = l0 + 64
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ar))) = 0
		as = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = at
			if at != 0 {
			} else {
				Fn2323(m, s)
				a = m.M
			}
		}
	}
	au = l0 + 68
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(au))) = 0
		av = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aw
			if aw != 0 {
			} else {
				Fn2323(m, t)
				a = m.M
			}
		}
	}
	ax = l0 + 72
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ax))) = 0
		ay = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < ay {
		} else {
			az = ay + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = az
			if az != 0 {
			} else {
				Fn2323(m, u)
				a = m.M
			}
		}
	}
	return
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, y, e, k, l, am, an, z, A, n, ao, B, j, b, ap int32
	var aq, C, o, D, d, E, F, p, G, ar, as, H, I, f, J, K int32
	var q, L, N, r, at, O, P, Q, au, R, av, aw, ax, ay, S, T int32
	var U, V, W, X, Y, Z, h, aa, ab, i, az, ac, s, t, aA, u int32
	var ad, aB, aC, v, w, aD, aE, ae, aF, af, ag, ah, ai, aj, x, ak int32
	var c int32
	_, _, _ = ay, aC, aF
	al = m.G0
	g = al - 32
	m.G0 = g
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	k = *(*int32)(unsafe.Add(a, uint32(e+20)))
	l = *(*int32)(unsafe.Add(a, uint32(e+y)))
	if l2 != 0 {
		goto j
	}
	j = l
	b = 0
k:
	if k < j {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aq != 0 {
		goto m
	}
	C = 16782541
n:
	Fn4467(m, ap, C)
	a = m.M
o:
	E = -1
	if b == 0 {
		c = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = E
		goto a
	}
	p = -1
	G = F + p
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = p
a:
	m.G0 = g + 32
	return c
j:
	if k < l {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if an != 0 {
		goto q
	}
	z = 16782541
r:
	Fn4467(m, am, z)
	a = m.M
	c = -1
	goto a
p:
	A = -1
	n = l + A
	*(*int32)(unsafe.Add(a, uint32(e+8))) = n
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = *(*int32)(unsafe.Add(a, uint32(ao+n<<2)))
	if B == 0 {
		c = A
		goto a
	}
	j = n
	b = B
	goto k
q:
	z = 16921148
	goto r
s:
	if k < o {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if as != 0 {
		goto u
	}
	H = 16782541
v:
	Fn4467(m, ar, H)
	a = m.M
w:
	if b == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	q = -1
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		c = q
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		c = q
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = q
	goto a
l:
	o = j + -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = *(*int32)(unsafe.Add(a, uint32(D+o<<2)))
	if d != 0 {
		goto s
	}
	goto o
m:
	C = 16921148
	goto n
x:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if at <= -1 {
		goto y
	}
	v = 16825820
	w = r
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aE
	if l2 != 0 {
		goto z
	}
	ae = 16966970
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	aF = Fn4454(m, aD, v, g)
	a = m.M
B:
	if b == 0 {
		goto c
	}
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj <= 1073741823 {
		goto D
	}
	c = -1
	goto a
t:
	I = j + -2
	*(*int32)(unsafe.Add(a, uint32(e+8))) = I
	f = *(*int32)(unsafe.Add(a, uint32(D+I<<2)))
	if f != 0 {
		goto x
	}
	goto w
u:
	H = 16921148
	goto v
y:
	O = *(*int32)(unsafe.Add(a, uint32(f+156)))
	if O == 0 {
		v = 16940207
		w = r
		goto f
	}
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(d+P)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if au&P == 0 {
		v = 16826324
		w = Q
		goto f
	}
	if l2 == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if av&32 == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		ax = *(*int32)(unsafe.Add(a, uint32(R+12)))
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = ax
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16945180
		ay = Fn4454(m, aw, 16824036, g+16)
		a = m.M
		goto C
	}
E:
	S = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, f, d, b)
	a = m.M
	if S == 0 {
		goto B
	}
	if b == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	Z = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ab = h + Z
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	az = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if i != az {
		u = i
		ad = aa
		goto F
	}
	ac = int32(uint32(i)>>3) + 6
	if uint32(i^2147483647) < uint32(ac) {
		goto e
	}
	s = ac + i
	if 536870911 < uint32(s) {
		goto e
	}
	t = Fn2581(m, aa, s<<2)
	a = m.M
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = s
	*(*int32)(unsafe.Add(a, uint32(h+12))) = t
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	u = aA
	ad = t
F:
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ad+u<<2))) = S
	c = 0
	goto a
e:
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn1228(m, aB)
	a = m.M
	c = -1
	goto a
z:
	ae = 16945180
	goto A
D:
	x = -1
	ak = aj + x
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		c = x
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = x
	goto a
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, c, a2, V, D, i, W, X, Y, a3, E, a4, e, q, a5, Z int32
	var aa, ab, a6, F, ac, a7, ad, j, a8, ae, af, ag, a9, ba, bb, ah int32
	var bc, ai, r, aj, ak, al, bd, G, k, H, be, am, an, s, ao, ap int32
	var f, aq, ar, t, I, u, as, at, J, l, K, bf, au, av, v, aw int32
	var ax, w, ay, az, aA, L, x, aB, aC, N, O, bg, d, bh, aD, bi int32
	var bj, P, aE, aF, aG, aH, Q, bk, bl, aI, g, aJ, y, aK, aL, aM int32
	var bm, R, n, S, bn, aN, aO, z, aP, aQ, h, aR, aS, A, B, aT int32
	var T, aU, aV, aW, aX, U, aY, C, aZ, a0, o, p, b int32
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if a2 == 2471 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = l1 + 16
	if D == 0 {
		goto l
	}
	if l2 != 0 {
		goto l
	}
	if V == 1 {
		Y = D
		goto s
	}
l:
	i = 0
	W = 1
	X = Fn4625(m, D, V, l2, i, 19866408, W, W, i, i, c+28)
	a = m.M
	if X == i {
		b = i
		goto a
	}
	Y = X
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	if e == E {
		b = E
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+28))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -1
	a5 = Fn6411(m, e, a3)
	a = m.M
	if a5 <= -1 {
		goto t
	}
	b = e
a:
	m.G0 = c + 32
	return b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ab != 1 {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a6 != 0 {
		goto b
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
d:
	O = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	if d == O {
		b = O
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(d+8))) = -1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD != 0 {
		goto x
	}
	b = d
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		b = q
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		b = q
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = q
	goto a
c:
	Fn2323(m, o)
	a = m.M
	b = p
	goto a
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if ba == 2470 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = 0
	if l2 == ah {
		ai = ah
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ai = bc
y:
	r = *(*int32)(unsafe.Add(a, _consts[123]))
	aj = ai + bb
	if aj < 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = 16
	al = c + ak
	bd = m.G0
	G = bd - ak
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	k = Fn3324(m, 17010255, al)
	a = m.M
	if k != 0 {
		goto A
	}
	t = -1
f:
	m.G0 = G + 16
	if t == 0 {
		goto d
	}
	I = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == I {
		b = I
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		b = I
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	J = 0
	if at == J {
		o = u
		p = J
		goto c
	}
	b = J
	goto a
u:
	if l2 == 0 {
		goto b
	}
	if ab != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a7 != 1 {
		goto b
	}
	ad = c + 28
	j = Fn3310(m, 16800486)
	a = m.M
	if j != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ag = -1
C:
	if ag < 0 {
		b = 0
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 != 0 {
		goto d
	}
	goto b
B:
	a8 = Fn1954(m, l2, j, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
m:
	ag = a8
	goto C
z:
	l = Fn3310(m, 17018875)
	a = m.M
	if l != 0 {
		goto D
	}
	aA = -1
E:
	if aA == 0 {
		goto d
	}
	L = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x == L {
		b = L
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		b = L
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	N = 0
	if aC == N {
		o = x
		p = N
		goto c
	}
	b = N
	goto a
A:
	H = 0
	be = *(*int32)(unsafe.Add(a, _consts[124]))
	if r != 0 {
		goto F
	}
	am = be
G:
	an = 0
	s = Fn3700(m, k, am, 1, an, an)
	a = m.M
	if s != 0 {
		goto H
	}
	f = -1
g:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		t = f
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		t = f
		goto f
	}
	Fn2323(m, k)
	a = m.M
	t = f
	goto f
H:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		f = H
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		f = H
		goto g
	}
	Fn2323(m, s)
	a = m.M
	f = H
	goto g
F:
	am = r
	goto G
D:
	K = 0
	bf = *(*int32)(unsafe.Add(a, _consts[124]))
	if r != 0 {
		goto I
	}
	au = bf
J:
	av = 0
	v = Fn3700(m, l, au, 1, av, av)
	a = m.M
	if v != 0 {
		goto K
	}
	w = -1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto n
	}
	Fn2323(m, l)
	a = m.M
n:
	aA = w
	goto E
K:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		w = K
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		w = K
		goto h
	}
	Fn2323(m, v)
	a = m.M
	w = K
	goto h
I:
	au = r
	goto J
x:
	bi = Fn6411(m, d, aD)
	a = m.M
	if -1 < bi {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if bj != 2470 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		goto o
	}
	Fn2323(m, P)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG <= 1073741823 {
		goto M
	}
	b = 0
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto N
	}
	b = d
	goto a
L:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = bl + 88
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk
	aJ = d + 20
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto i
	}
	Fn2323(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aM = *(*int32)(unsafe.Add(a, _consts[123]))
	bm = m.G0
	R = bm - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	n = Fn3324(m, 16956995, c)
	a = m.M
	if n != 0 {
		goto O
	}
	A = -1
j:
	m.G0 = R + 16
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == 0 {
		goto P
	}
	if 1073741823 < B {
		goto p
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto p
	}
	Fn2323(m, g)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aV
	if aV != 0 {
		goto q
	}
	Fn2323(m, T)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= 1073741823 {
		goto Q
	}
	b = 0
	goto a
M:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = 0
	if aH == Q {
		o = d
		p = Q
		goto c
	}
	b = Q
	goto a
O:
	S = 0
	bn = *(*int32)(unsafe.Add(a, _consts[124]))
	if aM != 0 {
		goto R
	}
	aN = bn
S:
	aO = 0
	z = Fn3700(m, n, aN, 1, aO, aO)
	a = m.M
	if z != 0 {
		goto T
	}
	h = -1
k:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		A = h
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		A = h
		goto j
	}
	Fn2323(m, n)
	a = m.M
	A = h
	goto j
T:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		h = S
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		h = S
		goto k
	}
	Fn2323(m, z)
	a = m.M
	h = S
	goto k
R:
	aN = aM
	goto S
P:
	if 1073741823 < B {
		goto e
	}
	aY = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
	goto e
Q:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	U = 0
	if aX == U {
		o = d
		p = U
		goto c
	}
	b = U
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(aZ <= 1073741823) {
		b = d
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		b = d
		goto a
	}
	o = C
	p = d
	goto c
}
func Fn6529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, q, L, x, aJ, r, y, z, N, O, P, A, Q, aK, R, B int32
	var C, aL, aM, aN, aO, S, aP, aQ, T, aR, h, s, aS, D, E, U int32
	var F, aT, G, i, aU, V, W, aV, X, aW, aX, Y, aY, Z, aZ, aa int32
	var a0, ab, j, t, a1, ac, a2, ad, a3, a4, ae, a5, af, a6, ag, ah int32
	var a7, ai, a8, aj, a9, k, l, ba, d, ak, bb, bc, bd, be, e, al int32
	var am, an, H, bf, u, v, bg, bh, ao, f, ap, aq, ar, as, at, I int32
	var au, bi, av, bj, g, aw, ax, J, ay, az, bk, bl, bm, w, aA, aB int32
	var aC, aD, aE, aF, b int32
	var c, bn, bo, K, bp, bq, br, n, bs, o, p, aG, aH, bt, bu int64
	_, _ = aT, a0
	aI = m.G0
	q = aI - 16
	m.G0 = q
	L = 4
	x = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	aJ = *(*int32)(unsafe.Add(a, _consts[125]))
	r = *(*int32)(unsafe.Add(a, uint32(aJ+L)))
	if x == r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto l
	}
	z = x
m:
	if z != r {
		goto n
	}
	C = 1
e:
	if C != 0 {
		goto d
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aM, 16897175)
	a = m.M
	b = aL
a:
	m.G0 = q + 16
	return b
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if aN != 0 {
		goto o
	}
	S = 19619644
p:
	if S == l0 {
		goto q
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aQ, 16882136)
	a = m.M
	b = aP
	goto a
c:
	C = B
	goto e
l:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if P < 1 {
		B = O
		goto c
	}
	A = y + 16
	Q = P
r:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == r {
		goto s
	}
	R = Q + -1
	if R == 0 {
		B = O
		goto c
	}
	A = A + 4
	Q = R
	goto r
t:
	B = base.B2i32(r == 19638760)
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if N != 0 {
		z = N
		goto m
	}
	goto t
s:
	C = 1
	goto e
o:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	S = aO
	goto p
q:
	T = 0
	aR = Fn6530(m, l1, q+8)
	a = m.M
	if aR != 0 {
		b = T
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(q)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bn = *(*int64)(unsafe.Add(a, uint32(s)))
	if bn <= c {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	k = aS
	l = 0
b:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	d = Fn547(m, l1, ba)
	a = m.M
	if d == 0 {
		b = T
		goto a
	}
	if l != 0 {
		goto v
	}
	b = d
	goto a
g:
	bu = *(*int64)(unsafe.Add(a, uint32(s+i<<3+-8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(ag)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj+ai)))
	k = aj
	l = base.B2i32(c-bu < base.I64_extend_i32_s(a8-a9))
	goto b
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ag = a6
	ah = l0 + 44
	goto g
f:
	W = l0 + 48
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+92))))
	if aV != 0 {
		j = W
		t = 0
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	Y = aW<<8 | aX
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	bp = m.T0[aY].(func(*base.Module, int32, int32) int64)(m, X, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	bq = m.T0[aZ].(func(*base.Module, int32, int32) int64)(m, Z, Y)
	a = m.M
	br = int64(*(*int32)(unsafe.Add(a, uint32(l0+60))))
	n = bp - br
	bs = int64(*(*int32)(unsafe.Add(a, uint32(l0+76))))
	o = bq - bs
	if o <= n {
		goto y
	}
	aa = base.B2i32(n <= c) & base.B2i32(c < o)
z:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0+80))))
	a0 = base.B2i32(0 < p)
	if 0 < p {
		goto A
	}
	aG = n
B:
	if 0 < p {
		goto C
	}
	aH = n - p
D:
	if aa != 0 {
		goto E
	}
	ab = 0
F:
	j = W + ab
	t = base.B2i32(aG <= c) & base.B2i32(c < aH)
x:
	switch h {
	case 0:
		k = j
		l = t
		goto b
	case 1:
		goto G
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ac = a1 + h<<2 + -8
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ad)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	ae = a3 - a4
	if ae < 1 {
		k = j
		l = t
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bt = *(*int64)(unsafe.Add(a, uint32(a5+h<<3+-8)))
	if c < bt+base.I64_extend_i32_u(ae) {
		goto I
	}
	af = t
J:
	k = j
	l = af
	goto b
u:
	bo = *(*int64)(unsafe.Add(a, uint32(s+h<<3+-8)))
	if bo < c {
		goto f
	}
	D = h
	E = 0
K:
	U = 1
	F = int32(uint32(D+E) >> (uint(U) % 32))
	K = *(*int64)(unsafe.Add(a, uint32(s+F<<3)))
	aT = base.B2i32(c < K)
	if c < K {
		goto L
	}
	G = F + U
M:
	if c < K {
		goto N
	}
	i = D
O:
	if uint32(G) < uint32(i) {
		D = i
		E = G
		goto K
	}
	if uint32(i) < 2 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	V = aU + i<<2
	ag = V + -4
	ah = V + -8
	goto g
L:
	G = E
	goto M
N:
	i = F
	goto O
y:
	aa = base.B2i32(n <= c) | base.B2i32(c < o)
	goto z
A:
	aG = o
	goto B
C:
	aH = o + p
	goto D
E:
	ab = 16
	goto F
G:
	ac = l0 + 44
	goto H
I:
	af = 1
	goto J
v:
	ak = 4
	bb = *(*int32)(unsafe.Add(a, uint32(d+ak)))
	bc = *(*int32)(unsafe.Add(a, _consts[125]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+ak)))
	if bb == bd {
		be = 1
		*(*uint8)(unsafe.Add(a, uint32(d+23))) = uint8(be)
		b = d
		goto a
	}
	e = Fn2348(m, d, 16913575)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	an = 0
	if e == an {
		b = an
		goto a
	}
	H = 19731580
	bf = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	if v == bf {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = bh + -1
	Fn2386(m, v)
	a = m.M
	f = v
Q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	I = f + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	au = f + -4
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | bi&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = ap
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ap
	av = aq + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = I
	g = f
R:
	if g != 0 {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	J = 0
	ay = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < ay {
		b = J
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = az
	if az != 0 {
		b = J
		goto a
	}
	Fn2323(m, H)
	a = m.M
	b = J
	goto a
T:
	Fn2323(m, e)
	a = m.M
	b = w
	goto a
S:
	bk = Fn2031(m, g, 16921998, 19674576)
	a = m.M
	if bk != 0 {
		w = 0
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = Fn900(m, bl, e, H, g)
	a = m.M
	w = bm
U:
	aA = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[126])) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, H)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	Fn2323(m, g)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		b = w
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		b = w
		goto a
	}
	goto T
P:
	ao = Fn4588(m, 19611248)
	a = m.M
	if ao != 0 {
		f = ao
		goto Q
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto R
}
func Fn6573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, h, l, ab, b, i, c, H, ac, aV, w, aW, aX, aY, ad, aZ int32
	var a0, ae, a1, af, a2, ag, ah, a3, ai, a4, aj, ak, al, I, x, am int32
	var an, J, ao, j, a5, a6, y, ap, K, aq, ar, a7, a8, L, z, N int32
	var f, k, as, O, at, au, av, a9, aw, ba, ax, P, bb, ay, bc, az int32
	var bd, be, bf, A, Q, bg, bh, B, bi, aA, o, aB, aC, R, S, T int32
	var aD, U, bj, C, V, bk, bl, D, bm, aE, p, aF, d, e, aG, aH int32
	var W int32
	var aI, q, E, bn, bo, bp, n, aJ, g, r, F, aK, X, aL, aM, G float64
	var aN, s, t, aO, aP, Y, aQ, u, v, bq, br, aR, aS, Z, aa float64
	var aT int64
	aU = m.G0
	h = aU - 256
	m.G0 = h
	l = Fn591(m, l1)
	a = m.M
	if l != 0 {
		goto p
	}
	W = 0
g:
	m.G0 = h + 256
	return W
p:
	ab = Fn592(m, l)
	a = m.M
	if ab == 0 {
		goto q
	}
	aI = float64(0)
	b = ab
	i = 32
	c = h
	H = 0
	q = aI
	E = aI
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 19603868 {
		goto s
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b+8)))
	g = bn
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if H < 1 {
		j = 0
		G = g
		goto t
	}
	I = c
	x = 0
	am = H
	r = g
u:
	F = *(*float64)(unsafe.Add(a, uint32(I)))
	an = base.F64_lt(base.F64_abs(r), base.F64_abs(F))
	if an != 0 {
		goto v
	}
	aK = F
w:
	X = base.F64_add(r, F)
	if an != 0 {
		goto x
	}
	aL = r
y:
	aM = base.F64_sub(aK, base.F64_sub(X, aL))
	if base.F64_eq(aM, float64(0)) != 0 {
		J = x
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(c+x<<3))) = aM
	J = x + 1
z:
	ao = am + -1
	if ao != 0 {
		I = I + 8
		x = J
		am = ao
		r = X
		goto u
	}
	j = J
	G = X
t:
	if base.F64_ne(G, float64(0)) != 0 {
		goto A
	}
	N = i
	f = c
	k = j
	s = q
	t = E
i:
	as = Fn592(m, l)
	a = m.M
	if as == 0 {
		goto B
	}
	b = as
	i = N
	c = f
	H = k
	q = s
	E = t
	goto r
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	if e == h {
		W = d
		goto g
	}
	Fn2582(m, e)
	a = m.M
	W = d
	goto g
f:
	bj = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	if V == bj {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))) = bl + -1
	p = V
k:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = aa
	aF = p
D:
	d = aF
	e = U
	goto a
B:
	P = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if ay == P {
		az = P
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bc
E:
	if az == 0 {
		goto F
	}
	d = P
	e = f
	goto a
q:
	av = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if aw == av {
		ax = av
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = ba
G:
	if ax == 0 {
		goto H
	}
	d = 0
	e = h
	goto a
l:
	O = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		d = O
		e = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		d = O
		e = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = O
	e = c
	goto a
s:
	if ac != 19610276 {
		goto I
	}
	aV = m.G0
	w = aV - 16
	m.G0 = w
	if b != 0 {
		goto J
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	n = float64(-1)
b:
	m.G0 = w + 16
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto e
	}
	ae = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	af = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if af == ae {
		ag = ae
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a2
K:
	if ag != 0 {
		goto l
	}
L:
	g = float64(-1)
	goto e
I:
	aJ = Fn1450(m, b)
	a = m.M
	if base.F64_ne(aJ, float64(-1)) != 0 {
		g = aJ
		goto e
	}
	ah = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if ai == ah {
		aj = ah
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a4
M:
	if aj != 0 {
		goto l
	}
	goto L
J:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&1 == 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aY, 16928100)
		a = m.M
		n = float64(-1)
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(ad)) {
		aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
		n = base.F64_convert_i32_s(aZ * (1 - ad&3))
		goto b
	}
	bo = Fn1840(m, b, w+8)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if !(aT < 1025) {
		a0 = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, a0, 16799542)
		a = m.M
		n = float64(-1)
		goto b
	}
	bp = Fn9437(m, bo, base.I32_wrap_i64(aT))
	a = m.M
	n = bp
	goto b
v:
	aK = r
	goto w
x:
	aL = F
	goto y
A:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto N
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto O
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a6, 16866203)
	a = m.M
	d = a5
	e = c
	goto a
N:
	if i <= j {
		goto P
	}
	L = i
	z = c
m:
	*(*float64)(unsafe.Add(a, uint32(z+j<<3))) = G
	N = L
	f = z
	k = j + 1
	s = q
	t = E
	goto i
O:
	if base.F64_eq(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	aN = q
R:
	N = i
	f = c
	k = 0
	s = aN
	t = base.F64_add(E, g)
	goto i
Q:
	aN = base.F64_add(q, g)
	goto R
P:
	y = i << 1
	if 268435454 < uint32(y) {
		goto c
	}
	if y <= j {
		goto c
	}
	ap = i << 4
	if c != h {
		goto S
	}
	K = Fn2579(m, ap)
	a = m.M
	if K == 0 {
		goto c
	}
	aq = j << 3
	if aq == 0 {
		goto T
	}
	base.MemoryCopy(m, K, h, aq)
T:
	L = y
	z = K
	goto m
c:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a8, 16812778)
	a = m.M
	d = a7
	e = c
	goto a
S:
	ar = Fn2581(m, c, ap)
	a = m.M
	if ar != 0 {
		L = y
		z = ar
		goto m
	}
	goto c
H:
	U = h
	aa = float64(0)
	goto f
F:
	aO = float64(0)
	if base.F64_eq(t, aO) != 0 {
		goto U
	}
	if base.F64_eq(s, s) != 0 {
		goto V
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, be, 16866233)
	a = m.M
	d = bd
	e = f
	goto a
U:
	if k < 1 {
		Z = aO
		goto n
	}
	aC = k<<3 + f
	aP = *(*float64)(unsafe.Add(a, uint32(aC+-8)))
	if k == 1 {
		Z = aP
		goto n
	}
	R = 2 - k
	S = aC + -16
	Y = aP
W:
	T = S + -8
	aD = R + 1
	aQ = *(*float64)(unsafe.Add(a, uint32(S)))
	u = base.F64_add(Y, aQ)
	v = base.F64_sub(aQ, base.F64_sub(u, Y))
	if R == 0 {
		goto X
	}
	if base.F64_eq(v, float64(0)) != 0 {
		R = aD
		S = T
		Y = u
		goto W
	}
X:
	if aD == 1 {
		goto d
	}
	if base.F64_lt(v, float64(0)) == 0 {
		goto Y
	}
	bq = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(bq, float64(0)) != 0 {
		goto Z
	}
Y:
	if base.F64_gt(v, float64(0)) == 0 {
		goto d
	}
	br = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_gt(br, float64(0)) == 0 {
		goto d
	}
Z:
	aR = base.F64_add(v, v)
	aS = base.F64_add(u, aR)
	if base.F64_ne(aR, base.F64_sub(aS, u)) != 0 {
		goto d
	}
	Z = aS
n:
	U = f
	aa = Z
	goto f
V:
	bf = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if Q == bf {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))) = bh + -1
	o = Q
o:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = t
	aB = o
ab:
	d = aB
	e = f
	goto a
aa:
	B = Fn2589(m, 16)
	a = m.M
	if B == 0 {
		bi = Fn4493(m)
		a = m.M
		aB = bi
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19603868
	aA = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aA {
		o = B
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aA + 1
	o = B
	goto o
d:
	U = f
	aa = u
	goto f
C:
	D = Fn2589(m, 16)
	a = m.M
	if D == 0 {
		bm = Fn4493(m)
		a = m.M
		aF = bm
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19603868
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aE {
		p = D
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aE + 1
	p = D
	goto k
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, l, bS, T, p, av, A, B, C, q, aw, bT, bU, d, bV, D int32
	var bW, E, bX, ax, F, bY, U, r, ay, az, aA, aB, V, aC, aD, aE int32
	var W, aF, aG, bZ, w, aH, b0, b1, b2, n, b3, b4, b5, aI, b6, X int32
	var aJ, G, aK, s, aL, b7, b8, e, b9, H, ca, I, cb, aM, J, cc int32
	var Y, t, aN, aO, aP, aQ, Z, aR, aS, aT, aa, aU, aV, cd, x, aW int32
	var ce, cf, cg, o, ch, ci, cj, aX, ck, ab, aY, cl, c, y, cm, K int32
	var cn, L, co, aZ, N, cp, ac, u, a0, a1, a2, a3, ad, a4, a5, a6 int32
	var ae, a7, a8, cq, z, a9, cr, cs, ba, af, ag, ct, O, P, cu, cv int32
	var bb, j, bc, bd, be, bf, bg, ah, bh, cw, bi, cx, ai, cy, cz, cA int32
	var cB, aj, ak, al, g, bj, cC, cD, cE, bk, k, bl, am, bm, bn, cF int32
	var cG, bo, bp, b, bq, cH, an, br, cI, bs, Q, ao, cJ, bt, bu, cK int32
	var h, v, bv, cL, cM, ap, bw, cN, cO, bx, cP, cQ, cR, cS, R, cT int32
	var by, cU, aq, bz, ar, bA, bB, bC, bD, cV, as, bE, bF, cW, cX, cY int32
	var cZ, at, au, c0, S, c1, bG, bH, bI, bJ, bK, c2, bL, c3, i, bM int32
	var bN, f int32
	var bO, bP, bQ int64
	_, _, _, _ = b6, ck, cD, cS
	bR = m.G0
	l = bR - 16
	m.G0 = l
	if l3 == 0 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	T = bS + l2
l:
	p = 0
	av = Fn4625(m, l1, l2, p, l3, 19875964, p, 3, p, p, l+4)
	a = m.M
	if av == p {
		f = p
		goto a
	}
	A = av
	B = T
y:
	C = 0
	if B == C {
		af = C
		ag = C
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	if q != 0 {
		goto z
	}
	G = 0
	aK = B
A:
	s = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if s == 0 {
		aY = 0
		goto m
	}
	aL = 0
	if s == 19619644 {
		ab = aL
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&16 == 0 {
		goto B
	}
	e = Fn3380(m, s, l)
	a = m.M
	if e == 0 {
		goto C
	}
	if e&3 == 0 {
		t = e
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b9 != 0 {
		goto D
	}
	aW = e - e
E:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW == ce {
		ab = e
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cf, 16842662)
	a = m.M
C:
	f = 0
a:
	m.G0 = l + 16
	return f
x:
	if l1 == 0 {
		T = l2
		goto l
	}
	if 4 <= uint32(l2) {
		T = l2
		goto l
	}
	A = l1
	B = l2
	goto y
k:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bj == 19619052 {
		goto o
	}
	cC = Fn2866(m, bj, 19619052)
	a = m.M
	if cC != 0 {
		goto o
	}
	cD = Fn4492(m)
	a = m.M
	bk = 0
F:
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 0
	am = *(*int32)(unsafe.Add(a, uint32(k+84)))
	bm = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if am&4 == bl {
		bp = bm
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+444)))
	cF = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	cG = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = cF + cG
	bp = bm + bo<<2 + (bo+3)&-4 + 4
G:
	b = Fn4589(m, bp, (int32(uint32(am)>>14)&1+base.B2i32(am&24 != bl))<<3)
	a = m.M
	if b == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
H:
	Fn2386(m, b)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if cH&4 == 0 {
		goto p
	}
	Fn2054(m, b, k)
	a = m.M
p:
	if b != 0 {
		goto I
	}
	i = 0
c:
	if al != 0 {
		f = i
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		f = i
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		f = i
		goto a
	}
	Fn2323(m, g)
	a = m.M
	f = i
	goto a
J:
	cy = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if cz&32 != 0 {
		aj = G
		ak = c
		al = ba
		g = y
		goto k
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cB, 16779395)
	a = m.M
	f = cA
	goto a
j:
	ct = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	if P == ct {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79]))) = cv + -1
	Fn2386(m, P)
	a = m.M
	j = P
L:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+3836)))
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = j + -8
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah
	bh = j + -4
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg | cw&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bc
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bc
	bi = bd + 3824
	cx = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	ai = j
M:
	if ai == 0 {
		f = C
		goto a
	}
	aj = af
	ak = ag
	al = 0
	g = ai
	goto k
z:
	aw = 0
	if q == 19619644 {
		X = aw
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&16 == 0 {
		goto N
	}
	d = Fn3380(m, q, l)
	a = m.M
	if d == 0 {
		goto O
	}
	if d&3 == 0 {
		r = d
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bV != 0 {
		goto P
	}
	aH = d - d
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH == b0 {
		X = d
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b1, 16842662)
	a = m.M
O:
	f = 0
	goto a
q:
	aJ = B + -1
	if aJ == 0 {
		af = X
		ag = aw
		goto j
	}
	G = X
	aK = aJ
	goto A
N:
	b2 = m.G0
	n = b2 - 16
	m.G0 = n
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 19619644 {
		goto R
	}
	aI = 16896318
S:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(n))) = 16891114
	b6 = Fn4454(m, b3, 16823403, n)
	a = m.M
	m.G0 = n + 16
	f = 0
	goto a
e:
	aH = w - d
	goto Q
d:
	ay = r + -5
	az = r + -4
T:
	aA = 4
	aB = ay + aA
	V = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = V
		goto T
	}
	aE = aB
	W = V
U:
	aF = 1
	aG = aE + aF
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bZ != 0 {
		aE = aG
		W = W + aF
		goto U
	}
	w = aG
	goto e
P:
	D = d + 1
	if D&3 == 0 {
		r = D
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bW == 0 {
		w = D
		goto e
	}
	E = d + 2
	if E&3 == 0 {
		r = E
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bX == 0 {
		w = E
		goto e
	}
	ax = 3
	F = d + ax
	if F&ax == 0 {
		r = F
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bY == 0 {
		w = F
		goto e
	}
	U = d + 4
	if U&3 != 0 {
		w = U
		goto e
	}
	r = U
	goto d
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	aI = b5
	goto S
r:
	if c == 0 {
		goto s
	}
	if c&3 == 0 {
		u = c
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cm != 0 {
		goto V
	}
	a9 = c - c
W:
	if uint32(a9) < 2 {
		goto s
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cs, 16896121)
	a = m.M
	f = cr
	goto a
m:
	cl = *(*int32)(unsafe.Add(a, uint32(A+8)))
	c = aY
	y = cl
	goto r
n:
	if uint32(aK) < 2 {
		c = ab
		y = aL
		goto r
	}
	aY = ab
	goto m
B:
	cg = m.G0
	o = cg - 16
	m.G0 = o
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 19619644 {
		goto X
	}
	aX = 16896318
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 17027550
	*(*int32)(unsafe.Add(a, uint32(o))) = 16891114
	ck = Fn4454(m, ch, 16823403, o)
	a = m.M
	m.G0 = o + 16
	f = 0
	goto a
g:
	aW = x - e
	goto E
b:
	aN = t + -5
	aO = t + -4
Z:
	aP = 4
	aQ = aN + aP
	Z = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = Z
		goto Z
	}
	aT = aQ
	aa = Z
aa:
	aU = 1
	aV = aT + aU
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cd != 0 {
		aT = aV
		aa = aa + aU
		goto aa
	}
	x = aV
	goto g
D:
	H = e + 1
	if H&3 == 0 {
		t = H
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ca == 0 {
		x = H
		goto g
	}
	I = e + 2
	if I&3 == 0 {
		t = I
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cb == 0 {
		x = I
		goto g
	}
	aM = 3
	J = e + aM
	if J&aM == 0 {
		t = J
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cc == 0 {
		x = J
		goto g
	}
	Y = e + 4
	if Y&3 != 0 {
		x = Y
		goto g
	}
	t = Y
	goto b
X:
	ci = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	aX = cj
	goto Y
s:
	ba = 1
	if y != 19619644 {
		goto ab
	}
	aj = G
	ak = c
	al = ba
	g = 0
	goto k
h:
	a9 = z - c
	goto W
f:
	a0 = u + -5
	a1 = u + -4
ac:
	a2 = 4
	a3 = a0 + a2
	ad = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = ad
		goto ac
	}
	a6 = a3
	ae = ad
ad:
	a7 = 1
	a8 = a6 + a7
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cq != 0 {
		a6 = a8
		ae = ae + a7
		goto ad
	}
	z = a8
	goto h
V:
	K = c + 1
	if K&3 == 0 {
		u = K
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cn == 0 {
		z = K
		goto h
	}
	L = c + 2
	if L&3 == 0 {
		u = L
		goto f
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if co == 0 {
		z = L
		goto h
	}
	aZ = 3
	N = c + aZ
	if N&aZ == 0 {
		u = N
		goto f
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cp == 0 {
		z = N
		goto h
	}
	ac = c + 4
	if ac&3 != 0 {
		z = ac
		goto h
	}
	u = ac
	goto f
ab:
	if y != 0 {
		goto J
	}
	af = G
	ag = c
	goto j
K:
	bb = Fn4588(m, 19611248)
	a = m.M
	if bb != 0 {
		j = bb
		goto L
	}
	Fn1928(m, 19614452)
	a = m.M
	ai = 0
	goto M
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = an
	*(*int32)(unsafe.Add(a, uint32(b+40))) = an
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 35184372088832
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = bO
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bO
	if g == an {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
t:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(b+44))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	bs = 0
	Q = Fn8867(m, aj, 19876008, ak, bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	ao = b + 8
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	if Q != 0 {
		goto ae
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4467(m, cJ, 16929627)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if bt <= 1073741823 {
		goto af
	}
	i = 0
	goto c
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bk = cE
	goto F
ae:
	cK = m.G0
	h = cK - 32
	m.G0 = h
	if Q == 0 {
		goto i
	}
	v = Q
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if bv != 0 {
		v = bv
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v+520)))
	if (cL+-1)&-3 == 0 {
		goto i
	}
	bP = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(v+536))) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[128]))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(v+552))) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(v+544))) = bQ
	ap = Fn9306(m, 16967737)
	a = m.M
	if ap == 0 {
		goto i
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bw
	cN = Fn9523(m, ap, h+28, 10)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[27]))
	if cO != 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bx == ap {
		goto u
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cP == 0 {
		goto ah
	}
u:
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = cQ
i:
	m.G0 = h + 32
	R = *(*int32)(unsafe.Add(a, uint32(ao)))
	if R == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	by = R + 4
	cU = *(*int32)(unsafe.Add(a, uint32(by)))
	if cT != cU {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = b
v:
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = 0
	if aq == bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aq+264))) = bz
	*(*int32)(unsafe.Add(a, uint32(aq+144))) = 2864
ai:
	ar = 19876032
	bA = -1
	bB = -4
aj:
	bC = bA + 1
	bD = bB + 4
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cV != 0 {
		ar = ar + 32
		bA = bC
		bB = bD
		goto aj
	}
	if uint32(bC) < 536870912 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF != 0 {
		goto w
	}
	Fn2323(m, b)
	a = m.M
w:
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	cX = Fn1228(m, cW)
	a = m.M
	i = cX
	goto c
af:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu != 0 {
		i = 0
		goto c
	}
	Fn2323(m, b)
	a = m.M
	i = 0
	goto c
ah:
	if cN == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h+16))) = bQ
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(h))) = 17018675
	cR = *(*int32)(unsafe.Add(a, _consts[84]))
	cS = Fn9489(m, cR, 17037585, h)
	a = m.M
	goto i
am:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[129]))
	if cZ == cY {
		goto an
	}
	at = as
	au = 19876064
ao:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c0 != 0 {
		at = at + 4
		au = au + 32
		goto ao
	}
an:
	S = b + -8
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c1 == 0 {
		goto ap
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	as = Fn2579(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = as
	if as != 0 {
		goto am
	}
	goto al
aq:
	i = b
	goto c
ap:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = S
	bK = b + -4
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | c2&3
	bL = bG + 3824
	c3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = S
	goto aq
}
func Fn6874(m *base.Module, l0 int32) int32 {
	a := m.M
	var aT, i, S, aU, aV, aW, j, T, U, aX, aY, C, V, aZ, a0, a1 int32
	var W, N, O, X, a2, Y, n, P, Z, D, r, h, aa, ab, ac, ad int32
	var E, o, a3, a4, a5, a6, ae, af, ag, ah, ai, aj, F, a7, G, ak int32
	var a8, a9, al, ba, bb, am, bc, bd, be, bf, s, an, ao, bg, H, ap int32
	var bh, bi, aq, bj, bk, ar, bl, bm, bn, bo, t, as, bp, I, at, bq int32
	var br, au, bs, bt, av, bu, bv, bw, bx, u, v, by, aw, ax, ay, bz int32
	var az, Q, bA, f, J, bB, bC, bD, k, bE, aA, aB, w, bF, aC, aD int32
	var bG, g, d, bH, bI, bJ, bK, bL, bM, bN, aE, bO, bP, bQ, bR, e int32
	var bS, K, q, aF, bT, L, x, bU, aG, aH, bV, R, aI, aJ, bW, y int32
	var aK, z, bX, aL, aM, A, bY, aN, aO, B, bZ, aP, aQ, b, b0, b1 int32
	var b2, b3, p, l, b4, aR, aS, c int32
	var b5, b6 int64
	_, _, _, _, _ = aV, be, bn, bw, b1
	aT = m.G0
	i = aT - 32
	m.G0 = i
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S == 19619052 {
		goto p
	}
	aU = Fn2866(m, S, 19619052)
	a = m.M
	if aU != 0 {
		goto p
	}
	aV = Fn4492(m)
	a = m.M
	j = 0
z:
	T = 16932780
	U = Fn9540(m, T)
	a = m.M
	if -1 < U {
		goto A
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aY, 16876201)
	a = m.M
	N = aX
B:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = N
	if N != 0 {
		goto C
	}
	c = -1
a:
	m.G0 = i + 32
	return c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = aW
	goto z
A:
	C = 0
	V = Fn3308(m, T, U, 1, C, C)
	a = m.M
	if V == C {
		W = C
		goto D
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn3312(m, a0, V, aZ)
	a = m.M
	W = a1
D:
	N = W
	goto B
C:
	O = 0
	X = Fn2882(m, O, 19878092, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		c = -1
		goto a
	}
	a2 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[129]))
	if Y == a2 {
		goto q
	}
	n = 19876032
	P = Y
E:
	*(*int32)(unsafe.Add(a, uint32(n+28))) = n
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 2868
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 2869
	Z = n + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = P
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 0
	h = Fn2864(m, 19580476, r)
	a = m.M
	if h == r {
		E = r
		goto c
	}
	Fn2390(m, h)
	a = m.M
	if D == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = D
	ab = Fn3490(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ab
	if ab != 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		E = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		E = r
		goto c
	}
	Fn2323(m, h)
	a = m.M
	o = 0
G:
	if o != 0 {
		goto H
	}
	c = -1
	goto a
q:
	aj = 0
	F = Fn4508(m, 16838800, aj, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	if F != 0 {
		goto I
	}
	c = -1
	goto a
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+132)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	a6 = Fn1998(m, a4, a5, o, 0, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto s
	}
	Fn2323(m, o)
	a = m.M
s:
	ag = -1
	if a6 <= ag {
		c = ag
		goto a
	}
	ah = n + 32
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 0 {
		n = ah
		P = ai
		goto E
	}
	goto q
c:
	o = E
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 0
	E = h
	goto c
I:
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ak == 19619052 {
		goto t
	}
	a8 = Fn2866(m, ak, 19619052)
	a = m.M
	if a8 != 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, a9, 16899825)
	a = m.M
	s = -1
d:
	m.G0 = G + 16
	if !(0 <= s) {
		c = -1
		goto a
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(j+an)))
	bg = m.G0
	H = bg - 16
	m.G0 = H
	ap = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	if ap == 19619052 {
		goto u
	}
	bh = Fn2866(m, ap, 19619052)
	a = m.M
	if bh != 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bi, 16899825)
	a = m.M
	t = -1
e:
	m.G0 = H + 16
	if 0 <= t {
		goto J
	}
	c = -1
	goto a
t:
	if F != 0 {
		goto K
	}
	al = -1
	ba = Fn4469(m)
	a = m.M
	if ba != 0 {
		s = al
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bb, 16965334)
	a = m.M
	s = al
	goto d
K:
	am = Fn2277(m, l0)
	a = m.M
	if am == 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[5]))
		bd = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(G))) = bd
		be = Fn4454(m, bc, 16940840, G)
		a = m.M
		s = -1
		goto d
	}
	bf = Fn2031(m, am, 16838532, F)
	a = m.M
	s = bf
	goto d
J:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = m.G0
	I = bp - 16
	m.G0 = I
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if at == 19619052 {
		goto v
	}
	bq = Fn2866(m, at, 19619052)
	a = m.M
	if bq != 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, br, 16899825)
	a = m.M
	u = -1
f:
	m.G0 = I + 16
	if 0 <= u {
		goto L
	}
	c = -1
	goto a
u:
	if ao != 0 {
		goto M
	}
	aq = -1
	bj = Fn4469(m)
	a = m.M
	if bj != 0 {
		t = aq
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bk, 16965334)
	a = m.M
	t = aq
	goto e
M:
	ar = Fn2277(m, l0)
	a = m.M
	if ar == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[5]))
		bm = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(H))) = bm
		bn = Fn4454(m, bl, 16940840, H)
		a = m.M
		t = -1
		goto e
	}
	bo = Fn2031(m, ar, 16838818, ao)
	a = m.M
	t = bo
	goto e
L:
	v = Fn3310(m, 16983939)
	a = m.M
	by = Fn5134(m, l0, 16964087, v)
	a = m.M
	if v == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto h
	}
	Fn2323(m, v)
	a = m.M
h:
	if 0 <= by {
		goto N
	}
	c = -1
	goto a
v:
	if as != 0 {
		goto O
	}
	au = -1
	bs = Fn4469(m)
	a = m.M
	if bs != 0 {
		u = au
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bt, 16965334)
	a = m.M
	u = au
	goto f
O:
	av = Fn2277(m, l0)
	a = m.M
	if av == 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[5]))
		bv = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(I))) = bv
		bw = Fn4454(m, bu, 16940840, I)
		a = m.M
		u = -1
		goto f
	}
	bx = Fn2031(m, av, 16894399, as)
	a = m.M
	u = bx
	goto f
N:
	ay = i + 20
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 38654705666
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b5
	az = 17010718
	Q = 0
	bA = m.G0
	f = bA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	J = Fn5126(m, az, Q)
	a = m.M
	if J < Q {
		k = Q
		goto i
	}
	if J != 0 {
		goto P
	}
	k = 19619644
i:
	m.G0 = f + 16
	bE = Fn5134(m, l0, 16851866, k)
	a = m.M
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if !(0 <= bE) {
		c = -1
		goto a
	}
	w = Fn3310(m, 16980467)
	a = m.M
	bF = Fn5134(m, l0, 16880513, w)
	a = m.M
	if w == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto k
	}
	Fn2323(m, w)
	a = m.M
k:
	if 0 <= bF {
		goto Q
	}
	c = -1
	goto a
P:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bB
	if J == 1 {
		bC = Fn5127(m, f+8, f+4)
		a = m.M
		k = bC
		goto i
	}
	bD = Fn5128(m, f+8, f+4, 0, J)
	a = m.M
	k = bD
	goto i
Q:
	bG = Fn6877(m, l0)
	a = m.M
	if !(0 <= bG) {
		c = -1
		goto a
	}
	g = -1
	d = Fn6881(m, l0, 16869560)
	a = m.M
	if d == 0 {
		e = g
		goto b
	}
	bH = Fn5139(m, d, 16943370, 16990907)
	a = m.M
	if bH < 0 {
		e = g
		goto b
	}
	bI = Fn5138(m, d, 16944469, 1)
	a = m.M
	if bI < 0 {
		e = g
		goto b
	}
	bJ = Fn5138(m, d, 16944714, 2)
	a = m.M
	if bJ < 0 {
		e = g
		goto b
	}
	bK = Fn5138(m, d, 16972987, 3)
	a = m.M
	if bK < 0 {
		e = g
		goto b
	}
	bL = Fn5138(m, d, 16970929, 4)
	a = m.M
	if bL < 0 {
		e = g
		goto b
	}
	bM = Fn5138(m, d, 16971997, 5)
	a = m.M
	if bM < 0 {
		e = g
		goto b
	}
	bN = Fn5138(m, d, 16962434, 6)
	a = m.M
	if bN < 0 {
		e = g
		goto b
	}
	aE = 0
	bO = Fn5138(m, d, 16970553, aE)
	a = m.M
	if bO < aE {
		e = g
		goto b
	}
	bP = Fn5138(m, d, 16948025, 1)
	a = m.M
	if bP < 0 {
		e = g
		goto b
	}
	bQ = Fn5138(m, d, 16963032, 2)
	a = m.M
	if bQ < 0 {
		e = g
		goto b
	}
	bR = Fn5138(m, d, 16955017, 3)
	a = m.M
	e = bR >> 31
b:
	if !(0 <= e) {
		c = -1
		goto a
	}
	bS = m.G0
	K = bS - 16
	m.G0 = K
	q = Fn1692(m, 0)
	a = m.M
	if q != 0 {
		goto R
	}
	y = -1
g:
	m.G0 = K + 16
	if !(0 <= y) {
		c = -1
		goto a
	}
	aK = 0
	z = Fn1784(m, aK)
	a = m.M
	bX = Fn5134(m, l0, 16957663, z)
	a = m.M
	if z == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	Fn2323(m, z)
	a = m.M
l:
	if 0 <= bX {
		goto S
	}
	c = -1
	goto a
R:
	aF = Fn8945(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bT == 0 {
		goto T
	}
	L = aF + 8
U:
	b6 = *(*int64)(unsafe.Add(a, uint32(L+-4)))
	*(*int64)(unsafe.Add(a, uint32(K))) = b6
	x = Fn5125(m, 16873411, K)
	a = m.M
	if x == 0 {
		goto w
	}
	bU = Fn1701(m, q, x)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto x
	}
	Fn2323(m, x)
	a = m.M
x:
	if bU < 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bV != 0 {
		L = L + 12
		goto U
	}
T:
	bW = Fn5135(m, l0, 16818392, q)
	a = m.M
	y = bW
	goto g
w:
	R = -1
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		y = R
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		y = R
		goto g
	}
	Fn2323(m, q)
	a = m.M
	y = R
	goto g
S:
	A = Fn1784(m, 1)
	a = m.M
	bY = Fn5134(m, l0, 16970660, A)
	a = m.M
	if A == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto m
	}
	Fn2323(m, A)
	a = m.M
m:
	if !(0 <= bY) {
		c = -1
		goto a
	}
	B = Fn1784(m, 2)
	a = m.M
	bZ = Fn5134(m, l0, 16954976, B)
	a = m.M
	if B == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto n
	}
	Fn2323(m, B)
	a = m.M
n:
	if !(0 <= bZ) {
		c = -1
		goto a
	}
	b = Fn2579(m, 120)
	a = m.M
	if b == 0 {
		b0 = *(*int32)(unsafe.Add(a, _consts[6]))
		b1 = Fn1228(m, b0)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16983237
	*(*int32)(unsafe.Add(a, uint32(b+116))) = 2870
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 2871
	*(*int32)(unsafe.Add(a, uint32(b+88))) = 2864
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 2872
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2873
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 2874
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 2875
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 2876
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 2877
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 2878
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 2879
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 2880
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2881
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2882
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2883
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 2884
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 2885
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 2886
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 2887
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 2888
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 9
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934712
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 2889
	*(*int32)(unsafe.Add(a, uint32(b+108))) = 2890
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 2891
	*(*int32)(unsafe.Add(a, uint32(b+100))) = 2892
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 2893
	if b != 0 {
		goto V
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, b3, 16840984)
	a = m.M
	l = b2
y:
	if l == 0 {
		Fn2582(m, b)
		a = m.M
		c = -1
		goto a
	}
	b4 = Fn5134(m, l0, 16967112, l)
	a = m.M
	if l == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	c = b4 >> 31
	goto a
V:
	p = Fn4588(m, 19576388)
	a = m.M
	if p == 0 {
		l = 0
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+20))) = 2894
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 16967104
	*(*int32)(unsafe.Add(a, uint32(p+8))) = b
	l = p
	goto y
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ad, ae, af, v, k, aY, aZ, a0, b, ag, l, w, a1, ah, ai, K int32
	var a2, d, n, aj, L, ak, a3, al, am, an, N, f, O, x, ao, y int32
	var z, ap, A, aq, a4, a5, ar, as, P, a6, a7, a8, r, at, Q, g int32
	var R, B, au, C, D, av, E, aw, a9, ba, S, ax, ay, az, T, h int32
	var U, F, aA, G, H, aB, I, aC, bb, bc, aD, aE, V, aF, W, aG int32
	var bd, aH, X, aI, aJ, s, be, Y, aK, Z, aL, bf, aa, aM, i, e int32
	var t, u, J, aN, aO, aP, aQ, o, p, j, q, bg, aR, aS, bh, bi int32
	var aT, ab, aU, bj, aV, aW, aX, bk, ac, bl, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= ad {
		goto k
	}
	ae = l2 + -1
	af = l1 + 4
	v = l7
	k = ad
t:
	switch ae {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3+k<<2)))
	b = a0
l:
	if 127 < uint32(b) {
		goto w
	}
	ag = 65535
	if b == 92 {
		l = ag
		goto d
	}
	if b == 126 {
		l = ag
		goto d
	}
	w = b
g:
	if 1 <= v {
		goto x
	}
	return -1
a:
	return c
k:
	c = 0
	goto a
v:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l3+k<<1))))
	b = aZ
	goto l
u:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l3+k))))
	b = aY
	goto l
m:
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	ac = bk + aW
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bl + aV
	if ac < l5 {
		v = v + aX
		k = ac
		goto t
	}
	goto k
y:
	if 2 <= v {
		goto z
	}
	return -1
d:
	if 62 < uint32((l+-161)&65535) {
		goto y
	}
	w = l
	goto g
w:
	if b == 165 {
		w = 92
		goto g
	}
	if b == 8254 {
		w = 126
		goto g
	}
	if 62 < uint32(b+-65377) {
		l = 65535
		goto d
	}
	l = b + 320
	goto d
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(w)
	ah = 1
	aV = ah
	aW = ah
	aX = -1
	goto m
z:
	ai = 65535
	K = l & ai
	if K == ai {
		goto A
	}
	aN = K
	aO = 1
	aP = 0
	aQ = K + -33
B:
	o = aN
	p = aO
	j = aP + -33
	q = aQ
b:
	bg = *(*int32)(unsafe.Add(a, uint32(l6)))
	aR = j >> 1
	if aR < 31 {
		goto C
	}
	aS = 193
D:
	bh = aS + aR
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l6)))
	aT = 1
	if j&aT != 0 {
		goto E
	}
	ab = q
F:
	if ab < 63 {
		goto G
	}
	aU = 65
H:
	bj = aU + ab
	*(*uint8)(unsafe.Add(a, uint32(bi+aT))) = uint8(bj)
	aV = 2
	aW = p
	aX = -2
	goto m
A:
	if 65535 < uint32(b) {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a2 != 2000 {
		goto n
	}
	d = 1
	if 23642 < b {
		goto J
	}
	if 21533 < b {
		goto K
	}
	if b == 20465 {
		c = d
		goto a
	}
	if b != 21085 {
		goto e
	}
	c = d
	goto a
c:
	t = int32(uint32(e) >> 8)
	u = e & 255
	J = u + -33
	if -1 < base.I32_extend16_s(e) {
		aN = u
		aO = i
		aP = t
		aQ = J
		goto B
	}
	if uint32(e) < 60928 {
		goto L
	}
	o = u
	p = i
	j = t + -135
	q = J
	goto b
I:
	s = 1
	if b&-65536 != 131072 {
		c = s
		goto a
	}
	if b != 134047 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	if be == 2000 {
		c = s
		goto a
	}
M:
	Y = int32(uint32(b)>>5) & 2040
	aK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
	if aK == 0 {
		c = s
		goto a
	}
	Z = b & 255
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[131]))))
	if uint32(Z) < uint32(aL) {
		c = s
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[132]))))
	if uint32(bf) < uint32(Z) {
		c = s
		goto a
	}
	aa = 1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(Z-aL)<<(uint(aa)%32)))))
	if aM == 65535 {
		c = aa
		goto a
	}
	i = aa
	e = aM
	goto c
n:
	n = int32(uint32(b)>>8) << 3
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	if aj == 0 {
		goto f
	}
	L = b & 255
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))))
	if uint32(L) < uint32(ak) {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))))
	if uint32(a3) < uint32(L) {
		goto f
	}
	al = 1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aj+(L-ak)<<(uint(al)%32)))))
	switch am + -65534 {
	case 0:
		goto N
	case 1:
		goto f
	default:
		i = al
		e = am
		goto c
	}
e:
	if b != 39709 {
		goto n
	}
	o = 59
	p = 1
	j = 118
	q = 26
	goto b
J:
	if 30245 < b {
		goto O
	}
	if b == 23643 {
		c = d
		goto a
	}
	if b != 24183 {
		goto e
	}
	c = d
	goto a
K:
	if b == 21534 {
		c = d
		goto a
	}
	if b == 22099 {
		c = d
		goto a
	}
	if b != 23032 {
		goto e
	}
	c = d
	goto a
O:
	if b == 30246 {
		c = d
		goto a
	}
	if b == 32363 {
		c = d
		goto a
	}
	if b == 39708 {
		c = d
		goto a
	}
	goto e
f:
	V = 1
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	if aF == 0 {
		c = V
		goto a
	}
	W = b & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[137]))))
	if uint32(W) < uint32(aG) {
		c = V
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[138]))))
	if uint32(bd) < uint32(W) {
		c = V
		goto a
	}
	aH = 1
	X = int32(*(*int16)(unsafe.Add(a, uint32(aF+(W-aG)<<(uint(aH)%32)))))
	if X < 0 {
		c = aH
		goto a
	}
	aI = X & 255
	aJ = -33
	o = aI
	p = 1
	j = int32(uint32(X)>>8) + aJ
	q = aI + aJ
	goto b
N:
	if 1 < l5-k {
		goto P
	}
	if l8&1 != 0 {
		goto Q
	}
	return -2
P:
	P = k + 1
	switch ae {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3+P<<2)))
	r = a8
o:
	at = 65533
	if 65535 < uint32(r) {
		S = at
		goto p
	}
	Q = b<<16 | r
	g = 23
	R = 0
	B = 46
T:
	au = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[139])))
	if uint32(au) <= uint32(Q) {
		goto U
	}
	if base.B2i32(B == g) == 0 {
		C = g
		D = R
		goto q
	}
	E = B
h:
	aw = E << 3
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	if Q != a9 {
		S = at
		goto p
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+uint32(_consts[140]))))
	S = ba
p:
	ax = S & 65535
	if ax == 65533 {
		goto V
	}
	if r != 0 {
		goto W
	}
	ay = 1
X:
	i = ay
	e = ax
	goto c
Q:
	an = 1
	N = b<<16 | 0
	f = 23
	O = 0
	x = 46
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[139])))
	if uint32(ao) <= uint32(N) {
		goto Z
	}
	if base.B2i32(x == f) == 0 {
		y = f
		z = O
		goto r
	}
	A = x
i:
	aq = A << 3
	a4 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
	if N != a4 {
		ar = 65533
		goto aa
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+uint32(_consts[140]))))
	ar = a5
aa:
	as = ar & 65535
	if as != 65533 {
		i = an
		e = as
		goto c
	}
	c = an
	goto a
ab:
	A = ap
	goto i
r:
	ap = (y + z) >> 1
	if z != y {
		f = ap
		O = z
		x = y
		goto Y
	}
	goto ab
Z:
	if uint32(N) <= uint32(ao) {
		A = f
		goto i
	}
	if O == f {
		A = f
		goto i
	}
	y = x
	z = f
	goto r
S:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+P<<1))))
	r = a7
	goto o
R:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+P))))
	r = a6
	goto o
V:
	az = 1
	T = b<<16 | 0
	h = 23
	U = 0
	F = 46
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[139])))
	if uint32(aA) <= uint32(T) {
		goto ad
	}
	if base.B2i32(F == h) == 0 {
		G = h
		H = U
		goto s
	}
	I = F
j:
	aC = I << 3
	bb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	if T != bb {
		aD = 65533
		goto ae
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[140]))))
	aD = bc
ae:
	aE = aD & 65535
	if aE != 65533 {
		i = az
		e = aE
		goto c
	}
	c = az
	goto a
af:
	E = av
	goto h
q:
	av = (C + D) >> 1
	if D != C {
		g = av
		R = D
		B = C
		goto T
	}
	goto af
U:
	if uint32(Q) <= uint32(au) {
		E = g
		goto h
	}
	if R == g {
		E = g
		goto h
	}
	C = B
	D = g
	goto q
W:
	ay = 2
	goto X
ag:
	I = aB
	goto j
s:
	aB = (G + H) >> 1
	if H != G {
		h = aB
		U = H
		F = G
		goto ac
	}
	goto ag
ad:
	if uint32(T) <= uint32(aA) {
		I = h
		goto j
	}
	if U == h {
		I = h
		goto j
	}
	G = F
	H = h
	goto s
L:
	if 44031 < uint32(e) {
		goto ah
	}
	if t != 168 {
		goto ai
	}
ah:
	o = u
	p = i
	j = t + -73
	q = J
	goto b
ai:
	o = u
	p = i
	j = t + -67
	q = J
	goto b
C:
	aS = 129
	goto D
E:
	ab = o + 61
	goto F
G:
	aU = 64
	goto H
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var W, X, Y, j, k, aJ, aK, aL, b, aM, Z, aN, d, l, aa, B int32
	var ab, aO, ac, ad, ae, C, f, D, o, af, p, q, ag, r, ah, aP int32
	var aQ, ai, aj, E, aR, aS, ak, s, F, G, g, t, al, u, v, am int32
	var w, an, aT, ao, aU, ap, H, h, I, x, aq, y, z, ar, A, as int32
	var aV, aW, at, au, av, J, aw, aX, ax, ay, aY, aZ, az, a0, a1, K int32
	var n, a2, L, aA, N, aB, a3, O, aC, e, i, aD, aE, aF, aG, a4 int32
	var a5, a6, a7, a8, P, Q, R, a9, aH, ba, bb, bc, aI, S, T, U int32
	var bd, V, be, c int32
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= W {
		goto k
	}
	X = l2 + -1
	Y = l1 + 4
	j = l7
	k = W
u:
	switch X {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3+k<<2)))
	b = aL
l:
	if 127 < uint32(b) {
		goto x
	}
	if 1 <= j {
		goto y
	}
	return -1
a:
	return c
k:
	c = 0
	goto a
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l3+k<<1))))
	b = aK
	goto l
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+k))))
	b = aJ
	goto l
e:
	bd = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = bd + T
	*(*int32)(unsafe.Add(a, uint32(l4))) = V
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = be + S
	if V < l5 {
		j = j + U
		k = V
		goto u
	}
	goto k
x:
	if 65535 < uint32(b) {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aN != 2000 {
		goto m
	}
	d = 1
	if 23642 < b {
		goto A
	}
	if 21533 < b {
		goto B
	}
	if b == 20465 {
		c = d
		goto a
	}
	if b != 21085 {
		goto c
	}
	c = d
	goto a
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(b)
	Z = 1
	S = Z
	T = Z
	U = -1
	goto e
n:
	S = 2
	T = aI
	U = -2
	goto e
f:
	if 2 <= j {
		goto C
	}
	return -1
o:
	if 3 <= j {
		goto D
	}
	return -1
b:
	aD = int32(uint32(e&65280) >> 8)
	if -1 < base.I32_extend16_s(e) {
		P = e
		Q = i
		R = aD
		goto f
	}
	aE = e
	aF = i
	aG = aD
	goto o
z:
	n = 1
	if b&-65536 != 131072 {
		c = n
		goto a
	}
	if b != 134047 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a2 == 2000 {
		c = n
		goto a
	}
E:
	L = int32(uint32(b)>>5) & 2040
	aA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	if aA == 0 {
		c = n
		goto a
	}
	N = b & 255
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[131]))))
	if uint32(N) < uint32(aB) {
		c = n
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[132]))))
	if uint32(a3) < uint32(N) {
		c = n
		goto a
	}
	O = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aA+(N-aB)<<(uint(O)%32)))))
	if aC == 65535 {
		c = O
		goto a
	}
	e = aC
	i = O
	goto b
m:
	l = int32(uint32(b)>>8) << 3
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	if aa == 0 {
		goto d
	}
	B = b & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[134]))))
	if uint32(B) < uint32(ab) {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[135]))))
	if uint32(aO) < uint32(B) {
		goto d
	}
	ac = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aa+(B-ab)<<(uint(ac)%32)))))
	switch ad + -65534 {
	case 0:
		goto F
	case 1:
		goto d
	default:
		e = ad
		i = ac
		goto b
	}
c:
	if b != 39709 {
		goto m
	}
	aE = 59
	aF = 1
	aG = 253
	goto o
A:
	if 30245 < b {
		goto G
	}
	if b == 23643 {
		c = d
		goto a
	}
	if b != 24183 {
		goto c
	}
	c = d
	goto a
B:
	if b == 21534 {
		c = d
		goto a
	}
	if b == 22099 {
		c = d
		goto a
	}
	if b != 23032 {
		goto c
	}
	c = d
	goto a
G:
	if b == 30246 {
		c = d
		goto a
	}
	if b == 32363 {
		c = d
		goto a
	}
	if b == 39708 {
		c = d
		goto a
	}
	goto c
d:
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	if av == 0 {
		goto g
	}
	J = b & 255
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[137]))))
	if uint32(J) < uint32(aw) {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))))
	if uint32(aX) < uint32(J) {
		goto g
	}
	ax = 1
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(av+(J-aw)<<(uint(ax)%32)))))
	if ay != 65535 {
		e = ay
		i = ax
		goto b
	}
g:
	if 62 < uint32(b+-65377) {
		goto H
	}
	if 2 <= j {
		goto I
	}
	return -1
F:
	if 1 < l5-k {
		goto J
	}
	if l8&1 != 0 {
		goto K
	}
	return -2
J:
	E = k + 1
	switch X {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+E<<2)))
	if 65535 < uint32(ak) {
		goto p
	}
	s = ak
q:
	F = s + b<<16
	G = 0
	g = 23
	t = 46
N:
	al = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[139])))
	if uint32(al) <= uint32(F) {
		goto O
	}
	if base.B2i32(t == g) == 0 {
		u = G
		v = g
		goto r
	}
	w = t
h:
	an = w << 3
	aT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[139])))
	if F != aT {
		goto p
	}
	if s != 0 {
		goto P
	}
	ao = 1
Q:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[140]))))
	e = aU
	i = ao
	goto b
K:
	ae = 1
	C = b<<16 | 0
	f = 23
	D = 0
	o = 46
R:
	af = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[139])))
	if uint32(af) <= uint32(C) {
		goto S
	}
	if base.B2i32(o == f) == 0 {
		p = f
		q = D
		goto s
	}
	r = o
i:
	ah = r << 3
	aP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	if C != aP {
		ai = 65533
		goto T
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[140]))))
	ai = aQ
T:
	aj = ai & 65535
	if aj != 65533 {
		e = aj
		i = ae
		goto b
	}
	c = ae
	goto a
U:
	r = ag
	goto i
s:
	ag = (p + q) >> 1
	if q != p {
		f = ag
		D = q
		o = p
		goto R
	}
	goto U
S:
	if uint32(C) <= uint32(af) {
		r = f
		goto i
	}
	if D == f {
		r = f
		goto i
	}
	p = o
	q = f
	goto s
p:
	ap = 1
	H = b&65535<<16 | 0
	h = 23
	I = 0
	x = 46
V:
	aq = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[139])))
	if uint32(aq) <= uint32(H) {
		goto W
	}
	if base.B2i32(x == h) == 0 {
		y = h
		z = I
		goto t
	}
	A = x
j:
	as = A << 3
	aV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[139])))
	if H != aV {
		at = 65533
		goto X
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(as)+uint32(_consts[140]))))
	at = aW
X:
	au = at & 65535
	if au != 65533 {
		e = au
		i = ap
		goto b
	}
	c = ap
	goto a
M:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l3+E<<1))))
	s = aS
	goto q
L:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+E))))
	s = aR
	goto q
Y:
	w = am
	goto h
r:
	am = (v + u) >> 1
	if u != v {
		G = u
		g = am
		t = v
		goto N
	}
	goto Y
O:
	if G == g {
		w = g
		goto h
	}
	if uint32(F) <= uint32(al) {
		w = g
		goto h
	}
	u = g
	v = t
	goto r
P:
	ao = 2
	goto Q
Z:
	A = ar
	goto j
t:
	ar = (y + z) >> 1
	if z != y {
		h = ar
		I = z
		x = y
		goto V
	}
	goto Z
W:
	if uint32(H) <= uint32(aq) {
		A = h
		goto j
	}
	if I == h {
		A = h
		goto j
	}
	y = x
	z = h
	goto t
H:
	K = 1
	if b != 65340 {
		goto aa
	}
	P = 64
	Q = K
	R = 33
	goto f
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	aZ = 142
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	az = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a1 = b + 64
	*(*uint8)(unsafe.Add(a, uint32(a0+az))) = uint8(a1)
	aI = az
	goto n
aa:
	if b != 65374 {
		c = K
		goto a
	}
	P = 50
	Q = K
	R = 34
	goto f
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = 143
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(a6+1))) = uint8(aG)
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = aE | 128
	*(*uint8)(unsafe.Add(a, uint32(a7+2))) = uint8(a8)
	S = 3
	T = aF
	U = -3
	goto e
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aH = 128
	ba = R | aH
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = P | aH
	*(*uint8)(unsafe.Add(a, uint32(bb+1))) = uint8(bc)
	aI = Q
	goto n
}
func Fn7693(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, h, B, av, aw, C, ax, ay, az, D, aA, aB, aC, aD, aE, aF int32
	var aG, aH, E, aI, F, G, f, aJ, aK, v, H, aL, e, I, c, J int32
	var aM, K, aN, aO, L, aP, aQ, N, O, aR, aS, P, aT, aU, Q, R int32
	var b, S, T, U, p, V, W, aV, X, w, aW, Y, i, aX, aY, j int32
	var aZ, a0, a1, Z, q, a2, a3, a4, a5, a6, a7, r, aa, ab, ac, ad int32
	var k, x, ae, af, ag, ah, ai, y, l, a8, a9, ba, aj, bb, g, n int32
	var o, ak, al, z, am, an, s, ao, ap, aq, ar, as, A, at, t, u int32
	var d int32
	_, _, _ = aQ, aU, a9
	au = m.G0
	h = au - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != -1 {
		d = B
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if av == 0 {
		goto k
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	C = 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	D = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aG != 0 {
		goto l
	}
	E = 19619644
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = Fn7580(m, aw<<(uint(C)%32)|ax, aF, aE, aD, aC, aB, ay<<(uint(C)%32)|az<<(uint(D)%32)|aA, E, 0, aI)
	a = m.M
	if F != 0 {
		f = F
		goto d
	}
	d = -1
a:
	m.G0 = h + 16
	return d
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if aJ != 0 {
		goto n
	}
	v = 19619644
o:
	H = 16793667
	aL = m.G0
	e = aL - 48
	m.G0 = e
	I = 19619644
	if v == I {
		b = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	c = Fn913(m, v, H, 16963679, e+32)
	a = m.M
	if c != 19619644 {
		goto p
	}
	b = c
b:
	m.G0 = e + 48
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if b != 0 {
		goto q
	}
	d = -1
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		f = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
	f = l0
	goto d
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	E = aH
	goto m
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f+24)))
	v = aK
	goto o
p:
	if c == 0 {
		b = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if J == 19897088 {
		goto r
	}
	aM = Fn2866(m, J, 19897088)
	a = m.M
	if aM == 0 {
		goto s
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K != -1 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aN == 0 {
		goto u
	}
	b = c
	goto b
g:
	Fn2323(m, c)
	a = m.M
	b = 0
	goto b
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	P = 0
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = Fn4454(m, aT, 17024634, e+16)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		b = P
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = P
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = Fn4454(m, aP, 16958723, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		b = L
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		goto g
	}
	b = L
	goto b
t:
	if uint32(K+-1) <= 4294967293 {
		goto h
	}
	b = c
	goto b
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aO < 1 {
		goto h
	}
	b = c
	goto b
q:
	U = l0 + 13
	if b != 19619644 {
		goto v
	}
	p = Fn5202(m, U, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = W
	if W != 0 {
		d = p
		goto a
	}
	t = p
	u = 19619644
e:
	Fn2323(m, u)
	a = m.M
	d = t
	goto a
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	w = aV<<8 | X
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	i = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[141])))
	if uint32(Y) < 3 {
		j = i
		goto c
	}
	if X&3 != 0 {
		j = i
		goto c
	}
	aX = base.I32_rem_u_s(w, int32(100))
	if aX == 0 {
		goto w
	}
	j = i + 1
c:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	Z = aZ*60 + a0*3600 + a1
	q = w + -1
	a2 = base.I32_div_s(q, int32(4))
	a3 = base.I32_div_s(q, int32(-100))
	a4 = base.I32_div_s(q, int32(400))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	r = a5<<8 | a6<<16 | a7
	if uint32(r) < 1000000 {
		k = Z
		x = r
		goto x
	}
	aa = 1000000
	ab = base.I32_div_u_s(r, aa)
	ac = ab*-1000000 + r
	ad = ac >> 31
	k = ab + Z + ad
	x = ad&aa + ac
x:
	ae = a2 + aW + q*365 + a3 + a4 + j
	if uint32(k) < 86400 {
		y = k
		l = ae
		goto y
	}
	af = 86400
	ag = base.I32_div_u_s(k, af)
	ah = ag*-86400 + k
	ai = ah >> 31
	y = ai&af + ah
	l = ag + ae + ai
y:
	if uint32(l+999999999) < 1999999999 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 999999999
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = Fn4454(m, a8, 16935353, h)
	a = m.M
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as <= 1073741823 {
		goto B
	}
	d = -1
	goto a
w:
	aY = base.I32_rem_u_s(w, int32(400))
	if aY != 0 {
		j = i
		goto c
	}
	j = i + 1
	goto c
z:
	if l|x|y != 0 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, _consts[142]))
	if ba == 19897088 {
		n = 19897396
		goto D
	}
C:
	aj = 0
	bb = *(*int32)(unsafe.Add(a, _consts[143]))
	g = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 19897088, aj)
	a = m.M
	if g == aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = x
	*(*int32)(unsafe.Add(a, uint32(g+16))) = y
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l
	*(*int32)(unsafe.Add(a, uint32(g+8))) = -1
	n = g
D:
	o = Fn7590(m, n, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	if o != 0 {
		goto E
	}
	z = -1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		d = z
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an == 0 {
		t = z
		u = b
		goto e
	}
	d = z
	goto a
E:
	s = Fn2347(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto j
	}
	Fn2323(m, o)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = s
		goto a
	}
	t = s
	u = b
	goto e
B:
	A = -1
	at = as + A
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		d = A
		goto a
	}
	t = A
	u = b
	goto e
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, d, X, H, a7, I, a8, t, Y, Z, a9, ba, bb, aa, bc, bd int32
	var be, bf, bg, u, bh, n, ab, bi, v, e, ac, w, ad, ae, af, ag int32
	var ah, bj, c, ai, bk, aj, g, J, bl, K, bm, bn, o, ak, bo, al int32
	var am, L, an, bp, bq, br, bs, ao, ap, aq, p, ar, x, bt, as, bu int32
	var N, O, at, y, z, bv, au, i, av, aw, A, ax, ay, bw, bx, q int32
	var B, az, by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, C, aA, aB int32
	var b, P, bI, Q, bJ, bK, r, aC, bL, aD, aE, R, aF, bM, bN, bO int32
	var bP, aG, aH, aI, aJ, aK, aL, aM, aN, bQ, aO, aP, aQ, bR, aR, aS int32
	var bS, bT, bU, D, h, bV, bW, bX, bY, bZ, l, aT, b0, aU, s, S int32
	var j, E, aV, aW, aX, aY, T, F, aZ, a0, a1, a2, U, G, a3, a4 int32
	var a5, V, W, f int32
	_, _, _, _ = bg, bs, bG, bP
	a6 = m.G0
	d = a6 - 48
	m.G0 = d
	X = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	if uint32(l2) < 2 {
		goto y
	}
	H = 0
	a7 = Fn4626(m, 16896780, l2, H, 1)
	a = m.M
	if a7 == H {
		f = H
		goto a
	}
y:
	if l2 < 1 {
		n = X
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = m.G0
	t = a8 - 16
	m.G0 = t
	if I == 19619644 {
		u = 1
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if Z == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z+132)))
	if a9 == 0 {
		goto q
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = Fn507(m, I, bb)
	a = m.M
	if aa != -1 {
		goto z
	}
	bc = Fn4469(m)
	a = m.M
	if bc != 0 {
		u = ba
		goto h
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aa
	u = 1
h:
	m.G0 = t + 16
	if u != 0 {
		goto A
	}
	f = 0
a:
	m.G0 = d + 48
	return f
p:
	ab = 0
	bi = Fn2340(m, l0, 19718636, d+44)
	a = m.M
	if bi < ab {
		f = ab
		goto a
	}
	v = 0
	e = Fn2328(m, 19573120)
	a = m.M
	if e != 0 {
		goto B
	}
	c = 0
g:
	if c == 0 {
		goto C
	}
	ai = c + 20
i:
	if n < 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n <= bk {
		goto c
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aj != 0 {
		goto E
	}
	A = 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	ax = 16
	ay = d + ax
	bw = 0
	bx = m.G0
	q = bx - ax
	m.G0 = q
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == bw {
		goto F
	}
	k = Fn2349(m, l0, 19719520)
	a = m.M
	if k != 0 {
		goto G
	}
	b = 0
d:
	m.G0 = q + 16
	if b != 0 {
		goto H
	}
	P = 0
	bI = m.G0
	Q = bI - 16
	m.G0 = Q
	bJ = *(*int32)(unsafe.Add(a, _consts[144]))
	bK = Fn4474(m, bJ)
	a = m.M
	if bK == P {
		R = P
		goto r
	}
	r = Fn4477(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aC == 0 {
		goto s
	}
	bL = Fn1789(m, aC, Q+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if bL != 27 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	Fn2323(m, r)
	a = m.M
t:
	R = 1
r:
	m.G0 = Q + 16
	if R != 0 {
		goto i
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if F == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto k
	}
	Fn2323(m, F)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		f = 0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	U = 0
	if a2 == U {
		V = U
		W = c
		goto l
	}
	f = U
	goto a
A:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = bh
	goto p
q:
	bd = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = Fn4454(m, bf, 17024217, t)
	a = m.M
	u = be
	goto h
l:
	Fn2323(m, W)
	a = m.M
	f = V
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if G == 0 {
		f = v
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		f = v
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	a5 = 0
	if a4 != 0 {
		f = a5
		goto a
	}
	V = a5
	W = G
	goto l
B:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ac
	w = Fn770(m, ac, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	if w != 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad <= 1073741823 {
		goto J
	}
	c = 0
	goto g
I:
	af = 16
	ag = w + af
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ag
	*(*int32)(unsafe.Add(a, uint32(e+af))) = ag
	ah = 8
	bj = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = v
	c = e
	goto g
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		c = 0
		goto g
	}
	Fn2323(m, e)
	a = m.M
	c = 0
	goto g
m:
	Fn2323(m, T)
	a = m.M
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if -1 < h {
		goto K
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bW, 16883995)
	a = m.M
	j = bV
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if E == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto n
	}
	Fn2323(m, E)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		f = j
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		f = j
		goto a
	}
	V = j
	W = c
	goto l
E:
	g = Fn903(m, aj, 19674576)
	a = m.M
	if g != 0 {
		goto L
	}
	J = 0
	bl = m.G0
	K = bl - 16
	m.G0 = K
	bm = *(*int32)(unsafe.Add(a, _consts[144]))
	bn = Fn4474(m, bm)
	a = m.M
	if bn == J {
		L = J
		goto u
	}
	o = Fn4477(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if ak == 0 {
		goto v
	}
	bo = Fn1789(m, ak, K+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if bo != 27 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto w
	}
	Fn2323(m, o)
	a = m.M
w:
	L = 1
u:
	m.G0 = K + 16
	if L != 0 {
		goto i
	}
	goto b
L:
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if bp&8 != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[144]))
	bs = Fn4454(m, br, 17023454, d+32)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto b
	}
	T = g
	goto m
v:
	Fn4456(m, o)
	a = m.M
	L = J
	goto u
M:
	aq = 1
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if p < aq {
		i = aq
		goto f
	}
	ar = g + 16
	if -1 < n {
		goto N
	}
	x = 0
O:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+x))))
	if bt != 10 {
		goto P
	}
	i = x + 1
f:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		A = i
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		A = i
		goto j
	}
	Fn2323(m, g)
	a = m.M
	A = i
	goto j
N:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = n - bu
	if p < N {
		goto Q
	}
	O = N
R:
	at = 0
	if at < O {
		goto S
	}
	y = at
T:
	if N < 1 {
		i = y
		goto f
	}
	z = 0
U:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+z))))
	if bv == 10 {
		goto V
	}
	au = z + 1
	if y == au {
		i = y
		goto f
	}
	z = au
	goto U
W:
	i = p
	goto f
P:
	as = x + 1
	if p != as {
		x = as
		goto O
	}
	goto W
Q:
	O = p
	goto R
S:
	y = O
	goto T
V:
	i = z + 1
	goto f
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if bM&8 != 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[144]))
	bP = Fn4454(m, bO, 17023583, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto b
	}
	T = b
	goto m
F:
	az = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if az == 0 {
		goto Y
	}
	by = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if by != 0 {
		b = 0
		goto d
	}
Y:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, B, bA, 16896653)
	a = m.M
	b = bz
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	bB = Fn2373(m, k)
	a = m.M
	if bB != 0 {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = Fn4459(m, B, bF, 16904163, q)
	a = m.M
	C = bE
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		b = C
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		b = C
		goto d
	}
	Fn2323(m, k)
	a = m.M
	b = C
	goto d
Z:
	bH = Fn910(m, B, k, 16866201, ay)
	a = m.M
	C = bH
	goto aa
s:
	Fn4456(m, r)
	a = m.M
	R = P
	goto r
X:
	aI = b + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
ab:
	aM = c + 8
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bQ = Fn674(m, c, aN+aJ)
	a = m.M
	if -1 < bQ {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto b
	}
	T = b
	goto m
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aQ == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	base.MemoryCopy(m, bR+aN, b+16, aQ)
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto x
	}
	Fn2323(m, b)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bT+-1))))
	if bU != 10 {
		goto i
	}
	goto c
K:
	if D == 0 {
		goto ae
	}
	if h == 1 {
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		j = bX*24 + 19690980
		goto e
	}
ae:
	if h == 0 {
		j = 19690960
		goto e
	}
	if !(uint32(h) < 2147483631) {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bZ, 16905618)
		a = m.M
		j = bY
		goto e
	}
	l = Fn2589(m, h+17)
	a = m.M
	if l == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19575216
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aT + 1
ag:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = h
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h+16))) = uint8(b0)
	s = l
ah:
	if D == 0 {
		S = s
		goto o
	}
	if h == 0 {
		S = s
		goto o
	}
	base.MemoryCopy(m, s+16, D, h)
	j = s
	goto e
o:
	j = S
	goto e
af:
	aU = Fn4493(m)
	a = m.M
	if aU != 0 {
		s = aU
		goto ah
	}
	S = 0
	goto o
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, bB, an, bC, bD, ao, bE, bF, r, S, ap, aq, s, ar, bG, bH int32
	var bI, T, bJ, F, t, bK, as, at, U, au, d, bL, G, H, bM, bN int32
	var u, bO, av, I, aw, ax, j, bP, ay, az, V, W, aA, v, aB, k int32
	var w, bQ, bR, bS, l, bT, bU, bV, bW, bX, bY, bZ, aC, aD, aE, b0 int32
	var b1, aF, aG, b2, aH, X, b3, Y, b4, b5, b6, Z, b7, b8, aI, b9 int32
	var aa, ca, n, cb, aJ, aK, ab, cc, aL, ac, cd, ce, x, ad, cf, aM int32
	var aN, aO, cg, c, aP, aQ, ch, ci, cj, f, g, y, aR, aS, ck, z int32
	var aT, aU, aV, aW, cl, aX, aY, cm, cn, co, aZ, a0, J, ae, cp, a1 int32
	var a2, e, o, a3, cq, cr, cs, a4, K, ct, A, B, cu, cv, cw, i int32
	var a5, a6, af, a7, a8, b, cx, L, N, cy, cz, C, cA, a9, O, ba int32
	var bb, p, cB, bc, bd, ag, ah, be, D, q, bf, ai, P, cC, bg, aj int32
	var bh, cD, bi, bj, bk, cE, cF, cG, bl, bm, bn, bo, bp, bq, ak, br int64
	var cH, cI, bs, al, cJ, bt, cK, bu, cL, bv, bw, cM, Q, E, R, am int64
	var h, bx, by, bz, cN int64
	_, _, _, _, _, _, _, _, _ = bO, bP, bX, b0, b7, co, cA, cB, cC
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < bA {
		goto v
	}
	bB = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bC == bB {
		goto w
	}
	Fn4467(m, an, 16930740)
	a = m.M
	return 0
v:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bD == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bE == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	s = int32(uint32(bF) >> 31)
h:
	ar = 0
	if s < ar {
		aj = ar
		goto m
	}
	if s == 0 {
		goto z
	}
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bG == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bh == -1 {
		goto i
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(bh-cD) == 0 {
		goto i
	}
	F = l0 + 20
A:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bi != -1 {
		goto B
	}
	k = 0
	w = F
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	cG = Fn5433(m, 0)
	a = m.M
	bR = Fn5057(m, bQ, cG, 0)
	a = m.M
	if bR != 0 {
		goto C
	}
	bS = m.G0
	l = bS - 32
	m.G0 = l
	bT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bU = Fn5698(m)
	a = m.M
	if bT != bU {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[77]))
	bX = Fn4454(m, bW, 16961528, l)
	a = m.M
	X = bV
n:
	m.G0 = l + 32
	if X == 0 {
		aj = 0
		goto m
	}
C:
	b3 = m.G0
	Y = b3 - 16
	m.G0 = Y
	b4 = *(*int32)(unsafe.Add(a, _consts[145]))
	if b4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if b5 != 0 {
		goto E
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(b6)
E:
	Z = 19666336
	b7 = Fn9331(m, Z)
	a = m.M
	b8 = Fn9332(m, Z, 19551284)
	a = m.M
	if b8 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = Z
o:
	aI = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	m.G0 = Y + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b9 == 0 {
		goto k
	}
	aa = 0
	ca = m.G0
	n = ca - 16
	m.G0 = n
	cb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cb == aa {
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if bl == -1 {
		goto e
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if bm == bl {
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	bo = 0
	aJ = l0 + 64
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if bp < bo {
		goto F
	}
	bq = bp - bn
G:
	ak = bn - bm + bq
	if ak == 0 {
		goto p
	}
	br = 0
	cH = Fn8014(m, l0, br-ak, 1)
	a = m.M
	if br <= cH {
		goto H
	}
	c = 0
a:
	m.G0 = n + 16
	if c == 0 {
		q = aa
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2323(m, c)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if ch == 0 {
		goto I
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cK != -1 {
		goto J
	}
	bu = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ci == 0 {
		Q = bu
		goto l
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if cL == -1 {
		Q = bu
		goto l
	}
J:
	bv = 0
	bw = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if bw < bv {
		Q = bv
		goto l
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	Q = cM - bw
l:
	cj = m.G0
	f = cj - 32
	m.G0 = f
	E = -1
	g = Fn1811(m, Q)
	a = m.M
	if g == 0 {
		h = E
		goto b
	}
	y = Fn1784(m, 1)
	a = m.M
	if y != 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		h = E
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		h = E
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = E
b:
	m.G0 = f + 32
	bx = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = bx
	if h == bx {
		q = aa
		goto d
	}
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = a0
	if a0 != 0 {
		goto k
	}
	Fn2323(m, 19619644)
	a = m.M
k:
	J = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ae = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(ae))) = -1
	cp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a1 = cp - k
	if a1 < 1 {
		b = k
		goto c
	}
	a2 = l0 + 48
	e = k
	o = a1
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if o <= a3 {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = Fn8012(m, l0, cq+e, o)
	a = m.M
	i = cr
N:
	if i == 0 {
		b = e
		goto c
	}
	if i != -2 {
		goto O
	}
	if 0 < e {
		b = e
		goto c
	}
O:
	if -1 < i {
		goto P
	}
	if i != -2 {
		q = 0
		goto d
	}
	a5 = 19619644
	a6 = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < a6 {
		q = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = a6 + 1
	q = a5
d:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bf
	ai = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cC = base.B2i32(P == 1)
	if P == 1 {
		goto Q
	}
	bg = P
R:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	if P == 1 {
		goto S
	}
	Fn5083(m, ai)
	a = m.M
S:
	aj = q
m:
	return aj
w:
	Fn4467(m, an, 16798682)
	a = m.M
	return 0
z:
	T = l0 + 20
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ != 0 {
		F = T
		goto A
	}
	k = 0
	w = T
	goto j
y:
	r = Fn2349(m, ao, 19708364)
	a = m.M
	if r == 0 {
		return 0
	}
	S = Fn2345(m, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		s = S
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		s = S
		goto h
	}
	Fn2323(m, r)
	a = m.M
	s = S
	goto h
i:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bI, 16902189)
	a = m.M
	return bH
B:
	bj = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	bk = bi - bj
	t = base.I32_wrap_i64(bk)
	if !(1 <= t) {
		k = 0
		w = F
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	as = bK + base.I32_wrap_i64(bj)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t < U {
		goto T
	}
	if U == 0 {
		goto U
	}
	base.MemoryCopy(m, at, as, U)
U:
	au = l0 + 56
	cE = *(*int64)(unsafe.Add(a, uint32(au)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(au))) = cE + base.I64_extend_i32_s(d)
	if 1029 < uint32(d+5) {
		goto V
	}
	v = d<<4 + 19674560
f:
	return v
T:
	if t == 0 {
		goto W
	}
	base.MemoryCopy(m, at, as, t)
W:
	aB = l0 + 56
	cF = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = cF + bk&2147483647
	k = t
	w = F
	goto j
V:
	if 2147483646 < uint32(d+1073741823) {
		goto X
	}
	bL = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	if H == bL {
		goto Y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = bN + -1
	Fn2386(m, H)
	a = m.M
	I = H
Z:
	aw = d >> 31
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d ^ aw - aw
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(I+ax))) = int32(uint32(d)>>30)&2 | ax
	v = I
	goto f
X:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto aa
	}
	bP = Fn4493(m)
	a = m.M
	v = 0
	goto f
Y:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		bO = Fn4493(m)
		a = m.M
		v = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	av = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = av + 1
ab:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	I = u
	goto Z
aa:
	ay = d >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = az + 1
ac:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(d)>>30)&2 | 16
	V = j + 12
	W = d ^ ay - ay
ad:
	*(*int32)(unsafe.Add(a, uint32(V))) = W & 1073741823
	aA = int32(uint32(W) >> 30)
	if aA != 0 {
		V = V + 4
		W = aA
		goto ad
	}
	v = j
	goto f
D:
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = Fn5246(m, bY)
	a = m.M
	aC = Fn4657(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bZ == 0 {
		aE = 1
		b0 = Fn5715(m, aD, aE)
		a = m.M
		Fn4658(m, aC)
		a = m.M
		X = aE
		goto n
	}
	b1 = Fn5713(m, aD, 1000000, 0)
	a = m.M
	Fn4658(m, aC)
	a = m.M
	aF = 1
	if b1 == aF {
		X = aF
		goto n
	}
	aG = Fn2336(m, l0)
	a = m.M
	if aG == 0 {
		aH = 16979303
		goto ae
	}
	b2 = Fn3381(m, aG)
	a = m.M
	aH = b2
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	Fn5249(m, 16778512, 16822115, l+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 19619644
	goto a
p:
	ab = l0 + 80
af:
	bs = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	al = *(*int64)(unsafe.Add(a, uint32(ab)))
	if bs <= al {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = Fn8015(m, l0, cc+base.I32_wrap_i64(al), base.I32_wrap_i64(bs-al))
	a = m.M
	switch aL + 2 {
	case 0:
		goto ag
	case 1:
		c = 0
		goto a
	default:
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(ab)))
	bt = cJ + base.I64_extend_i32_u(aL)
	*(*int64)(unsafe.Add(a, uint32(aJ))) = bt
	*(*int64)(unsafe.Add(a, uint32(ab))) = bt
	aO = 0
	cg = Fn7545(m)
	a = m.M
	if aO <= cg {
		goto af
	}
	c = aO
	goto a
F:
	bq = bo
	goto G
H:
	aK = l0 + 64
	cI = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = cI - ak
	goto p
ag:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16880008
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	ce = *(*int32)(unsafe.Add(a, _consts[148]))
	x = Fn909(m, ce, 16852402, n)
	a = m.M
	if x == ac {
		c = ac
		goto a
	}
	ad = 0
	cf = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn4462(m, cf, x)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		c = ad
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		c = ad
		goto a
	}
	Fn2323(m, x)
	a = m.M
	c = ad
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	z = Fn921(m, ck, 19720692, f+16)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto s
	}
	Fn2323(m, y)
	a = m.M
s:
	if z == 0 {
		h = E
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn7886(m, z, cl)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto t
	}
	Fn2323(m, z)
	a = m.M
t:
	am = -1
	if am < R {
		goto ah
	}
	cm = Fn4469(m)
	a = m.M
	if cm != 0 {
		h = am
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	cn = *(*int32)(unsafe.Add(a, _consts[144]))
	co = Fn4454(m, cn, 16922022, f)
	a = m.M
	h = am
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = R
	h = R
	goto b
c:
	if 1029 < uint32(b+5) {
		goto ai
	}
	D = b<<4 + 19674560
g:
	q = D
	goto d
aj:
	b = a7
	goto c
u:
	a7 = af + e
	a8 = o - af
	if 0 < a8 {
		e = a7
		o = a8
		goto L
	}
	goto aj
M:
	if l2 == 0 {
		goto ak
	}
	if e != 0 {
		b = e
		goto c
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if cs != 0 {
		goto al
	}
	K = 0
am:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	A = Fn8012(m, l0, ct+K, a3-K)
	a = m.M
	if A < 1 {
		i = A
		goto N
	}
	bz = base.I64_extend_i32_s(A + K)
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = bz
	*(*int64)(unsafe.Add(a, uint32(ae))) = bz
	if uint32(A) < uint32(o) {
		goto an
	}
	B = o
ao:
	if B == 0 {
		goto ap
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, cu+e, cv+cw, B)
ap:
	cN = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = cN + base.I64_extend_i32_u(B)
	af = B
	goto u
al:
	by = *(*int64)(unsafe.Add(a, uint32(ae)))
	if by == -1 {
		goto aq
	}
	a4 = base.I32_wrap_i64(by)
ar:
	K = a4
	goto am
aq:
	a4 = 0
	goto ar
an:
	B = A
	goto ao
P:
	if l2 == 0 {
		af = i
		goto u
	}
	b = i + e
	goto c
ai:
	if 2147483646 < uint32(b+1073741823) {
		goto as
	}
	cx = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	if N == cx {
		goto at
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23]))) = cz + -1
	Fn2386(m, N)
	a = m.M
	O = N
au:
	ba = b >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = b ^ ba - ba
	bb = 8
	*(*int32)(unsafe.Add(a, uint32(O+bb))) = int32(uint32(b)>>30)&2 | bb
	D = O
	goto g
as:
	p = Fn2589(m, 20)
	a = m.M
	if p != 0 {
		goto av
	}
	cB = Fn4493(m)
	a = m.M
	D = 0
	goto g
at:
	C = Fn2589(m, 16)
	a = m.M
	if C == 0 {
		cA = Fn4493(m)
		a = m.M
		D = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19610276
	a9 = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = a9 + 1
aw:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	O = C
	goto au
av:
	bc = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	bd = *(*int32)(unsafe.Add(a, _consts[81]))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = bd + 1
ax:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = int32(uint32(b)>>30)&2 | 16
	ag = p + 12
	ah = b ^ bc - bc
ay:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah & 1073741823
	be = int32(uint32(ah) >> 30)
	if be != 0 {
		ag = ag + 4
		ah = be
		goto ay
	}
	D = p
	goto g
Q:
	bg = bf
	goto R
}
func Fn8502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, b, J, aV, aW, aX, aY, K, aZ, i, L, a0, a1, a2, a3, a4 int32
	var a5, N, O, a6, a7, P, c, Q, R, a8, S, a9, ba, T, bb, bc int32
	var bd, be, r, j, bf, bg, bh, bi, s, U, V, h, W, X, g, Y int32
	var Z, bj, bk, bl, bm, t, u, aa, ab, v, ac, ad, bn, ae, af, k int32
	var ag, ah, bo, ai, d, bp, l, n, bq, br, aj, e, ak, al, am, an int32
	var ao, w, ap, bs, aq, bt, x, bu, bv, bw, y, o, ar, as, at, au int32
	var z, av, bx, aw, by, ax, A, ay, bz, p, B, C, az, aA, D, aB int32
	var aC, E, F, aD, aE, aF, aG, G, bA, aH, aI, aJ, H, bB, aK, aL int32
	var aM, q, bC, aN, aO, I, aP, aQ, aR, bD, bE, bF, aS, aT, f int32
	aU = m.G0
	b = aU - 32
	m.G0 = b
	J = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&J != 0 {
		goto l
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aY, 16890555)
	a = m.M
	f = aX
a:
	m.G0 = b + 32
	return f
l:
	K = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	aZ = m.G0
	i = aZ - K
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	L = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&L != 0 {
		goto m
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a3, 16900702)
	a = m.M
	N = a2
n:
	m.G0 = i + 16
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto o
	}
	P = 0
p:
	if P == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if a8&Q == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == 19619644 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+87))))
	if ba&32 == 0 {
		goto b
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == 19619644 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&32 != 0 {
		goto f
	}
b:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, be, 16890555)
	a = m.M
	f = bd
	goto a
f:
	r = 0
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == r {
		k = r
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+j<<2+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bf != bg {
		goto r
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bi, 16924493)
	a = m.M
	f = bh
	goto a
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a5 = Fn4600(m, l1, l1+16, a4, 16963326, i+12, 0)
	a = m.M
	N = a5
	goto n
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+64)))
	P = base.B2i32(a7 != 0)
	goto p
c:
	if R == 19637168 {
		goto s
	}
	ag = Fn590(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	ai = ag
t:
	if ai != 0 {
		goto g
	}
	f = 0
	goto a
r:
	s = j + -1
	if s < 1 {
		k = r
		goto c
	}
	U = 3
	V = s & U
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	W = 0
	if uint32(j+-2) < uint32(U) {
		aa = W
		ab = W
		goto u
	}
	X = 0
	g = c + 28
	Y = X
	Z = X
v:
	bj = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	bl = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Y + base.B2i32(bj == h) + base.B2i32(bk == h) + base.B2i32(bl == h) + base.B2i32(bm == h)
	u = Z + 4
	if s&2147483644 != u {
		g = g + 16
		Y = t
		Z = u
		goto v
	}
	if V == 0 {
		k = t
		goto c
	}
	aa = t
	ab = u
u:
	v = ab<<2 + c + 16
	ac = aa
	ad = V
w:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = ac + base.B2i32(bn == h)
	af = ad + -1
	if af != 0 {
		v = v + 4
		ac = ae
		ad = af
		goto w
	}
	k = ae
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 19619644 {
		goto x
	}
	bp = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	if n == bp {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = br + -1
	Fn2386(m, n)
	a = m.M
	e = n
z:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = e + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	ap = e + -4
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | bs&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak
	aq = al + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	x = e
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	p = x
d:
	if p != 0 {
		goto B
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		f = B
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		f = B
		goto a
	}
	Fn2323(m, C)
	a = m.M
	f = B
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = bo
	goto t
x:
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bu == 19611248 {
		goto C
	}
	if d == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&32 != 0 {
		goto E
	}
D:
	Fn4503(m, 16937485, 4552)
	a = m.M
	A = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	p = A
	goto d
y:
	aj = Fn4588(m, 19611248)
	a = m.M
	if aj != 0 {
		e = aj
		goto z
	}
	Fn1928(m, 19614452)
	a = m.M
	x = 0
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = bz
	goto d
E:
	y = 0
	o = Fn2003(m, d, y)
	a = m.M
	if o == y {
		ax = y
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = o + -8
	*(*int32)(unsafe.Add(a, uint32(au))) = z
	av = o + -4
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | bx&3
	aw = ar + 3824
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = z
	ax = o
G:
	A = ax
	goto F
B:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D != 19619644 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
h:
	aC = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aC))) = F
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aF
	if aF != 0 {
		goto i
	}
	Fn2323(m, E)
	a = m.M
i:
	aG = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(aG)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bA
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aI
	if aI != 0 {
		goto j
	}
	Fn2323(m, G)
	a = m.M
j:
	aJ = l0 + 16
	H = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bB
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
	if aL != 0 {
		goto k
	}
	Fn2323(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = k
	aM = l0 + 20
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC
	if q == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	I = 0
	aP = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+85))))
	if bD&aP == I {
		aS = I
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(aQ+bE)))
	aS = bF
J:
	if aS != 0 {
		goto K
	}
	aT = I
L:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = aT
	f = 19619644
	goto a
H:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
	goto h
K:
	aT = 4265
	goto L
}
func Fn8658(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, co, al, am, f, cp, an, ao, g, cq, ap, aq, h, cr, ar int32
	var as, i, cs, at, au, j, ct, av, aw, k, cu, ax, ay, az, l, cv int32
	var aA, aB, aC, n, cw, aD, aE, aF, o, cx, aG, aH, p, cy, aI, aJ int32
	var q, cz, aK, aL, r, cA, aM, aN, s, cB, aO, aP, t, cC, aQ, aR int32
	var u, cD, aS, aT, v, cE, aU, aV, w, cF, aW, aX, x, cG, aY, aZ int32
	var y, cH, a0, a1, z, cI, a2, a3, A, cJ, a4, a5, B, cK, a6, a7 int32
	var C, cL, a8, a9, D, cM, ba, bb, E, cN, bc, bd, F, cO, be, bf int32
	var G, cP, bg, bh, H, cQ, bi, bj, I, cR, bk, bl, J, cS, bm, bn int32
	var K, cT, bo, bp, L, cU, bq, br, N, cV, bs, bt, O, cW, bu, bv int32
	var P, cX, bw, bx, Q, cY, by, bz, R, cZ, bA, bB, S, c0, bC, bD int32
	var T, c1, bE, bF, U, c2, bG, bH, V, c3, bI, bJ, W, c4, bK, bL int32
	var X, c5, bM, bN, Y, c6, bO, bP, Z, c7, bQ, bR, aa, c8, bS, bT int32
	var bU, ab, bV, bW, bX, ac, bY, bZ, b0, ad, b1, b2, b3, ae, b4, b5 int32
	var b6, af, b7, b8, b9, ag, ca, cb, cc, ah, cd, ce, cf, ai, cg, ch int32
	var ci, aj, cj, ck, cl, ak, c9, cm, cn, d, b int32
	c = -1
	e = Fn1784(m, 16384)
	a = m.M
	co = Fn5134(m, l0, 16957562, e)
	a = m.M
	if e == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = am
			if am != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	if co < 0 {
		b = c
	} else {
		f = Fn1784(m, 8192)
		a = m.M
		cp = Fn5134(m, l0, 16957620, f)
		a = m.M
		if f == 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < an {
			} else {
				ao = an + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = ao
				if ao != 0 {
				} else {
					Fn2323(m, f)
					a = m.M
				}
			}
		}
		if cp < 0 {
			b = c
		} else {
			g = Fn1784(m, 24576)
			a = m.M
			cq = Fn5134(m, l0, 16966667, g)
			a = m.M
			if g == 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < ap {
				} else {
					aq = ap + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = aq
					if aq != 0 {
					} else {
						Fn2323(m, g)
						a = m.M
					}
				}
			}
			if cq < 0 {
				b = c
			} else {
				h = Fn1784(m, 32768)
				a = m.M
				cr = Fn5134(m, l0, 16968462, h)
				a = m.M
				if h == 0 {
				} else {
					ar = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < ar {
					} else {
						as = ar + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = as
						if as != 0 {
						} else {
							Fn2323(m, h)
							a = m.M
						}
					}
				}
				if cr < 0 {
					b = c
				} else {
					i = Fn1784(m, 4096)
					a = m.M
					cs = Fn5134(m, l0, 16963583, i)
					a = m.M
					if i == 0 {
					} else {
						at = *(*int32)(unsafe.Add(a, uint32(i)))
						if 1073741823 < at {
						} else {
							au = at + -1
							*(*int32)(unsafe.Add(a, uint32(i))) = au
							if au != 0 {
							} else {
								Fn2323(m, i)
								a = m.M
							}
						}
					}
					if cs < 0 {
						b = c
					} else {
						j = Fn1784(m, 40960)
						a = m.M
						ct = Fn5134(m, l0, 16966583, j)
						a = m.M
						if j == 0 {
						} else {
							av = *(*int32)(unsafe.Add(a, uint32(j)))
							if 1073741823 < av {
							} else {
								aw = av + -1
								*(*int32)(unsafe.Add(a, uint32(j))) = aw
								if aw != 0 {
								} else {
									Fn2323(m, j)
									a = m.M
								}
							}
						}
						if ct < 0 {
							b = c
						} else {
							k = Fn1784(m, 49152)
							a = m.M
							cu = Fn5134(m, l0, 16966713, k)
							a = m.M
							if k == 0 {
							} else {
								ax = *(*int32)(unsafe.Add(a, uint32(k)))
								if 1073741823 < ax {
								} else {
									ay = ax + -1
									*(*int32)(unsafe.Add(a, uint32(k))) = ay
									if ay != 0 {
									} else {
										Fn2323(m, k)
										a = m.M
									}
								}
							}
							if cu < 0 {
								b = c
							} else {
								az = 0
								l = Fn1784(m, az)
								a = m.M
								cv = Fn5134(m, l0, 16957433, l)
								a = m.M
								if l == az {
								} else {
									aA = *(*int32)(unsafe.Add(a, uint32(l)))
									if 1073741823 < aA {
									} else {
										aB = aA + -1
										*(*int32)(unsafe.Add(a, uint32(l))) = aB
										if aB != 0 {
										} else {
											Fn2323(m, l)
											a = m.M
										}
									}
								}
								if cv < 0 {
									b = c
								} else {
									aC = 0
									n = Fn1784(m, aC)
									a = m.M
									cw = Fn5134(m, l0, 16947880, n)
									a = m.M
									if n == aC {
									} else {
										aD = *(*int32)(unsafe.Add(a, uint32(n)))
										if 1073741823 < aD {
										} else {
											aE = aD + -1
											*(*int32)(unsafe.Add(a, uint32(n))) = aE
											if aE != 0 {
											} else {
												Fn2323(m, n)
												a = m.M
											}
										}
									}
									if cw < 0 {
										b = c
									} else {
										aF = 0
										o = Fn1784(m, aF)
										a = m.M
										cx = Fn5134(m, l0, 16949013, o)
										a = m.M
										if o == aF {
										} else {
											aG = *(*int32)(unsafe.Add(a, uint32(o)))
											if 1073741823 < aG {
											} else {
												aH = aG + -1
												*(*int32)(unsafe.Add(a, uint32(o))) = aH
												if aH != 0 {
												} else {
													Fn2323(m, o)
													a = m.M
												}
											}
										}
										if cx < 0 {
											b = c
										} else {
											p = Fn1784(m, 2048)
											a = m.M
											cy = Fn5134(m, l0, 16972850, p)
											a = m.M
											if p == 0 {
											} else {
												aI = *(*int32)(unsafe.Add(a, uint32(p)))
												if 1073741823 < aI {
												} else {
													aJ = aI + -1
													*(*int32)(unsafe.Add(a, uint32(p))) = aJ
													if aJ != 0 {
													} else {
														Fn2323(m, p)
														a = m.M
													}
												}
											}
											if cy < 0 {
												b = c
											} else {
												q = Fn1784(m, 1024)
												a = m.M
												cz = Fn5134(m, l0, 16972905, q)
												a = m.M
												if q == 0 {
												} else {
													aK = *(*int32)(unsafe.Add(a, uint32(q)))
													if 1073741823 < aK {
													} else {
														aL = aK + -1
														*(*int32)(unsafe.Add(a, uint32(q))) = aL
														if aL != 0 {
														} else {
															Fn2323(m, q)
															a = m.M
														}
													}
												}
												if cz < 0 {
													b = c
												} else {
													r = Fn1784(m, 512)
													a = m.M
													cA = Fn5134(m, l0, 16945001, r)
													a = m.M
													if r == 0 {
													} else {
														aM = *(*int32)(unsafe.Add(a, uint32(r)))
														if 1073741823 < aM {
														} else {
															aN = aM + -1
															*(*int32)(unsafe.Add(a, uint32(r))) = aN
															if aN != 0 {
															} else {
																Fn2323(m, r)
																a = m.M
															}
														}
													}
													if cA < 0 {
														b = c
													} else {
														s = Fn1784(m, 1024)
														a = m.M
														cB = Fn5134(m, l0, 16948692, s)
														a = m.M
														if s == 0 {
														} else {
															aO = *(*int32)(unsafe.Add(a, uint32(s)))
															if 1073741823 < aO {
															} else {
																aP = aO + -1
																*(*int32)(unsafe.Add(a, uint32(s))) = aP
																if aP != 0 {
																} else {
																	Fn2323(m, s)
																	a = m.M
																}
															}
														}
														if cB < 0 {
															b = c
														} else {
															t = Fn1784(m, 256)
															a = m.M
															cC = Fn5134(m, l0, 16973653, t)
															a = m.M
															if t == 0 {
															} else {
																aQ = *(*int32)(unsafe.Add(a, uint32(t)))
																if 1073741823 < aQ {
																} else {
																	aR = aQ + -1
																	*(*int32)(unsafe.Add(a, uint32(t))) = aR
																	if aR != 0 {
																	} else {
																		Fn2323(m, t)
																		a = m.M
																	}
																}
															}
															if cC < 0 {
																b = c
															} else {
																u = Fn1784(m, 128)
																a = m.M
																cD = Fn5134(m, l0, 16970039, u)
																a = m.M
																if u == 0 {
																} else {
																	aS = *(*int32)(unsafe.Add(a, uint32(u)))
																	if 1073741823 < aS {
																	} else {
																		aT = aS + -1
																		*(*int32)(unsafe.Add(a, uint32(u))) = aT
																		if aT != 0 {
																		} else {
																			Fn2323(m, u)
																			a = m.M
																		}
																	}
																}
																if cD < 0 {
																	b = c
																} else {
																	v = Fn1784(m, 64)
																	a = m.M
																	cE = Fn5134(m, l0, 16974245, v)
																	a = m.M
																	if v == 0 {
																	} else {
																		aU = *(*int32)(unsafe.Add(a, uint32(v)))
																		if 1073741823 < aU {
																		} else {
																			aV = aU + -1
																			*(*int32)(unsafe.Add(a, uint32(v))) = aV
																			if aV != 0 {
																			} else {
																				Fn2323(m, v)
																				a = m.M
																			}
																		}
																	}
																	if cE < 0 {
																		b = c
																	} else {
																		w = Fn1784(m, 448)
																		a = m.M
																		cF = Fn5134(m, l0, 16946345, w)
																		a = m.M
																		if w == 0 {
																		} else {
																			aW = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < aW {
																			} else {
																				aX = aW + -1
																				*(*int32)(unsafe.Add(a, uint32(w))) = aX
																				if aX != 0 {
																				} else {
																					Fn2323(m, w)
																					a = m.M
																				}
																			}
																		}
																		if cF < 0 {
																			b = c
																		} else {
																			x = Fn1784(m, 256)
																			a = m.M
																			cG = Fn5134(m, l0, 16957236, x)
																			a = m.M
																			if x == 0 {
																			} else {
																				aY = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < aY {
																				} else {
																					aZ = aY + -1
																					*(*int32)(unsafe.Add(a, uint32(x))) = aZ
																					if aZ != 0 {
																					} else {
																						Fn2323(m, x)
																						a = m.M
																					}
																				}
																			}
																			if cG < 0 {
																				b = c
																			} else {
																				y = Fn1784(m, 128)
																				a = m.M
																				cH = Fn5134(m, l0, 16957228, y)
																				a = m.M
																				if y == 0 {
																				} else {
																					a0 = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < a0 {
																					} else {
																						a1 = a0 + -1
																						*(*int32)(unsafe.Add(a, uint32(y))) = a1
																						if a1 != 0 {
																						} else {
																							Fn2323(m, y)
																							a = m.M
																						}
																					}
																				}
																				if cH < 0 {
																					b = c
																				} else {
																					z = Fn1784(m, 64)
																					a = m.M
																					cI = Fn5134(m, l0, 16957220, z)
																					a = m.M
																					if z == 0 {
																					} else {
																						a2 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < a2 {
																						} else {
																							a3 = a2 + -1
																							*(*int32)(unsafe.Add(a, uint32(z))) = a3
																							if a3 != 0 {
																							} else {
																								Fn2323(m, z)
																								a = m.M
																							}
																						}
																					}
																					if cI < 0 {
																						b = c
																					} else {
																						A = Fn1784(m, 56)
																						a = m.M
																						cJ = Fn5134(m, l0, 16967701, A)
																						a = m.M
																						if A == 0 {
																						} else {
																							a4 = *(*int32)(unsafe.Add(a, uint32(A)))
																							if 1073741823 < a4 {
																							} else {
																								a5 = a4 + -1
																								*(*int32)(unsafe.Add(a, uint32(A))) = a5
																								if a5 != 0 {
																								} else {
																									Fn2323(m, A)
																									a = m.M
																								}
																							}
																						}
																						if cJ < 0 {
																							b = c
																						} else {
																							B = Fn1784(m, 32)
																							a = m.M
																							cK = Fn5134(m, l0, 16962648, B)
																							a = m.M
																							if B == 0 {
																							} else {
																								a6 = *(*int32)(unsafe.Add(a, uint32(B)))
																								if 1073741823 < a6 {
																								} else {
																									a7 = a6 + -1
																									*(*int32)(unsafe.Add(a, uint32(B))) = a7
																									if a7 != 0 {
																									} else {
																										Fn2323(m, B)
																										a = m.M
																									}
																								}
																							}
																							if cK < 0 {
																								b = c
																							} else {
																								C = Fn1784(m, 16)
																								a = m.M
																								cL = Fn5134(m, l0, 16962640, C)
																								a = m.M
																								if C == 0 {
																								} else {
																									a8 = *(*int32)(unsafe.Add(a, uint32(C)))
																									if 1073741823 < a8 {
																									} else {
																										a9 = a8 + -1
																										*(*int32)(unsafe.Add(a, uint32(C))) = a9
																										if a9 != 0 {
																										} else {
																											Fn2323(m, C)
																											a = m.M
																										}
																									}
																								}
																								if cL < 0 {
																									b = c
																								} else {
																									D = Fn1784(m, 8)
																									a = m.M
																									cM = Fn5134(m, l0, 16962632, D)
																									a = m.M
																									if D == 0 {
																									} else {
																										ba = *(*int32)(unsafe.Add(a, uint32(D)))
																										if 1073741823 < ba {
																										} else {
																											bb = ba + -1
																											*(*int32)(unsafe.Add(a, uint32(D))) = bb
																											if bb != 0 {
																											} else {
																												Fn2323(m, D)
																												a = m.M
																											}
																										}
																									}
																									if cM < 0 {
																										b = c
																									} else {
																										E = Fn1784(m, 7)
																										a = m.M
																										cN = Fn5134(m, l0, 16963221, E)
																										a = m.M
																										if E == 0 {
																										} else {
																											bc = *(*int32)(unsafe.Add(a, uint32(E)))
																											if 1073741823 < bc {
																											} else {
																												bd = bc + -1
																												*(*int32)(unsafe.Add(a, uint32(E))) = bd
																												if bd != 0 {
																												} else {
																													Fn2323(m, E)
																													a = m.M
																												}
																											}
																										}
																										if cN < 0 {
																											b = c
																										} else {
																											F = Fn1784(m, 4)
																											a = m.M
																											cO = Fn5134(m, l0, 16967344, F)
																											a = m.M
																											if F == 0 {
																											} else {
																												be = *(*int32)(unsafe.Add(a, uint32(F)))
																												if 1073741823 < be {
																												} else {
																													bf = be + -1
																													*(*int32)(unsafe.Add(a, uint32(F))) = bf
																													if bf != 0 {
																													} else {
																														Fn2323(m, F)
																														a = m.M
																													}
																												}
																											}
																											if cO < 0 {
																												b = c
																											} else {
																												G = Fn1784(m, 2)
																												a = m.M
																												cP = Fn5134(m, l0, 16967336, G)
																												a = m.M
																												if G == 0 {
																												} else {
																													bg = *(*int32)(unsafe.Add(a, uint32(G)))
																													if 1073741823 < bg {
																													} else {
																														bh = bg + -1
																														*(*int32)(unsafe.Add(a, uint32(G))) = bh
																														if bh != 0 {
																														} else {
																															Fn2323(m, G)
																															a = m.M
																														}
																													}
																												}
																												if cP < 0 {
																													b = c
																												} else {
																													H = Fn1784(m, 1)
																													a = m.M
																													cQ = Fn5134(m, l0, 16967328, H)
																													a = m.M
																													if H == 0 {
																													} else {
																														bi = *(*int32)(unsafe.Add(a, uint32(H)))
																														if 1073741823 < bi {
																														} else {
																															bj = bi + -1
																															*(*int32)(unsafe.Add(a, uint32(H))) = bj
																															if bj != 0 {
																															} else {
																																Fn2323(m, H)
																																a = m.M
																															}
																														}
																													}
																													if cQ < 0 {
																														b = c
																													} else {
																														I = Fn1784(m, 65535)
																														a = m.M
																														cR = Fn5134(m, l0, 16971348, I)
																														a = m.M
																														if I == 0 {
																														} else {
																															bk = *(*int32)(unsafe.Add(a, uint32(I)))
																															if 1073741823 < bk {
																															} else {
																																bl = bk + -1
																																*(*int32)(unsafe.Add(a, uint32(I))) = bl
																																if bl != 0 {
																																} else {
																																	Fn2323(m, I)
																																	a = m.M
																																}
																															}
																														}
																														if cR < 0 {
																															b = c
																														} else {
																															J = Fn1784(m, 1)
																															a = m.M
																															cS = Fn5134(m, l0, 16962824, J)
																															a = m.M
																															if J == 0 {
																															} else {
																																bm = *(*int32)(unsafe.Add(a, uint32(J)))
																																if 1073741823 < bm {
																																} else {
																																	bn = bm + -1
																																	*(*int32)(unsafe.Add(a, uint32(J))) = bn
																																	if bn != 0 {
																																	} else {
																																		Fn2323(m, J)
																																		a = m.M
																																	}
																																}
																															}
																															if cS < 0 {
																																b = c
																															} else {
																																K = Fn1784(m, 2)
																																a = m.M
																																cT = Fn5134(m, l0, 16971301, K)
																																a = m.M
																																if K == 0 {
																																} else {
																																	bo = *(*int32)(unsafe.Add(a, uint32(K)))
																																	if 1073741823 < bo {
																																	} else {
																																		bp = bo + -1
																																		*(*int32)(unsafe.Add(a, uint32(K))) = bp
																																		if bp != 0 {
																																		} else {
																																			Fn2323(m, K)
																																			a = m.M
																																		}
																																	}
																																}
																																if cT < 0 {
																																	b = c
																																} else {
																																	L = Fn1784(m, 4)
																																	a = m.M
																																	cU = Fn5134(m, l0, 16972723, L)
																																	a = m.M
																																	if L == 0 {
																																	} else {
																																		bq = *(*int32)(unsafe.Add(a, uint32(L)))
																																		if 1073741823 < bq {
																																		} else {
																																			br = bq + -1
																																			*(*int32)(unsafe.Add(a, uint32(L))) = br
																																			if br != 0 {
																																			} else {
																																				Fn2323(m, L)
																																				a = m.M
																																			}
																																		}
																																	}
																																	if cU < 0 {
																																		b = c
																																	} else {
																																		N = Fn1784(m, 8)
																																		a = m.M
																																		cV = Fn5134(m, l0, 16969720, N)
																																		a = m.M
																																		if N == 0 {
																																		} else {
																																			bs = *(*int32)(unsafe.Add(a, uint32(N)))
																																			if 1073741823 < bs {
																																			} else {
																																				bt = bs + -1
																																				*(*int32)(unsafe.Add(a, uint32(N))) = bt
																																				if bt != 0 {
																																				} else {
																																					Fn2323(m, N)
																																					a = m.M
																																				}
																																			}
																																		}
																																		if cV < 0 {
																																			b = c
																																		} else {
																																			O = Fn1784(m, 16)
																																			a = m.M
																																			cW = Fn5134(m, l0, 16966608, O)
																																			a = m.M
																																			if O == 0 {
																																			} else {
																																				bu = *(*int32)(unsafe.Add(a, uint32(O)))
																																				if 1073741823 < bu {
																																				} else {
																																					bv = bu + -1
																																					*(*int32)(unsafe.Add(a, uint32(O))) = bv
																																					if bv != 0 {
																																					} else {
																																						Fn2323(m, O)
																																						a = m.M
																																					}
																																				}
																																			}
																																			if cW < 0 {
																																				b = c
																																			} else {
																																				P = Fn1784(m, 32)
																																				a = m.M
																																				cX = Fn5134(m, l0, 16973200, P)
																																				a = m.M
																																				if P == 0 {
																																				} else {
																																					bw = *(*int32)(unsafe.Add(a, uint32(P)))
																																					if 1073741823 < bw {
																																					} else {
																																						bx = bw + -1
																																						*(*int32)(unsafe.Add(a, uint32(P))) = bx
																																						if bx != 0 {
																																						} else {
																																							Fn2323(m, P)
																																							a = m.M
																																						}
																																					}
																																				}
																																				if cX < 0 {
																																					b = c
																																				} else {
																																					Q = Fn1784(m, 64)
																																					a = m.M
																																					cY = Fn5134(m, l0, 16973364, Q)
																																					a = m.M
																																					if Q == 0 {
																																					} else {
																																						by = *(*int32)(unsafe.Add(a, uint32(Q)))
																																						if 1073741823 < by {
																																						} else {
																																							bz = by + -1
																																							*(*int32)(unsafe.Add(a, uint32(Q))) = bz
																																							if bz != 0 {
																																							} else {
																																								Fn2323(m, Q)
																																								a = m.M
																																							}
																																						}
																																					}
																																					if cY < 0 {
																																						b = c
																																					} else {
																																						R = Fn1784(m, 128)
																																						a = m.M
																																						cZ = Fn5134(m, l0, 16948707, R)
																																						a = m.M
																																						if R == 0 {
																																						} else {
																																							bA = *(*int32)(unsafe.Add(a, uint32(R)))
																																							if 1073741823 < bA {
																																							} else {
																																								bB = bA + -1
																																								*(*int32)(unsafe.Add(a, uint32(R))) = bB
																																								if bB != 0 {
																																								} else {
																																									Fn2323(m, R)
																																									a = m.M
																																								}
																																							}
																																						}
																																						if cZ < 0 {
																																							b = c
																																						} else {
																																							S = Fn1784(m, 32768)
																																							a = m.M
																																							c0 = Fn5134(m, l0, 16964581, S)
																																							a = m.M
																																							if S == 0 {
																																							} else {
																																								bC = *(*int32)(unsafe.Add(a, uint32(S)))
																																								if 1073741823 < bC {
																																								} else {
																																									bD = bC + -1
																																									*(*int32)(unsafe.Add(a, uint32(S))) = bD
																																									if bD != 0 {
																																									} else {
																																										Fn2323(m, S)
																																										a = m.M
																																									}
																																								}
																																							}
																																							if c0 < 0 {
																																								b = c
																																							} else {
																																								T = Fn1784(m, -65536)
																																								a = m.M
																																								c1 = Fn5134(m, l0, 16971360, T)
																																								a = m.M
																																								if T == 0 {
																																								} else {
																																									bE = *(*int32)(unsafe.Add(a, uint32(T)))
																																									if 1073741823 < bE {
																																									} else {
																																										bF = bE + -1
																																										*(*int32)(unsafe.Add(a, uint32(T))) = bF
																																										if bF != 0 {
																																										} else {
																																											Fn2323(m, T)
																																											a = m.M
																																										}
																																									}
																																								}
																																								if c1 < 0 {
																																									b = c
																																								} else {
																																									U = Fn1784(m, 65536)
																																									a = m.M
																																									c2 = Fn5134(m, l0, 16973047, U)
																																									a = m.M
																																									if U == 0 {
																																									} else {
																																										bG = *(*int32)(unsafe.Add(a, uint32(U)))
																																										if 1073741823 < bG {
																																										} else {
																																											bH = bG + -1
																																											*(*int32)(unsafe.Add(a, uint32(U))) = bH
																																											if bH != 0 {
																																											} else {
																																												Fn2323(m, U)
																																												a = m.M
																																											}
																																										}
																																									}
																																									if c2 < 0 {
																																										b = c
																																									} else {
																																										V = Fn1784(m, 131072)
																																										a = m.M
																																										c3 = Fn5134(m, l0, 16971314, V)
																																										a = m.M
																																										if V == 0 {
																																										} else {
																																											bI = *(*int32)(unsafe.Add(a, uint32(V)))
																																											if 1073741823 < bI {
																																											} else {
																																												bJ = bI + -1
																																												*(*int32)(unsafe.Add(a, uint32(V))) = bJ
																																												if bJ != 0 {
																																												} else {
																																													Fn2323(m, V)
																																													a = m.M
																																												}
																																											}
																																										}
																																										if c3 < 0 {
																																											b = c
																																										} else {
																																											W = Fn1784(m, 262144)
																																											a = m.M
																																											c4 = Fn5134(m, l0, 16972733, W)
																																											a = m.M
																																											if W == 0 {
																																											} else {
																																												bK = *(*int32)(unsafe.Add(a, uint32(W)))
																																												if 1073741823 < bK {
																																												} else {
																																													bL = bK + -1
																																													*(*int32)(unsafe.Add(a, uint32(W))) = bL
																																													if bL != 0 {
																																													} else {
																																														Fn2323(m, W)
																																														a = m.M
																																													}
																																												}
																																											}
																																											if c4 < 0 {
																																												b = c
																																											} else {
																																												X = Fn1784(m, 1048576)
																																												a = m.M
																																												c5 = Fn5134(m, l0, 16966620, X)
																																												a = m.M
																																												if X == 0 {
																																												} else {
																																													bM = *(*int32)(unsafe.Add(a, uint32(X)))
																																													if 1073741823 < bM {
																																													} else {
																																														bN = bM + -1
																																														*(*int32)(unsafe.Add(a, uint32(X))) = bN
																																														if bN != 0 {
																																														} else {
																																															Fn2323(m, X)
																																															a = m.M
																																														}
																																													}
																																												}
																																												if c5 < 0 {
																																													b = c
																																												} else {
																																													Y = Fn1784(m, 2097152)
																																													a = m.M
																																													c6 = Fn5134(m, l0, 16948145, Y)
																																													a = m.M
																																													if Y == 0 {
																																													} else {
																																														bO = *(*int32)(unsafe.Add(a, uint32(Y)))
																																														if 1073741823 < bO {
																																														} else {
																																															bP = bO + -1
																																															*(*int32)(unsafe.Add(a, uint32(Y))) = bP
																																															if bP != 0 {
																																															} else {
																																																Fn2323(m, Y)
																																																a = m.M
																																															}
																																														}
																																													}
																																													if c6 < 0 {
																																														b = c
																																													} else {
																																														Z = Fn1784(m, 8388608)
																																														a = m.M
																																														c7 = Fn5134(m, l0, 16966632, Z)
																																														a = m.M
																																														if Z == 0 {
																																														} else {
																																															bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
																																															if 1073741823 < bQ {
																																															} else {
																																																bR = bQ + -1
																																																*(*int32)(unsafe.Add(a, uint32(Z))) = bR
																																																if bR != 0 {
																																																} else {
																																																	Fn2323(m, Z)
																																																	a = m.M
																																																}
																																															}
																																														}
																																														if c7 < 0 {
																																															b = c
																																														} else {
																																															aa = Fn1784(m, 1073741824)
																																															a = m.M
																																															c8 = Fn5134(m, l0, 16955512, aa)
																																															a = m.M
																																															if aa == 0 {
																																															} else {
																																																bS = *(*int32)(unsafe.Add(a, uint32(aa)))
																																																if 1073741823 < bS {
																																																} else {
																																																	bT = bS + -1
																																																	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
																																																	if bT != 0 {
																																																	} else {
																																																		Fn2323(m, aa)
																																																		a = m.M
																																																	}
																																																}
																																															}
																																															if c8 < 0 {
																																																b = c
																																															} else {
																																																bU = 0
																																																ab = Fn1784(m, bU)
																																																a = m.M
																																																bV = Fn5134(m, l0, 16971659, ab)
																																																a = m.M
																																																if ab == bU {
																																																} else {
																																																	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
																																																	if 1073741823 < bW {
																																																	} else {
																																																		bX = bW + -1
																																																		*(*int32)(unsafe.Add(a, uint32(ab))) = bX
																																																		if bX != 0 {
																																																		} else {
																																																			Fn2323(m, ab)
																																																			a = m.M
																																																		}
																																																	}
																																																}
																																																if bV < 0 {
																																																	d = bV
																																																} else {
																																																	ac = Fn1784(m, 1)
																																																	a = m.M
																																																	bY = Fn5134(m, l0, 16963345, ac)
																																																	a = m.M
																																																	if ac == 0 {
																																																	} else {
																																																		bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
																																																		if 1073741823 < bZ {
																																																		} else {
																																																			b0 = bZ + -1
																																																			*(*int32)(unsafe.Add(a, uint32(ac))) = b0
																																																			if b0 != 0 {
																																																			} else {
																																																				Fn2323(m, ac)
																																																				a = m.M
																																																			}
																																																		}
																																																	}
																																																	if bY < 0 {
																																																		d = bY
																																																	} else {
																																																		ad = Fn1784(m, 2)
																																																		a = m.M
																																																		b1 = Fn5134(m, l0, 16946218, ad)
																																																		a = m.M
																																																		if ad == 0 {
																																																		} else {
																																																			b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
																																																			if 1073741823 < b2 {
																																																			} else {
																																																				b3 = b2 + -1
																																																				*(*int32)(unsafe.Add(a, uint32(ad))) = b3
																																																				if b3 != 0 {
																																																				} else {
																																																					Fn2323(m, ad)
																																																					a = m.M
																																																				}
																																																			}
																																																		}
																																																		if b1 < 0 {
																																																			d = b1
																																																		} else {
																																																			ae = Fn1784(m, 3)
																																																			a = m.M
																																																			b4 = Fn5134(m, l0, 16966599, ae)
																																																			a = m.M
																																																			if ae == 0 {
																																																			} else {
																																																				b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
																																																				if 1073741823 < b5 {
																																																				} else {
																																																					b6 = b5 + -1
																																																					*(*int32)(unsafe.Add(a, uint32(ae))) = b6
																																																					if b6 != 0 {
																																																					} else {
																																																						Fn2323(m, ae)
																																																						a = m.M
																																																					}
																																																				}
																																																			}
																																																			if b4 < 0 {
																																																				d = b4
																																																			} else {
																																																				af = Fn1784(m, 4)
																																																				a = m.M
																																																				b7 = Fn5134(m, l0, 16972843, af)
																																																				a = m.M
																																																				if af == 0 {
																																																				} else {
																																																					b8 = *(*int32)(unsafe.Add(a, uint32(af)))
																																																					if 1073741823 < b8 {
																																																					} else {
																																																						b9 = b8 + -1
																																																						*(*int32)(unsafe.Add(a, uint32(af))) = b9
																																																						if b9 != 0 {
																																																						} else {
																																																							Fn2323(m, af)
																																																							a = m.M
																																																						}
																																																					}
																																																				}
																																																				if b7 < 0 {
																																																					d = b7
																																																				} else {
																																																					ag = Fn1784(m, 5)
																																																					a = m.M
																																																					ca = Fn5134(m, l0, 16972898, ag)
																																																					a = m.M
																																																					if ag == 0 {
																																																					} else {
																																																						cb = *(*int32)(unsafe.Add(a, uint32(ag)))
																																																						if 1073741823 < cb {
																																																						} else {
																																																							cc = cb + -1
																																																							*(*int32)(unsafe.Add(a, uint32(ag))) = cc
																																																							if cc != 0 {
																																																							} else {
																																																								Fn2323(m, ag)
																																																								a = m.M
																																																							}
																																																						}
																																																					}
																																																					if ca < 0 {
																																																						d = ca
																																																					} else {
																																																						ah = Fn1784(m, 6)
																																																						a = m.M
																																																						cd = Fn5134(m, l0, 16969282, ah)
																																																						a = m.M
																																																						if ah == 0 {
																																																						} else {
																																																							ce = *(*int32)(unsafe.Add(a, uint32(ah)))
																																																							if 1073741823 < ce {
																																																							} else {
																																																								cf = ce + -1
																																																								*(*int32)(unsafe.Add(a, uint32(ah))) = cf
																																																								if cf != 0 {
																																																								} else {
																																																									Fn2323(m, ah)
																																																									a = m.M
																																																								}
																																																							}
																																																						}
																																																						if cd < 0 {
																																																							d = cd
																																																						} else {
																																																							ai = Fn1784(m, 7)
																																																							a = m.M
																																																							cg = Fn5134(m, l0, 16970885, ai)
																																																							a = m.M
																																																							if ai == 0 {
																																																							} else {
																																																								ch = *(*int32)(unsafe.Add(a, uint32(ai)))
																																																								if 1073741823 < ch {
																																																								} else {
																																																									ci = ch + -1
																																																									*(*int32)(unsafe.Add(a, uint32(ai))) = ci
																																																									if ci != 0 {
																																																									} else {
																																																										Fn2323(m, ai)
																																																										a = m.M
																																																									}
																																																								}
																																																							}
																																																							if cg < 0 {
																																																								d = cg
																																																							} else {
																																																								aj = Fn1784(m, 8)
																																																								a = m.M
																																																								cj = Fn5134(m, l0, 16970834, aj)
																																																								a = m.M
																																																								if aj == 0 {
																																																								} else {
																																																									ck = *(*int32)(unsafe.Add(a, uint32(aj)))
																																																									if 1073741823 < ck {
																																																									} else {
																																																										cl = ck + -1
																																																										*(*int32)(unsafe.Add(a, uint32(aj))) = cl
																																																										if cl != 0 {
																																																										} else {
																																																											Fn2323(m, aj)
																																																											a = m.M
																																																										}
																																																									}
																																																								}
																																																								if cj < 0 {
																																																									d = cj
																																																								} else {
																																																									ak = Fn1784(m, 9)
																																																									a = m.M
																																																									c9 = Fn5134(m, l0, 16970876, ak)
																																																									a = m.M
																																																									if ak == 0 {
																																																									} else {
																																																										cm = *(*int32)(unsafe.Add(a, uint32(ak)))
																																																										if 1073741823 < cm {
																																																										} else {
																																																											cn = cm + -1
																																																											*(*int32)(unsafe.Add(a, uint32(ak))) = cn
																																																											if cn != 0 {
																																																											} else {
																																																												Fn2323(m, ak)
																																																												a = m.M
																																																											}
																																																										}
																																																									}
																																																									d = c9
																																																								}
																																																							}
																																																						}
																																																					}
																																																				}
																																																			}
																																																		}
																																																	}
																																																}
																																																b = d >> 31
																																															}
																																														}
																																													}
																																												}
																																											}
																																										}
																																									}
																																								}
																																							}
																																						}
																																					}
																																				}
																																			}
																																		}
																																	}
																																}
																															}
																														}
																													}
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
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
func Fn8710(m *base.Module, l0 int32) {
	a := m.M
	var e, a1, D, a2, u, v, a3, E, F, a4, a5, n, a6, a7, i, a8 int32
	var G, b, H, I, J, o, K, L, N, O, P, Q, f, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, a9, ai int32
	var aj, ak, al, p, am, an, ao, ap, aq, ar, g, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, q, c, r int32
	var d, aK, ba, w, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aL, j int32
	var x, aM, bl, aN, aO, aP, aQ, bm, aR, aS, k, y, aT, bn, bo, z int32
	var bp, bq, A, aU, br, B, bs, bt, C, h, bu, bv, l, aV, aW, s int32
	var bw, aX, aY, aZ, t, bx, by, a0 int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	D = a1
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = a2 - (D + u)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(u) < uint32(e+-262+a3) {
		aJ = u
		q = v
		goto f
	}
	E = e - v
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, F, F+e, E)
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = a4 - e
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = a5 - e
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = n
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a6 - e
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(a7) <= uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = n
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = a8 + i<<1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = i & 3
	if H == 0 {
		P = G
		Q = i
		goto i
	}
	I = G
	J = H
j:
	o = I + -2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	L = K - b
	if uint32(K) < uint32(L) {
		goto k
	}
	N = L
l:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(N)
	O = J + -1
	if O != 0 {
		I = o
		J = O
		goto j
	}
	P = o
	Q = i & -4
i:
	if uint32(i+-1) < 3 {
		goto m
	}
	f = P + -8
	R = Q
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	T = S - b
	if uint32(S) < uint32(T) {
		goto o
	}
	U = T
p:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(U)
	V = f + 6
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	X = W - b
	if uint32(W) < uint32(X) {
		goto q
	}
	Y = X
r:
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(Y)
	Z = f + 4
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	ab = aa - b
	if uint32(aa) < uint32(ab) {
		goto s
	}
	ac = ab
t:
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ac)
	ad = f + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = ae - b
	if uint32(ae) < uint32(af) {
		goto u
	}
	ag = af
v:
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(ag)
	ah = R + -4
	if ah != 0 {
		f = f + -8
		R = ah
		goto n
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = a9 + b<<1
	aj = b & 3
	if aj != 0 {
		goto w
	}
	aq = ai
	ar = b
x:
	if uint32(b+-1) < 3 {
		goto y
	}
	g = aq + -8
	as = ar
z:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	au = at - b
	if uint32(at) < uint32(au) {
		goto A
	}
	av = au
B:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	aw = g + 6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ay = ax - b
	if uint32(ax) < uint32(ay) {
		goto C
	}
	az = ay
D:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(az)
	aA = g + 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aC = aB - b
	if uint32(aB) < uint32(aC) {
		goto E
	}
	aD = aC
F:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(aD)
	aE = g + 2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aG = aF - b
	if uint32(aF) < uint32(aG) {
		goto G
	}
	aH = aG
H:
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aH)
	aI = as + -4
	if aI != 0 {
		g = g + -8
		as = aI
		goto z
	}
y:
	aJ = n
	q = v + e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto a
	}
	if uint32(r) < uint32(q) {
		goto I
	}
	d = q
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if q == 0 {
		aL = aK
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = ba + aJ + aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r - d
	if d == 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, w, bb, d)
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	switch bd + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + d
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj + d
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aL = bk
K:
	j = aL + d
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(x+j) < 3 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aN = bl - x
	aO = aM + aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aS = int32(int64(aP<<(uint(aQ)%32))^int64(bm)) & aR
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aS
	k = aN
	y = x
	aT = aS
O:
	if y == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2+k))))
	A = int32(int64(aT<<(uint(aQ)%32))^int64(bq)) & aR
	aU = bp + A<<(uint(z)%32)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(bn+bo&k<<(uint(z)%32)))) = uint16(br)
	B = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(k)
	if 2 < uint32(j+B) {
		k = k + z
		y = B
		aT = A
		goto O
	}
c:
	if 261 < uint32(j) {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		D = j
		goto e
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[149])))
	if uint32(C) <= uint32(h) {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = bu + bv
	if uint32(l) <= uint32(h) {
		goto P
	}
	aV = C - l
	aW = 258
	if uint32(aV) < uint32(aW) {
		goto Q
	}
	s = aW
R:
	if s == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bw+l, int32(0), s)
S:
	a0 = s + l
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[149]))) = a0
d:
	return
k:
	N = 0
	goto l
o:
	U = 0
	goto p
q:
	Y = 0
	goto r
s:
	ac = 0
	goto t
u:
	ag = 0
	goto v
w:
	ak = ai
	al = aj
U:
	p = ak + -2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	an = am - b
	if uint32(am) < uint32(an) {
		goto V
	}
	ao = an
W:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ao)
	ap = al + -1
	if ap != 0 {
		ak = p
		al = ap
		goto U
	}
	aq = p
	ar = b & -4
	goto x
V:
	ao = 0
	goto W
A:
	av = 0
	goto B
C:
	az = 0
	goto D
E:
	aD = 0
	goto F
G:
	aH = 0
	goto H
I:
	d = r
	goto J
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bh = Fn8702(m, bg, w, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bh
	goto b
M:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bf = Fn8699(m, be, w, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	goto b
P:
	aX = l + 258
	if uint32(aX) <= uint32(h) {
		goto d
	}
	aY = aX - h
	aZ = C - h
	if uint32(aY) < uint32(aZ) {
		goto X
	}
	t = aZ
Y:
	if t == 0 {
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, bx+h, int32(0), t)
Z:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[149])))
	a0 = by + t
	goto T
Q:
	s = aV
	goto R
X:
	t = aY
	goto Y
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, ac, o, A, ad, ae, B, C, D, E, i, af, ag, ah, ai int32
	var aj, ak, F, al, G, am, an, ao, ap, j, aq, ar, as, at, p, au int32
	var av, e, f, aw, ax, H, ay, az, aA, aB, q, aC, I, J, aD, aE int32
	var aF, r, d, K, L, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, O, P, aR, aS, aT, s, t, u, g, Q, k, l, v, R, S int32
	var aU, T, w, U, V, aV, n, aW, aX, aY, aZ, x, W, X, h, y int32
	var Y, z, Z, aa, c int32
	ab = m.G0
	b = ab - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ac != 0 {
		goto e
	}
	o = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if A == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ae {
		goto g
	}
	C = l0 + 312
	D = l0 + 308
h:
	E = l0 + 64
	i = l0 + 636
i:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3, b+8, ag)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + F
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, al, G, am-G)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + -1
	if uint32(F) < uint32(ai) {
		goto i
	}
	c = o
a:
	m.G0 = b + 16
	return c
e:
	at = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	p = l2 + at<<1
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = l0 + 456
	f = l0 + 468
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw != 0 {
		goto j
	}
	ax = Fn8878(m, e)
	a = m.M
	if ax == 0 {
		goto k
	}
j:
	H = p + av
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	az = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, H, f, ay)
	a = m.M
	if uint32(aA) < 2 {
		goto m
	}
	aB = Fn8878(m, e)
	a = m.M
	if aB != 0 {
		goto l
	}
k:
	c = 0
	goto a
f:
	j = l0 + 636
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, ar, l2, l3-l2)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as + -1
	c = o
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	C = B + 4
	D = B
	goto h
m:
	q = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if aC == q {
		c = q
		goto a
	}
	I = l0 + 468
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if J != aD {
		r = J
		goto n
	}
	aE = Fn8878(m, e)
	a = m.M
	if aE == 0 {
		c = q
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	r = aF
n:
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(d)
	K = l0 + 472
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == d {
		c = d
		goto a
	}
	N = l0 + 468
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l1, H)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if aK != 0 {
		goto c
	}
	aL = Fn8878(m, e)
	a = m.M
	if aL == 0 {
		c = d
		goto a
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3-aJ<<1, f, aM)
	a = m.M
	if uint32(aO) < 2 {
		goto o
	}
	aP = Fn8878(m, e)
	a = m.M
	if aP != 0 {
		goto c
	}
	c = d
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if aQ == 0 {
		c = d
		goto a
	}
	O = l0 + 468
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if P != aR {
		s = P
		goto p
	}
	aS = Fn8878(m, e)
	a = m.M
	if aS == 0 {
		c = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aT
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = s + 1
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if u == t {
		c = t
		goto a
	}
	g = u
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch Q {
	case 0:
		goto d
	default:
	case 13:
		goto r
	}
	g = g + 1
	goto q
d:
	n = l0 + 636
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, aX, L, u)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + -1
	x = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	W = l0 + 460
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = x
b:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = aa
	*(*int64)(unsafe.Add(a, uint32(l0+464))) = 0
	c = 1
	goto a
r:
	k = g
	l = g
	v = Q
t:
	if v&255 != 13 {
		goto u
	}
	R = 10
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = k + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU == R {
		goto v
	}
	T = S
w:
	w = T
x:
	U = l + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V != 0 {
		k = w
		l = U
		v = V
		goto t
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aV)
	goto d
u:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
	w = k + 1
	goto x
v:
	T = k + 2
	goto w
s:
	if x == 0 {
		goto b
	}
	y = x
	z = X
	h = y
	Y = z
y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = h
	if Z != 0 {
		y = Z
		z = h
		h = y
		Y = z
		goto y
	}
	goto b
	goto b
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, b, X, x, y, Y, Z, aa, z, A, B, ab, d, ac, C, ad int32
	var ae, af, D, E, c, ag, F, ah, ai, aj, n, G, ak, g, al, H int32
	var am, an, ao, o, I, ap, h, aq, e, J, ar, K, L, as, N, p int32
	var at, au, av, O, i, j, q, r, aw, k, P, ax, Q, s, ay, az int32
	var aA, t, f, u, aB, v, aC, R, aD, aE, aF, w, S, aG, aH, T int32
	var aI, U, aJ, aK, aL, V, l int32
	_, _, _, _, _, _, _, _ = Y, ad, ah, am, at, ay, aD, aJ
	W = m.G0
	b = W - 16
	m.G0 = b
	if l1 != l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	l = 1
c:
	m.G0 = b + 16
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	x = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = b + 12
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, l2, b+4, y)
	a = m.M
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa == x {
		goto i
	}
	z = Z
j:
	A = z + -9
	if 23 < uint32(A) {
		e = l1
		goto a
	}
	if int32(1)<<(uint(A)%32)&8388627 == 0 {
		e = l1
		goto a
	}
	B = l1
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	d = B + ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	C = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af == C {
		goto l
	}
	D = ae
m:
	E = D + -9
	if 23 < uint32(E) {
		goto n
	}
	if int32(1)<<(uint(E)%32)&8388627 != 0 {
		B = d
		goto k
	}
n:
	if d != l2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
p:
	J = l0 + 64
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	K = h + ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = l0 + 56
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	N = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	p = b + 12
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, l2, b+4, p)
	a = m.M
	au = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == N {
		goto q
	}
	O = au
r:
	i = O
	j = K
s:
	q = i + -9
	if 30 < uint32(q) {
		goto t
	}
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto u
	}
	if int32(1)<<(uint(q)%32)&1107296256 != 0 {
		goto v
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = j
	l = 0
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
	l = 0
	goto c
i:
	z = -1
	goto j
l:
	D = -1
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	c = d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	F = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == F {
		goto x
	}
	n = ai
y:
	switch n + 1 {
	case 0:
		e = c
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto z
	case 10, 11, 14, 33:
		goto A
	default:
	}
	if n == 61 {
		goto B
	}
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	c = c + ap
	goto w
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h != aq {
		goto p
	}
	e = h
	goto a
f:
	if o != 61 {
		e = g
		goto a
	}
	h = g
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	h = c
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	G = c
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	g = G + ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	al = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	H = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, b+12)
	a = m.M
	an = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao == H {
		goto D
	}
	o = an
E:
	I = o + -9
	if 23 < uint32(I) {
		goto f
	}
	if int32(1)<<(uint(I)%32)&8388627 != 0 {
		G = g
		goto C
	}
	goto f
x:
	n = -1
	goto y
D:
	o = -1
	goto E
q:
	O = -1
	goto r
u:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	T = j + aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	U = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, p)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aL == U {
		goto F
	}
	V = aK
G:
	i = V
	j = T
	goto s
v:
	r = l0 + 64
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	k = j + aw
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	P = l0 + 56
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	s = b + 12
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, b+4, s)
	a = m.M
	az = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA == Q {
		goto H
	}
	t = az
I:
	if t == i {
		S = k
		goto g
	}
	f = t
	u = k
J:
	if 4294967285 < uint32(f+-58) {
		goto b
	}
	if 4294967269 < uint32(f&-33+-91) {
		goto b
	}
	if uint32(f+-45) < 2 {
		goto b
	}
	if f == 95 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	l = 0
	goto c
g:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S + aG
	goto d
H:
	t = -1
	goto I
K:
	S = v
	goto g
b:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	v = u + aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+12, l2, b+4, s)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF == R {
		goto L
	}
	w = aE
M:
	if w != i {
		f = w
		u = v
		goto J
	}
	goto K
L:
	w = -1
	goto M
F:
	V = -1
	goto G
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, f, t, e, k, q, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, l, u, v, c, n, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, i, w, x, y, z, A, B, j, C int32
	var D, E, o, d, ay, az, aA, aB, aC, aD, aE, aF, F, r, aG, g int32
	var G, H, I, J, K, L, N, O, P, h, Q, R, s, aH, aI, S int32
	var p, T, U, b int32
	V = m.G0
	f = V - 16
	m.G0 = f
	t = 1
	e = -1
	k = l2 - l1
	if k < t {
		b = e
		goto a
	}
	q = l0 + 72
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q+W))))
	switch X + -5 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 17, 19:
		l = t
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
j:
	b = 0
a:
	m.G0 = f + 16
	return b
e:
	u = l1 + l
	v = l2 - u
	if v < 1 {
		b = e
		goto a
	}
	c = u
	n = v
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+ak))))
	switch al + -5 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	case 4, 5, 16:
		goto r
	case 10:
		goto s
	case 17, 19, 20, 21, 22:
		p = 1
		goto f
	case 24:
		goto b
	}
	S = c
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	goto j
m:
	if 4 <= uint32(k) {
		goto u
	}
	b = -2
	goto a
l:
	if 3 <= uint32(k) {
		goto v
	}
	b = -2
	goto a
k:
	if k == 1 {
		b = -2
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab == 0 {
		goto c
	}
	l = 2
	goto e
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if af == 0 {
		goto c
	}
	l = 3
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aj == 0 {
		goto c
	}
	l = 4
	goto e
f:
	T = c + p
	U = l2 - T
	if 0 < U {
		c = T
		n = U
		goto n
	}
	b = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto j
w:
	R = 1
	s = c + R
	if l2-s < R {
		b = e
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH != 62 {
		S = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = aI
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	goto j
s:
	H = f + 12
	*(*int32)(unsafe.Add(a, uint32(H))) = 11
	I = 1
	if c-l1 != 3 {
		h = I
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 120 {
		goto x
	}
	K = 0
y:
	L = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	if N == 109 {
		O = K
		goto z
	}
	if N != 77 {
		h = L
		goto d
	}
	O = 1
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if P == 108 {
		goto A
	}
	if P != 76 {
		h = 1
		goto d
	}
	Q = 0
B:
	if Q != 0 {
		goto w
	}
	goto b
r:
	i = 11
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if c-l1 != 3 {
		j = i
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 120 {
		goto C
	}
	x = 0
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if y == 109 {
		z = x
		goto E
	}
	if y != 77 {
		j = i
		goto h
	}
	z = 1
E:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if A == 76 {
		goto b
	}
	if A != 108 {
		j = i
		goto h
	}
	if z != 0 {
		goto b
	}
	B = 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	j = B
h:
	C = 1
	D = c + C
	E = l2 - D
	if E < C {
		b = e
		goto a
	}
	o = E
	d = D
F:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q+ay))))
	switch az {
	case 0, 1, 8:
		goto g
	default:
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 15:
		goto J
	}
	g = d + 1
i:
	G = l2 - g
	if 0 < G {
		o = G
		d = g
		goto F
	}
	b = e
	goto a
q:
	if 4 <= uint32(n) {
		goto K
	}
	b = -2
	goto a
p:
	if 3 <= uint32(n) {
		goto L
	}
	b = -2
	goto a
o:
	if n == 1 {
		b = -2
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ap == 0 {
		goto b
	}
	p = 2
	goto f
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if at == 0 {
		goto b
	}
	p = 3
	goto f
K:
	au = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if ax == 0 {
		goto b
	}
	p = 4
	goto f
C:
	if w != 88 {
		j = i
		goto h
	}
	x = 1
	goto D
J:
	F = 1
	r = d + F
	if l2-r < F {
		b = e
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aG != 62 {
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 2
	b = j
	goto a
I:
	if 4 <= uint32(o) {
		goto M
	}
	b = -2
	goto a
H:
	if 3 <= uint32(o) {
		goto N
	}
	b = -2
	goto a
G:
	if o == 1 {
		b = -2
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aB != 0 {
		goto g
	}
	g = d + 2
	goto i
N:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aD != 0 {
		goto g
	}
	g = d + 3
	goto i
M:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if aF != 0 {
		goto g
	}
	g = d + 4
	goto i
d:
	Q = h
	goto B
x:
	if J != 88 {
		h = I
		goto d
	}
	K = 1
	goto y
A:
	if O != 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 12
	h = 1
	goto d
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, i, g, j, l, U, V, W, X, u, Y, v, w, x, y, h int32
	var o, c, p, Z, aa, ab, ac, z, ad, A, e, B, C, ae, D, E int32
	var af, F, G, f, H, d, q, I, ag, ah, ai, aj, J, n, ak, al int32
	var k, K, L, N, am, O, P, an, Q, R, ao, S, r, s, ap, aq int32
	var ar, t, b int32
	T = m.G0
	i = T - 16
	m.G0 = i
	g = -1
	j = l2 - l1
	if j < 2 {
		b = g
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if l == 0 {
		goto s
	}
	switch l + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto e
	default:
	case 39:
		goto t
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<5|int32(uint32(u)>>3)&28)+uint32(_consts[151])))
	if int32(uint32(Y)>>(uint(u)%32))&1 == 0 {
		goto e
	}
u:
	v = 2
	w = l1 + v
	x = l2 - w
	if x < v {
		b = g
		goto a
	}
	y = l0 + 72
	h = 0
	o = x
v:
	c = l1 + h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	switch p + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		goto h
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto w
	default:
	}
	if p == 0 {
		goto x
	}
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[152]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<5|int32(uint32(z)>>3)&28)+uint32(_consts[151])))
	if int32(uint32(ad)>>(uint(z)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
b:
	b = 0
a:
	m.G0 = i + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto b
y:
	if j != 2 {
		goto e
	}
	b = -2
	goto a
l:
	if 4 <= uint32(j) {
		goto e
	}
	b = -2
	goto a
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 253 < uint32(W) {
		goto e
	}
	goto m
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U+72))))
	switch V + -5 {
	default:
		goto e
	case 1:
		goto y
	case 2:
		goto l
	case 17, 19:
		goto u
	case 24:
		goto m
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	goto b
z:
	L = c + 2
	N = i + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = 11
	if L-l1 != 6 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if am != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 120 {
		goto A
	}
	P = 0
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if an != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if Q == 109 {
		R = P
		goto C
	}
	if Q != 77 {
		goto c
	}
	R = 1
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if ao != 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if S == 108 {
		goto D
	}
	if S != 76 {
		goto c
	}
	r = 0
p:
	if r != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	goto b
h:
	t = c + 2
	goto j
F:
	e = 11
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	if l != 0 {
		f = e
		goto d
	}
	if h != 4 {
		f = e
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 120 {
		goto G
	}
	C = 0
H:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if ae != 0 {
		f = e
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if D == 109 {
		E = C
		goto I
	}
	if D != 77 {
		f = e
		goto d
	}
	E = 1
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if af != 0 {
		f = e
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if F == 76 {
		goto q
	}
	if F != 108 {
		f = e
		goto d
	}
	if E != 0 {
		goto q
	}
	G = 12
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	f = G
d:
	H = j - h + -4
	if H < 2 {
		b = g
		goto a
	}
	d = c + 4
	q = H
J:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch I + -216 {
	case 0, 1, 2, 3:
		goto r
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto K
	default:
	}
	if I != 0 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y+ah))))
	switch ai {
	case 0, 1, 8:
		goto f
	default:
	case 6:
		goto L
	case 7:
		goto r
	case 15:
		goto M
	}
k:
	k = d + 2
g:
	K = l2 - k
	if 1 < K {
		d = k
		q = K
		goto J
	}
	b = g
	goto a
n:
	if 4 <= uint32(o) {
		goto N
	}
	b = -2
	goto a
O:
	if j+-4 != h {
		goto P
	}
	b = -2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
o:
	A = o + -2
	if 1 < A {
		h = h + 2
		o = A
		goto v
	}
	b = g
	goto a
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+aa))))
	switch ab + -5 {
	case 0:
		goto Q
	case 1:
		goto O
	case 2:
		goto n
	default:
		goto h
	case 4, 5, 16:
		goto F
	case 10:
		goto z
	case 17, 19, 20, 21, 22:
		goto o
	case 24:
		goto i
	}
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if uint32(Z) <= 253 {
		goto i
	}
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto b
G:
	if B != 88 {
		f = e
		goto d
	}
	C = 1
	goto H
M:
	J = 2
	n = d + J
	if l2-n < J {
		b = g
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ak != 0 {
		k = n
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if al != 62 {
		k = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 4
	b = f
	goto a
R:
	k = d + 4
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto b
r:
	if 4 <= uint32(q) {
		goto S
	}
	b = -2
	goto a
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 253 < uint32(ag) {
		goto f
	}
	goto k
L:
	if q == 2 {
		b = -2
		goto a
	}
	k = d + 3
	goto g
S:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if aj&252 == 220 {
		goto R
	}
	goto f
E:
	if j-h+-4 < 2 {
		b = g
		goto a
	}
	s = c + 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if ap != 0 {
		t = s
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 62 {
		t = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 6
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = ar
	goto a
c:
	r = 1
	goto p
A:
	if O != 88 {
		goto c
	}
	P = 1
	goto B
D:
	if R != 0 {
		r = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 12
	goto c
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, j, h, k, o, Z, aa, ab, ac, v, w, ad, x, y, z, A int32
	var i, q, c, r, ae, af, ag, ah, B, C, ai, D, f, E, F, aj int32
	var G, H, ak, I, J, g, K, d, s, L, al, am, an, ao, N, p int32
	var ap, aq, l, O, P, Q, R, ar, n, S, T, as, U, V, at, W int32
	var e, X, t, au, av, aw, u, b int32
	Y = m.G0
	j = Y - 16
	m.G0 = j
	h = -1
	k = l2 - l1
	if k < 2 {
		b = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		goto r
	}
	switch o + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto e
	default:
	case 39:
		goto s
	}
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))))
	v = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<5|int32(uint32(w)>>3)&28)+uint32(_consts[151])))
	if int32(uint32(ad)>>(uint(w)%32))&v == 0 {
		goto e
	}
t:
	x = 2
	y = l1 + x
	z = l2 - y
	if z < x {
		b = h
		goto a
	}
	A = l0 + 72
	i = 0
	q = z
u:
	c = l1 + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch r + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		goto h
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto v
	default:
	}
	if r == 0 {
		goto w
	}
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[152]))))
	B = 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<5|int32(uint32(C)>>(uint(B)%32))&28)+uint32(_consts[151])))
	if int32(uint32(ai)>>(uint(C)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
c:
	b = 0
a:
	m.G0 = j + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto c
x:
	if k != 2 {
		goto e
	}
	b = -2
	goto a
l:
	if 4 <= uint32(k) {
		goto e
	}
	b = -2
	goto a
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(ab) {
		goto e
	}
	goto m
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Z+72))))
	switch aa + -5 {
	default:
		goto e
	case 1:
		goto x
	case 2:
		goto l
	case 17, 19:
		goto t
	case 24:
		goto m
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	goto c
y:
	P = c + 2
	Q = j + 12
	*(*int32)(unsafe.Add(a, uint32(Q))) = 11
	R = 1
	if P-l1 != 6 {
		e = R
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ar != 0 {
		e = R
		goto b
	}
	n = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if S != 120 {
		goto z
	}
	T = 0
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if as != 0 {
		e = n
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if U == 109 {
		V = T
		goto B
	}
	if U != 77 {
		e = n
		goto b
	}
	V = 1
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if at != 0 {
		e = n
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if W == 108 {
		goto C
	}
	if W != 76 {
		e = 1
		goto b
	}
	X = 0
D:
	if X != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	goto c
h:
	u = c + 2
	goto j
F:
	f = 11
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	if o != 0 {
		g = f
		goto d
	}
	if i != 4 {
		g = f
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if E != 120 {
		goto G
	}
	F = 0
H:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aj != 0 {
		g = f
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if G == 109 {
		H = F
		goto I
	}
	if G != 77 {
		g = f
		goto d
	}
	H = 1
I:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if ak != 0 {
		g = f
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if I == 76 {
		goto p
	}
	if I != 108 {
		g = f
		goto d
	}
	if H != 0 {
		goto p
	}
	J = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	g = J
d:
	K = k - i + -4
	if K < 2 {
		b = h
		goto a
	}
	d = c + 4
	s = K
J:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch L + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto K
	default:
	}
	if L != 0 {
		goto k
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
	switch an {
	case 0, 1, 8:
		goto f
	default:
	case 6:
		goto L
	case 7:
		goto q
	case 15:
		goto M
	}
k:
	l = d + 2
g:
	O = l2 - l
	if 1 < O {
		d = l
		s = O
		goto J
	}
	b = h
	goto a
n:
	if 4 <= uint32(q) {
		goto N
	}
	b = -2
	goto a
O:
	if k+-4 != i {
		goto P
	}
	b = -2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
o:
	D = q + -2
	if 1 < D {
		i = i + 2
		q = D
		goto u
	}
	b = h
	goto a
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+af))))
	switch ag + -5 {
	case 0:
		goto Q
	case 1:
		goto O
	case 2:
		goto n
	default:
		goto h
	case 4, 5, 16:
		goto F
	case 10:
		goto y
	case 17, 19, 20, 21, 22:
		goto o
	case 24:
		goto i
	}
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if uint32(ae) <= 253 {
		goto i
	}
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 2
	goto c
G:
	if E != 88 {
		g = f
		goto d
	}
	F = 1
	goto H
M:
	N = 2
	p = d + N
	if l2-p < N {
		b = h
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ap != 0 {
		l = p
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if aq != 62 {
		l = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 4
	b = g
	goto a
R:
	l = d + 4
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto c
q:
	if 4 <= uint32(s) {
		goto S
	}
	b = -2
	goto a
K:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 253 < uint32(al) {
		goto f
	}
	goto k
L:
	if s == 2 {
		b = -2
		goto a
	}
	l = d + 3
	goto g
S:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao&252 == 220 {
		goto R
	}
	goto f
E:
	if k-i+-4 < 2 {
		b = h
		goto a
	}
	t = c + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 0 {
		u = t
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if av != 62 {
		u = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 6
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = aw
	goto a
b:
	X = e
	goto D
z:
	if S != 88 {
		e = n
		goto b
	}
	T = 1
	goto A
C:
	if V != 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 12
	e = 1
	goto b
}
func Fn9401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, O, b, ap, e, h, P, i, Q, j, R, k, S, T, U int32
	var l, V, aq, n, o, W, A, ar, X, B, Y, Z, aa, C, ab, ac int32
	var D, as, E, p, ad, F, G, H, q, ae, r, s, t, af, ag, u int32
	var ah, at, v, w, ai, I, aj, au, ak, f, av, J, K, al, L, am int32
	var x, an, y, z, ao, N, c int32
	_, _, _, _, _ = ap, aq, ar, at, av
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto c
	}
	e = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(O)%32)) ^ base.I32_rotr(g, O)
d:
	if uint32(int32(uint32(l1)>>2)) <= uint32(e) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = 8
	if b == -1794895138 {
		goto e
	}
	i = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(P)%32)) ^ base.I32_rotr(h, P)
f:
	Q = l1 - e<<2
	if uint32(Q) <= uint32(i) {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 8
	if b == -1794895138 {
		goto g
	}
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(j, R)
h:
	if uint32(Q) <= uint32(k) {
		c = d
		goto a
	}
	if (k|i)&3 != 0 {
		c = d
		goto a
	}
	S = l0 + i&-4
	T = e & -2
	U = S + T<<2
	l = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 8
	aq = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto i
	}
	n = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(V)%32)) ^ base.I32_rotr(l, V)
j:
	if uint32(l1) <= uint32(n) {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 8
	if b == -1794895138 {
		goto k
	}
	A = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(o, W)
l:
	if uint32(l1-n) <= uint32(A) {
		c = d
		goto a
	}
	ar = base.B2i32(b == -1794895138)
	X = int32(uint32(e) >> 1)
	B = e
	Y = n
	Z = A
	aa = X
	C = X
	ab = 0
	ac = T
m:
	D = l0 + Y
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D+Z))))
	if as == 0 {
		goto n
	}
	return 0
a:
	return c
c:
	e = g
	goto d
e:
	i = h
	goto f
g:
	k = j
	goto h
i:
	n = l
	goto j
k:
	A = o
	goto l
o:
	c = f
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if p == 0 {
		r = E
		s = p
		goto b
	}
	if p != E&255 {
		r = E
		s = p
		goto b
	}
	ad = 1
	F = l2 + ad
	G = D + ad
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if q == 0 {
		r = H
		s = q
		goto b
	}
	ae = 1
	if q == H&255 {
		F = F + ae
		G = G + ae
		goto p
	}
	r = H
	s = q
b:
	t = s - r&255
	if t != 0 {
		goto q
	}
	af = 2
	ag = l0 + int32(uint32(k)>>2)<<(uint(af)%32) + ac<<(uint(af)%32)
	u = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = 8
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto r
	}
	v = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(ah)%32)) ^ base.I32_rotr(u, ah)
s:
	if uint32(v) < uint32(l1) {
		goto t
	}
	return 0
q:
	if B != 1 {
		goto u
	}
	return 0
t:
	w = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 8
	if b == -1794895138 {
		goto v
	}
	I = int32(uint32((w^base.I32_rotr(w, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(w, ai)
w:
	if uint32(l1-v) <= uint32(I) {
		c = 0
		goto a
	}
	aj = l0 + v
	au = int32(*(*uint8)(unsafe.Add(a, uint32(aj+I))))
	if au != 0 {
		goto x
	}
	ak = aj
y:
	return ak
r:
	v = u
	goto s
v:
	I = w
	goto w
x:
	ak = 0
	goto y
u:
	f = 0
	av = base.B2i32(t < f)
	if t < f {
		goto z
	}
	J = aa
A:
	if t < f {
		goto B
	}
	K = B - C
C:
	al = int32(uint32(K) >> 1)
	L = J + al
	am = S + L<<3
	x = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = 8
	if b == -1794895138 {
		goto D
	}
	y = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(an)%32)) ^ base.I32_rotr(x, an)
E:
	if uint32(l1) <= uint32(y) {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = 8
	if b == -1794895138 {
		goto F
	}
	N = int32(uint32((z^base.I32_rotr(z, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(z, ao)
G:
	if uint32(N) < uint32(l1-y) {
		B = K
		Y = y
		Z = N
		aa = L
		C = al
		ab = J
		ac = L << 1
		goto m
	}
	goto o
z:
	J = ab
	goto A
B:
	K = C
	goto C
D:
	y = x
	goto E
F:
	N = z
	goto G
}
func Fn9404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bW, em, b, en, eo, ep, eq, er, es, et, eu, bX, H, bY, I, bZ int32
	var b0, J, b1, v, a1, b2, a2, b3, b4, b5, a3, a4, b6, a5, b7, an int32
	var b8, o, K, ao, ev, ew, b9, c, a6, ca, L, cb, N, cc, cd, O int32
	var ce, w, a7, cf, a8, cg, ch, ci, a9, ba, cj, bb, ck, ap, cl, p int32
	var P, aq, ex, ey, cm, d, bc, cn, Q, co, R, cp, cq, S, cr, x int32
	var bd, cs, be, ct, cu, cv, bf, bg, cw, bh, cx, ar, cy, q, T, as int32
	var ez, eA, cz, e, bi, cA, U, cB, V, cC, cD, W, cE, y, bj, cF int32
	var bk, cG, cH, cI, bl, bm, cJ, bn, cK, at, cL, r, X, au, eB, eC int32
	var cM, f, bo, cN, Y, cO, Z, cP, cQ, aa, cR, z, bp, cS, bq, cT int32
	var cU, cV, br, bs, cW, bt, cX, av, cY, s, ab, aw, eD, eE, cZ, h int32
	var bu, c0, ac, c1, ad, c2, c3, ae, c4, A, bv, c5, bw, c6, c7, c8 int32
	var bx, by, c9, bz, da, ax, db, t, bA, ay, eF, bB, eG, u, az, aA int32
	var aB, aC, aD, i, eH, aE, eI, aF, eJ, dc, aG, eK, bC, B, dd, de int32
	var df, dg, bD, dh, di, dj, bE, dk, dl, eL, af, ag, eM, dm, j, eN int32
	var aH, eO, aI, eP, dn, aJ, eQ, bF, C, do, dp, dq, dr, bG, ds, dt int32
	var du, bH, dv, dw, eR, ah, aK, dx, eS, dy, k, eT, aL, eU, aM, eV int32
	var dz, aN, eW, bI, D, dA, dB, dC, dD, bJ, dE, dF, dG, bK, dH, dI int32
	var eX, ai, aO, dJ, eY, dK, l, eZ, aP, e0, aQ, e1, dL, aR, e2, bL int32
	var E, dM, dN, dO, dP, bM, dQ, dR, dS, bN, dT, dU, e3, aj, aS, dV int32
	var e4, dW, n, e5, aT, e6, aU, e7, dX, aV, e8, bO, F, dY, dZ, d0 int32
	var d1, bP, d2, d3, d4, bQ, d5, d6, e9, ak, aW, d7, fa, d8, g, fb int32
	var aX, fc, aY, fd, d9, aZ, fe, bR, G, ea, eb, ec, ed, bS, ee, ef int32
	var eg, bT, eh, ei, ff, al, a0, fg, ej, ek, bU, fh, bV, el, am int32
	var fi, fj, fk int64
	_, _, _ = en, eu, eG
	bW = 0
	em = m.G0
	b = em - 32
	m.G0 = b
	if 6 < uint32(l0) {
		am = bW
		goto z
	}
	if l0 != 6 {
		goto M
	}
	if l1 != 0 {
		goto N
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[153]))
	ep = *(*int32)(unsafe.Add(a, _consts[154]))
	eq = *(*int32)(unsafe.Add(a, _consts[155]))
	er = *(*int32)(unsafe.Add(a, _consts[156]))
	es = *(*int32)(unsafe.Add(a, _consts[157]))
	et = *(*int32)(unsafe.Add(a, _consts[158]))
	u = et
	az = eo
	aA = es
	aB = ep
	aC = eq
	aD = er
O:
	if u != 0 {
		goto P
	}
	i = 16974475
Q:
	if i&3 == 0 {
		B = i
		goto h
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eH != 0 {
		goto R
	}
	ag = i - i
S:
	if ag == 0 {
		goto T
	}
	base.MemoryCopy(m, int32(19951584), i, ag)
T:
	eM = 59
	*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[159]))) = uint8(eM)
	dm = ag + 19951585
	if aA != 0 {
		goto U
	}
	j = 16974475
V:
	if j&3 == 0 {
		C = j
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eN != 0 {
		goto W
	}
	aK = j - j
X:
	if aK == 0 {
		goto Y
	}
	base.MemoryCopy(m, dm, j, aK)
Y:
	dx = dm + aK
	eS = 59
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(eS)
	dy = dx + 1
	if aD != 0 {
		goto Z
	}
	k = 16974475
aa:
	if k&3 == 0 {
		D = k
		goto j
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eT != 0 {
		goto ab
	}
	aO = k - k
ac:
	if aO == 0 {
		goto ad
	}
	base.MemoryCopy(m, dy, k, aO)
ad:
	dJ = dy + aO
	eY = 59
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(eY)
	dK = dJ + 1
	if aC != 0 {
		goto ae
	}
	l = 16974475
af:
	if l&3 == 0 {
		E = l
		goto k
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eZ != 0 {
		goto ag
	}
	aS = l - l
ah:
	if aS == 0 {
		goto ai
	}
	base.MemoryCopy(m, dK, l, aS)
ai:
	dV = dK + aS
	e4 = 59
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(e4)
	dW = dV + 1
	if aB != 0 {
		goto aj
	}
	n = 16974475
ak:
	if n&3 == 0 {
		F = n
		goto l
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e5 != 0 {
		goto al
	}
	aW = n - n
am:
	if aW == 0 {
		goto an
	}
	base.MemoryCopy(m, dW, n, aW)
an:
	d7 = dW + aW
	fa = 59
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(fa)
	d8 = d7 + 1
	if az != 0 {
		goto ao
	}
	g = 16974475
ap:
	if g&3 == 0 {
		G = g
		goto m
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fb != 0 {
		goto aq
	}
	a0 = g - g
ar:
	if a0 == 0 {
		goto as
	}
	base.MemoryCopy(m, d8, g, a0)
as:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+a0))) = uint8(fg)
	if aA == u {
		goto at
	}
	ej = 1
au:
	if ej+base.B2i32(aD == u)+base.B2i32(aC == u)+base.B2i32(aB == u)+base.B2i32(az == u) == 6 {
		goto av
	}
	ek = 19951584
aw:
	am = ek
z:
	m.G0 = b + 32
	return am
g:
	am = 0
	goto z
M:
	if l1 == 0 {
		goto ax
	}
	bU = Fn9403(m, l0, l1)
	a = m.M
	if bU == -1 {
		am = bW
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[158]))) = bU
	bV = bU
ay:
	if bV != 0 {
		goto az
	}
	el = 16974475
aA:
	am = el
	goto z
N:
	eu = 0
	fi = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	if l1&3 == 0 {
		v = l1
		goto n
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bX != 0 {
		goto aB
	}
	K = l1
A:
	ao = K - l1
	if 23 < ao {
		c = l1
		goto aC
	}
	if ao == 0 {
		goto aD
	}
	base.MemoryCopy(m, b, l1, ao)
aD:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ao))) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ew != 0 {
		goto aE
	}
	b9 = l1
aF:
	c = b9
aC:
	a6 = Fn9403(m, 0, b)
	a = m.M
	if a6 == -1 {
		goto g
	}
	if c&3 == 0 {
		w = c
		goto o
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ca != 0 {
		goto aG
	}
	P = c
B:
	aq = P - c
	if 23 < aq {
		d = c
		goto aH
	}
	if aq == 0 {
		goto aI
	}
	base.MemoryCopy(m, b, c, aq)
aI:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aq))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ey != 0 {
		goto aJ
	}
	cm = c
aK:
	d = cm
aH:
	bc = Fn9403(m, 1, b)
	a = m.M
	if bc == -1 {
		goto g
	}
	if d&3 == 0 {
		x = d
		goto p
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cn != 0 {
		goto aL
	}
	T = d
C:
	as = T - d
	if 23 < as {
		e = d
		goto aM
	}
	if as == 0 {
		goto aN
	}
	base.MemoryCopy(m, b, d, as)
aN:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(b+as))) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eA != 0 {
		goto aO
	}
	cz = d
aP:
	e = cz
aM:
	bi = Fn9403(m, 2, b)
	a = m.M
	if bi == -1 {
		goto g
	}
	if e&3 == 0 {
		y = e
		goto q
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cA != 0 {
		goto aQ
	}
	X = e
D:
	au = X - e
	if 23 < au {
		f = e
		goto aR
	}
	if au == 0 {
		goto aS
	}
	base.MemoryCopy(m, b, e, au)
aS:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+au))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eC != 0 {
		goto aT
	}
	cM = e
aU:
	f = cM
aR:
	bo = Fn9403(m, 3, b)
	a = m.M
	if bo == -1 {
		goto g
	}
	if f&3 == 0 {
		z = f
		goto r
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cN != 0 {
		goto aV
	}
	ab = f
E:
	aw = ab - f
	if 23 < aw {
		h = f
		goto aW
	}
	if aw == 0 {
		goto aX
	}
	base.MemoryCopy(m, b, f, aw)
aX:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aw))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eE != 0 {
		goto aY
	}
	cZ = f
aZ:
	h = cZ
aW:
	bu = Fn9403(m, 4, b)
	a = m.M
	if bu == -1 {
		goto g
	}
	if h&3 == 0 {
		A = h
		goto s
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c0 != 0 {
		goto a0
	}
	bA = h
F:
	ay = bA - h
	if 23 < ay {
		goto a1
	}
	if ay == 0 {
		goto a2
	}
	base.MemoryCopy(m, b, h, ay)
a2:
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ay))) = uint8(eF)
a1:
	bB = Fn9403(m, 5, b)
	a = m.M
	if bB == -1 {
		goto g
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = bB
	*(*int32)(unsafe.Add(a, _consts[154])) = bu
	*(*int32)(unsafe.Add(a, _consts[155])) = bo
	*(*int32)(unsafe.Add(a, _consts[156])) = bi
	*(*int32)(unsafe.Add(a, _consts[157])) = bc
	*(*int32)(unsafe.Add(a, _consts[158])) = a6
	u = a6
	az = bB
	aA = bc
	aB = bu
	aC = bo
	aD = bi
	goto O
a:
	K = o
	goto A
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = -2139062144
	if (16843008-a1|a1)&b2 != b2 {
		a5 = v
		goto G
	}
	a2 = v
	b3 = a1
a3:
	b4 = b3 ^ 993737531
	b5 = -2139062144
	if (16843008-b4|b4)&b5 != b5 {
		a5 = a2
		goto G
	}
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b6 = -2139062144
	if (16843008-a4|a4)&b6 == b6 {
		a2 = a3
		b3 = a4
		goto a3
	}
	a5 = a3
G:
	b7 = a5 + -1
a4:
	an = b7 + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b8 == 0 {
		o = an
		goto a
	}
	if b8 != 59 {
		b7 = an
		goto a4
	}
	o = an
	goto a
a5:
	H = l1 + 1
	if H&3 != 0 {
		goto a6
	}
	v = H
	goto n
aB:
	if bX != 59 {
		goto a5
	}
	K = l1
	goto A
a6:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bY == 0 {
		o = H
		goto a
	}
	if bY == 59 {
		o = H
		goto a
	}
	I = l1 + 2
	if I&3 == 0 {
		v = I
		goto n
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bZ == 0 {
		o = I
		goto a
	}
	if bZ == 59 {
		o = I
		goto a
	}
	b0 = 3
	J = l1 + b0
	if J&b0 == 0 {
		v = J
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b1 == 0 {
		o = J
		goto a
	}
	if b1 == 59 {
		o = J
		goto a
	}
	v = l1 + 4
	goto n
aE:
	b9 = K + 1
	goto aF
b:
	P = p
	goto B
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = -2139062144
	if (16843008-a7|a7)&cf != cf {
		bb = w
		goto H
	}
	a8 = w
	cg = a7
a7:
	ch = cg ^ 993737531
	ci = -2139062144
	if (16843008-ch|ch)&ci != ci {
		bb = a8
		goto H
	}
	a9 = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = -2139062144
	if (16843008-ba|ba)&cj == cj {
		a8 = a9
		cg = ba
		goto a7
	}
	bb = a9
H:
	ck = bb + -1
a8:
	ap = ck + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cl == 0 {
		p = ap
		goto b
	}
	if cl != 59 {
		ck = ap
		goto a8
	}
	p = ap
	goto b
a9:
	L = c + 1
	if L&3 != 0 {
		goto ba
	}
	w = L
	goto o
aG:
	if ca != 59 {
		goto a9
	}
	P = c
	goto B
ba:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cb == 0 {
		p = L
		goto b
	}
	if cb == 59 {
		p = L
		goto b
	}
	N = c + 2
	if N&3 == 0 {
		w = N
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cc == 0 {
		p = N
		goto b
	}
	if cc == 59 {
		p = N
		goto b
	}
	cd = 3
	O = c + cd
	if O&cd == 0 {
		w = O
		goto o
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ce == 0 {
		p = O
		goto b
	}
	if ce == 59 {
		p = O
		goto b
	}
	w = c + 4
	goto o
aJ:
	cm = P + 1
	goto aK
c:
	T = q
	goto C
p:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = -2139062144
	if (16843008-bd|bd)&cs != cs {
		bh = x
		goto I
	}
	be = x
	ct = bd
bb:
	cu = ct ^ 993737531
	cv = -2139062144
	if (16843008-cu|cu)&cv != cv {
		bh = be
		goto I
	}
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	cw = -2139062144
	if (16843008-bg|bg)&cw == cw {
		be = bf
		ct = bg
		goto bb
	}
	bh = bf
I:
	cx = bh + -1
bc:
	ar = cx + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cy == 0 {
		q = ar
		goto c
	}
	if cy != 59 {
		cx = ar
		goto bc
	}
	q = ar
	goto c
bd:
	Q = d + 1
	if Q&3 != 0 {
		goto be
	}
	x = Q
	goto p
aL:
	if cn != 59 {
		goto bd
	}
	T = d
	goto C
be:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if co == 0 {
		q = Q
		goto c
	}
	if co == 59 {
		q = Q
		goto c
	}
	R = d + 2
	if R&3 == 0 {
		x = R
		goto p
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cp == 0 {
		q = R
		goto c
	}
	if cp == 59 {
		q = R
		goto c
	}
	cq = 3
	S = d + cq
	if S&cq == 0 {
		x = S
		goto p
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cr == 0 {
		q = S
		goto c
	}
	if cr == 59 {
		q = S
		goto c
	}
	x = d + 4
	goto p
aO:
	cz = T + 1
	goto aP
d:
	X = r
	goto D
q:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	cF = -2139062144
	if (16843008-bj|bj)&cF != cF {
		bn = y
		goto J
	}
	bk = y
	cG = bj
bf:
	cH = cG ^ 993737531
	cI = -2139062144
	if (16843008-cH|cH)&cI != cI {
		bn = bk
		goto J
	}
	bl = bk + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	cJ = -2139062144
	if (16843008-bm|bm)&cJ == cJ {
		bk = bl
		cG = bm
		goto bf
	}
	bn = bl
J:
	cK = bn + -1
bg:
	at = cK + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cL == 0 {
		r = at
		goto d
	}
	if cL != 59 {
		cK = at
		goto bg
	}
	r = at
	goto d
bh:
	U = e + 1
	if U&3 != 0 {
		goto bi
	}
	y = U
	goto q
aQ:
	if cA != 59 {
		goto bh
	}
	X = e
	goto D
bi:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cB == 0 {
		r = U
		goto d
	}
	if cB == 59 {
		r = U
		goto d
	}
	V = e + 2
	if V&3 == 0 {
		y = V
		goto q
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cC == 0 {
		r = V
		goto d
	}
	if cC == 59 {
		r = V
		goto d
	}
	cD = 3
	W = e + cD
	if W&cD == 0 {
		y = W
		goto q
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cE == 0 {
		r = W
		goto d
	}
	if cE == 59 {
		r = W
		goto d
	}
	y = e + 4
	goto q
aT:
	cM = X + 1
	goto aU
e:
	ab = s
	goto E
r:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	cS = -2139062144
	if (16843008-bp|bp)&cS != cS {
		bt = z
		goto K
	}
	bq = z
	cT = bp
bj:
	cU = cT ^ 993737531
	cV = -2139062144
	if (16843008-cU|cU)&cV != cV {
		bt = bq
		goto K
	}
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	cW = -2139062144
	if (16843008-bs|bs)&cW == cW {
		bq = br
		cT = bs
		goto bj
	}
	bt = br
K:
	cX = bt + -1
bk:
	av = cX + 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cY == 0 {
		s = av
		goto e
	}
	if cY != 59 {
		cX = av
		goto bk
	}
	s = av
	goto e
bl:
	Y = f + 1
	if Y&3 != 0 {
		goto bm
	}
	z = Y
	goto r
aV:
	if cN != 59 {
		goto bl
	}
	ab = f
	goto E
bm:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cO == 0 {
		s = Y
		goto e
	}
	if cO == 59 {
		s = Y
		goto e
	}
	Z = f + 2
	if Z&3 == 0 {
		z = Z
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cP == 0 {
		s = Z
		goto e
	}
	if cP == 59 {
		s = Z
		goto e
	}
	cQ = 3
	aa = f + cQ
	if aa&cQ == 0 {
		z = aa
		goto r
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cR == 0 {
		s = aa
		goto e
	}
	if cR == 59 {
		s = aa
		goto e
	}
	z = f + 4
	goto r
aY:
	cZ = ab + 1
	goto aZ
f:
	bA = t
	goto F
s:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = -2139062144
	if (16843008-bv|bv)&c5 != c5 {
		bz = A
		goto L
	}
	bw = A
	c6 = bv
bn:
	c7 = c6 ^ 993737531
	c8 = -2139062144
	if (16843008-c7|c7)&c8 != c8 {
		bz = bw
		goto L
	}
	bx = bw + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	c9 = -2139062144
	if (16843008-by|by)&c9 == c9 {
		bw = bx
		c6 = by
		goto bn
	}
	bz = bx
L:
	da = bz + -1
bo:
	ax = da + 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if db == 0 {
		t = ax
		goto f
	}
	if db != 59 {
		da = ax
		goto bo
	}
	t = ax
	goto f
bp:
	ac = h + 1
	if ac&3 != 0 {
		goto bq
	}
	A = ac
	goto s
a0:
	if c0 != 59 {
		goto bp
	}
	bA = h
	goto F
bq:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c1 == 0 {
		t = ac
		goto f
	}
	if c1 == 59 {
		t = ac
		goto f
	}
	ad = h + 2
	if ad&3 == 0 {
		A = ad
		goto s
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c2 == 0 {
		t = ad
		goto f
	}
	if c2 == 59 {
		t = ad
		goto f
	}
	c3 = 3
	ae = h + c3
	if ae&c3 == 0 {
		A = ae
		goto s
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c4 == 0 {
		t = ae
		goto f
	}
	if c4 == 59 {
		t = ae
		goto f
	}
	A = h + 4
	goto s
P:
	i = u + 8
	goto Q
t:
	ag = af - i
	goto S
h:
	dd = B + -5
	de = B + -4
br:
	df = 4
	dg = dd + df
	bD = de + df
	dh = *(*int32)(unsafe.Add(a, uint32(bD)))
	di = -2139062144
	if (16843008-dh|dh)&di == di {
		dd = dg
		de = bD
		goto br
	}
	dj = dg
	bE = bD
bs:
	dk = 1
	dl = dj + dk
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eL != 0 {
		dj = dl
		bE = bE + dk
		goto bs
	}
	af = dl
	goto t
R:
	aE = i + 1
	if aE&3 == 0 {
		B = aE
		goto h
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eI == 0 {
		af = aE
		goto t
	}
	aF = i + 2
	if aF&3 == 0 {
		B = aF
		goto h
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eJ == 0 {
		af = aF
		goto t
	}
	dc = 3
	aG = i + dc
	if aG&dc == 0 {
		B = aG
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eK == 0 {
		af = aG
		goto t
	}
	bC = i + 4
	if bC&3 != 0 {
		af = bC
		goto t
	}
	B = bC
	goto h
U:
	j = aA + 8
	goto V
u:
	aK = ah - j
	goto X
i:
	do = C + -5
	dp = C + -4
bt:
	dq = 4
	dr = do + dq
	bG = dp + dq
	ds = *(*int32)(unsafe.Add(a, uint32(bG)))
	dt = -2139062144
	if (16843008-ds|ds)&dt == dt {
		do = dr
		dp = bG
		goto bt
	}
	du = dr
	bH = bG
bu:
	dv = 1
	dw = du + dv
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if eR != 0 {
		du = dw
		bH = bH + dv
		goto bu
	}
	ah = dw
	goto u
W:
	aH = j + 1
	if aH&3 == 0 {
		C = aH
		goto i
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eO == 0 {
		ah = aH
		goto u
	}
	aI = j + 2
	if aI&3 == 0 {
		C = aI
		goto i
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eP == 0 {
		ah = aI
		goto u
	}
	dn = 3
	aJ = j + dn
	if aJ&dn == 0 {
		C = aJ
		goto i
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eQ == 0 {
		ah = aJ
		goto u
	}
	bF = j + 4
	if bF&3 != 0 {
		ah = bF
		goto u
	}
	C = bF
	goto i
Z:
	k = aD + 8
	goto aa
v:
	aO = ai - k
	goto ac
j:
	dA = D + -5
	dB = D + -4
bv:
	dC = 4
	dD = dA + dC
	bJ = dB + dC
	dE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dF = -2139062144
	if (16843008-dE|dE)&dF == dF {
		dA = dD
		dB = bJ
		goto bv
	}
	dG = dD
	bK = bJ
bw:
	dH = 1
	dI = dG + dH
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eX != 0 {
		dG = dI
		bK = bK + dH
		goto bw
	}
	ai = dI
	goto v
ab:
	aL = k + 1
	if aL&3 == 0 {
		D = aL
		goto j
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eU == 0 {
		ai = aL
		goto v
	}
	aM = k + 2
	if aM&3 == 0 {
		D = aM
		goto j
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eV == 0 {
		ai = aM
		goto v
	}
	dz = 3
	aN = k + dz
	if aN&dz == 0 {
		D = aN
		goto j
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eW == 0 {
		ai = aN
		goto v
	}
	bI = k + 4
	if bI&3 != 0 {
		ai = bI
		goto v
	}
	D = bI
	goto j
ae:
	l = aC + 8
	goto af
w:
	aS = aj - l
	goto ah
k:
	dM = E + -5
	dN = E + -4
bx:
	dO = 4
	dP = dM + dO
	bM = dN + dO
	dQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	dR = -2139062144
	if (16843008-dQ|dQ)&dR == dR {
		dM = dP
		dN = bM
		goto bx
	}
	dS = dP
	bN = bM
by:
	dT = 1
	dU = dS + dT
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if e3 != 0 {
		dS = dU
		bN = bN + dT
		goto by
	}
	aj = dU
	goto w
ag:
	aP = l + 1
	if aP&3 == 0 {
		E = aP
		goto k
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if e0 == 0 {
		aj = aP
		goto w
	}
	aQ = l + 2
	if aQ&3 == 0 {
		E = aQ
		goto k
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if e1 == 0 {
		aj = aQ
		goto w
	}
	dL = 3
	aR = l + dL
	if aR&dL == 0 {
		E = aR
		goto k
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if e2 == 0 {
		aj = aR
		goto w
	}
	bL = l + 4
	if bL&3 != 0 {
		aj = bL
		goto w
	}
	E = bL
	goto k
aj:
	n = aB + 8
	goto ak
x:
	aW = ak - n
	goto am
l:
	dY = F + -5
	dZ = F + -4
bz:
	d0 = 4
	d1 = dY + d0
	bP = dZ + d0
	d2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	d3 = -2139062144
	if (16843008-d2|d2)&d3 == d3 {
		dY = d1
		dZ = bP
		goto bz
	}
	d4 = d1
	bQ = bP
bA:
	d5 = 1
	d6 = d4 + d5
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if e9 != 0 {
		d4 = d6
		bQ = bQ + d5
		goto bA
	}
	ak = d6
	goto x
al:
	aT = n + 1
	if aT&3 == 0 {
		F = aT
		goto l
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e6 == 0 {
		ak = aT
		goto x
	}
	aU = n + 2
	if aU&3 == 0 {
		F = aU
		goto l
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e7 == 0 {
		ak = aU
		goto x
	}
	dX = 3
	aV = n + dX
	if aV&dX == 0 {
		F = aV
		goto l
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e8 == 0 {
		ak = aV
		goto x
	}
	bO = n + 4
	if bO&3 != 0 {
		ak = bO
		goto x
	}
	F = bO
	goto l
ao:
	g = az + 8
	goto ap
y:
	a0 = al - g
	goto ar
m:
	ea = G + -5
	eb = G + -4
bB:
	ec = 4
	ed = ea + ec
	bS = eb + ec
	ee = *(*int32)(unsafe.Add(a, uint32(bS)))
	ef = -2139062144
	if (16843008-ee|ee)&ef == ef {
		ea = ed
		eb = bS
		goto bB
	}
	eg = ed
	bT = bS
bC:
	eh = 1
	ei = eg + eh
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ff != 0 {
		eg = ei
		bT = bT + eh
		goto bC
	}
	al = ei
	goto y
aq:
	aX = g + 1
	if aX&3 == 0 {
		G = aX
		goto m
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fc == 0 {
		al = aX
		goto y
	}
	aY = g + 2
	if aY&3 == 0 {
		G = aY
		goto m
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fd == 0 {
		al = aY
		goto y
	}
	d9 = 3
	aZ = g + d9
	if aZ&d9 == 0 {
		G = aZ
		goto m
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fe == 0 {
		al = aZ
		goto y
	}
	bR = g + 4
	if bR&3 != 0 {
		al = bR
		goto y
	}
	G = bR
	goto m
at:
	ej = 2
	goto au
av:
	ek = g
	goto aw
ax:
	fh = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[158])))
	bV = fh
	goto ay
az:
	el = bV + 8
	goto aA
}
