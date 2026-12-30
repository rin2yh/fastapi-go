//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56"
	"unsafe"
)

func Fn700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bE, s, F, bF, ao, ap, aq, bG, bH, bI, ar, as, B, at, au, bJ int32
	var bK, bL, bM, G, l, H, av, aw, N, ax, ay, az, aA, n, aB, aC int32
	var x, b, h, o, aD, bN, O, d, aE, bO, bP, aF, P, i, aG, bQ int32
	var bR, bS, aH, e, I, bT, aI, bU, Q, aJ, aK, aL, bV, C, bW, aM int32
	var R, t, aN, S, J, bX, bY, bZ, aO, f, K, b0, b1, aP, b2, T int32
	var aQ, aR, D, aS, aT, aU, aV, b3, U, V, aW, aX, W, aY, c, g int32
	var k, aZ, j, a0, b4, b5, b6, b7, u, a1, b8, a2, a3, a4, v, X int32
	var a5, a6, a7, y, a8, b9, a9, ba, Y, Z, ca, bb, bc, bd, z, aa int32
	var ab, cb, be, ac, cc, bf, bg, ad, cd, bh, bi, bj, ae, bk, bl, ce int32
	var A, bm, af, ag, cf, bn, ah, cg, bo, ai, bp, bq, br, bs, ch, ci int32
	var cj, bt, bu, bv, ck, E, aj, bw, bx, cl, cm, cn, co, cp, p, q int32
	var r, by, bz, ak, al, bA, bB, am, an, w, bC, bD, L, cq int32
	_, _, _ = bP, cb, cp
	bE = m.G0
	s = bE - 464
	m.G0 = s
	F = l0 + 24
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bF + 1
	if l1 != 0 {
		goto v
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if aq == ao {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bG != 0 {
		x = ao
		goto c
	}
w:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ap, bI, 16920368)
	a = m.M
	b = bH
g:
	if b != 0 {
		goto x
	}
	L = 0
h:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cq + -1
	m.G0 = s + 464
	return L
x:
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h != 0 {
		goto y
	}
	o = Fn2147(m, 20152128)
	a = m.M
	if o != 0 {
		goto z
	}
	w = 0
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		L = w
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		L = w
		goto h
	}
	Fn2144(m, b)
	a = m.M
	L = w
	goto h
c:
	b = x
	goto g
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ar == 20187664 {
		goto A
	}
	if ar != 20216096 {
		goto B
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < as {
		x = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = as + 1
	b = l1
	goto g
B:
	B = Fn571(m, l1)
	a = m.M
	if B != 0 {
		goto C
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bK = Fn4121(m, au, bJ)
	a = m.M
	if bK == at {
		x = at
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, au, bM, 16927446)
	a = m.M
	b = bL
	goto g
C:
	G = 0
	l = Fn1558(m, G)
	a = m.M
	if l == G {
		n = G
		goto d
	}
	H = Fn1575(m, l, B)
	a = m.M
	if H != 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		n = G
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	N = 0
	if aw == N {
		az = N
		aA = l
		goto k
	}
	n = N
d:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		x = n
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		x = n
		goto c
	}
	Fn2144(m, B)
	a = m.M
	x = n
	goto c
k:
	Fn2144(m, aA)
	a = m.M
	n = az
	goto d
D:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(ax <= 1073741823) {
		n = l
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		n = l
		goto d
	}
	az = l
	aA = H
	goto k
y:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 11 {
		goto E
	}
	if 48806446 < uint32(h) {
		goto F
	}
	aE = Fn2362(m, h*44)
	a = m.M
	if aE != 0 {
		i = aE
		goto l
	}
F:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = Fn1132(m, bO)
	a = m.M
	w = 0
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+28))) = 20268832
	aD = 20268848
	*(*int32)(unsafe.Add(a, uint32(o+20))) = aD
	*(*int32)(unsafe.Add(a, uint32(o+16))) = aD
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bN
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	w = o
	goto e
m:
	if an == s+16 {
		w = am
		goto e
	}
	Fn2365(m, an)
	a = m.M
	w = am
	goto e
n:
	al = ak
	bA = by
G:
	Fn515(m, al)
	a = m.M
	bB = bA + -1
	if bB != 0 {
		al = al + 44
		bA = bB
		goto G
	}
	am = bz
	an = ak
	goto m
b:
	if p <= 0 {
		am = q
		an = r
		goto m
	}
	by = p
	bz = q
	ak = r
	goto n
o:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto p
	}
	Fn2144(m, E)
	a = m.M
p:
	cl = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	cp = Fn4103(m, co, 16944017, s)
	a = m.M
	p = aj
	q = cn
	r = i
	goto b
q:
	ck = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn4116(m, ck, bu)
	a = m.M
	by = bt
	bz = 0
	ak = i
	goto n
H:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cj, 16907705)
	a = m.M
	p = h
	q = ci
	r = i
	goto b
r:
	j = Fn2147(m, 20152128)
	a = m.M
	if j != 0 {
		goto I
	}
	p = c
	q = 0
	r = g
	goto b
l:
	aG = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&2 == 0 {
		aH = aG
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aH = bS
J:
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bT == 20154224 {
		goto K
	}
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
L:
	aI = 0
	bU = Fn516(m, e, i, aI)
	a = m.M
	if bU == aI {
		goto M
	}
	E = e
	aj = 0
	goto o
E:
	aF = s + 16
	if 1 <= h {
		i = aF
		goto l
	}
	P = 0
	c = P
	g = aF
	k = P
	aZ = P
	goto r
f:
	bW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bW {
		goto N
	}
	bt = 1
	bu = 16881662
	bv = 20162324
	goto q
K:
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	aL = 8
	bV = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	*(*int32)(unsafe.Add(a, uint32(i+aL))) = bV
	C = 1
	goto f
M:
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		C = Q
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		C = Q
		goto f
	}
	Fn2144(m, e)
	a = m.M
	C = Q
	goto f
N:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if h == 1 {
		W = aM
		aY = C
		goto s
	}
	R = aM
	t = i
	aN = C
	S = 4
	J = 1
P:
	bX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if bY&2 == 0 {
		aO = aG
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aO = bZ
Q:
	f = *(*int32)(unsafe.Add(a, uint32(aO+S)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b0 != 20154224 {
		goto R
	}
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = f + 16
	*(*int32)(unsafe.Add(a, uint32(t+48))) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(t+52))) = b1
	D = aN
i:
	aS = 16900359
	aT = 20162608
	aU = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if R^2147483647 < aU {
		U = aS
		V = aT
		goto t
	}
	aV = aU + R
	if aV^2147483647 < d {
		U = aS
		V = aT
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == b3 {
		goto T
	}
	U = 16881662
	V = 20162324
t:
	bt = J + 1
	bu = U
	bv = V
	goto q
s:
	if W <= -1 {
		goto H
	}
	c = h
	g = i
	k = W
	aZ = base.B2i32(aY == 0)
	goto r
U:
	W = aW
	aY = D
	goto s
R:
	if 1073741823 < K {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
V:
	aP = 0
	b2 = Fn516(m, f, t+44, aP)
	a = m.M
	if b2 != aP {
		E = f
		aj = J
		goto o
	}
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		D = T
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		D = T
		goto i
	}
	Fn2144(m, f)
	a = m.M
	D = T
	goto i
T:
	aW = aV + d
	aX = J + 1
	if h != aX {
		R = aW
		t = t + 44
		aN = D
		S = S + 4
		J = aX
		goto P
	}
	goto U
I:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j+24))) = a0
	if -1 < k {
		goto W
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b5, 16907759)
	a = m.M
	v = b4
j:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = v
	if v != 0 {
		goto X
	}
	X = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		p = c
		q = X
		r = g
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		p = c
		q = X
		r = g
		goto b
	}
	Fn2144(m, j)
	a = m.M
	p = c
	q = X
	r = g
	goto b
W:
	if k == 0 {
		v = 20268832
		goto j
	}
	if !(uint32(k) < 2147483631) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, b7, 16928966)
		a = m.M
		v = b6
		goto j
	}
	u = Fn2372(m, k+17)
	a = m.M
	if u == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20154224
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = a1 + 1
Z:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = k
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+k+16))) = uint8(b8)
	a3 = u
aa:
	a4 = a3
ab:
	v = a4
	goto j
Y:
	a2 = Fn4137(m)
	a = m.M
	if a2 != 0 {
		a3 = a2
		goto aa
	}
	a4 = 0
	goto ab
X:
	a7 = 16
	y = v + a7
	*(*int32)(unsafe.Add(a, uint32(j+20))) = y
	*(*int32)(unsafe.Add(a, uint32(j+a7))) = y
	a8 = 8
	b9 = *(*int32)(unsafe.Add(a, uint32(v+a8)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b9
	*(*int32)(unsafe.Add(a, uint32(j+a8))) = k
	a9 = base.B2i32(uint32(k) < 1048576) | aZ
	if a9&1 != 0 {
		Y = a0
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, ba)
	a = m.M
	Y = ba
ac:
	if d == 0 {
		goto ad
	}
	if c < 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if Z == 0 {
		goto ae
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, y, ca, Z)
ae:
	bb = 1
	if c == bb {
		goto a
	}
	bc = y + Z
	if c == 2 {
		bj = bb
		ae = bc
		goto af
	}
	bd = c + -1
	z = g + 96
	aa = 0
	ab = bc
ag:
	cb = base.B2i32(d == 0)
	if d == 0 {
		goto ah
	}
	base.MemoryCopy(m, ab, O, d)
ah:
	be = ab + d
	ac = *(*int32)(unsafe.Add(a, uint32(z+-44)))
	if ac == 0 {
		goto ai
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z+-52)))
	base.MemoryCopy(m, be, cc, ac)
ai:
	bf = be + ac
	if d == 0 {
		goto aj
	}
	base.MemoryCopy(m, bf, O, d)
aj:
	bg = bf + d
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z+-8)))
	base.MemoryCopy(m, bg, cd, ad)
ak:
	bh = bg + ad
	bi = aa + 2
	if bd&-2 != bi {
		z = z + 88
		aa = bi
		ab = bh
		goto ag
	}
	if bd&1 == 0 {
		goto a
	}
	bj = aa + 3
	ae = bh
af:
	if d == 0 {
		goto al
	}
	base.MemoryCopy(m, ae, O, d)
al:
	bk = g + bj*44
	bl = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if bl == 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	base.MemoryCopy(m, ae+d, ce, bl)
a:
	if a9&1 != 0 {
		goto u
	}
	if Y != 0 {
		goto am
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if c < 1 {
		goto a
	}
	if c == 1 {
		bp = 0
		bq = y
		goto an
	}
	A = g
	bm = 0
	af = y
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ag == 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, af, cf, ag)
ap:
	bn = af + ag
	ah = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if ah == 0 {
		goto aq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+44)))
	base.MemoryCopy(m, bn, cg, ah)
aq:
	bo = bn + ah
	ai = bm + 2
	if c&2147483646 != ai {
		A = A + 88
		bm = ai
		af = bo
		goto ao
	}
	if c&1 == 0 {
		goto a
	}
	bp = ai
	bq = bo
an:
	br = g + bp*44
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	if bs == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(br)))
	base.MemoryCopy(m, bq, ch, bs)
	goto a
u:
	p = c
	q = j
	r = g
	goto b
am:
	Fn4781(m, Y)
	a = m.M
	goto u
}
func Fn2345(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, j, y, aj, k, l, n, o, h, ak, p, al, q, am, r, an int32
	var s, f, ao, ap, z, aq, A, B, C, ar, as, at, D, E, F, G int32
	var au, H, I, J, K, av, b, L, aw, N, O, P, Q, t, u, v int32
	var w, x, R, S, T, U, V, W, X, ax, i, ay, Y, Z, aa, g int32
	var c, az, ab int32
	var aA, aB, aC, aD, aE, aF, ac, ad, ae, af, ag, ah, d, e int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ai, aj, ak, al, am, an, ao, aq, ar, as, at, av, ax, ay, az
	ai = 968
	j = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j != 0 {
		goto f
	}
	y = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(y)
	if j != 0 {
		aj = Fn4595(m, 20244008, -1, 1)
		a = m.M
	}
	switch l0 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3, 4:
		goto j
	default:
		X = -1
	case 7, 8:
		goto k
	}
l:
	ax = 968
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ay = base.B2i32(i == 1)
	if i == 1 {
		goto m
	}
	Y = i
n:
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(Y)
	if i == 1 {
		goto c
	}
	Z = 20244008
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aa&1 == 0 {
		goto d
	}
	g = aa
o:
	if g&2 == 0 {
		goto p
	}
	Fn4674(m, Z, 1904, Z)
	a = m.M
c:
	return X
f:
	y = j
	goto g
a:
	X = 0
	goto l
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	*(*int32)(unsafe.Add(a, _consts[8])) = R
	*(*int32)(unsafe.Add(a, _consts[9])) = T
	*(*int32)(unsafe.Add(a, _consts[10])) = U
	*(*int32)(unsafe.Add(a, _consts[11])) = V
	*(*int32)(unsafe.Add(a, _consts[12])) = S
	goto a
b:
	R = t
	S = u
	T = v
	U = w
	V = x
	W = 1
	goto e
j:
	av = 0
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = b
	d = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, _consts[16])) = d
	e = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[18])) = e
	*(*int64)(unsafe.Add(a, _consts[19])) = e
	*(*int64)(unsafe.Add(a, _consts[20])) = d
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int64)(unsafe.Add(a, _consts[12])) = e
	*(*int64)(unsafe.Add(a, _consts[10])) = d
	*(*int32)(unsafe.Add(a, _consts[8])) = b
	L = 4
	*(*int32)(unsafe.Add(a, _consts[7])) = base.B2i32(l0 == L)
	if l0 != L {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 997
	*(*int32)(unsafe.Add(a, _consts[22])) = 999
	*(*int32)(unsafe.Add(a, _consts[16])) = 998
	aw = 1000
	*(*int32)(unsafe.Add(a, _consts[23])) = aw
	N = 1004
	*(*int32)(unsafe.Add(a, _consts[21])) = N
	O = 1002
	*(*int32)(unsafe.Add(a, _consts[24])) = O
	P = 1003
	*(*int32)(unsafe.Add(a, _consts[20])) = P
	Q = 1001
	*(*int32)(unsafe.Add(a, _consts[25])) = Q
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int64)(unsafe.Add(a, _consts[27])) = d
	*(*int64)(unsafe.Add(a, _consts[28])) = e
	*(*int32)(unsafe.Add(a, _consts[18])) = 20244072
	*(*int64)(unsafe.Add(a, _consts[29])) = e
	*(*int64)(unsafe.Add(a, _consts[30])) = d
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[19])) = 20244096
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int64)(unsafe.Add(a, _consts[33])) = d
	*(*int64)(unsafe.Add(a, _consts[34])) = e
	t = N
	u = 20244120
	v = O
	w = P
	x = Q
	goto b
k:
	at = 0
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[14])) = D
	ac = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[16])) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[18])) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[19])) = ae
	af = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[20])) = af
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	ag = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[12])) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[10])) = ah
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[8])) = F
	G = 8
	*(*int32)(unsafe.Add(a, _consts[7])) = base.B2i32(l0 == G)
	if l0 != G {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 997
	*(*int32)(unsafe.Add(a, _consts[22])) = 999
	*(*int32)(unsafe.Add(a, _consts[16])) = 998
	au = 1000
	*(*int32)(unsafe.Add(a, _consts[23])) = au
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	*(*int64)(unsafe.Add(a, _consts[27])) = ac
	*(*int64)(unsafe.Add(a, _consts[28])) = ad
	*(*int32)(unsafe.Add(a, _consts[18])) = 20244072
	*(*int64)(unsafe.Add(a, _consts[29])) = ae
	*(*int64)(unsafe.Add(a, _consts[30])) = af
	*(*int32)(unsafe.Add(a, _consts[31])) = E
	H = 1004
	*(*int32)(unsafe.Add(a, _consts[21])) = H
	I = 1002
	*(*int32)(unsafe.Add(a, _consts[24])) = I
	J = 1003
	*(*int32)(unsafe.Add(a, _consts[20])) = J
	K = 1001
	*(*int32)(unsafe.Add(a, _consts[25])) = K
	*(*int32)(unsafe.Add(a, _consts[19])) = 20244096
	*(*int64)(unsafe.Add(a, _consts[34])) = ag
	*(*int64)(unsafe.Add(a, _consts[33])) = ah
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	t = H
	u = 20244120
	v = I
	w = J
	x = K
	goto b
i:
	ak = 984
	p = 994
	*(*int32)(unsafe.Add(a, _consts[22])) = p
	al = 980
	q = 995
	*(*int32)(unsafe.Add(a, _consts[16])) = q
	am = 976
	r = 996
	*(*int32)(unsafe.Add(a, _consts[23])) = r
	an = 972
	s = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = s
	*(*int32)(unsafe.Add(a, _consts[14])) = 997
	f = 993
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	*(*int32)(unsafe.Add(a, _consts[25])) = r
	ao = 992
	*(*int32)(unsafe.Add(a, _consts[19])) = s
	aA = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = 998
	*(*int32)(unsafe.Add(a, _consts[22])) = 999
	aB = *(*int64)(unsafe.Add(a, _consts[18]))
	ap = 1000
	*(*int32)(unsafe.Add(a, _consts[23])) = ap
	*(*int32)(unsafe.Add(a, _consts[18])) = 20244072
	*(*int64)(unsafe.Add(a, _consts[28])) = aB
	*(*int64)(unsafe.Add(a, _consts[27])) = aA
	z = 1004
	*(*int32)(unsafe.Add(a, _consts[24])) = p
	*(*int32)(unsafe.Add(a, _consts[20])) = q
	aq = 1008
	*(*int32)(unsafe.Add(a, _consts[21])) = f
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	aC = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, _consts[30])) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, _consts[29])) = aD
	A = 1001
	*(*int32)(unsafe.Add(a, _consts[25])) = A
	*(*int32)(unsafe.Add(a, _consts[19])) = 20244096
	B = 1002
	*(*int32)(unsafe.Add(a, _consts[24])) = B
	C = 1003
	*(*int32)(unsafe.Add(a, _consts[20])) = C
	*(*int32)(unsafe.Add(a, _consts[21])) = z
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	ar = 1012
	*(*int32)(unsafe.Add(a, _consts[12])) = s
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	as = 1020
	*(*int32)(unsafe.Add(a, _consts[10])) = q
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	aE = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, _consts[33])) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, _consts[34])) = aF
	t = z
	u = 20244120
	v = B
	w = C
	x = A
	goto b
h:
	k = 993
	*(*int32)(unsafe.Add(a, _consts[21])) = k
	l = 994
	*(*int32)(unsafe.Add(a, _consts[24])) = l
	n = 995
	*(*int32)(unsafe.Add(a, _consts[20])) = n
	o = 996
	*(*int32)(unsafe.Add(a, _consts[25])) = o
	h = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	*(*int32)(unsafe.Add(a, _consts[22])) = l
	*(*int32)(unsafe.Add(a, _consts[16])) = n
	*(*int32)(unsafe.Add(a, _consts[23])) = o
	*(*int32)(unsafe.Add(a, _consts[18])) = h
	R = k
	S = h
	T = l
	U = n
	V = o
	W = h
	goto e
m:
	Y = 0
	goto n
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto d
p:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	az = base.B2i32(c == g&255)
	if c == g&255 {
		goto r
	}
	ab = c
s:
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(ab)
	if c == g&255 {
		goto c
	}
	if c&1 != 0 {
		g = c
		goto o
	}
	goto q
r:
	ab = 0
	goto s
}
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cV, b, u, cW, D, Z, aa, z, aF, ab, aG, cX, p, q, cY, cZ int32
	var c0, aH, ac, aI, aJ, c1, aK, c2, c3, E, ad, c4, r, ae, c5, c6 int32
	var c7, aL, aM, F, v, c8, aN, aO, c9, aP, da, aQ, aR, db, aS, aT int32
	var aU, dc, dd, h, af, de, aV, df, aW, dg, dh, di, dj, aX, dk, dl int32
	var dm, G, dn, aY, aZ, a0, a1, do, ag, ah, a2, dp, H, a3, a4, dq int32
	var a5, k, dr, ds, dt, a6, ai, a7, a8, du, a9, dv, dw, I, aj, dx int32
	var s, ak, dy, dz, dA, ba, bb, J, w, dB, bc, bd, dC, be, dD, bf int32
	var bg, dE, bh, bi, bj, dF, dG, i, bk, dH, bl, dI, bm, dJ, dK, dL int32
	var dM, bn, dN, dO, dP, K, dQ, bo, bp, bq, br, dR, al, am, bs, dS int32
	var L, bt, bu, dT, bv, g, dU, dV, dW, bw, an, bx, by, dX, bz, dY int32
	var dZ, N, ao, d0, t, ap, d1, d2, d3, bA, bB, O, x, d4, bC, bD int32
	var d5, bE, d6, bF, bG, d7, bH, bI, bJ, d8, d9, j, bK, ea, bL, eb int32
	var bM, ec, ed, ee, ef, eg, eh, ei, P, ej, bN, bO, bP, bQ, ek, aq int32
	var ar, bR, el, Q, bS, bT, em, bU, R, bV, bW, bX, en, eo, ep, bY int32
	var bZ, A, b0, b1, eq, er, es, et, S, l, T, b2, b3, as, b4, b5 int32
	var b6, b7, n, b8, b9, y, d, eu, ev, ew, at, ex, ey, ca, cb, f int32
	var ez, au, eA, eB, cc, cd, eC, av, eD, eE, ce, cf, eF, aw, eG, eH int32
	var cg, ch, eI, o, eJ, ci, eK, eL, eM, eN, eO, ax, U, eP, cj, eQ int32
	var eR, eS, eT, eU, ay, ck, B, cl, e, cm, V, cn, eV, eW, eX, co int32
	var az, cp, cq, cr, cs, eY, ct, aA, aB, cu, W, eZ, e0, cv, C, e1 int32
	var cw, cx, cy, cz, cA, cB, cC, cD, aC, X, cE, e2, e3, e4, e5, cF int32
	var cG, cH, cI, aD, Y, cJ, cK, cL, cM, cN, cO, cP, cQ, aE, cR, e6 int32
	var cS, e7, cT, cU, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = db, dc, dj, dE, dF, dM, d7, d8, ef, ey, eB, eE, eH, eO, eU, e5
	cV = m.G0
	b = cV - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Z = l1 + 16
	aa = cW + u
p:
	z = 0
	aF = Fn4244(m, Z, u, l2, z, 20215296, 1, 2, z, z, b+116)
	a = m.M
	if aF == z {
		c = z
		goto a
	}
	ab = aF
	aG = aa
K:
	if aG == 1 {
		p = 0
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	p = cX
L:
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cY&2 == 0 {
		goto M
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[44]))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	aH = c0 + -1
	ac = cZ + aH*28
	aI = ac + 91548
	if 10 < uint32(aH) {
		goto N
	}
	aJ = ac + 97240
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	if c1 == l0 {
		goto P
	}
	aK = aJ
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	E = c2
R:
	ad = 20294852
	c4 = m.G0
	r = c4 - 16
	m.G0 = r
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ae == 20193232 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	if c5&536870912 != 0 {
		goto i
	}
	c6 = Fn2627(m, ae, 20193232)
	a = m.M
	if c6 != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	h = 0
d:
	m.G0 = r + 16
	if h != 0 {
		goto S
	}
	af = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if aV == af {
		aW = af
		goto T
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	aW = df
T:
	if aW != 0 {
		c = af
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 20294852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	dj = Fn4103(m, di, 16858998, b)
	a = m.M
	c = dh
a:
	m.G0 = b + 128
	return c
J:
	D = l1 + 16
	if D == 0 {
		Z = D
		aa = u
		goto p
	}
	if 2 <= uint32(u+-1) {
		Z = D
		aa = u
		goto p
	}
	ab = D
	aG = u
	goto K
S:
	aX = 0
	if h != 0 {
		goto U
	}
	Fn4147(m, 16960771, 714)
	a = m.M
q:
	a5 = -1
V:
	k = a5
r:
	if k < 0 {
		c = aX
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dr&2 == 0 {
		goto W
	}
	ds = *(*int32)(unsafe.Add(a, _consts[44]))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	a6 = dt + -1
	ai = ds + a6*28
	a7 = ai + 91548
	if 10 < uint32(a6) {
		goto X
	}
	a8 = ai + 97240
Y:
	du = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	if du == l0 {
		goto Z
	}
	a9 = a8
aa:
	dv = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	I = dv
ab:
	aj = 20294820
	dx = m.G0
	s = dx - 16
	m.G0 = s
	ak = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ak == 20193232 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dy&536870912 != 0 {
		goto j
	}
	dz = Fn2627(m, ak, 20193232)
	a = m.M
	if dz != 0 {
		goto j
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	i = 0
e:
	m.G0 = s + 16
	if i != 0 {
		goto ac
	}
	bk = 0
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if bl == bk {
		bm = bk
		goto ad
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = dI
ad:
	if bm != 0 {
		c = aX
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 20294820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	dM = Fn4103(m, dL, 16858998, b+16)
	a = m.M
	c = dK
	goto a
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	E = c3
	goto R
N:
	aJ = aI
	goto O
P:
	aK = aI
	goto Q
i:
	c7 = *(*int32)(unsafe.Add(a, _consts[46]))
	if c7 != 20225472 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, _consts[47]))
	if aL != -1 {
		aU = aL
		goto s
	}
ae:
	aM = Fn2165(m, ad)
	a = m.M
	if aM != -1 {
		aU = aM
		goto s
	}
	F = 0
	v = Fn4125(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	if c8 == aN {
		goto af
	}
	Fn4105(m, v)
	a = m.M
	h = F
	goto d
s:
	dc = Fn1781(m, E, ad, aU, r+12)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = dd
	goto d
af:
	aO = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if aO != 20193232 {
		goto ag
	}
	aQ = 17036955
	aR = aN
ah:
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	db = Fn4103(m, aR, aQ, r)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		h = F
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		h = F
		goto d
	}
	Fn2144(m, v)
	a = m.M
	h = F
	goto d
ag:
	c9 = Fn2627(m, aO, 20193232)
	a = m.M
	if c9 != 0 {
		goto ai
	}
	aP = 17036996
aj:
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = aP
	aR = da
	goto ah
ai:
	aP = 17036955
	goto aj
U:
	dk = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+87))))
	if dl&1 == 0 {
		dm = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dm, 16951298)
		a = m.M
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if !(15 < uint32(G)) {
		dn = *(*int32)(unsafe.Add(a, uint32(h+12)))
		k = dn * (1 - G&3)
		goto r
	}
	aY = 3
	aZ = int32(uint32(G) >> (uint(aY) % 32))
	a0 = G & aY
	a1 = aZ<<2 + h
	do = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ag = do
	ah = a1 + 4
	a2 = aZ + -1
ak:
	if 3 < uint32(ag) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ah)))
	H = dp | ag<<30
	a3 = a2 + -1
	if 0 < a3 {
		ag = H
		ah = ah + -4
		a2 = a3
		goto ak
	}
	if H < 0 {
		goto al
	}
	k = H * (1 - a0)
	goto r
k:
	dq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dq, 16803312)
	a = m.M
	goto q
al:
	if uint32(a0) < 2 {
		goto k
	}
	a4 = -2147483648
	if H == a4 {
		a5 = a4
		goto V
	}
	goto k
ac:
	bn = 0
	if i != 0 {
		goto am
	}
	Fn4147(m, 16960771, 714)
	a = m.M
t:
	bv = -1
an:
	g = bv
u:
	if g < 0 {
		c = bn
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dU&2 == 0 {
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, _consts[44]))
	dW = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	bw = dW + -1
	an = dV + bw*28
	bx = an + 91548
	if 10 < uint32(bw) {
		goto ap
	}
	by = an + 97240
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	if dX == l0 {
		goto ar
	}
	bz = by
as:
	dY = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	N = dY
at:
	ao = 20294892
	d0 = m.G0
	t = d0 - 16
	m.G0 = t
	ap = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ap == 20193232 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if d1&536870912 != 0 {
		goto l
	}
	d2 = Fn2627(m, ap, 20193232)
	a = m.M
	if d2 != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	j = 0
f:
	m.G0 = t + 16
	if j != 0 {
		goto au
	}
	bK = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, uint32(ea+88)))
	if bL == bK {
		bM = bK
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = eb
av:
	if bM != 0 {
		c = bn
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20294892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	ef = Fn4103(m, ee, 16858998, b+32)
	a = m.M
	c = ed
	goto a
W:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	I = dw
	goto ab
X:
	a8 = a7
	goto Y
Z:
	a9 = a7
	goto aa
j:
	dA = *(*int32)(unsafe.Add(a, _consts[48]))
	if dA != 20225472 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, _consts[49]))
	if ba != -1 {
		bj = ba
		goto v
	}
aw:
	bb = Fn2165(m, aj)
	a = m.M
	if bb != -1 {
		bj = bb
		goto v
	}
	J = 0
	w = Fn4125(m)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	if dB == bc {
		goto ax
	}
	Fn4105(m, w)
	a = m.M
	i = J
	goto e
v:
	dF = Fn1781(m, I, aj, bj, s+12)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = dG
	goto e
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bd != 20193232 {
		goto ay
	}
	bf = 17036955
	bg = bc
az:
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	dE = Fn4103(m, bg, bf, s)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		i = J
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		i = J
		goto e
	}
	Fn2144(m, w)
	a = m.M
	i = J
	goto e
ay:
	dC = Fn2627(m, bd, 20193232)
	a = m.M
	if dC != 0 {
		goto aA
	}
	be = 17036996
aB:
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = be
	bg = dD
	goto az
aA:
	be = 17036955
	goto aB
am:
	dN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+87))))
	if dO&1 == 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dP, 16951298)
		a = m.M
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if !(15 < uint32(K)) {
		dQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
		g = dQ * (1 - K&3)
		goto u
	}
	bo = 3
	bp = int32(uint32(K) >> (uint(bo) % 32))
	bq = K & bo
	br = bp<<2 + i
	dR = *(*int32)(unsafe.Add(a, uint32(br+8)))
	al = dR
	am = br + 4
	bs = bp + -1
aC:
	if 3 < uint32(al) {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	L = dS | al<<30
	bt = bs + -1
	if 0 < bt {
		al = L
		am = am + -4
		bs = bt
		goto aC
	}
	if L < 0 {
		goto aD
	}
	g = L * (1 - bq)
	goto u
m:
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dT, 16803312)
	a = m.M
	goto t
aD:
	if uint32(bq) < 2 {
		goto m
	}
	bu = -2147483648
	if L == bu {
		bv = bu
		goto an
	}
	goto m
au:
	if j != 0 {
		goto aE
	}
	Fn4147(m, 16960771, 714)
	a = m.M
w:
	bU = -1
aF:
	R = bU
x:
	if 0 <= R {
		goto aG
	}
	c = 0
	goto a
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	N = dZ
	goto at
ap:
	by = bx
	goto aq
ar:
	bz = bx
	goto as
l:
	d3 = *(*int32)(unsafe.Add(a, _consts[50]))
	if d3 != 20225472 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	if bA != -1 {
		bJ = bA
		goto y
	}
aH:
	bB = Fn2165(m, ao)
	a = m.M
	if bB != -1 {
		bJ = bB
		goto y
	}
	O = 0
	x = Fn4125(m)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	if d4 == bC {
		goto aI
	}
	Fn4105(m, x)
	a = m.M
	j = O
	goto f
y:
	d8 = Fn1781(m, N, ao, bJ, t+12)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = d9
	goto f
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bD != 20193232 {
		goto aJ
	}
	bF = 17036955
	bG = bC
aK:
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	d7 = Fn4103(m, bG, bF, t)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		j = O
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		j = O
		goto f
	}
	Fn2144(m, x)
	a = m.M
	j = O
	goto f
aJ:
	d5 = Fn2627(m, bD, 20193232)
	a = m.M
	if d5 != 0 {
		goto aL
	}
	bE = 17036996
aM:
	d6 = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = bE
	bG = d6
	goto aK
aL:
	bE = 17036955
	goto aM
aG:
	if q != 0 {
		goto aN
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if bX == bV {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if en != 0 {
		y = bV
		goto c
	}
aO:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, bW, ep, 16920368)
	a = m.M
	d = eo
n:
	if d != 0 {
		goto aP
	}
	c = 0
	goto a
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+87))))
	if eh&1 == 0 {
		ei = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ei, 16951298)
		a = m.M
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(P)) {
		ej = *(*int32)(unsafe.Add(a, uint32(j+12)))
		R = ej * (1 - P&3)
		goto x
	}
	bN = 3
	bO = int32(uint32(P) >> (uint(bN) % 32))
	bP = P & bN
	bQ = bO<<2 + j
	ek = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	aq = ek
	ar = bQ + 4
	bR = bO + -1
aQ:
	if 3 < uint32(aq) {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	Q = el | aq<<30
	bS = bR + -1
	if 0 < bS {
		aq = Q
		ar = ar + -4
		bR = bS
		goto aQ
	}
	if Q < 0 {
		goto aR
	}
	R = Q * (1 - bP)
	goto x
o:
	em = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, em, 16803312)
	a = m.M
	goto w
aR:
	if uint32(bP) < 2 {
		goto o
	}
	bT = -2147483648
	if Q == bT {
		bU = bT
		goto aF
	}
	goto o
aP:
	if p == 0 {
		goto z
	}
	eu = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+87))))
	if ev&32 != 0 {
		goto z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ew
	at = 0
	ex = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = Fn4103(m, ex, 16783160, b+112)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		c = at
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		c = at
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = at
	goto a
c:
	d = y
	goto n
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bY == 20187664 {
		goto aS
	}
	if bY != 20216096 {
		goto aT
	}
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		y = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
	d = q
	goto n
aT:
	A = Fn571(m, q)
	a = m.M
	if A != 0 {
		goto aU
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	er = Fn4121(m, b1, eq)
	a = m.M
	if er == b0 {
		y = b0
		goto c
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, b1, et, 16935406)
	a = m.M
	d = es
	goto n
aU:
	S = 0
	l = Fn1558(m, S)
	a = m.M
	if l == S {
		n = S
		goto g
	}
	T = Fn1575(m, l, A)
	a = m.M
	if T != 0 {
		goto aV
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		n = S
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	as = 0
	if b3 == as {
		b6 = as
		b7 = l
		goto A
	}
	n = as
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		y = n
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		y = n
		goto c
	}
	Fn2144(m, A)
	a = m.M
	y = n
	goto c
A:
	Fn2144(m, b7)
	a = m.M
	n = b6
	goto g
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if !(b4 <= 1073741823) {
		n = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		n = l
		goto g
	}
	b6 = l
	b7 = T
	goto A
z:
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if k == g {
		goto aW
	}
	if k <= f {
		goto aX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	au = 0
	eA = *(*int32)(unsafe.Add(a, _consts[2]))
	eB = Fn4103(m, eA, 17029519, b+80)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		c = au
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		c = au
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = au
	goto a
B:
	eI = m.G0
	o = eI - 32
	m.G0 = o
	eJ = Fn2608(m, l0)
	a = m.M
	ci = Fn1801(m, eJ, 20294820)
	a = m.M
	if ci != 0 {
		goto aY
	}
	eK = Fn4117(m)
	a = m.M
	if eK != 0 {
		e = 0
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eL
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	eO = Fn4103(m, eN, 16858998, o)
	a = m.M
	e = eM
b:
	m.G0 = o + 32
	if e == 0 {
		goto aZ
	}
	if f == 0 {
		goto a0
	}
	cm = 16
	V = 0
	cn = f
a1:
	eV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV+87))))
	if eW&2 == 0 {
		co = d + cm
		goto a2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	co = eX
a2:
	az = *(*int32)(unsafe.Add(a, uint32(co+V)))
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(e+cm+V))) = az
	cq = cn + -1
	if cq != 0 {
		V = V + 4
		cn = cq
		goto a1
	}
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto C
	}
	Fn2144(m, d)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if eY < 1 {
		goto D
	}
	if g <= f {
		goto E
	}
	ct = 20
	aA = f*ct - R*ct
	aB = f<<2 + e + 16
	cu = g - f
	W = 0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+aA)))
	cv = b + 124
	C = Fn3052(m, e0)
	a = m.M
	if C != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cy = -1
a6:
	if -1 < cy {
		goto a7
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto F
	}
	Fn2144(m, e)
	a = m.M
F:
	c = 0
	goto a
aW:
	if f == k {
		goto B
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aw = 0
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = Fn4103(m, eG, 17029580, b+64)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		c = aw
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		c = aw
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = aw
	goto a
aX:
	if uint32(f) <= uint32(g) {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	av = 0
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = Fn4103(m, eD, 17029459, b+96)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		c = av
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		c = av
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = av
	goto a
aZ:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if cT <= 1073741823 {
		goto a8
	}
	c = 0
	goto a
aY:
	ax = 0
	U = Fn1656(m, ci)
	a = m.M
	if U < ax {
		e = ax
		goto b
	}
	eP = Fn2608(m, l0)
	a = m.M
	cj = Fn1801(m, eP, 20294852)
	a = m.M
	if cj != 0 {
		goto a9
	}
	eQ = Fn4117(m)
	a = m.M
	if eQ != 0 {
		e = ax
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eR
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[2]))
	eU = Fn4103(m, eT, 16858998, o+16)
	a = m.M
	e = eS
	goto b
a9:
	ay = 0
	ck = Fn1656(m, cj)
	a = m.M
	if ck < ay {
		e = ay
		goto b
	}
	B = Fn4222(m, l0, U)
	a = m.M
	if B == 0 {
		e = ay
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ck
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	if U == 0 {
		goto G
	}
	cl = U << 2
	if cl == 0 {
		goto G
	}
	base.MemoryFill(m, B+16, int32(0), cl)
G:
	e = B
	goto b
h:
	cN = *(*int32)(unsafe.Add(a, _consts[44]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+3836)))
	cP = cO + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aE = e + -8
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aE
	cR = e + -4
	e6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ | e6&3
	cS = cN + 3824
	e7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP))) = aE
	c = e
	goto a
D:
	if g <= f {
		goto h
	}
	cH = 1
	if (g-f)&cH == 0 {
		aD = f
		goto ba
	}
	cI = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < cI {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = cI + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(e+16+f<<2))) = 20198636
	aD = f + 1
ba:
	if g == f+cH {
		goto h
	}
	Y = aD<<2 + e + 20
	cJ = g - aD
bc:
	cK = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = cK + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(Y+-4))) = 20198636
	cL = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < cL {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = cL + 1
be:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 20198636
	cM = cJ + -2
	if cM != 0 {
		Y = Y + 8
		cJ = cM
		goto bc
	}
	goto h
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int32)(unsafe.Add(a, _consts[2]))
	e5 = Fn4103(m, e4, 17027188, b+48)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if cF <= 1073741823 {
		goto bf
	}
	c = 0
	goto a
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if e2 <= X {
		goto h
	}
	goto E
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cB != 0 {
		goto bh
	}
	cC = 20198636
	cD = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < cD {
		aC = cC
		X = W
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = cD + 1
	aC = cC
	X = W
H:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	cE = cu + -1
	if cE != 0 {
		aA = aA + 20
		aB = aB + 4
		cu = cE
		W = X
		goto a4
	}
	goto bg
a5:
	e1 = Fn1799(m, p, C, cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto I
	}
	Fn2144(m, C)
	a = m.M
I:
	cy = e1
	goto a6
bh:
	aC = cB
	X = W + 1
	goto H
bf:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		c = 0
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = 0
	goto a
a8:
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		c = 0
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = 0
	goto a
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, cm, cn, co, cp, cq, cr, g, aw, cs, ax, E, ct, cu int32
	var ay, az, cv, aA, cw, cx, cy, cz, F, aB, G, u, aC, cA, H, aD int32
	var I, aE, cB, aF, J, aG, K, aH, aI, i, aJ, cC, n, d, aK, cD int32
	var cE, aL, L, aM, N, cF, aN, aO, cG, cH, cI, aP, cJ, cK, cL, aQ int32
	var aR, aS, v, w, cM, cN, aT, o, aU, aV, aW, aX, O, aY, cO, aZ int32
	var cP, e, cQ, a0, a1, cR, a2, P, a3, a4, x, j, f, k, a5, Q int32
	var a6, cS, cT, cU, a7, R, a8, a9, cV, ba, bb, bc, r, cW, cX, cY int32
	var bd, S, be, bf, cZ, bg, bh, bi, bj, T, bk, U, V, bl, bm, bn int32
	var bo, W, X, l, Y, bp, bq, c0, br, Z, y, bs, z, A, c1, aa int32
	var bt, c2, bu, bv, bw, s, ab, c3, B, c4, ac, ad, bx, by, c5, c6 int32
	var c7, c8, ae, bz, c9, C, af, bA, da, bB, bC, bD, bE, ag, ah, bF int32
	var db, D, ai, dc, aj, bG, dd, de, df, t, dg, bH, bI, p, q, dh int32
	var di, bJ, dj, dk, dl, dm, dn, do, bK, bL, ak, bM, bN, bO, al, am int32
	var dp, dq, bP, bQ, bR, bS, dr, ds, h, bT, dt, du, bU, an, bV, ao int32
	var dv, bW, bX, dw, dx, dy, bY, dz, dA, dB, ap, bZ, b0, b1, dC, dD int32
	var dE, b2, b3, dF, dG, dH, b4, aq, b5, ar, dI, b6, b7, dJ, dK, dL int32
	var b8, dM, dN, dO, b9, ca, cb, as, cc, cd, ce, cf, at, cg, au, av int32
	var dP, ch, dQ, dR, ci, cj, dS, dT, dU, dV, c int32
	_, _, _, _, _, _ = cn, cr, cz, c7, dE, dV
	ck = m.G0
	b = ck - 176
	m.G0 = b
	if l1 != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16965074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	cn = Fn4103(m, cm, 17046949, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 176
	return c
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if co&1 != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16965074
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
		cq = *(*int32)(unsafe.Add(a, _consts[2]))
		cr = Fn4103(m, cq, 17047038, b+96)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 16965074
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	g = -1
	aw = b + 80
	cs = m.G0
	ax = 16
	E = cs - ax
	m.G0 = E
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aw
	cu = Fn5018(m, ct, 16965161, 16984598, aw)
	a = m.M
	m.G0 = E + ax
	if cu < 0 {
		c = g
		goto a
	}
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(l1+ay)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if cv&ay == 0 {
		aA = 12
		cw = *(*int32)(unsafe.Add(a, uint32(az+aA)))
		cx = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
		cy = *(*int32)(unsafe.Add(a, _consts[2]))
		cz = Fn4103(m, cy, 16858057, b+16)
		a = m.M
		c = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if F == 0 {
		goto E
	}
	if F < 1 {
		goto j
	}
	aB = l1 + 16
	if l0 == 20217688 {
		goto F
	}
	G = 0
G:
	u = *(*int32)(unsafe.Add(a, uint32(aB+G<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(aC+84)))
	if 0 <= cA {
		ci = aC
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if H == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aD < 1 {
		goto l
	}
	I = H + 16
	aE = aD
I:
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if cB == l0 {
		goto c
	}
	aF = aE + -1
	if aF == 0 {
		goto l
	}
	I = I + 4
	aE = aF
	goto I
k:
	cj = 12
	dS = *(*int32)(unsafe.Add(a, uint32(ci+cj)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+cj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	dV = Fn4103(m, dU, 17046106, b+48)
	a = m.M
	c = g
	goto a
c:
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dR, 16926111)
	a = m.M
	c = g
	goto a
F:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ch+84)))
	if -1 < dQ {
		ci = ch
		goto k
	}
	goto c
f:
	Fn2144(m, av)
	a = m.M
	c = au
	goto a
d:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if dF != l1 {
		goto J
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dG&2 == 0 {
		goto m
	}
	dH = Fn4217(m, d)
	a = m.M
	if dH == 0 {
		goto n
	}
	b4 = d + -8
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aq == 0 {
		goto n
	}
	b5 = -4
	ar = d + b5
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	b6 = dI & b5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq
	b7 = aq + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dJ&3 | b6
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = dK
	dL = *(*int32)(unsafe.Add(a, _consts[44]))
	b8 = dL + 3824
	dM = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM + -1
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dN & 1
n:
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dO {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1342177280
m:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	if ca != 0 {
		goto o
	}
	Fn2144(m, l1)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		c = g
		goto a
	}
	as = -1
	cc = cb + as
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc == 0 {
		au = as
		av = i
		goto f
	}
	c = as
	goto a
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
E:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = Fn4103(m, dD, 17040160, b+32)
	a = m.M
	c = g
	goto a
j:
	i = Fn2644(m, l1)
	a = m.M
	if i == 0 {
		c = g
		goto a
	}
	aJ = 0
	cC = Fn2758(m, l0, i, 16965074, aJ)
	a = m.M
	if cC == aJ {
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aK {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK + 1
K:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cD&2 == 0 {
		goto q
	}
	cE = Fn4217(m, l1)
	a = m.M
	if cE == 0 {
		goto r
	}
	aL = l1 + -8
	L = *(*int32)(unsafe.Add(a, uint32(aL)))
	if L == 0 {
		goto r
	}
	aM = -4
	N = l1 + aM
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = cF & aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	aO = L + 4
	cG = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG&3 | aN
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH
	cI = *(*int32)(unsafe.Add(a, _consts[44]))
	aP = cI + 3824
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + -1
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cK & 1
r:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
q:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = l1
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = i
	aR = 0
	aS = 0
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	if w == aS {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53]))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54]))) = cN + -1
	Fn2197(m, w)
	a = m.M
	o = w
N:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	O = o + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = O
	aY = o + -4
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | cO&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aR
	aZ = aU + 3824
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cP + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	e = o
O:
	if e == 0 {
		goto d
	}
	cQ = Fn2759(m, l0, e)
	a = m.M
	if cQ < 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if cR != l1 {
		C = 0
		goto Q
	}
	Fn2681(m, l0, d)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a2 < 1 {
		bq = 0
		goto R
	}
	P = l1 + 16
	a3 = 0
	a4 = a2
S:
	x = -1
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Fn1667(m, l0)
	a = m.M
	if f == 0 {
		l = x
		goto b
	}
	k = Fn3363(m, l0, 0)
	a = m.M
	if k != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		l = x
		goto b
	}
	Q = -1
	a6 = a5 + Q
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 == 0 {
		W = Q
		X = f
		goto g
	}
	l = Q
b:
	if -1 < l {
		goto U
	}
	Y = x
V:
	bp = a4 + -1
	if bp != 0 {
		P = P + 4
		a3 = Y
		a4 = bp
		goto S
	}
	bq = Y
R:
	c0 = 0
	br = *(*int32)(unsafe.Add(a, _consts[55]))
	if br == c0 {
		goto W
	}
	Z = 20218128
	y = br
X:
	bs = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if y != 0 {
		goto Y
	}
	bu = b + 128
Z:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bw == bv {
		ae = y
		goto t
	}
	s = bw
	ab = b + 128
aa:
	if uint32(s) <= 20218128 {
		ad = s
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	B = s
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(B+-24)))
	if c4 != c3 {
		ad = B
		goto u
	}
	ac = B + -28
	if 20218128 < uint32(ac) {
		B = ac
		goto ab
	}
	ad = ac
u:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	bx = ab + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by != 0 {
		s = by
		ab = bx
		goto aa
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c5 == 0 {
		ae = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 128
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = Fn2744(m, l0, bs, b+120)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[55]))
	ae = c8
t:
	bz = Z + 28
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c9 != 0 {
		Z = bz
		y = ae
		goto X
	}
W:
	Fn2618(m, l0)
	a = m.M
	C = bq
Q:
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if af != 0 {
		goto ac
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto j
v:
	aI = G + 1
	if aI != F {
		G = aI
		goto G
	}
	goto ad
l:
	K = u
ae:
	if K == l0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if aH != 0 {
		K = aH
		goto ae
	}
	goto v
H:
	J = u
af:
	if J == l0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if aG != 0 {
		J = aG
		goto af
	}
	goto v
ag:
	e = aS
	goto O
M:
	aT = Fn4220(m, 20187664)
	a = m.M
	if aT == 0 {
		goto ag
	}
	o = aT
	goto N
P:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag+-1 < 0 {
		goto p
	}
	ah = ag<<2 + -4
	bF = ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(e+12)))
	D = *(*int32)(unsafe.Add(a, uint32(db+ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	ai = b + 64
	dc = m.G0
	aj = dc - 16
	m.G0 = aj
	bG = 4
	dd = *(*int32)(unsafe.Add(a, uint32(D+bG)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+87))))
	if de&bG != 0 {
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, df, 16924280)
	a = m.M
e:
	m.G0 = aj + 16
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = bR + 172
	dr = *(*int32)(unsafe.Add(a, uint32(bS)))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dr != ds {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bT + 1
aj:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bR+84))))
	if dt&2 == 0 {
		goto i
	}
	du = Fn4217(m, h)
	a = m.M
	if du == 0 {
		goto w
	}
	bU = h + -8
	an = *(*int32)(unsafe.Add(a, uint32(bU)))
	if an == 0 {
		goto w
	}
	bV = -4
	ao = h + bV
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	bW = dv & bV
	*(*int32)(unsafe.Add(a, uint32(bW))) = an
	bX = an + 4
	dw = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dw&3 | bW
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = dx
	dy = *(*int32)(unsafe.Add(a, _consts[44]))
	bY = dy + 3824
	dz = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dz + -1
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA & 1
w:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1342177280
i:
	*(*int32)(unsafe.Add(a, uint32(bS))) = h
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0
	if b0 != 0 {
		goto h
	}
	Fn2144(m, ap)
	a = m.M
h:
	b1 = bF + -1
	if 0 < b1 {
		ah = ah + -4
		bF = b1
		goto ah
	}
	goto p
g:
	Fn2144(m, X)
	a = m.M
	l = W
	goto b
T:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if cS&2 == 0 {
		goto ak
	}
	cT = *(*int32)(unsafe.Add(a, _consts[44]))
	cU = *(*int32)(unsafe.Add(a, uint32(j+180)))
	a7 = cU + -1
	R = cT + a7*28
	a8 = R + 91548
	if 10 < uint32(a7) {
		goto al
	}
	a9 = R + 97240
am:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	if cV == j {
		goto an
	}
	ba = a9
ao:
	bb = ba + 20
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		U = bc
		goto x
	}
	r = Fn1776(m)
	a = m.M
	if r == 0 {
		goto aq
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if cW&2 == 0 {
		goto ar
	}
	cX = *(*int32)(unsafe.Add(a, _consts[44]))
	cY = *(*int32)(unsafe.Add(a, uint32(j+180)))
	bd = cY + -1
	S = cX + bd*28
	be = S + 91548
	if 10 < uint32(bd) {
		goto as
	}
	bf = S + 97240
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	if cZ == j {
		goto au
	}
	bg = bf
av:
	*(*int32)(unsafe.Add(a, uint32(bg+20))) = r
	U = r
x:
	V = Fn1807(m, U, f, k)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto y
	}
	Fn2144(m, k)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		l = V
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		l = V
		goto b
	}
	W = V
	X = f
	goto g
ak:
	bb = j + 180
	goto ap
al:
	a9 = a8
	goto am
an:
	ba = a8
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(j+180))) = r
	U = r
	goto x
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto z
	}
	Fn2144(m, f)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		l = x
		goto b
	}
	T = -1
	bk = bj + T
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		W = T
		X = k
		goto g
	}
	l = T
	goto b
as:
	bf = be
	goto at
au:
	bg = be
	goto av
U:
	Y = a3
	goto V
Y:
	z = 20218128
	A = b + 128
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if c1 != bs {
		aa = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	aa = A + 4
ax:
	bt = z + 28
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if c2 != 0 {
		z = bt
		A = aa
		goto aw
	}
	bu = aa
	goto Z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto B
	}
	Fn2144(m, d)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		c = C
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE == 0 {
		au = C
		av = n
		goto f
	}
	c = C
	goto a
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[56]))))
	if bA == 255 {
		goto A
	}
	da = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[56]))) = uint8(da)
	goto A
ai:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	t = *(*int32)(unsafe.Add(a, uint32(D+8)))
	dg = Fn4245(m, 17063712, t, 2, 3)
	a = m.M
	if dg == 0 {
		goto e
	}
	if t < 1 {
		goto e
	}
	bH = t & 3
	if uint32(t) < 4 {
		bM = 0
		bN = ai
		goto ay
	}
	bI = 0
	p = D + 28
	q = ai
az:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	di = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	bJ = 4
	dj = *(*int32)(unsafe.Add(a, uint32(q+bJ)))
	dk = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	bK = 16
	bL = q + bK
	ak = bI + bJ
	if t&2147483644 != ak {
		bI = ak
		p = p + bK
		q = bL
		goto az
	}
	if bH == 0 {
		goto e
	}
	bM = ak
	bN = bL
ay:
	bO = bH
	al = bM<<2 + D + 16
	am = bN
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	bP = 4
	bQ = bO + -1
	if bQ != 0 {
		bO = bQ
		al = al + bP
		am = am + bP
		goto aA
	}
	goto e
J:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto C
	}
	Fn2144(m, d)
	a = m.M
C:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		c = g
		goto a
	}
	at = -1
	cg = cf + at
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		c = at
		goto a
	}
	au = at
	av = n
	goto f
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b2, g, f, O, P, ar, as, q, h, B, C, k, r, at, b3, au int32
	var b4, av, b5, aw, b6, ax, b7, ay, b8, az, aA, s, aB, aC, b9, ca int32
	var aD, cb, aE, cc, aF, cd, aG, ce, aH, cf, aI, cg, Q, aJ, ch, i int32
	var u, ci, aK, aL, v, aM, cj, ck, aN, aO, aP, aQ, R, cl, S, aR int32
	var aS, cm, cn, T, co, cp, U, aT, aU, d, aV, aW, aX, aY, aZ, c int32
	var a0, a1, cq, cr, cs, ct, cu, cv, cw, a2, V, p, a3, w, a4, W int32
	var x, y, X, a5, cx, a6, cy, a7, cz, a8, cA, a9, cB, ba, cC, Y int32
	var Z, cD, aa, cE, bb, ab, bc, cF, bd, cG, l, be, cH, cI, cJ, cK int32
	var cL, cM, cN, D, bf, bg, ac, bh, cO, cP, bi, bj, b, cQ, cR, cS int32
	var cT, E, bk, cU, cV, cW, cX, cY, z, cZ, ad, c0, bl, j, c1, bm int32
	var c2, bn, F, G, c3, bo, c4, bp, bq, A, br, c5, c6, ae, c7, af int32
	var bs, t, bt, ag, bu, ah, c8, c9, bv, bw, da, db, H, bx, dc, dd int32
	var de, df, dg, by, dh, di, ai, bz, bA, I, aj, bB, dj, J, bC, ak int32
	var dk, dl, bD, bE, al, dm, dn, bF, bG, am, do, dp, bH, dq, an, bI int32
	var bJ, bK, bL, bM, dr, bN, ao, bO, K, bP, ds, n, bQ, dt, du, dv int32
	var dw, dx, dy, dz, L, bR, bS, ap, bT, dA, dB, bU, dC, bV, dD, o int32
	var bW, dE, dF, dG, dH, dI, dJ, dK, N, bX, bY, bZ, aq, b0, dL, dM int32
	var b1, e int32
	_, _, _, _, _ = cp, cE, cX, dg, dr
	b2 = m.G0
	g = b2 - 64
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = f + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P <= O {
		c = O
		goto d
	}
	ar = l2 + 48
	as = 2
	q = l0 + 28
	h = O
	B = f<<1 + as
	C = f<<(uint(as)%32) + 4
C:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = k & 32
	at = int32(uint32(k)>>2) & 7
	b3 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b3 != 20226272 {
		goto D
	}
	switch at + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if r == 0 {
		goto G
	}
	if k&64 != 0 {
		goto H
	}
	ay = 28
I:
	az = l0 + ay
J:
	aA = *(*int32)(unsafe.Add(a, uint32(az+C)))
	if 65535 < uint32(aA) {
		goto c
	}
	s = aA
r:
	if s == 0 {
		c = h
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8+int32(uint32(s)>>11)))))
	if aB == 255 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aB<<4+int32(uint32(s)>>7)&15))))
	if aC == 255 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b9<<4+aC<<7+s&127))))
	if ca == 0 {
		goto c
	}
	c = h
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a0 != 0 {
		a3 = a0
		goto K
	}
	a1 = 1
	if l6 == 0 {
		V = a1
		goto n
	}
	cq = Fn12679(m, l6, 16798100)
	a = m.M
	if cq == 0 {
		V = a1
		goto n
	}
	cr = Fn12679(m, l6, 16918738)
	a = m.M
	if cr != 0 {
		goto L
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	a3 = p
K:
	w = -1
	switch a3 + w {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 3:
		goto f
	case 6:
		goto O
	}
	b = Fn3101(m, l6, l5, 16874814, 16998410, l0, l3, f, c, g+16)
	a = m.M
	if b == 0 {
		e = w
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+87))))
	if cR&8 == 0 {
		goto P
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	cT = m.G0
	E = cT - 16
	m.G0 = E
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if cU&8 != 0 {
		goto Q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	cX = Fn4103(m, cW, 16944285, E)
	a = m.M
	z = -1
R:
	m.G0 = E + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(l8)))
	ad = z + cZ
	if ad <= cS {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	bl = c0 << 1
	if bl < ad {
		goto S
	}
	j = bl
T:
	if -1 < j {
		goto U
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, c1, 17003519)
	a = m.M
	t = -1
g:
	if t == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bt {
		e = w
		goto a
	}
	ag = -1
	bu = bt + ag
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu == 0 {
		K = ag
		goto l
	}
	e = ag
a:
	m.G0 = g + 64
	return e
h:
	e = -1
	goto a
V:
	c = P
	goto d
c:
	aZ = h + 1
	if P != aZ {
		h = aZ
		B = B + 2
		C = C + 4
		goto C
	}
	goto V
D:
	switch at + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	if r == 0 {
		goto Y
	}
	if k&64 != 0 {
		goto Z
	}
	aH = 28
aa:
	aI = l0 + aH
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(aI+C)))
	Q = cg
t:
	aJ = 16
	ch = m.G0
	i = ch - aJ
	m.G0 = i
	u = Fn1648(m, Q)
	a = m.M
	if u != 0 {
		goto ac
	}
	d = 0
b:
	m.G0 = i + 16
	if d == 0 {
		goto h
	}
	if d == 20198636 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		c = h
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		c = h
		goto d
	}
	Fn2144(m, d)
	a = m.M
	c = h
	goto d
F:
	if r == 0 {
		goto ae
	}
	if k&64 != 0 {
		goto af
	}
	aw = 28
ag:
	ax = l0 + aw
ah:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ax+B))))
	s = b7
	goto r
E:
	if r == 0 {
		goto ai
	}
	if k&64 != 0 {
		goto aj
	}
	au = 28
ak:
	av = l0 + au
al:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(av+h))))
	s = b5
	goto r
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	av = b4
	goto al
aj:
	au = 20
	goto ak
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = b6
	goto ah
af:
	aw = 20
	goto ag
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	az = b8
	goto J
H:
	ay = 20
	goto I
X:
	if r == 0 {
		goto am
	}
	if k&64 != 0 {
		goto an
	}
	aF = 28
ao:
	aG = l0 + aF
ap:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aG+B))))
	Q = ce
	goto t
W:
	if r == 0 {
		goto aq
	}
	if k&64 != 0 {
		goto ar
	}
	aD = 28
as:
	aE = l0 + aD
at:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aE+h))))
	Q = cc
	goto t
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = cb
	goto at
ar:
	aD = 20
	goto as
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = cd
	goto ap
an:
	aF = 20
	goto ao
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = cf
	goto ab
Z:
	aH = 20
	goto aa
ac:
	ci = Fn508(m, l2, u, i+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto u
	}
	Fn2144(m, u)
	a = m.M
u:
	if ci == 0 {
		d = 20198636
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if v != 0 {
		goto au
	}
	aM = 0
	cj = *(*int32)(unsafe.Add(a, _consts[58]))
	ck = Fn4122(m, cj)
	a = m.M
	if ck == aM {
		d = aM
		goto b
	}
	Fn4127(m)
	a = m.M
	d = 20198636
	goto b
au:
	aN = 20198636
	if v == aN {
		d = aN
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if aP&16777216 == 0 {
		goto av
	}
	aQ = Fn1654(m, v)
	a = m.M
	if uint32(aQ) < 256 {
		goto aw
	}
	R = 0
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cl, 17038141)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aR {
		d = R
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aS
	if aS != 0 {
		d = R
		goto b
	}
	Fn2144(m, S)
	a = m.M
	d = R
	goto b
av:
	if aP&134217728 != 0 {
		d = v
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	T = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	cp = Fn4103(m, co, 16848290, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		d = T
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aU
	if aU != 0 {
		d = T
		goto b
	}
	Fn2144(m, U)
	a = m.M
	d = T
	goto b
aw:
	*(*uint8)(unsafe.Add(a, uint32(g+aJ))) = uint8(aQ)
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = cm
	goto b
ad:
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = aY
	if aY != 0 {
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
	goto c
n:
	p = V
	goto e
L:
	cs = Fn12679(m, l6, 16936858)
	a = m.M
	if cs == 0 {
		p = 3
		goto e
	}
	ct = Fn12679(m, l6, 16916140)
	a = m.M
	if ct == 0 {
		p = 4
		goto e
	}
	cu = Fn12679(m, l6, 16936819)
	a = m.M
	if cu == 0 {
		p = 5
		goto e
	}
	cv = Fn12679(m, l6, 16809078)
	a = m.M
	if cv == 0 {
		p = 6
		goto e
	}
	cw = Fn12679(m, l6, 16936836)
	a = m.M
	if cw != 0 {
		goto ax
	}
	a2 = 7
ay:
	V = a2
	goto n
ax:
	a2 = 8
	goto ay
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	goto a
N:
	if c <= f {
		goto f
	}
	bU = c
az:
	dC = Fn3145(m, 63, l2, l7, l8)
	a = m.M
	switch dC + -1 {
	case 0:
		goto aA
	case 1:
		goto h
	default:
	}
	b1 = bU + -1
	if f != b1 {
		bU = b1
		goto az
	}
	goto f
M:
	bP = 16998410
	ds = m.G0
	n = ds - 32
	m.G0 = n
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bQ != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(n))) = 16874814
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	dt = *(*int32)(unsafe.Add(a, _consts[59]))
	du = Fn867(m, dt, 16835663, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = du
i:
	m.G0 = n + 32
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap == 0 {
		e = w
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if dA&64 == 0 {
		goto aC
	}
	Fn4111(m, bT, ap)
	a = m.M
aD:
	e = w
	goto a
O:
	if c <= f {
		goto f
	}
	a4 = 16
	W = l0 + 28
	x = f
aE:
	y = *(*int32)(unsafe.Add(a, uint32(l0+a4)))
	X = y & 32
	switch int32(uint32(y)>>2)&7 + -1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	if X == 0 {
		goto aH
	}
	if y&64 != 0 {
		goto aI
	}
	a9 = 28
aJ:
	ba = l0 + a9
aK:
	cC = *(*int32)(unsafe.Add(a, uint32(ba+x<<2)))
	Y = cC
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	Z = 16
	cD = m.G0
	aa = cD - Z
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	cE = Fn12663(m, g+Z, 16999293, g)
	a = m.M
	m.G0 = aa + Z
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bb == 0 {
		goto aL
	}
	ab = g + a4 | 1
	bc = bb
aM:
	cF = Fn3145(m, base.I32_extend8_s(bc), l2, l7, l8)
	a = m.M
	switch cF + -1 {
	case 0:
		goto aN
	case 1:
		goto h
	default:
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bi != 0 {
		ab = ab + 1
		bc = bi
		goto aM
	}
aL:
	bj = x + 1
	if bj != c {
		x = bj
		goto aE
	}
	goto f
aG:
	if X == 0 {
		goto aO
	}
	if y&64 != 0 {
		goto aP
	}
	a7 = 28
aQ:
	a8 = l0 + a7
aR:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a8+x<<1))))
	Y = cA
	goto v
aF:
	if X == 0 {
		goto aS
	}
	if y&64 != 0 {
		goto aT
	}
	a5 = 28
aU:
	a6 = l0 + a5
aV:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6+x))))
	Y = cy
	goto v
aS:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = cx
	goto aV
aT:
	a5 = 20
	goto aU
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	a8 = cz
	goto aR
aP:
	a7 = 20
	goto aQ
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	ba = cB
	goto aK
aI:
	a9 = 20
	goto aJ
aN:
	bd = 16998410
	cG = m.G0
	l = cG - 32
	m.G0 = l
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if be != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(l))) = 16874814
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	cH = *(*int32)(unsafe.Add(a, _consts[59]))
	cI = Fn867(m, cH, 16835663, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = cI
j:
	m.G0 = l + 32
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if cO&64 == 0 {
		goto aX
	}
	Fn4111(m, bh, ac)
	a = m.M
aY:
	e = -1
	goto a
aW:
	cJ = Fn1120(m, be, f)
	a = m.M
	if cJ != 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	cL = Fn1124(m, cK, c)
	a = m.M
	if cL != 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	cN = Fn1127(m, cM, bd)
	a = m.M
	if cN == 0 {
		goto j
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
	goto j
aX:
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cP, 16935915)
	a = m.M
	goto aY
l:
	Fn2144(m, b)
	a = m.M
	e = K
	goto a
P:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aj&32 == 0 {
		goto aZ
	}
	if aj&64 != 0 {
		goto a0
	}
	bB = 28
a1:
	J = b + bB
a2:
	if I < 1 {
		goto o
	}
	switch int32(uint32(aj)>>2)&7 + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	bG = I
	am = J
a5:
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = Fn3145(m, do, l2, l7, l8)
	a = m.M
	switch dp + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bH = bG + -1
	if bH != 0 {
		bG = bH
		am = am + 4
		goto a5
	}
o:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq
	an = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		e = an
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		e = an
		goto a
	}
	K = an
	goto l
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if ah == 0 {
		bv = l7
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if c8 == 0 {
		goto a6
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bw = c9
a7:
	da = *(*int32)(unsafe.Add(a, uint32(l8)))
	db = m.G0
	H = db - 16
	m.G0 = H
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if dc&8 != 0 {
		goto a8
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = Fn4103(m, df, 16944285, H)
	a = m.M
	by = de
a9:
	m.G0 = H + 16
	if z == 0 {
		goto ba
	}
	base.MemoryCopy(m, bw+da, by, z)
ba:
	dh = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = dh + z
	di = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = di
	ai = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bz {
		e = ai
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA == 0 {
		K = ai
		goto l
	}
	e = ai
	goto a
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = cY
	goto R
S:
	j = ad
	goto T
U:
	bm = l7 + 260
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if j <= c2 {
		goto m
	}
	bn = 256
	F = l7 + bn
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		bo = bn
		goto bb
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bo = c3
bb:
	if j <= bo {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l7+268)))
	if c4 == 0 {
		A = j
		goto bc
	}
	bp = int32(uint32(j) >> 2)
	if uint32(bp^2147483647) < uint32(j) {
		goto bd
	}
	bq = bp
be:
	A = bq + j
bc:
	br = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if G == 0 {
		goto bf
	}
	if br == 0 {
		goto bg
	}
	c5 = Fn643(m, G, A)
	a = m.M
	if c5 != 0 {
		t = -1
		goto g
	}
m:
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	t = 0
	goto g
bd:
	bq = 0
	goto be
bf:
	if br == 0 {
		goto bh
	}
	ae = Fn640(m, 0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	if ae != 0 {
		goto bi
	}
	t = -1
	goto g
bg:
	c6 = Fn779(m, F, A)
	a = m.M
	if c6 == 0 {
		goto m
	}
	t = -1
	goto g
y:
	base.MemoryCopy(m, bs, l7, int32(256))
	goto m
bh:
	af = Fn740(m, 0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	if af != 0 {
		goto bj
	}
	t = -1
	goto g
bi:
	c7 = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	bs = c7
	goto y
bj:
	bs = af + 16
	goto y
x:
	bw = bv
	goto a7
a6:
	bv = ah + 16
	goto x
a8:
	by = b + 16
	goto a9
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	J = dj
	goto a2
a0:
	bB = 20
	goto a1
q:
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		e = -1
		goto a
	}
	ao = -1
	bO = bN + ao
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		e = ao
		goto a
	}
	K = ao
	goto l
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		goto z
	}
	Fn2144(m, b)
	a = m.M
z:
	Fn3102(m, l3, 16874814, l0, f, c, 16998410)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bM == 0 {
		goto bk
	}
	dr = Fn3806(m, bM)
	a = m.M
bk:
	goto h
a4:
	bE = I
	al = J
bl:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	dn = Fn3145(m, dm, l2, l7, l8)
	a = m.M
	switch dn + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bF = bE + -1
	if bF == 0 {
		goto o
	}
	bE = bF
	al = al + 2
	goto bl
a3:
	bC = I
	ak = J
bm:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dl = Fn3145(m, dk, l2, l7, l8)
	a = m.M
	switch dl + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bD = bC + -1
	if bD != 0 {
		bC = bD
		ak = ak + 1
		goto bm
	}
	goto o
aB:
	dv = Fn1120(m, bQ, f)
	a = m.M
	if dv != 0 {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	dx = Fn1124(m, dw, c)
	a = m.M
	if dx != 0 {
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	dz = Fn1127(m, dy, bP)
	a = m.M
	if dz == 0 {
		goto i
	}
A:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		goto i
	}
	Fn2144(m, L)
	a = m.M
	goto i
aC:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dB, 16935915)
	a = m.M
	goto aD
aA:
	bV = 16998410
	dD = m.G0
	o = dD - 32
	m.G0 = o
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bW != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bV
	*(*int32)(unsafe.Add(a, uint32(o))) = 16874814
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	dE = *(*int32)(unsafe.Add(a, _consts[59]))
	dF = Fn867(m, dE, 16835663, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = dF
k:
	m.G0 = o + 32
	bZ = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aq == 0 {
		e = bZ
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if dL&64 == 0 {
		goto bo
	}
	Fn4111(m, b0, aq)
	a = m.M
bp:
	e = bZ
	goto a
bn:
	dG = Fn1120(m, bW, f)
	a = m.M
	if dG != 0 {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	dI = Fn1124(m, dH, c)
	a = m.M
	if dI != 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dK = Fn1127(m, dJ, bV)
	a = m.M
	if dK == 0 {
		goto k
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bY
	if bY != 0 {
		goto k
	}
	Fn2144(m, N)
	a = m.M
	goto k
bo:
	dM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dM, 16935915)
	a = m.M
	goto bp
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dp, b, dq, dr, H, ds, a2, dt, a3, a4, a5, I, y, du, dv, dw int32
	var aC, J, dx, dy, a6, a7, a8, a9, ba, bb, X, bc, bd, aD, dz, be int32
	var dA, bf, bg, dB, dC, bh, dD, bi, dE, aE, dF, dG, dH, K, dI, dJ int32
	var dK, dL, dM, aF, k, l, Y, Z, dN, aG, dO, dP, bj, L, aa, dQ int32
	var bk, bl, bm, bn, bo, z, bp, bq, dR, br, bs, bt, dS, bu, dT, ab int32
	var n, h, dU, dV, dW, bv, bw, bx, by, bz, dX, bA, dY, dZ, bB, c int32
	var bC, d0, o, p, ac, ad, d1, aH, d2, d3, bD, N, ae, d4, bE, bF int32
	var bG, bH, bI, A, bJ, bK, d5, bL, bM, bN, d6, bO, d7, af, q, O int32
	var aI, bP, bQ, f, r, s, ag, ah, d8, aJ, d9, ea, bR, P, ai, eb int32
	var bS, bT, bU, bV, bW, B, bX, bY, ec, bZ, b0, b1, ed, b2, ee, aj int32
	var t, Q, aK, b3, b4, b5, b6, ef, b7, eg, aL, eh, ei, ak, al, ej int32
	var ek, R, el, b8, am, b9, ca, C, em, cb, cc, aM, aN, cd, i, aO int32
	var ce, cf, e, cg, ch, en, aP, u, eo, D, ci, cj, ep, aQ, ck, cl int32
	var S, cm, cn, eq, er, es, an, co, cp, j, ao, et, ap, aR, aS, aT int32
	var aq, ar, eu, ev, ew, ex, v, w, as, at, ey, aU, ez, eA, cq, T int32
	var au, eB, cr, cs, ct, cu, cv, E, cw, cx, eC, cy, cz, cA, eD, cB int32
	var eE, av, F, eF, G, d, aw, x, cC, cD, cE, cF, cG, aV, eG, eH int32
	var cH, eI, eJ, eK, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, eL, cS int32
	var cT, eM, eN, cU, cV, cW, eO, cX, eP, eQ, cY, cZ, eR, c0, eS, c1 int32
	var aW, U, c2, c3, c4, c5, V, ax, aX, aY, W, ay, c6, c7, c8, c9 int32
	var da, db, dc, aZ, g, a0, dd, de, eT, df, eU, eV, dg, dh, di, dj int32
	var eW, az, dk, dl, dm, aA, dn, do, a1 int32
	var aB, eX int64
	_, _, _, _, _, _ = dU, dZ, el, em, eq, er
	dp = m.G0
	b = dp - 192
	m.G0 = b
	if l3 != 0 {
		goto W
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, dr, 16954862)
	a = m.M
	a1 = dq
w:
	m.G0 = b + 192
	return a1
W:
	H = b + 36
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(H))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 127
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ds)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	a3 = 100
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt + a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	eX = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eX
	a4 = Fn3309(m, b+120, b+a3, b+112, b+88, b+76, b+72, b+116)
	a = m.M
	if a4 != 2 {
		dc = a4
		goto x
	}
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == y {
		goto Y
	}
	if a5 != 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if du != dv {
		goto y
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dw)
y:
	aC = b + 36
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y != 0 {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if I != dx {
		goto z
	}
	dy = Fn3003(m, aC, J)
	a = m.M
	aE = dy
A:
	if aE < 0 {
		goto a
	}
Y:
	if a5 == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dF != dG {
		goto Z
	}
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dH)
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dM = Fn3310(m, dJ, dK, dL, b+164, b+160, b+144, l4)
	a = m.M
	if dM == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aF != -1 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if k != 0 {
		goto ab
	}
	h = 20198636
ac:
	if l2 != 0 {
		goto ad
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[60]))
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, dW, dV, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	dm = b + 36
	aA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aA == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = do
	if do != 0 {
		goto o
	}
	Fn2144(m, aA)
	a = m.M
o:
	a1 = 0
	goto w
c:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	if dc == 0 {
		goto a
	}
	aZ = b + 36
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if a0 != 0 {
		goto ae
	}
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dd {
		goto p
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	eT = Fn3036(m)
	a = m.M
	az = eT
q:
	a1 = az
	goto w
af:
	dc = db
	goto x
z:
	if I == y {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if a6&64 != 0 {
		bb = 127
		goto ag
	}
	a7 = 2
	a8 = int32(uint32(a6)>>(uint(a7)%32)) & 7
	if a8 == a7 {
		goto ah
	}
	a9 = 1114111
ai:
	if a8 == 1 {
		goto aj
	}
	ba = a9
ak:
	bb = ba
ag:
	X = I - y
	bc = b + 48
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(bb) <= uint32(bd) {
		be = bd
		goto al
	}
	aD = Fn3059(m, J, y, I)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(dz) < uint32(aD) {
		bg = aD
		goto am
	}
	be = aD
al:
	dA = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if X <= dA-bf {
		bh = bf
		goto D
	}
	bg = be
am:
	dB = Fn2996(m, aC, X, bg)
	a = m.M
	if 0 <= dB {
		goto an
	}
	aE = -1
	goto A
C:
	aE = 0
	goto A
ah:
	a9 = 65535
	goto ai
aj:
	ba = 255
	goto ak
D:
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn3044(m, dD, bh, J, y, X)
	a = m.M
	bi = b + 56
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dE + X
	goto C
an:
	dC = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bh = dC
	goto D
B:
	db = Fn3309(m, b+120, b+100, b+112, b+88, b+76, b+72, b+116)
	a = m.M
	if db == 2 {
		goto X
	}
	goto af
E:
	c = bB
r:
	bC = Fn3311(m, b+144, b+188, b+160, b+176)
	a = m.M
	if bC == 2 {
		goto ao
	}
	if bC == 1 {
		goto ap
	}
	goto c
aa:
	if l1 != 0 {
		goto aq
	}
	dX = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, dX, 16846334)
	a = m.M
	goto a
ab:
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if l != 0 {
		goto F
	}
	if Y < Z {
		goto F
	}
	dN = Fn3182(m, k)
	a = m.M
	n = dN
d:
	if n == 0 {
		goto a
	}
	h = n
	goto ac
F:
	if l < 0 {
		goto ar
	}
	if Y < Z {
		goto as
	}
	aG = Z
at:
	if -1 < aG {
		goto au
	}
ar:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4116(m, dP, 16929449)
	a = m.M
	n = dO
	goto d
au:
	bj = 20275416
	if Y < l {
		ab = bj
		goto i
	}
	if Z <= l {
		ab = bj
		goto i
	}
	L = aG - l
	aa = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aa&64 == 0 {
		goto av
	}
	if aa&32 == 0 {
		goto aw
	}
	bk = k + 20
ax:
	bl = bk + l
	if L != 1 {
		goto ay
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	bn = bm & 255
	if bm < 0 {
		goto az
	}
	bo = bn*24 + 20302276
aA:
	n = bo
	goto d
as:
	aG = Y
	goto at
i:
	n = ab
	goto d
av:
	bs = k + 28
	bt = int32(uint32(aa)>>2) & 7
	if aa&32 != 0 {
		bu = bs
		goto aB
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = dS
aB:
	dT = Fn3056(m, bt, bu+bt*l, L)
	a = m.M
	ab = dT
	goto i
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bk = dQ
	goto ax
ay:
	z = Fn3042(m, L, 127)
	a = m.M
	if z != 0 {
		goto aC
	}
	n = 0
	goto d
az:
	bo = bn<<5 + 20301252
	goto aA
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if bp&32 == 0 {
		goto aD
	}
	if bp&64 != 0 {
		goto aE
	}
	bq = 28
aF:
	br = z + bq
aG:
	if L == 0 {
		ab = z
		goto i
	}
	base.MemoryCopy(m, br, bl, L)
	n = z
	goto d
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(z+28)))
	br = dR
	goto aG
aE:
	bq = 20
	goto aF
ad:
	bx = Fn504(m, l2, h)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto G
	}
	Fn2144(m, h)
	a = m.M
G:
	if bx == 0 {
		goto a
	}
	bB = bx
	goto E
aq:
	bA = Fn506(m, l1, aF)
	a = m.M
	if bA != 0 {
		bB = bA
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	dY = *(*int32)(unsafe.Add(a, _consts[61]))
	dZ = Fn4103(m, dY, 16923826, b+32)
	a = m.M
	goto a
ap:
	switch K + -97 {
	case 0:
		goto aH
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	default:
	}
	if K == 0 {
		j = c
		goto H
	}
aI:
	cn = *(*int32)(unsafe.Add(a, _consts[57]))
	if 93 < uint32(K+-33) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	eq = Fn4103(m, cn, 16961489, b)
	a = m.M
	ax = c
s:
	aX = 0
	aY = ax
I:
	W = aX
	ay = aY
	c6 = 1
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto J
	}
	Fn2144(m, ay)
	a = m.M
J:
	if W == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = da
	if da != 0 {
		goto t
	}
	Fn2144(m, W)
	a = m.M
t:
	if c6 != 0 {
		goto a
	}
	goto B
ao:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d0 == 0 {
		goto aN
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o != 0 {
		goto aO
	}
	O = 20198636
aP:
	aI = Fn2167(m, c, O)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		e = aI
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		e = aI
		goto b
	}
	Fn2144(m, O)
	a = m.M
	e = aI
b:
	if e == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		c = e
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		c = e
		goto r
	}
	Fn2144(m, c)
	a = m.M
	c = e
	goto r
aN:
	f = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f != -1 {
		goto aQ
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if r != 0 {
		goto aR
	}
	Q = 20198636
aS:
	aK = Fn504(m, c, Q)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		e = aK
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		e = aK
		goto b
	}
	Fn2144(m, Q)
	a = m.M
	e = aK
	goto b
aO:
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ad = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p != 0 {
		goto K
	}
	if ac < ad {
		goto K
	}
	d1 = Fn3182(m, o)
	a = m.M
	q = d1
e:
	if q == 0 {
		goto c
	}
	O = q
	goto aP
K:
	if p < 0 {
		goto aT
	}
	if ac < ad {
		goto aU
	}
	aH = ad
aV:
	if -1 < aH {
		goto aW
	}
aT:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4116(m, d3, 16929449)
	a = m.M
	q = d2
	goto e
aW:
	bD = 20275416
	if ac < p {
		af = bD
		goto j
	}
	if ad <= p {
		af = bD
		goto j
	}
	N = aH - p
	ae = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ae&64 == 0 {
		goto aX
	}
	if ae&32 == 0 {
		goto aY
	}
	bE = o + 20
aZ:
	bF = bE + p
	if N != 1 {
		goto a0
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	bH = bG & 255
	if bG < 0 {
		goto a1
	}
	bI = bH*24 + 20302276
a2:
	q = bI
	goto e
aU:
	aH = ac
	goto aV
j:
	q = af
	goto e
aX:
	bM = o + 28
	bN = int32(uint32(ae)>>2) & 7
	if ae&32 != 0 {
		bO = bM
		goto a3
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = d6
a3:
	d7 = Fn3056(m, bN, bO+bN*p, N)
	a = m.M
	af = d7
	goto j
aY:
	d4 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bE = d4
	goto aZ
a0:
	A = Fn3042(m, N, 127)
	a = m.M
	if A != 0 {
		goto a4
	}
	q = 0
	goto e
a1:
	bI = bH<<5 + 20301252
	goto a2
a4:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bJ&32 == 0 {
		goto a5
	}
	if bJ&64 != 0 {
		goto a6
	}
	bK = 28
a7:
	bL = A + bK
a8:
	if N == 0 {
		af = A
		goto j
	}
	base.MemoryCopy(m, bL, bF, N)
	q = A
	goto e
a5:
	d5 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bL = d5
	goto a8
a6:
	bK = 20
	goto a7
aQ:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if ef&32 != 0 {
		aL = b5
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if b7 == 0 {
		aL = b5
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aL = base.B2i32(eg != 0)
L:
	if aL == 0 {
		goto a9
	}
	eh = Fn506(m, c, f)
	a = m.M
	e = eh
	goto b
aR:
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s != 0 {
		goto M
	}
	if ag < ah {
		goto M
	}
	d8 = Fn3182(m, r)
	a = m.M
	t = d8
f:
	if t == 0 {
		goto c
	}
	Q = t
	goto aS
M:
	if s < 0 {
		goto ba
	}
	if ag < ah {
		goto bb
	}
	aJ = ah
bc:
	if -1 < aJ {
		goto bd
	}
ba:
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4116(m, ea, 16929449)
	a = m.M
	t = d9
	goto f
bd:
	bR = 20275416
	if ag < s {
		aj = bR
		goto k
	}
	if ah <= s {
		aj = bR
		goto k
	}
	P = aJ - s
	ai = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if ai&64 == 0 {
		goto be
	}
	if ai&32 == 0 {
		goto bf
	}
	bS = r + 20
bg:
	bT = bS + s
	if P != 1 {
		goto bh
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	bV = bU & 255
	if bU < 0 {
		goto bi
	}
	bW = bV*24 + 20302276
bj:
	t = bW
	goto f
bb:
	aJ = ag
	goto bc
k:
	t = aj
	goto f
be:
	b0 = r + 28
	b1 = int32(uint32(ai)>>2) & 7
	if ai&32 != 0 {
		b2 = b0
		goto bk
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = ed
bk:
	ee = Fn3056(m, b1, b2+b1*s, P)
	a = m.M
	aj = ee
	goto k
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(r+28)))
	bS = eb
	goto bg
bh:
	B = Fn3042(m, P, 127)
	a = m.M
	if B != 0 {
		goto bl
	}
	t = 0
	goto f
bi:
	bW = bV<<5 + 20301252
	goto bj
bl:
	bX = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if bX&32 == 0 {
		goto bm
	}
	if bX&64 != 0 {
		goto bn
	}
	bY = 28
bo:
	bZ = B + bY
bp:
	if P == 0 {
		aj = B
		goto k
	}
	base.MemoryCopy(m, bZ, bT, P)
	t = B
	goto f
bm:
	ec = *(*int32)(unsafe.Add(a, uint32(B+28)))
	bZ = ec
	goto bp
bn:
	bY = 20
	goto bo
a9:
	if 1029 < uint32(f+5) {
		goto bq
	}
	i = f<<4 + 20252432
l:
	if i == 0 {
		goto c
	}
	aO = Fn504(m, c, i)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		e = aO
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		e = aO
		goto b
	}
	Fn2144(m, i)
	a = m.M
	e = aO
	goto b
bq:
	if 2147483646 < uint32(f+1073741823) {
		goto br
	}
	ei = 0
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[62])))
	if al == ei {
		goto bs
	}
	ej = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[62]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[63]))) = ek + -1
	Fn2197(m, al)
	a = m.M
	am = al
bt:
	b9 = f >> 31
	*(*int32)(unsafe.Add(a, uint32(am+12))) = f ^ b9 - b9
	ca = 8
	*(*int32)(unsafe.Add(a, uint32(am+ca))) = int32(uint32(f)>>30)&2 | ca
	i = am
	goto l
br:
	C = Fn2372(m, 20)
	a = m.M
	if C != 0 {
		goto bu
	}
	em = Fn4137(m)
	a = m.M
	i = 0
	goto l
bs:
	R = Fn2372(m, 16)
	a = m.M
	if R == 0 {
		el = Fn4137(m)
		a = m.M
		i = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 20189268
	b8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = b8 + 1
bv:
	Fn2197(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 1
	am = R
	goto bt
bu:
	cb = f >> 31
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20189268
	cc = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < cc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = cc + 1
bw:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = int32(uint32(f)>>30)&2 | 16
	aM = C + 12
	aN = f ^ cb - cb
bx:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN & 1073741823
	cd = int32(uint32(aN) >> 30)
	if cd != 0 {
		aM = aM + 4
		aN = cd
		goto bx
	}
	i = C
	goto l
H:
	if dI != 0 {
		goto by
	}
	ap = 0
	aR = b + 80
	aS = b + 84
	aT = b + 76
bz:
	aq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aq != 20225472 {
		goto bA
	}
	ar = 1420
u:
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	ex = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+36, j, eu, ev, ew)
	a = m.M
	V = base.B2i32(ex == 0)
m:
	if V == 0 {
		aX = ap
		aY = j
		goto I
	}
	W = ap
	ay = j
	c6 = 0
	goto aM
v:
	if an == 0 {
		ax = c
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto N
	}
	Fn2144(m, c)
	a = m.M
N:
	j = an
	goto H
aJ:
	es = Fn2153(m, c)
	a = m.M
	an = es
	goto v
aH:
	aP = 0
	u = Fn2153(m, c)
	a = m.M
	if u == aP {
		S = aP
		goto g
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if eo&64 == 0 {
		goto bB
	}
	cm = u
bC:
	an = cm
	goto v
aK:
	en = Fn2152(m, c)
	a = m.M
	an = en
	goto v
g:
	cm = S
	goto bC
bB:
	D = Fn3103(m, u, 16936819)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto O
	}
	Fn2144(m, u)
	a = m.M
O:
	if D == 0 {
		S = aP
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aQ = Fn3082(m, D+16, ep, 0)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		S = aQ
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		S = aQ
		goto g
	}
	Fn2144(m, D)
	a = m.M
	S = aQ
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	er = Fn4103(m, cn, 16785753, b+16)
	a = m.M
	ax = c
	goto s
by:
	ao = Fn3301(m, b+76, l1, l2, l3+-1, l4)
	a = m.M
	if ao == 0 {
		ax = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	et = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = et
	ap = ao
	aR = b + 136
	aS = b + 132
	aT = b + 140
	goto bz
bD:
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	if v == 0 {
		goto bE
	}
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	as = *(*int32)(unsafe.Add(a, uint32(aS)))
	at = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if w != 0 {
		goto P
	}
	if as < at {
		goto P
	}
	ey = Fn3182(m, v)
	a = m.M
	F = ey
h:
	G = F
bF:
	if G == 0 {
		aX = ap
		aY = j
		goto I
	}
	d = Fn521(m, j, G)
	a = m.M
	if d != 0 {
		goto bG
	}
	U = 0
bH:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto Q
	}
	Fn2144(m, G)
	a = m.M
Q:
	if d == 0 {
		V = U
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		V = U
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		V = U
		goto m
	}
	Fn2144(m, d)
	a = m.M
	V = U
	goto m
bA:
	if aq == 20189268 {
		ar = 1421
		goto u
	}
	if aq == 20182860 {
		ar = 1422
		goto u
	}
	if aq != 20158236 {
		goto bD
	}
	ar = 1423
	goto u
bE:
	eF = *(*int32)(unsafe.Add(a, _consts[65]))
	G = eF
	goto bF
P:
	if w < 0 {
		goto bI
	}
	if as < at {
		goto bJ
	}
	aU = at
bK:
	if -1 < aU {
		goto bL
	}
bI:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn4116(m, eA, 16929449)
	a = m.M
	F = ez
	goto h
bL:
	cq = 20275416
	if as < w {
		av = cq
		goto n
	}
	if at <= w {
		av = cq
		goto n
	}
	T = aU - w
	au = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if au&64 == 0 {
		goto bM
	}
	if au&32 == 0 {
		goto bN
	}
	cr = v + 20
bO:
	cs = cr + w
	if T != 1 {
		goto bP
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	cu = ct & 255
	if ct < 0 {
		goto bQ
	}
	cv = cu*24 + 20302276
bR:
	F = cv
	goto h
bJ:
	aU = as
	goto bK
n:
	F = av
	goto h
bM:
	cz = v + 28
	cA = int32(uint32(au)>>2) & 7
	if au&32 != 0 {
		cB = cz
		goto bS
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = eD
bS:
	eE = Fn3056(m, cA, cB+cA*w, T)
	a = m.M
	av = eE
	goto n
bN:
	eB = *(*int32)(unsafe.Add(a, uint32(v+28)))
	cr = eB
	goto bO
bP:
	E = Fn3042(m, T, 127)
	a = m.M
	if E != 0 {
		goto bT
	}
	F = 0
	goto h
bQ:
	cv = cu<<5 + 20301252
	goto bR
bT:
	cw = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cw&32 == 0 {
		goto bU
	}
	if cw&64 != 0 {
		goto bV
	}
	cx = 28
bW:
	cy = E + cx
bX:
	if T == 0 {
		av = E
		goto n
	}
	base.MemoryCopy(m, cy, cs, T)
	F = E
	goto h
bU:
	eC = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cy = eC
	goto bX
bV:
	cx = 20
	goto bW
bG:
	aw = b + 36
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if x != 0 {
		goto bY
	}
	aW = 0
R:
	U = base.B2i32(aW != -1)
	goto bH
bY:
	cC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cC&64 != 0 {
		aV = 127
		goto bZ
	}
	cD = 2
	cE = int32(uint32(cC)>>(uint(cD)%32)) & 7
	if cE == cD {
		goto b0
	}
	cF = 1114111
b1:
	if cE == 1 {
		goto b2
	}
	cG = cF
b3:
	aV = cG
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if uint32(eG) < uint32(aV) {
		goto b4
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+52)))
	cH = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if x <= eH-cH {
		cY = cH
		goto S
	}
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eI != 0 {
		goto T
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+68))))
	if eJ != 0 {
		goto T
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(b+69))) = uint8(eK)
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	cJ = d + 16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK&64 != 0 {
		cP = 127
		goto b6
	}
	cL = 2
	cM = int32(uint32(cK)>>(uint(cL)%32)) & 7
	if cM == cL {
		goto b7
	}
	cN = 1114111
b8:
	if cM == 1 {
		goto b9
	}
	cO = cN
ca:
	cP = cO
b6:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cQ&32 == 0 {
		goto cb
	}
	if cQ&64 != 0 {
		goto cc
	}
	cR = 28
cd:
	cS = d + cR
ce:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = cS
	cT = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if eM != 0 {
		cU = cT
		cV = cT
		goto cf
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cU = int32(uint32(eN)>>2) & 7
	cV = x
cf:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = cV
	*(*int32)(unsafe.Add(a, uint32(b+44))) = cU
	cW = b + 56
	eO = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = eO + x
	aW = 0
	goto R
b0:
	cF = 65535
	goto b1
b2:
	cG = 255
	goto b3
U:
	aW = c1
	goto R
S:
	cZ = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn3044(m, eR, cY, d, cZ, x)
	a = m.M
	c0 = b + 56
	eS = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = eS + x
	c1 = cZ
	goto U
T:
	cX = -1
	eP = Fn2996(m, aw, x, aV)
	a = m.M
	if eP == cX {
		c1 = cX
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cY = eQ
	goto S
b7:
	cN = 65535
	goto b8
b9:
	cO = 255
	goto ca
cb:
	eL = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cS = eL
	goto ce
cc:
	cR = 20
	goto cd
ae:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if eU != df {
		az = g
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if eV != a0 {
		goto cg
	}
	dj = g
ch:
	eW = Fn3040(m, dj)
	a = m.M
	az = eW
	goto q
cg:
	dg = Fn3041(m, g, a0)
	a = m.M
	if dg != 0 {
		dj = dg
		goto ch
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto V
	}
	Fn2144(m, g)
	a = m.M
V:
	az = 0
	goto q
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bV, l, bW, bX, g, c, bY, bZ, b0, az, aA, b1, b2, b3, Z, b4 int32
	var aB, aC, n, aD, aE, aF, o, aG, aH, aI, p, aJ, aK, aL, q, aM int32
	var aN, aO, r, aP, aQ, aR, s, aS, aT, aU, t, aV, aW, aX, aY, b5 int32
	var b6, aZ, b7, aa, a0, a1, a2, a3, b8, b9, ca, a4, a5, k, a6, a7 int32
	var cb, cc, cd, ce, u, h, v, a8, a9, ab, ba, bb, bc, bd, i, be int32
	var bf, j, d, bg, bh, bi, bj, w, bk, x, ac, bl, cf, cg, ch, bm int32
	var b, ci, bn, cj, e, bo, bp, bq, ck, cl, ad, y, ae, af, ag, z int32
	var br, A, B, C, bs, bt, bu, ah, D, ai, aj, ak, E, bv, F, G int32
	var H, bw, bx, by, al, I, am, an, ao, J, bz, K, L, N, bA, bB int32
	var bC, cm, cn, co, ap, O, aq, ar, as, P, bD, Q, R, bE, S, bF int32
	var bG, bH, cp, cq, cr, at, T, au, av, aw, U, bI, V, W, X, bJ int32
	var bK, bL, cs, ct, cu, cv, cw, cx, bM, Y, bN, bO, bP, cy, cz, cA int32
	var ax, cB, cC, bQ, bR, ay, bS, bT, bU, f int32
	_, _ = cl, cC
	bV = m.G0
	l = bV - 16
	m.G0 = l
	if uint32(l2+-1) < 2 {
		goto w
	}
	bW = Fn4245(m, 16804919, l2, 1, 2)
	a = m.M
	if bW != 0 {
		goto w
	}
	f = 0
a:
	m.G0 = l + 16
	return f
w:
	if l2 < 2 {
		g = 20198636
		goto A
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = bX
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[57]))
		Fn4116(m, bZ, 16952407)
		a = m.M
		f = bY
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = 60
	aA = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA+az)))
	if b0 != b1 {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b3, 16808393)
		a = m.M
		f = b2
		goto a
	}
	Z = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = Fn2166(m, b4, 16944856)
	a = m.M
	if aB == Z {
		f = Z
		goto a
	}
	aC = c + 48
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if n == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	aF = c + 52
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	aI = c + 56
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	aL = c + 60
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	aO = c + 64
	r = *(*int32)(unsafe.Add(a, uint32(aO)))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	aR = c + 68
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto j
	}
	Fn2144(m, s)
	a = m.M
j:
	aU = c + 72
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	if g != 20198636 {
		goto B
	}
	aX = 16944929
	aY = Fn12685(m, aX)
	a = m.M
	if -1 < aY {
		goto C
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, b6, 16900328)
	a = m.M
	aa = b5
D:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = aa
	if aa != 0 {
		goto E
	}
	a0 = 0
F:
	f = a0
	goto a
B:
	if g != 0 {
		goto G
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if a3 == a1 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if b8 != 0 {
		j = a1
		goto c
	}
H:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, a2, ca, 16920368)
	a = m.M
	d = b9
l:
	if d == 0 {
		f = Z
		goto a
	}
	bg = 0
	bh = c + 52
	bi = c + 56
	bj = c + 60
	w = aA + 72
	bk = c + 68
	x = bg
	ac = bg
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if cg&2 != 0 {
		goto J
	}
	if x < bl {
		bm = d + 16
		goto x
	}
K:
	ay = 20198636
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		f = ay
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		f = ay
		goto a
	}
	bU = ay
L:
	Fn2144(m, d)
	a = m.M
	f = bU
	goto a
C:
	aZ = 0
	b7 = Fn3050(m, aX, aY, 1, aZ, aZ)
	a = m.M
	aa = b7
	goto D
E:
	a0 = 20198636
	goto F
c:
	d = j
	goto l
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a4 == 20187664 {
		goto M
	}
	if a4 != 20216096 {
		goto N
	}
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
	d = g
	goto l
N:
	k = Fn571(m, g)
	a = m.M
	if k != 0 {
		goto O
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	cc = Fn4121(m, a7, cb)
	a = m.M
	if cc == a6 {
		j = a6
		goto c
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, a7, ce, 16935548)
	a = m.M
	d = cd
	goto l
O:
	u = 0
	h = Fn1558(m, u)
	a = m.M
	if h == u {
		i = u
		goto d
	}
	v = Fn1575(m, h, k)
	a = m.M
	if v != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		i = u
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ab = 0
	if a9 == ab {
		bc = ab
		bd = h
		goto y
	}
	i = ab
d:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		j = i
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		j = i
		goto c
	}
	Fn2144(m, k)
	a = m.M
	j = i
	goto c
y:
	Fn2144(m, bd)
	a = m.M
	i = bc
	goto d
P:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ba <= 1073741823) {
		i = h
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		i = h
		goto d
	}
	bc = h
	bd = v
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	ax = 0
	cB = *(*int32)(unsafe.Add(a, _consts[57]))
	cC = Fn4103(m, cB, 17046495, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		f = ax
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		f = ax
		goto a
	}
	bU = ax
	goto L
x:
	b = *(*int32)(unsafe.Add(a, uint32(bm+ac)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(ci+84)))
	if bn&268435456 == 0 {
		goto R
	}
	cj = Fn3114(m, b, 0)
	a = m.M
	e = cj
S:
	if e != 0 {
		goto T
	}
U:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto z
	}
	Fn2144(m, d)
	a = m.M
z:
	bq = 0
	ck = *(*int32)(unsafe.Add(a, _consts[57]))
	cl = Fn4103(m, ck, 16935181, bq)
	a = m.M
	f = bq
	goto a
J:
	if bl <= x {
		goto K
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bm = ch
	goto x
T:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y == 0 {
		A = ad
		B = y
		goto m
	}
	if y != ad&255 {
		A = ad
		B = y
		goto m
	}
	ae = e + 1
	af = 16789873
V:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if z == 0 {
		A = ag
		B = z
		goto m
	}
	br = 1
	if z == ag&255 {
		ae = ae + br
		af = af + br
		goto V
	}
	A = ag
	B = z
m:
	if B-A&255 != 0 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bs + 1
X:
	*(*int32)(unsafe.Add(a, uint32(bh))) = b
	if C == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto b
	}
	Fn2144(m, C)
	a = m.M
b:
	x = x + 1
	ac = ac + 4
	goto I
R:
	if bn&134217728 == 0 {
		goto U
	}
	e = b + 16
	goto S
n:
	goto Q
W:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 0 {
		F = ah
		G = D
		goto o
	}
	if D != ah&255 {
		F = ah
		G = D
		goto o
	}
	ai = e + 1
	aj = 16944930
Y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if E == 0 {
		F = ak
		G = E
		goto o
	}
	bv = 1
	if E == ak&255 {
		ai = ai + bv
		aj = aj + bv
		goto Y
	}
	F = ak
	G = E
o:
	if G-F&255 != 0 {
		goto Z
	}
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(bi))) = b
	if H == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto b
	}
	Fn2144(m, H)
	a = m.M
	goto b
Z:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I == 0 {
		K = al
		L = I
		goto p
	}
	if I != al&255 {
		K = al
		L = I
		goto p
	}
	am = e + 1
	an = 16835971
ab:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if J == 0 {
		K = ao
		L = J
		goto p
	}
	bz = 1
	if J == ao&255 {
		am = am + bz
		an = an + bz
		goto ab
	}
	K = ao
	L = J
p:
	if L-K&255 != 0 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(bj))) = b
	if N == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto q
	}
	Fn2144(m, N)
	a = m.M
q:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+64)))
	m.T0[co].(func(*base.Module, int32, int32, int32))(m, cm, 2979, 2980)
	a = m.M
	goto b
ac:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O == 0 {
		Q = ap
		R = O
		goto r
	}
	if O != ap&255 {
		Q = ap
		R = O
		goto r
	}
	aq = e + 1
	ar = 16835980
ae:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if P == 0 {
		Q = as
		R = P
		goto r
	}
	bD = 1
	if P == as&255 {
		aq = aq + bD
		ar = ar + bD
		goto ae
	}
	Q = as
	R = P
r:
	if R-Q&255 != 0 {
		goto af
	}
	bE = c + 64
	S = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(bE))) = b
	if S == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto s
	}
	Fn2144(m, S)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+64)))
	m.T0[cr].(func(*base.Module, int32, int32, int32))(m, cp, 2979, 2980)
	a = m.M
	goto b
af:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if T == 0 {
		V = at
		W = T
		goto t
	}
	if T != at&255 {
		V = at
		W = T
		goto t
	}
	au = e + 1
	av = 16793265
ah:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if U == 0 {
		V = aw
		W = U
		goto t
	}
	bI = 1
	if U == aw&255 {
		au = au + bI
		av = av + bI
		goto ah
	}
	V = aw
	W = U
t:
	if W-V&255 != 0 {
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = b
	if X == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto u
	}
	Fn2144(m, X)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+52)))
	m.T0[cu].(func(*base.Module, int32, int32))(m, cs, 2985)
	a = m.M
	goto b
ai:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cv != 112 {
		goto n
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cw != 105 {
		goto n
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cx != 0 {
		goto n
	}
	bM = c + 72
	Y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(bM))) = b
	if Y == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto v
	}
	Fn2144(m, Y)
	a = m.M
v:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+68)))
	m.T0[cA].(func(*base.Module, int32, int32))(m, cy, 2986)
	a = m.M
	goto b
}
func Fn7416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, cy, b, cz, cA, cB, aJ, cC, cD, cE, cF, o, cG, cH, cI, cJ int32
	var cK, cL, cM, aK, aL, aM, cN, cO, aN, aO, cP, aP, af, cQ, ag, cR int32
	var cS, cT, ah, cU, cV, aQ, cW, cX, aR, cY, cZ, aS, c0, ai, aT, c1 int32
	var c2, s, aj, aU, aV, t, K, c3, c4, c5, c6, L, aW, aX, c7, c8 int32
	var c9, ak, da, aY, db, p, dc, aZ, a0, al, dd, a1, am, de, df, u int32
	var an, dg, a2, a3, a4, dh, e, di, dj, a5, h, ao, n, dk, a6, ap int32
	var aq, dl, N, dm, a7, dn, v, a8, a9, w, O, ba, bb, bc, ar, bd int32
	var do, dp, be, bf, dq, x, dr, ds, dt, du, dv, i, P, dw, dx, bg int32
	var Q, bh, bi, dy, dz, bj, R, bk, bl, dA, as, at, bm, bn, bo, bp int32
	var dB, dC, bq, y, dD, dE, br, bs, dF, dG, q, dH, dI, z, dJ, bt int32
	var bu, bv, au, bw, dK, bx, S, by, bz, bA, dL, dM, dN, bB, bC, bD int32
	var bE, dO, dP, dQ, j, k, A, bF, bG, dR, B, bH, bI, bJ, bK, dS int32
	var bL, bM, dT, dU, dV, bN, dW, f, g, dX, dY, dZ, av, aw, d0, d1 int32
	var bO, d2, bP, bQ, d3, bR, T, bS, bT, d4, d5, d6, d7, bU, ax, d8 int32
	var C, ay, d9, ea, bV, bW, bX, D, az, bY, eb, ec, ed, ee, ef, eg int32
	var aA, bZ, eh, b0, U, b1, b2, b3, ei, ej, ek, b4, b5, d, el, V int32
	var W, em, en, E, eo, b6, X, b7, b8, r, ep, b9, ca, aB, aC, cb int32
	var F, c, cc, aD, Y, eq, cd, G, er int32
	var H, es, et, eu, ce, ev, Z, ew, ex, aa, cf, I, cg, ey, ch, ci int64
	var cj, ck, cl, cm, aE, cn, ez, eA, co, aF, eB, cp, eC, cq, aG, eD int64
	var cr, eE, eF, eG, cs, eH, eI, ct, eJ, eK, eL, aH, cu, cv, J, ab int64
	var aI, l, eM, ac, cw, ad, cx int64
	_, _, _, _, _, _, _ = cK, cN, cU, dV, eo, ep, eq
	ae = 0
	H = 0
	cy = m.G0
	b = cy - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	cz = Fn516(m, l1, b+16, ae)
	a = m.M
	if cz != 0 {
		G = ae
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < cA {
		goto L
	}
	cB = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cC == cB {
		goto M
	}
	Fn4116(m, aJ, 16954067)
	a = m.M
	G = 0
e:
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if er == 0 {
		goto N
	}
	Fn515(m, b+16)
	a = m.M
N:
	m.G0 = b + 64
	return G
L:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	es = Fn4870(m, 0)
	a = m.M
	cE = Fn4595(m, cD, es, 0)
	a = m.M
	if cE != 0 {
		goto w
	}
	cF = m.G0
	o = cF - 32
	m.G0 = o
	cG = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	cH = Fn5115(m)
	a = m.M
	if cG != cH {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[71]))
	cK = Fn4103(m, cJ, 16983070, o)
	a = m.M
	af = cI
x:
	m.G0 = o + 32
	if af != 0 {
		goto w
	}
	G = 0
	goto e
M:
	Fn4116(m, aJ, 16801249)
	a = m.M
	G = 0
	goto e
w:
	cQ = m.G0
	ag = cQ - 16
	m.G0 = ag
	cR = *(*int32)(unsafe.Add(a, _consts[72]))
	if cR != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if cS != 0 {
		goto P
	}
	cT = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(cT)
P:
	ah = 20244208
	cU = Fn12477(m, ah)
	a = m.M
	cV = Fn12478(m, ah, 20130272)
	a = m.M
	if cV != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = ah
y:
	aQ = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aQ
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aQ
	cW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if cW == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cX == 0 {
		goto R
	}
	aR = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+aR)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+aR)))
	t = int32(uint32(cZ) >> 31)
j:
	K = 0
	if t < K {
		c = K
		goto a
	}
	if t == 0 {
		goto S
	}
Q:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, c4, 16925690)
	a = m.M
	c = c3
a:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cc
	aD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	eq = base.B2i32(Y == 1)
	if Y == 1 {
		goto T
	}
	cd = Y
U:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cd)
	if Y == 1 {
		goto V
	}
	Fn4611(m, aD)
	a = m.M
V:
	G = c
	goto e
O:
	cL = *(*int32)(unsafe.Add(a, _consts[44]))
	cM = Fn4735(m, cL)
	a = m.M
	aK = Fn4272(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if cM == 0 {
		aM = 1
		cN = Fn5125(m, aL, aM)
		a = m.M
		Fn4273(m, aK)
		a = m.M
		af = aM
		goto x
	}
	cO = Fn5123(m, aL, 1000000, 0)
	a = m.M
	Fn4273(m, aK)
	a = m.M
	aN = 1
	if cO == aN {
		af = aN
		goto x
	}
	aO = Fn2154(m, l0)
	a = m.M
	if aO == 0 {
		aP = 16998440
		goto W
	}
	cP = Fn3115(m, aO)
	a = m.M
	aP = cP
W:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aP
	Fn4738(m, 16782082, 16846685, o+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c5 == 0 {
		goto X
	}
	et = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if et != -1 {
		goto z
	}
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c6 == 0 {
		goto Y
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if eu != -1 {
		goto z
	}
Y:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = ce
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ce
z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if aW <= L {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aW-aX < L {
		goto A
	}
	if L == 0 {
		goto Z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, c7+aX, c8, L)
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c9 != 0 {
		goto aa
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aa = ev
B:
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aa
	cf = aa
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = cf + base.I64_extend_i32_s(ak)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = I
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if da == 0 {
		goto k
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cg == -1 {
		goto k
	}
	if I <= cg {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = I
k:
	aY = l0 + 88
	ey = *(*int64)(unsafe.Add(a, uint32(aY)))
	if I <= ey {
		d = ak
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(aY))) = I
	d = ak
l:
	if 1029 < uint32(d+5) {
		goto ac
	}
	F = d<<4 + 20252432
f:
	c = F
	goto a
R:
	aS = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS < c0 {
		goto ad
	}
	ai = 0
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c1 == ai {
		goto ae
	}
	Fn4116(m, aT, 16954067)
	a = m.M
	c = ai
	goto a
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2167(m, c2, 20286236)
	a = m.M
	if s == 0 {
		c = aS
		goto a
	}
	aj = Fn2163(m, s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		t = aj
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		t = aj
		goto j
	}
	Fn2144(m, s)
	a = m.M
	t = aj
	goto j
ae:
	Fn4116(m, aT, 16801249)
	a = m.M
	c = ai
	goto a
A:
	db = m.G0
	p = db - 16
	m.G0 = p
	dc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dc == 0 {
		goto g
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ch == -1 {
		goto g
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if ci == ch {
		goto g
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ck = 0
	aZ = l0 + 64
	cl = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if cl < ck {
		goto af
	}
	cm = cl - cj
ag:
	aE = cj - ci + cm
	if aE == 0 {
		goto C
	}
	cn = 0
	ez = Fn7388(m, l0, cn-aE, 1)
	a = m.M
	if cn <= ez {
		goto ah
	}
	e = 0
c:
	m.G0 = p + 16
	if e != 0 {
		goto ai
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = dj + 88
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = di
	if h == 0 {
		goto aj
	}
	ao = 0
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if h == ao {
		i = ao
		goto b
	}
	if n == 0 {
		i = ao
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk+84)))
	if a6&67108864 == 0 {
		goto ak
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = Fn3721(m, aq, 2)
	a = m.M
	if dl == ap {
		goto al
	}
	N = aq + 88
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	dn = *(*int32)(unsafe.Add(a, _consts[76]))
	v = Fn3052(m, 16924155)
	a = m.M
	if v == a7 {
		goto m
	}
	Fn4107(m, aq, dn, v)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto m
	}
	Fn2144(m, v)
	a = m.M
m:
	w = 0
	Fn4119(m, 16924106, w)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if O == w {
		i = w
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		i = w
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		i = w
		goto b
	}
	Fn2144(m, O)
	a = m.M
	P = 0
n:
	if P != 0 {
		goto am
	}
aj:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = dx + 88
	Q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
	if Q == dw {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto o
	}
	Fn2144(m, Q)
	a = m.M
o:
	c = K
	goto a
aa:
	Z = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ew = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ew == -1 {
		aa = Z
		goto B
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if ex <= Z {
		cf = Z
		goto ab
	}
	aa = Z
	goto B
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto D
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto D
	}
	Fn2144(m, e)
	a = m.M
D:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dO == 0 {
		goto an
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if eK != -1 {
		goto ao
	}
an:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dP == 0 {
		goto h
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if eL == -1 {
		goto h
	}
ao:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if aH < 0 {
		goto h
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if aH == cu {
		goto h
	}
	cv = aH - cu
	dQ = m.G0
	j = dQ - 32
	m.G0 = j
	J = -1
	k = Fn1669(m, 0-cv)
	a = m.M
	if k == 0 {
		l = J
		goto d
	}
	A = Fn1648(m, 1)
	a = m.M
	if A != 0 {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		l = J
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		l = J
		goto d
	}
	Fn2144(m, k)
	a = m.M
	l = J
d:
	m.G0 = j + 32
	if l < 0 {
		c = K
		goto a
	}
	bN = l0 + 64
	eM = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bN))) = eM - cv
h:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	g = dW
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if g < dX {
		goto E
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = Fn7389(m, l0, dY+f, dZ-f)
	a = m.M
	switch av + 2 {
	case 0:
		goto ar
	case 1:
		c = 0
		goto a
	default:
	}
	bX = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	az = D + 12
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if bY&16 == bX {
		goto as
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = eb & -17
	Fn4219(m, D)
	a = m.M
as:
	if bY&8 == 0 {
		goto F
	}
	ec = Fn4282(m, D)
	a = m.M
	if 0 <= ec {
		goto F
	}
	aA = -1
G:
	if 0 <= aA {
		f = av + f
		g = g - av
		goto aq
	}
	c = bX
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	e = 20198636
	goto c
C:
	al = l0 + 80
at:
	co = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	aF = *(*int64)(unsafe.Add(a, uint32(al)))
	if co <= aF {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = Fn7389(m, l0, dd+base.I32_wrap_i64(aF), base.I32_wrap_i64(co-aF))
	a = m.M
	switch a1 + 2 {
	case 0:
		goto au
	case 1:
		e = 0
		goto c
	default:
	}
	eB = *(*int64)(unsafe.Add(a, uint32(al)))
	cp = eB + base.I64_extend_i32_u(a1)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = cp
	*(*int64)(unsafe.Add(a, uint32(al))) = cp
	a4 = 0
	dh = Fn6923(m)
	a = m.M
	if a4 <= dh {
		goto at
	}
	e = a4
	goto c
af:
	cm = ck
	goto ag
ah:
	a0 = l0 + 64
	eA = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = eA - aE
	goto C
au:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16904159
	am = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	de = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	df = *(*int32)(unsafe.Add(a, _consts[75]))
	u = Fn867(m, df, 16876901, p)
	a = m.M
	if u == am {
		e = am
		goto c
	}
	an = 0
	dg = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4111(m, dg, u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		e = an
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		e = an
		goto c
	}
	Fn2144(m, u)
	a = m.M
	e = an
	goto c
am:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = dz + 88
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = h
	if R == dy {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto p
	}
	Fn2144(m, R)
	a = m.M
p:
	if h != -52 {
		goto av
	}
	c = 0
	goto a
b:
	P = i
	goto n
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if dq&64 != 0 {
		goto aw
	}
	x = h
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+84)))
	if -1 < ds {
		goto i
	}
	if -1 < a6 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if dt&1073741824 == 0 {
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if du&64 == 0 {
		goto i
	}
	dv = Fn2627(m, x, n)
	a = m.M
	P = dv
	goto n
al:
	bc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bc < 1 {
		i = ap
		goto b
	}
	ar = n + 16
	bd = bc
ay:
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	dp = Fn4118(m, h, do)
	a = m.M
	if dp != 0 {
		goto az
	}
	be = bd + -1
	if be == 0 {
		i = ap
		goto b
	}
	ar = ar + 4
	bd = be
	goto ay
az:
	P = 1
	goto n
i:
	i = base.B2i32(x == n)
	goto b
aw:
	x = bf
	goto ax
av:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dA == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
aA:
	as = l0 + 88
	eC = *(*int64)(unsafe.Add(a, uint32(as)))
	at = l0 + 80
	cq = *(*int64)(unsafe.Add(a, uint32(at)))
	bm = base.I32_wrap_i64(eC - cq)
	if bm == 0 {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	base.MemoryCopy(m, bn, bn+base.I32_wrap_i64(cq), bm)
aB:
	aG = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	eD = *(*int64)(unsafe.Add(a, uint32(as)))
	cr = eD - aG
	*(*int64)(unsafe.Add(a, uint32(as))) = cr
	bo = l0 + 64
	eE = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = eE - aG
	bp = l0 + 56
	eF = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = eF - aG
	dB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	bq = base.I32_wrap_i64(cr)
	y = dC - bq
	if dB <= y {
		goto aC
	}
	if y == 0 {
		goto aD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, dD+bq, dE, y)
aD:
	br = l0 + 88
	eG = *(*int64)(unsafe.Add(a, uint32(br)))
	cs = base.I64_extend_i32_s(y)
	*(*int64)(unsafe.Add(a, uint32(br))) = eG + cs
	bs = l0 + 56
	eH = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = eH + cs
	dF = 0
	dG = m.G0
	q = dG - 16
	m.G0 = q
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16904159
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	dH = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[75]))
	z = Fn867(m, dI, 16876901, q)
	a = m.M
	if z == dF {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4111(m, dJ, z)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto q
	}
	Fn2144(m, z)
	a = m.M
q:
	m.G0 = q + 16
	c = 0
	goto a
aC:
	bv = 88
	au = l0 + bv
	bw = 0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = dK + bv
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	if S == bw {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto r
	}
	Fn2144(m, S)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bA == 0 {
		goto aE
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, dL+dM, dN, bA)
aE:
	eI = *(*int64)(unsafe.Add(a, uint32(au)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = base.I64_extend_i32_s(bB)
	*(*int64)(unsafe.Add(a, uint32(au))) = eI + ct
	bC = l0 + 56
	eJ = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = eJ + ct
	d = bB
	goto l
ap:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = k
	B = Fn874(m, dR, 20298564, j+16)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto H
	}
	Fn2144(m, k)
	a = m.M
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto I
	}
	Fn2144(m, A)
	a = m.M
I:
	if B == 0 {
		l = J
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, _consts[57]))
	ab = Fn7260(m, B, dS)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	aI = -1
	if aI < ab {
		goto aF
	}
	dT = Fn4117(m)
	a = m.M
	if dT != 0 {
		l = aI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = ab
	dU = *(*int32)(unsafe.Add(a, _consts[78]))
	dV = Fn4103(m, dU, 16945270, j)
	a = m.M
	l = aI
	goto d
aF:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = ab
	l = ab
	goto d
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b3 == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
aG:
	if g < 1 {
		b4 = f
		b5 = b3
		goto aH
	}
	if g == 0 {
		goto aI
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, ei, ej+f, g)
aI:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b4 = f + g
	b5 = ek
aH:
	ad = base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = ad
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ad
	if b5 == 0 {
		goto s
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cx == -1 {
		goto s
	}
	if ad <= cx {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ad
s:
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	d = b4
	goto l
aJ:
	bZ = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = eh + 88
	U = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	if U == bZ {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto t
	}
	Fn2144(m, U)
	a = m.M
t:
	goto E
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if g <= aw {
		goto aJ
	}
	if aw == 0 {
		goto aK
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, d0, d1+f, aw)
aK:
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ac = base.I64_extend_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ac
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d2 == 0 {
		goto u
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cw == -1 {
		goto u
	}
	if ac <= cw {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ac
u:
	bP = 88
	*(*int64)(unsafe.Add(a, uint32(l0+bP))) = ac
	bQ = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = d3 + bP
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ
	if T == bQ {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto v
	}
	Fn2144(m, T)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16904159
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO + f
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = *(*int32)(unsafe.Add(a, _consts[75]))
	d7 = m.G0
	bU = 16
	ax = d7 - bU
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn868(m, d8, d6, 16876901, b)
	a = m.M
	m.G0 = ax + bU
	if C == 0 {
		c = d4
		goto a
	}
	ay = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[75]))
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, ea, d9, C)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		c = ay
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		c = ay
		goto a
	}
	Fn2144(m, C)
	a = m.M
	c = ay
	goto a
F:
	ed = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ee = Fn4829(m)
	a = m.M
	if ee == 0 {
		goto K
	}
	ef = Fn4809(m)
	a = m.M
	if ed != ef {
		goto K
	}
	eg = Fn6924(m, D)
	a = m.M
	if !(0 <= eg) {
		aA = -1
		goto G
	}
K:
	aA = 0
	goto G
ac:
	if 2147483646 < uint32(d+1073741823) {
		goto aL
	}
	el = 0
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	if W == el {
		goto aM
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63]))) = en + -1
	Fn2197(m, W)
	a = m.M
	X = W
aN:
	b7 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(X+12))) = d ^ b7 - b7
	b8 = 8
	*(*int32)(unsafe.Add(a, uint32(X+b8))) = int32(uint32(d)>>30)&2 | b8
	F = X
	goto f
aL:
	r = Fn2372(m, 20)
	a = m.M
	if r != 0 {
		goto aO
	}
	ep = Fn4137(m)
	a = m.M
	F = 0
	goto f
aM:
	E = Fn2372(m, 16)
	a = m.M
	if E == 0 {
		eo = Fn4137(m)
		a = m.M
		F = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20189268
	b6 = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = b6 + 1
aP:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	X = E
	goto aN
aO:
	b9 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	ca = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ca + 1
aQ:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = int32(uint32(d)>>30)&2 | 16
	aB = r + 12
	aC = d ^ b9 - b9
aR:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC & 1073741823
	cb = int32(uint32(aC) >> 30)
	if cb != 0 {
		aB = aB + 4
		aC = cb
		goto aR
	}
	F = r
	goto f
T:
	cd = cc
	goto U
}
func Fn7473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b3, f, b4, b5, b6, j, b7, b8, b9, aj, ca, ak, cb, cc, cd, ce int32
	var cf, cg, ch, ci, al, cj, k, ck, cl, am, r, an, ao, ap, aq, ar int32
	var as, at, cm, cn, co, s, au, cp, av, P, aw, ax, cq, cr, ay, az int32
	var aA, cs, ct, cu, aB, d, cv, cw, cx, x, Q, aC, aD, aE, R, aF int32
	var S, aG, aH, cy, aI, aJ, aK, aL, aM, cz, aN, aO, aP, cA, cB, t int32
	var y, aQ, cC, cD, cE, l, cF, cG, cH, cI, cJ, cK, cL, z, aR, aS int32
	var n, aT, aU, aV, cM, T, o, aW, aX, aY, U, aZ, V, a0, a1, cN int32
	var a2, a3, a4, a5, a6, cO, W, X, a7, cP, cQ, e, Y, a8, u, cR int32
	var cS, cT, a9, cU, Z, cV, cW, cX, b, ba, bb, g, bc, cY, cZ, aa int32
	var c0, c1, bd, be, ab, c2, c3, c4, bf, bg, bh, p, c5, ac, bi, A int32
	var B, c6, c7, bj, h, bk, bl, bm, c8, bn, bo, bp, bq, br, ad, bs int32
	var c9, bt, da, C, bu, bv, bw, bx, db, dc, dd, by, de, bz, ae, df int32
	var dg, af, D, bA, bB, bC, dh, bD, bE, bF, di, dj, dk, i, dl, bG int32
	var dm, bH, E, dn, F, G, bI, bJ, H, bK, bL, bM, bN, do, bO, bP int32
	var I, bQ, bR, J, bS, bT, bU, ag, K, bV, bW, dp, L, N, dq, dr int32
	var v, ds, bX, O, bY, bZ, q, dt, b0, b1, ah, ai, b2, w, c int32
	_, _, _, _, _ = ca, cK, c1, ds, dt
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+87))))
	if b5&16 != 0 {
		goto G
	}
	b6 = m.G0
	j = b6 - 16
	m.G0 = j
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 20198636 {
		goto H
	}
	aj = 16920033
I:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(j))) = 16913635
	ca = Fn4103(m, b7, 16847981, j)
	a = m.M
	m.G0 = j + 16
	c = 0
a:
	m.G0 = f + 32
	return c
G:
	ak = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak < cb {
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, cc, 16801249)
	a = m.M
	c = ak
	goto a
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aj = b9
	goto I
J:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cd != 0 {
		ce = 0
		cf = *(*int32)(unsafe.Add(a, _consts[57]))
		Fn4116(m, cf, 16954031)
		a = m.M
		c = ce
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+60)))
	if cg != ci {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if al == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al+8)))
	at = int32(uint32(cj) >> 31)
M:
	if !(at < 1) {
		cm = 0
		cn = *(*int32)(unsafe.Add(a, _consts[57]))
		Fn4116(m, cn, 17015398)
		a = m.M
		c = cm
		goto a
	}
N:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if cs != 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	Fn4116(m, cu, 16927114)
	a = m.M
	c = 0
	goto a
K:
	co = m.G0
	s = co - 16
	m.G0 = s
	au = Fn2158(m, l0, 20286236, s+12)
	a = m.M
	if au < 1 {
		ay = au
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = Fn2163(m, cp)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	if ax != 0 {
		goto m
	}
	Fn2144(m, P)
	a = m.M
m:
	if av < 1 {
		ay = av
		goto l
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, cr, 17015398)
	a = m.M
	aA = cq
P:
	m.G0 = s + 16
	if aA != 0 {
		goto N
	}
	c = 0
	goto a
L:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k == 0 {
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[57]))
		Fn4116(m, cl, 16954031)
		a = m.M
		c = ck
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
Q:
	r = Fn2167(m, k, 20286236)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	if r == 0 {
		c = 0
		goto a
	}
	ap = Fn2163(m, r)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto o
	}
	Fn2144(m, r)
	a = m.M
o:
	as = 0
	if ap < as {
		c = as
		goto a
	}
	at = ap
	goto M
l:
	if ay != 0 {
		goto R
	}
	az = 20198636
S:
	aA = az
	goto P
R:
	az = 0
	goto S
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB + 1
T:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52))))
	if cv == 0 {
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if cw != 0 {
		goto V
	}
U:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if cx == 0 {
		goto W
	}
V:
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < d {
		R = Q
		goto p
	}
	if d <= -1 {
		goto X
	}
	R = d
p:
	aF = R - x
	if 1 <= aF {
		goto Y
	}
	aM = -1
Z:
	if aM == -1 {
		goto aa
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52))))
	if cz == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aN == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 17063705
	aO = 16
	aP = f + aO
	cA = 0
	cB = m.G0
	t = cB - aO
	m.G0 = t
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == cA {
		goto ab
	}
	l = Fn2167(m, l1, 20297908)
	a = m.M
	if l != 0 {
		goto ac
	}
	n = 0
b:
	m.G0 = t + 16
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, l1)
	a = m.M
r:
	if n != 0 {
		a7 = n
		goto s
	}
	c = 0
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		goto ad
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cR&64 == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cT < cS {
		goto f
	}
	if u == 3919 {
		goto u
	}
	if u == 3920 {
		goto u
	}
	if u != 3921 {
		goto f
	}
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		Z = e
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
	Z = e
v:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(cV)
	b = Z
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	Fn2144(m, e)
	a = m.M
w:
	g = 0
	if b == g {
		c = g
		goto a
	}
	if b == e {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if cY&8 != 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	aa = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[2]))
	c1 = Fn4103(m, c0, 17043331, f)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		c = aa
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		c = aa
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = aa
	goto a
s:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	e = a7
	Y = base.B2i32(cP != 0)
	a8 = cQ
	goto t
q:
	a7 = l1
	goto s
g:
	e = l1
	Y = W
	a8 = X
	goto t
W:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	W = 0
	X = cO
	goto g
aa:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if cM == 0 {
		W = x
		X = aV
		goto g
	}
	T = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o < o {
		U = o
		goto y
	}
	if o <= -1 {
		goto af
	}
	U = o
y:
	aZ = U - T
	if 1 <= aZ {
		goto ag
	}
	a6 = -1
ah:
	W = base.B2i32(a6 != -1)
	X = aV
	goto g
X:
	aC = Q + d
	aD = 0
	if aD < aC {
		goto ai
	}
	aE = aD
aj:
	R = aE
	goto p
ai:
	aE = aC
	goto aj
Y:
	S = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aG = int32(uint32(S)>>2) & 7
	if S&32 == 0 {
		goto ak
	}
	if S&64 != 0 {
		goto al
	}
	aH = 28
am:
	aI = l1 + aH
an:
	aJ = -1
	aK = Fn3112(m, aI+aG*x, aG, aF, 10, 1)
	a = m.M
	if aK == aJ {
		goto ao
	}
	aL = aK + x
ap:
	aM = aL
	goto Z
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aI = cy
	goto an
al:
	aH = 20
	goto am
ao:
	aL = aJ
	goto ap
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if aQ == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if cC != 0 {
		n = 0
		goto b
	}
aq:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, y, cE, 16920368)
	a = m.M
	n = cD
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aP
	cF = Fn2184(m, l)
	a = m.M
	if cF != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = Fn4108(m, y, cJ, 16927714, t)
	a = m.M
	z = cI
as:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		n = z
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		n = z
		goto b
	}
	Fn2144(m, l)
	a = m.M
	n = z
	goto b
ar:
	cL = Fn868(m, y, l, 16809665, aP)
	a = m.M
	z = cL
	goto as
af:
	aW = o + o
	aX = 0
	if aX < aW {
		goto at
	}
	aY = aX
au:
	U = aY
	goto y
at:
	aY = aW
	goto au
ag:
	V = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a0 = int32(uint32(V)>>2) & 7
	if V&32 == 0 {
		goto av
	}
	if V&64 != 0 {
		goto aw
	}
	a1 = 28
ax:
	a2 = l1 + a1
ay:
	a3 = -1
	a4 = Fn3112(m, a2+a0*T, a0, aZ, 13, 1)
	a = m.M
	if a4 == a3 {
		goto az
	}
	a5 = a4 + T
aA:
	a6 = a5
	goto ah
av:
	cN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a2 = cN
	goto ay
aw:
	a1 = 20
	goto ax
az:
	a5 = a3
	goto aA
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cW
	cX = Fn873(m, 20288668, f+24, -2147483646, 0)
	a = m.M
	b = cX
	goto ae
f:
	cU = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	Z = cU
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ab < c2 {
		goto z
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if c3 == 0 {
		goto z
	}
	c4 = Fn7466(m, l0)
	a = m.M
	if -1 < c4 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		c = g
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	if bg != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
z:
	if ab < 1 {
		goto aC
	}
	bh = l0 + 76
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	if p != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b
c:
	bC = l0 + 80
	dh = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dh + ab
h:
	bF = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Y|(base.B2i32(a8&255 != bF)|base.B2i32(dj <= di)) != 1 {
		goto aE
	}
	dk = Fn7466(m, l0)
	a = m.M
	if dk < 0 {
		c = bF
		goto a
	}
aE:
	if Y == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 0 {
		goto aF
	}
	dl = 0
	bG = *(*int32)(unsafe.Add(a, _consts[57]))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dl < dm {
		goto aG
	}
	Fn4116(m, bG, 16801249)
	a = m.M
B:
	if i != 0 {
		goto aH
	}
	c = 0
	goto a
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	if bE != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
	goto h
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if c5 == 20187664 {
		goto aI
	}
	ac = 2
	bi = 0
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	if B == bi {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53]))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54]))) = c7 + -1
	Fn2197(m, B)
	a = m.M
	h = B
aK:
	bk = Fn2363(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bk
	if bk != 0 {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto C
	}
	Fn2144(m, h)
	a = m.M
C:
	c8 = Fn4137(m)
	a = m.M
	bn = c8
aM:
	C = bn
aN:
	if C != 0 {
		goto aO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		c = g
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
aI:
	if b == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+84)))
	if dd&33554432 == 0 {
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 1
aP:
	de = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bz = p + 8
	ae = *(*int32)(unsafe.Add(a, uint32(bz)))
	if de <= ae {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ae + 1
	df = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(df+ae<<2))) = b
	af = 0
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < af {
		goto aR
	}
	if 1073741823 < D {
		c = g
		goto a
	}
	bA = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bx = l0 + 76
	db = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = db
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = b
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	goto c
aL:
	bo = *(*int32)(unsafe.Add(a, _consts[44]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ad = h + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = ad
	bs = h + -4
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | c9&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac
	bt = bo + 3824
	da = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = da + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad
	C = h
	goto aN
aJ:
	bj = Fn4220(m, 20187664)
	a = m.M
	if bj == 0 {
		bn = bi
		goto aM
	}
	h = bj
	goto aK
D:
	Fn4147(m, 16960581, 569)
	a = m.M
	af = -1
	goto E
aQ:
	dg = Fn1566(m, p, b)
	a = m.M
	af = dg
	goto E
aR:
	if 1073741823 < D {
		goto c
	}
	bB = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
A:
	bN = l0 + 84
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	if do == 0 {
		goto d
	}
	bO = 0
	bP = l0 + 68
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	if I == bO {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto i
	}
	Fn2144(m, I)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(bN)))
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto d
	}
	Fn2144(m, J)
	a = m.M
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bU == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bU
	ag = 0
	K = Fn873(m, 20298060, f+24, -2147483647, ag)
	a = m.M
	if K == ag {
		c = ag
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto j
	}
	Fn2144(m, K)
	a = m.M
j:
	if 1029 < uint32(d+5) {
		goto aS
	}
	w = d<<4 + 20252432
e:
	c = w
	goto a
aH:
	E = 0
	dn = m.G0
	F = dn - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	G = Fn873(m, 20290124, F+12, -2147483647, E)
	a = m.M
	if G != 0 {
		goto aT
	}
	H = -1
k:
	m.G0 = F + 16
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto F
	}
	Fn2144(m, i)
	a = m.M
F:
	bM = 0
	if H < bM {
		c = bM
		goto a
	}
	goto A
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aU:
	goto B
aG:
	Fn4116(m, bG, 16954031)
	a = m.M
	goto B
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		H = E
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		H = E
		goto k
	}
	Fn2144(m, G)
	a = m.M
	H = E
	goto k
aS:
	if 2147483646 < uint32(d+1073741823) {
		goto aV
	}
	dp = 0
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	if N == dp {
		goto aW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62]))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63]))) = dr + -1
	Fn2197(m, N)
	a = m.M
	O = N
aX:
	bY = d >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = d ^ bY - bY
	bZ = 8
	*(*int32)(unsafe.Add(a, uint32(O+bZ))) = int32(uint32(d)>>30)&2 | bZ
	w = O
	goto e
aV:
	q = Fn2372(m, 20)
	a = m.M
	if q != 0 {
		goto aY
	}
	dt = Fn4137(m)
	a = m.M
	w = 0
	goto e
aW:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		ds = Fn4137(m)
		a = m.M
		w = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20189268
	bX = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = bX + 1
aZ:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	O = v
	goto aX
aY:
	b0 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	b1 = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < b1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = b1 + 1
a0:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = int32(uint32(d)>>30)&2 | 16
	ah = q + 12
	ai = d ^ b0 - b0
a1:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai & 1073741823
	b2 = int32(uint32(ai) >> 30)
	if b2 != 0 {
		ah = ah + 4
		ai = b2
		goto a1
	}
	w = q
	goto e
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bH, g, bI, bJ, b, i, Y, Z, bK, bL, w, bM, r, aa, ab, ac int32
	var s, x, ad, y, ae, z, af, ag, ah, A, ai, bN, aj, t, ak, bO int32
	var B, al, am, an, ao, ap, aq, ar, bP, bQ, bR, d, I, as, at, bS int32
	var au, bT, C, bU, u, av, aw, ax, v, D, J, ay, az, aA, aB, aC int32
	var aD, K, aE, aF, l, bV, bW, e, bX, f, aG, aH, L, aI, aJ, aK int32
	var N, E, bY, aL, bZ, aM, b0, aN, O, aO, aP, aQ, aR, aS, aT, aU int32
	var F, aV, aW, aX, aY, aZ, a0, a1, j, b1, G, b2, P, Q, a2, k int32
	var R, a3, a4, S, a5, a6, h, a7, a8, a9, ba, bb, bc, bd, T, be int32
	var bf, bg, bh, bi, bj, n, bk, o, U, H, b3, bl, b4, bm, b5, bn int32
	var V, bo, bp, bq, br, bs, bt, bu, bv, W, bw, bx, by, bz, bA, X int32
	var bB, bC, bD, bE, bF, bG, p, q, c int32
	bH = m.G0
	g = bH - 16
	m.G0 = g
	bI = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = Fn7891(m, bI, l1, l2, bJ)
	a = m.M
	if b == 0 {
		goto d
	}
	i = Fn2165(m, b)
	a = m.M
	if i != -1 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z == 0 {
		goto g
	}
d:
	c = 0
a:
	m.G0 = g + 16
	return c
c:
	Fn2144(m, q)
	a = m.M
	c = p
	goto a
t:
	ar = l0 + 52
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn860(m, bR, bQ, l1, l2)
	a = m.M
	if d != 0 {
		goto u
	}
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = I
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at == 0 {
		p = I
		q = b
		goto c
	}
	c = I
	goto a
g:
	Fn2144(m, b)
	a = m.M
	goto d
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bL = m.G0
	w = bL - 16
	m.G0 = w
	bM = Fn1781(m, bK, b, i, w+12)
	a = m.M
	if bM != -3 {
		goto v
	}
	s = -1
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = x
	m.G0 = w + 16
	if s < 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad+y)))
	z = 8
	af = *(*int32)(unsafe.Add(a, uint32(ad+z)))
	*(*int32)(unsafe.Add(a, uint32(ae+z))) = af
	*(*int32)(unsafe.Add(a, uint32(af+y))) = ae
	ag = l0 + z
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	*(*int32)(unsafe.Add(a, uint32(ah+y))) = A
	*(*int32)(unsafe.Add(a, uint32(A+z))) = ah
	*(*int32)(unsafe.Add(a, uint32(A+y))) = l0
	ai = l0 + 40
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		B = aj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = bO
x:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, B)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		p = t
		q = b
		goto c
	}
	c = t
	goto a
w:
	if -1 < s {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto d
	}
	goto g
v:
	r = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if r == 0 {
		aa = 0
		s = aa
		x = aa
		goto e
	}
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		s = ab
		x = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	s = ab
	x = r
	goto e
u:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	au = 12
	bT = m.G0
	C = bT - 16
	m.G0 = C
	bU = Fn1781(m, bS, b, i, C+au)
	a = m.M
	if bU != -3 {
		goto y
	}
	v = -1
	D = 0
f:
	*(*int32)(unsafe.Add(a, uint32(g+au))) = D
	m.G0 = C + 16
	if v < 1 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto i
	}
	Fn2144(m, J)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA <= 1073741823 {
		goto A
	}
	c = d
	goto a
z:
	if -1 < v {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		c = K
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		c = K
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = K
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if u == 0 {
		av = 0
		v = av
		D = av
		goto f
	}
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		v = aw
		D = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	v = aw
	D = u
	goto f
A:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = d
	goto a
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bV < bW {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != l0 {
		goto D
	}
C:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	f = Fn2147(m, bX)
	a = m.M
	if f != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	L = 0
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		c = L
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		c = L
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = L
	goto a
D:
	F = 8
	aV = e + F
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(e+aX)))
	*(*int32)(unsafe.Add(a, uint32(aW+aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(aY+F))) = aW
	aZ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a0 = 16
	a1 = *(*int32)(unsafe.Add(a, uint32(e+a0)))
	j = g + F
	b1 = m.G0
	G = b1 - a0
	m.G0 = G
	b2 = *(*int32)(unsafe.Add(a, uint32(l+F)))
	if b2 != 0 {
		goto F
	}
	P = 0
	if j == P {
		h = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = P
b:
	m.G0 = G + 16
	if -1 < h {
		goto G
	}
	a7 = 12
	a8 = l0 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = e
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = e
	*(*int32)(unsafe.Add(a, uint32(e+a7))) = a9
	*(*int32)(unsafe.Add(a, uint32(aV))) = l0
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto H
	}
	c = 0
	goto a
E:
	aK = 24
	*(*int32)(unsafe.Add(a, uint32(f+aK))) = d
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = *(*int32)(unsafe.Add(a, uint32(N+aK)))
	if bY != 20193444 {
		goto I
	}
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
J:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
K:
	bZ = Fn1805(m, N, b, i, f)
	a = m.M
	aN = bZ
L:
	if -1 < aN {
		goto M
	}
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		c = O
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		c = O
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = O
	goto a
M:
	aQ = 8
	aR = l0 + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = f
	aT = 12
	*(*int32)(unsafe.Add(a, uint32(aS+aT))) = f
	*(*int32)(unsafe.Add(a, uint32(f+aQ))) = aS
	*(*int32)(unsafe.Add(a, uint32(f+aT))) = l0
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU <= 1073741823 {
		goto N
	}
	c = d
	goto a
I:
	if 1073741823 < E {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
O:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
P:
	b0 = Fn1806(m, N, b, i, f)
	a = m.M
	aN = b0
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	c = d
	goto a
G:
	if h != 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bg <= 1073741823 {
		goto R
	}
	c = d
	goto a
F:
	Q = Fn1781(m, l, aZ, a1, G+12)
	a = m.M
	if Q != -3 {
		goto S
	}
	a2 = -1
	if j == 0 {
		h = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = a2
	goto b
S:
	if Q == -1 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if k != 0 {
		goto U
	}
T:
	R = 0
	if j == R {
		h = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = R
	goto b
U:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if a3 == 0 {
		goto V
	}
	Fn1789(m, a3, 2, l, aZ, 0)
	a = m.M
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a4 + 1
W:
	Fn1815(m, l, a1, Q, k)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = k
		h = 1
		goto b
	}
	S = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		h = S
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		h = S
		goto b
	}
	Fn2144(m, k)
	a = m.M
	h = S
	goto b
H:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	T = 0
	if bd == T {
		p = T
		q = d
		goto c
	}
	c = T
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	bi = 24
	bj = e + bi
	n = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d
	bk = e + 20
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = b
	U = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(U+bi)))
	if b3 != 20193444 {
		goto X
	}
	if 1073741823 < H {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
Z:
	b4 = Fn1805(m, U, b, i, e)
	a = m.M
	bn = b4
aa:
	if -1 < bn {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		goto n
	}
	Fn2144(m, V)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu <= 1073741823 {
		goto ac
	}
	c = 0
	goto a
R:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh == 0 {
		p = d
		q = b
		goto c
	}
	c = d
	goto a
ab:
	bw = 8
	bx = l0 + bw
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = e
	bz = 12
	*(*int32)(unsafe.Add(a, uint32(by+bz))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bw))) = by
	*(*int32)(unsafe.Add(a, uint32(e+bz))) = l0
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
ad:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		goto q
	}
	Fn2144(m, X)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto r
	}
	Fn2144(m, o)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if bF <= 1073741823 {
		goto ae
	}
	c = d
	goto a
X:
	if 1073741823 < H {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
af:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
ag:
	b5 = Fn1806(m, U, b, i, e)
	a = m.M
	bn = b5
	goto aa
ac:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	W = 0
	if bv == W {
		p = W
		q = n
		goto c
	}
	c = W
	goto a
ae:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		c = d
		goto a
	}
	p = d
	q = n
	goto c
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bz, c, b, am, bA, an, ao, ap, aq, T, R, j, y, ar, as, bB int32
	var at, q, bC, bD, r, U, bE, e, V, au, bF, bG, bH, t, z, W int32
	var bI, bJ, av, aw, ax, ay, bK, bL, bM, bN, bO, bP, az, H, aA, aB int32
	var bQ, aC, bR, aD, bS, aE, bT, I, A, J, aF, aG, aH, aI, B, K int32
	var aJ, aK, aL, k, i, l, aM, bU, aN, bV, bW, X, L, aO, aP, aQ int32
	var aR, aS, bX, bY, f, Y, aT, bZ, b0, b1, u, C, Z, b2, b3, aU int32
	var aV, aW, aX, b4, b5, n, b6, b7, b8, b9, aY, N, aZ, a0, a1, ca int32
	var a2, a3, cb, a4, a5, cc, a6, a7, cd, O, o, p, a8, a9, ba, aa int32
	var ce, cf, cg, g, ab, bb, ch, ci, cj, v, D, ac, ck, cl, bc, bd int32
	var be, bf, cm, cn, bg, co, cp, cq, bh, cr, bi, ad, cs, ct, ae, bj int32
	var cu, af, cv, cw, cx, bk, ag, cy, bl, bm, bn, bo, S, P, bp, w int32
	var E, F, cz, cA, h, ah, bq, cB, cC, cD, x, G, ai, cE, cF, br int32
	var bs, bt, bu, cG, cH, bv, cI, cJ, bw int32
	var aj, d, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, s int64
	var ak, cX, cY, cZ, Q, c0, c1, c2, c3, bx, by, al int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bA, bJ, bL, b3, b5, cl, cn, cs, cv, cy, cF, cH
	bz = m.G0
	c = bz - 48
	m.G0 = c
	aj = base.I64_extend_i32_u(l2)
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(d^-1) < uint64(aj) {
		bw = 3
		goto U
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	am = (b + -8) & 255
	if 6 <= uint32(am) {
		goto V
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[80]))))
	cL = base.I64_rem_u_s(d, cK)
	bA = base.B2i32(d == 0)
	if d == 0 {
		goto k
	}
	if cL != 0 {
		goto k
	}
	an = 144
	switch b + -8 {
	default:
		T = 136
	case 1:
		j = an
		y = an
		goto d
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	}
Z:
	switch b + -8 {
	default:
	case 1:
		j = T
		y = 144
		goto d
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	}
	R = 136
j:
	j = T
	y = R
d:
	if uint32(y-j) < uint32(l2) {
		goto ad
	}
	ar = (b + -8) & 255
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	cP = base.I64_rem_u_s(d, cO)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto l
	}
	if cP != 0 {
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[80]))))
	at = bB
ae:
	if l2 == 0 {
		goto af
	}
	base.MemoryCopy(m, as+at, l1, l2)
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	al = d + aj
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	bw = 0
U:
	m.G0 = c + 48
	return bw
c:
	cz = base.I32_div_u_s(w, E)
	cA = m.G0
	h = cA - 288
	m.G0 = h
	ah = b + -8
	bq = ah & 255
	if 6 <= uint32(bq) {
		goto ag
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[80]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	cD = base.I32_div_u_s(cz*cB, cC)
	x = 0
	G = l1
	ai = l1
ah:
	if uint32(cD) <= uint32(x) {
		goto ai
	}
	base.MemoryFill(m, h+32, int32(0), int32(256))
	switch ah {
	case 0, 5:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(h))) = 16961452
	cE = *(*int32)(unsafe.Add(a, _consts[79]))
	cF = Fn12634(m, cE, 17055801, h)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = S * P
	w = bp
	E = P
	F = l1 + bp
	goto c
n:
	S = bo
	P = 144
	goto i
o:
	S = bn
	P = 104
	goto i
p:
	S = bm
	P = 72
	goto i
q:
	S = bl
	P = 168
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961452
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	cx = m.G0
	bk = 16
	ag = cx - bk
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	cy = Fn12717(m, cw, 17055801, c)
	a = m.M
	m.G0 = ag + bk
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16961452
	ct = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = 16
	bj = c + ae
	cu = m.G0
	af = cu - ae
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bj
	cv = Fn12717(m, ct, 17055801, bj)
	a = m.M
	m.G0 = af + ae
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16961452
	cq = *(*int32)(unsafe.Add(a, _consts[79]))
	bh = c + 32
	cr = m.G0
	bi = 16
	ad = cr - bi
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bh
	cs = Fn12717(m, cq, 17055801, bh)
	a = m.M
	m.G0 = ad + bi
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	cN = base.I64_rem_u_s(d, cM)
	T = base.I32_wrap_i64(cN)
	goto Z
Y:
	aq = 168
	j = aq
	y = aq
	goto d
X:
	ap = 72
	j = ap
	y = ap
	goto d
W:
	ao = 104
	j = ao
	y = ao
	goto d
ac:
	R = 168
	goto j
ab:
	R = 72
	goto j
aa:
	R = 104
	goto j
ad:
	q = l0 + 1
	if j != 0 {
		goto aq
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bD)
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	cU = base.I64_rem_u_s(d, cT)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto ar
	}
	if cU == 0 {
		goto as
	}
ar:
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	cW = base.I64_rem_u_s(d, cV)
	if cW == 0 {
		goto r
	}
as:
	bE = m.G0
	e = bE - 288
	m.G0 = e
	V = b + -8
	au = V & 255
	if 6 <= uint32(au) {
		goto at
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[80]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	bH = base.I32_div_u_s(1*bF, bG)
	t = 0
	z = r
	W = r
au:
	if uint32(bH) <= uint32(t) {
		goto av
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch V {
	case 0, 5:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961452
	bI = *(*int32)(unsafe.Add(a, _consts[79]))
	bJ = Fn12634(m, bI, 17055801, e)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[80]))))
	cS = base.I64_rem_u_s(d, cR)
	at = base.I32_wrap_i64(cS)
	goto ae
aq:
	aF = b + -8
	switch aF {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	}
	B = 136 - j
	K = l1 + B
	switch aF {
	default:
	case 1:
		s = 144
		k = B
		i = K
		goto b
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		aK = B
		aL = K
		goto s
	}
	s = 136
	k = B
	i = K
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	cX = base.I64_rem_u_s(d, s)
	aM = (b + -8) & 255
	if d == 0 {
		goto t
	}
	if cX != 0 {
		goto t
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[80]))))
	aN = bU
aH:
	if k == 0 {
		goto aI
	}
	base.MemoryCopy(m, l+aN, l1, k)
aI:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	Q = d + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(bW)
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	c1 = base.I64_rem_u_s(Q, c0)
	X = base.I32_wrap_i64(int64(uint64(ak) >> 32))
	L = base.I32_wrap_i64(ak)
	if Q == 0 {
		goto aJ
	}
	if c1 == 0 {
		goto aK
	}
aJ:
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	c3 = base.I64_rem_u_s(Q, c2)
	if c3 == 0 {
		goto u
	}
aK:
	aO = L + -8
	if 6 <= uint32(aO&255) {
		goto ap
	}
	aP = 255
	aQ = L & aP
	bx = 150256350695560
	aR = 3
	by = 248
	aS = 248
	bX = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(bx)>>(uint(base.I64_extend_i32_u(b<<(uint(aR)%32)+-64)&by)%64)))&aS, base.I32_wrap_i64(int64(uint64(bx)>>(uint(base.I64_extend_i32_u(aO<<(uint(aR)%32))&by)%64)))&aS)
	bY = m.G0
	f = bY - 288
	m.G0 = f
	Y = aQ + -8
	aT = Y & aP
	if 6 <= uint32(aT) {
		goto aL
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[80]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81]))))
	b1 = base.I32_div_u_s(bX*bZ, b0)
	u = 0
	C = l
	Z = l
aM:
	if uint32(b1) <= uint32(u) {
		goto aN
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch Y {
	case 0, 5:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	b2 = *(*int32)(unsafe.Add(a, _consts[79]))
	b3 = Fn12634(m, b2, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	bN = base.I32_rem_u_s(l2, bM)
	if bN != 0 {
		goto aT
	}
	switch b + -8 {
	default:
		az = 136
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	}
aY:
	H = l2 - az
	aA = b + -8
	switch aA {
	default:
	case 1:
		aB = H
		goto v
	case 2:
		aC = H
		goto w
	case 3:
		aD = H
		goto x
	case 4:
		aE = H
		goto y
	}
	I = base.I32_div_u_s(H, int32(136))
	switch aA {
	default:
	case 1:
		bo = I
		goto n
	case 2:
		bn = I
		goto o
	case 3:
		bm = I
		goto p
	case 4:
		bl = I
		goto q
	}
	A = I * 136
	J = l1 + A
	switch b + -8 {
	default:
	case 1:
		w = A
		E = 144
		F = J
		goto c
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	}
	w = A
	E = 136
	F = J
	goto c
av:
	m.G0 = e + 288
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16961452
	bK = *(*int32)(unsafe.Add(a, _consts[79]))
	bL = Fn12634(m, bK, 17055801, e+16)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8170(m, e+32, U)
	a = m.M
	t = t + 1
	z = z + 136
	W = W + 144
	goto au
a2:
	base.MemoryCopy(m, e+32, z, int32(136))
	goto e
z:
	base.MemoryCopy(m, e+32, ay, int32(168))
	goto e
aA:
	ay = r + t*168
	goto z
A:
	base.MemoryCopy(m, e+32, ax, int32(72))
	goto e
az:
	ax = r + t*72
	goto A
B:
	base.MemoryCopy(m, e+32, aw, int32(104))
	goto e
ay:
	aw = r + t*104
	goto B
C:
	base.MemoryCopy(m, e+32, av, int32(144))
	goto e
ax:
	av = W
	goto C
aw:
	switch V {
	default:
		goto a2
	case 1:
		av = r + t*136
		goto C
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
	}
	ay = z
	goto z
a4:
	ax = z
	goto A
a3:
	aw = z
	goto B
y:
	bT = base.I32_div_u_s(aE, int32(168))
	bl = bT
	goto q
aX:
	aE = l2 + -168
	goto y
x:
	bS = base.I32_div_u_s(aD, int32(72))
	bm = bS
	goto p
aW:
	aD = l2 + -72
	goto x
w:
	bR = base.I32_div_u_s(aC, int32(104))
	bn = bR
	goto o
aV:
	aC = l2 + -104
	goto w
v:
	bQ = base.I32_div_u_s(aB, int32(144))
	bo = bQ
	goto n
aU:
	aB = l2 + -144
	goto v
aT:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	bP = base.I32_rem_u_s(l2, bO)
	az = bP
	goto aY
a1:
	w = A
	E = 168
	F = J
	goto c
a0:
	w = A
	E = 72
	F = J
	goto c
aZ:
	w = A
	E = 104
	F = J
	goto c
s:
	s = 168
	k = aK
	i = aL
	goto b
aE:
	aJ = 168 - j
	aK = aJ
	aL = l1 + aJ
	goto s
aD:
	aI = 72 - j
	s = 72
	k = aI
	i = l1 + aI
	goto b
aC:
	aH = 104 - j
	s = 104
	k = aH
	i = l1 + aH
	goto b
aB:
	aG = 144 - j
	s = 144
	k = aG
	i = l1 + aG
	goto b
aG:
	s = 72
	k = B
	i = K
	goto b
aF:
	s = 104
	k = B
	i = K
	goto b
t:
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[80]))))
	cZ = base.I64_rem_u_s(d, cY)
	aN = base.I32_wrap_i64(cZ)
	goto aH
u:
	n = l2 - k
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	b7 = base.I32_rem_u_s(n, b6)
	if b7 != 0 {
		goto D
	}
	if l2 == k {
		goto D
	}
	switch b + -8 {
	default:
		aY = 136
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	}
a9:
	N = n - aY
	aZ = b + -8
	switch aZ {
	default:
	case 1:
		a0 = N
		goto E
	case 2:
		a2 = N
		goto F
	case 3:
		a4 = N
		goto G
	case 4:
		a6 = N
		goto H
	}
	O = base.I32_div_u_s(N, int32(136))
	switch aZ {
	default:
	case 1:
		o = 144
		p = O
		goto a
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	}
	o = 136
	p = O
a:
	a8 = (L + -8) & 255
	if 6 <= uint32(a8) {
		goto ao
	}
	a9 = 255
	ba = L & a9
	aa = o * p
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[80]))))
	cf = base.I32_div_u_s(aa, ce)
	cg = m.G0
	g = cg - 288
	m.G0 = g
	ab = ba + -8
	bb = ab & a9
	if 6 <= uint32(bb) {
		goto bd
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[80]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[81]))))
	cj = base.I32_div_u_s(cf*ch, ci)
	v = 0
	D = i
	ac = i
be:
	if uint32(cj) <= uint32(v) {
		goto bf
	}
	base.MemoryFill(m, g+32, int32(0), int32(256))
	switch ab {
	case 0, 5:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4:
		goto bk
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(g))) = 16961452
	ck = *(*int32)(unsafe.Add(a, _consts[79]))
	cl = Fn12634(m, ck, 17055801, g)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	goto u
aN:
	m.G0 = f + 288
	goto bl
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16961452
	b4 = *(*int32)(unsafe.Add(a, _consts[79]))
	b5 = Fn12634(m, b4, 17055801, f+16)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8170(m, f+32, X)
	a = m.M
	u = u + 1
	C = C + 136
	Z = Z + 144
	goto aM
bm:
	base.MemoryCopy(m, f+32, C, int32(136))
	goto f
I:
	base.MemoryCopy(m, f+32, aX, int32(168))
	goto f
aS:
	aX = l + u*168
	goto I
J:
	base.MemoryCopy(m, f+32, aW, int32(72))
	goto f
aR:
	aW = l + u*72
	goto J
K:
	base.MemoryCopy(m, f+32, aV, int32(104))
	goto f
aQ:
	aV = l + u*104
	goto K
L:
	base.MemoryCopy(m, f+32, aU, int32(144))
	goto f
aP:
	aU = Z
	goto L
aO:
	switch Y {
	default:
		goto bm
	case 1:
		aU = l + u*136
		goto L
	case 2:
		goto bn
	case 3:
		goto bo
	case 4:
	}
	aX = C
	goto I
bo:
	aW = C
	goto J
bn:
	aV = C
	goto K
H:
	a7 = 168
	cd = base.I32_div_u_s(a6, a7)
	o = a7
	p = cd
	goto a
a8:
	a6 = n + -168
	goto H
G:
	a5 = 72
	cc = base.I32_div_u_s(a4, a5)
	o = a5
	p = cc
	goto a
a7:
	a4 = n + -72
	goto G
F:
	a3 = 104
	cb = base.I32_div_u_s(a2, a3)
	o = a3
	p = cb
	goto a
a6:
	a2 = n + -104
	goto F
E:
	a1 = 144
	ca = base.I32_div_u_s(a0, a1)
	o = a1
	p = ca
	goto a
a5:
	a0 = n + -144
	goto E
D:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	b9 = base.I32_rem_u_s(n, b8)
	aY = b9
	goto a9
bc:
	o = 168
	p = O
	goto a
bb:
	o = 72
	p = O
	goto a
ba:
	o = 104
	p = O
	goto a
bp:
	bg = n - aa
	if bg == 0 {
		goto bq
	}
	base.MemoryCopy(m, l, i+aa, bg)
bq:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(cp)
	al = Q + base.I64_extend_i32_u(n)
	goto m
bf:
	m.G0 = g + 288
	goto bp
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16961452
	cm = *(*int32)(unsafe.Add(a, _consts[79]))
	cn = Fn12634(m, cm, 17055801, g+16)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8170(m, g+32, X)
	a = m.M
	v = v + 1
	D = D + 136
	ac = ac + 144
	goto be
br:
	base.MemoryCopy(m, g+32, D, int32(136))
	goto g
M:
	base.MemoryCopy(m, g+32, bf, int32(168))
	goto g
bk:
	bf = i + v*168
	goto M
N:
	base.MemoryCopy(m, g+32, be, int32(72))
	goto g
bj:
	be = i + v*72
	goto N
O:
	base.MemoryCopy(m, g+32, bd, int32(104))
	goto g
bi:
	bd = i + v*104
	goto O
P:
	base.MemoryCopy(m, g+32, bc, int32(144))
	goto g
bh:
	bc = ac
	goto P
bg:
	switch ab {
	default:
		goto br
	case 1:
		bc = i + v*136
		goto P
	case 2:
		goto bs
	case 3:
		goto bt
	case 4:
	}
	bf = D
	goto M
bt:
	be = D
	goto N
bs:
	bd = D
	goto O
bu:
	bv = l2 - w
	if bv == 0 {
		goto bv
	}
	base.MemoryCopy(m, r, F, bv)
bv:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(cJ)
	al = d + aj
	goto m
ai:
	m.G0 = h + 288
	goto bu
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16961452
	cG = *(*int32)(unsafe.Add(a, _consts[79]))
	cH = Fn12634(m, cG, 17055801, h+16)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8170(m, h+32, U)
	a = m.M
	x = x + 1
	G = G + 136
	ai = ai + 144
	goto ah
bw:
	base.MemoryCopy(m, h+32, G, int32(136))
	goto h
Q:
	base.MemoryCopy(m, h+32, bu, int32(168))
	goto h
an:
	bu = l1 + x*168
	goto Q
R:
	base.MemoryCopy(m, h+32, bt, int32(72))
	goto h
am:
	bt = l1 + x*72
	goto R
S:
	base.MemoryCopy(m, h+32, bs, int32(104))
	goto h
al:
	bs = l1 + x*104
	goto S
T:
	base.MemoryCopy(m, h+32, br, int32(144))
	goto h
ak:
	br = ai
	goto T
aj:
	switch ah {
	default:
		goto bw
	case 1:
		br = l1 + x*136
		goto T
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
	}
	bu = G
	goto Q
by:
	bt = G
	goto R
bx:
	bs = G
	goto S
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, n, L, a4, a5, a6, a7, ak, a8, al, am, an, N, b, O, A int32
	var P, a9, ba, bb, bc, ao, bd, ap, x, Q, R, be, aq, ar, as, d int32
	var B, S, bf, bg, bh, bi, at, bj, bk, au, av, aw, C, ax, T, bl int32
	var bm, ay, e, bn, bo, az, bp, aA, bq, D, E, aB, aC, aD, i, U int32
	var t, V, br, aE, aF, bs, F, bt, bu, aG, aH, y, W, j, X, bv int32
	var aI, aJ, aK, aL, r, aM, bw, bx, by, aN, aO, G, bz, bA, aP, Y int32
	var k, l, bB, aQ, H, aR, bC, bD, bE, aS, Z, aT, I, z, s, bF int32
	var bG, aU, aV, c, aa, aW, bH, bI, bJ, bK, aX, J, bL, bM, ab, bN int32
	var u, aY, ac, bO, aZ, a0, o, p, v, ad, K, h, bP, bQ, ae, bR int32
	var bS, af, bT, bU, ag, bV, bW, ah, bX, bY, ai, bZ, aj, b0, a1, a2 int32
	var f, g, a3, q int32
	_, _ = bO, b0
	w = -1
	n = l2 - l1
	if !(2 <= n) {
		return -1
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch L + -216 {
	case 0, 1, 2, 3:
		goto r
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto m
	case 39:
		goto F
	default:
	}
	if L == 0 {
		goto G
	}
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[82]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<5|int32(uint32(ak)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(a8)>>(uint(ak)%32))&1 == 0 {
		goto f
	}
H:
	al = 2
	am = l1 + al
	an = l2 - am
	if an < al {
		q = w
		goto e
	}
	N = l0 + 72
	b = am
	O = an
	A = 0
I:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch P + -216 {
	case 0, 1, 2, 3:
		goto s
	case 4, 5, 6, 7:
		e = b
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto n
	case 39:
		goto J
	default:
	}
	if P == 0 {
		goto K
	}
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[84]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<5|int32(uint32(ao)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(bd)>>(uint(ao)%32))&1 == 0 {
		e = b
		goto a
	}
	D = 2
	E = A
o:
	aB = b + D
	aC = l2 - aB
	if 1 < aC {
		b = aB
		O = aC
		A = E
		goto I
	}
	q = w
e:
	return q
h:
	q = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto h
L:
	if n != 2 {
		goto f
	}
	return -2
r:
	if 4 <= uint32(n) {
		goto f
	}
	return -2
M:
	aQ = 2
	H = l1 + aQ
	if l2-H < aQ {
		q = -1
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if aR != 0 {
		goto N
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bC+72))))
	aT = bD
O:
	switch aT&255 + -20 {
	case 0:
		goto P
	default:
	case 7:
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto h
R:
	bB = Fn8483(m, l0, l1+2, l2, l3)
	a = m.M
	return bB
S:
	aD = 2
	i = l1 + aD
	U = l2 - i
	if aD <= U {
		goto T
	}
	return -1
G:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a5+72))))
	switch a6 + -5 {
	default:
		goto f
	case 1:
		goto L
	case 2:
		goto r
	case 10:
		goto R
	case 11:
		goto M
	case 12:
		goto S
	case 17, 19:
		goto H
	case 24:
		goto m
	}
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(a4) <= 253 {
		goto m
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	goto h
t:
	if 4 <= uint32(Q) {
		goto g
	}
	return -2
U:
	if Q != 2 {
		goto g
	}
	return -2
j:
	az = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[82]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<5|int32(uint32(aA)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(bq)>>(uint(aA)%32))&az == 0 {
		goto g
	}
	D = 4
	E = az
	goto o
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N+bn))))
	switch bo + -5 {
	default:
		goto g
	case 1:
		goto U
	case 2:
		goto t
	case 17, 19:
		D = 4
		E = 1
		goto o
	case 24:
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto h
u:
	ax = 2
	T = C + ax
	if l2-T < ax {
		q = -1
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	if bl != 0 {
		goto W
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bm == 62 {
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	goto h
v:
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = av + aw
	return aw
Y:
	aq = 2
	ar = b + aq
	as = l2 - ar
	if as < aq {
		q = w
		goto e
	}
	d = ar
	B = as
Z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if S == 0 {
		goto aa
	}
	switch S + -216 {
	case 0, 1, 2, 3:
		goto w
	case 4, 5, 6, 7:
		e = d
		goto a
	default:
	case 39:
		goto ab
	}
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[82]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<5|int32(uint32(at)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(bj)>>(uint(at)%32))&1 == 0 {
		e = d
		goto a
	}
ac:
	bk = Fn8505(m, l0, d+2, l2, l3)
	a = m.M
	return bk
ad:
	if A != 0 {
		e = b
		goto a
	}
	ap = 2
	x = b + ap
	Q = l2 - x
	if Q < ap {
		q = w
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	switch R + -216 {
	case 0, 1, 2, 3:
		goto t
	case 4, 5, 6, 7:
		goto g
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto ae
	default:
	}
	if R == 0 {
		goto V
	}
	goto j
s:
	if 4 <= uint32(O) {
		e = b
		goto a
	}
	return -2
af:
	if O != 2 {
		e = b
		goto a
	}
	return -2
K:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(N+ba))))
	switch bb + -5 {
	default:
		e = b
		goto a
	case 1:
		goto af
	case 2:
		goto s
	case 4, 5, 16:
		goto Y
	case 6:
		av = b
		goto v
	case 12:
		C = b
		goto u
	case 17, 19, 20, 21, 22:
		D = 2
		E = A
		goto o
	case 18:
		goto ad
	case 24:
		goto n
	}
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(a9) <= 253 {
		goto n
	}
	e = b
	goto a
ae:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(be) <= 253 {
		goto j
	}
	goto g
ag:
	au = B + -2
	if 1 < au {
		d = d + 2
		B = au
		goto Z
	}
	q = w
	goto e
w:
	if 4 <= uint32(B) {
		e = d
		goto a
	}
	return -2
ah:
	if B != 2 {
		e = d
		goto a
	}
	return -2
ab:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 253 < uint32(bh) {
		e = d
		goto a
	}
	goto x
aa:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N+bf))))
	switch bg + -5 {
	default:
		e = d
		goto a
	case 1:
		goto ah
	case 2:
		goto w
	case 4, 5, 16:
		goto ag
	case 6:
		av = d
		goto v
	case 12:
		C = d
		goto u
	case 17, 19:
		goto ac
	case 24:
		goto x
	}
X:
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = C + ay
	return ay
T:
	t = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch V + -216 {
	case 0, 1, 2, 3:
		goto y
	case 4, 5, 6, 7:
		k = i
		l = t
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ai
	case 39:
		goto aj
	default:
	}
	if V == 0 {
		goto ak
	}
ai:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = br
z:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[82]))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<5|int32(uint32(F)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(bu)>>(uint(F)%32))&1 == 0 {
		k = i
		l = t
		goto c
	}
al:
	aG = -4
	if 2 <= n+aG {
		goto am
	}
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return l
an:
	if U != 2 {
		k = i
		l = t
		goto c
	}
	return -2
y:
	if 4 <= uint32(U) {
		k = i
		l = t
		goto c
	}
	return -2
ak:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aF+72))))
	switch bs + -6 {
	case 0:
		goto an
	case 1:
		goto y
	default:
		k = i
		l = t
		goto c
	case 16, 18:
		goto al
	case 23:
		F = aF
		goto z
	}
aj:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 253 < uint32(aE) {
		k = i
		l = t
		goto c
	}
	F = aE
	goto z
am:
	aH = l0 + 72
	y = 0
	W = aG
ao:
	j = l1 + y
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	switch X + -216 {
	case 0, 1, 2, 3:
		goto A
	case 4, 5, 6, 7:
		goto k
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ap
	case 39:
		goto aq
	default:
	}
	if X == 0 {
		goto ar
	}
ap:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	G = bv
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[84]))))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<5|int32(uint32(G)>>3)&28)+uint32(_consts[83])))
	if int32(uint32(bA)>>(uint(G)%32))&1 == 0 {
		goto k
	}
as:
	aP = W + -2
	if 1 < n+aP {
		y = y + 2
		W = aP
		goto ao
	}
	return -1
p:
	k = Y
	l = 0
	goto c
k:
	Y = j + 4
	goto p
aq:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if 253 < uint32(aO) {
		goto k
	}
	G = aO
	goto B
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 6
	return 5
au:
	aK = n - y + -6
	if 2 <= aK {
		goto av
	}
	return -1
A:
	if uint32(n+W) < 4 {
		goto aw
	}
	Y = j + 4
	goto p
ar:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aI))))
	if uint32(aJ+-22) < 6 {
		goto as
	}
	switch aJ + -6 {
	case 0:
	case 1:
		goto A
	default:
		goto k
	case 3, 4, 15:
		goto au
	case 5:
		goto at
	case 23:
		G = aI
		goto B
	}
	if n+-6 != y {
		Y = j + 4
		goto p
	}
	return -2
aw:
	return -2
av:
	aL = aK
	r = j + 6
ax:
	aM = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if bw != 0 {
		k = r
		l = aM
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH+bx))))
	switch by + -9 {
	case 0, 1, 12:
		goto ay
	case 2:
		goto az
	default:
		k = r
		l = aM
		goto c
	}
aA:
	return -1
ay:
	aN = aL + -2
	if 1 < aN {
		aL = aN
		r = r + 2
		goto ax
	}
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 2
	return 5
N:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	switch aR + 40 {
	case 0, 1, 2, 3:
		aS = 7
		goto aB
	case 4, 5, 6, 7:
		goto aC
	default:
	case 39:
		goto aD
	}
aE:
	aS = 29
aB:
	Z = aS
C:
	aT = Z
	goto O
aD:
	if uint32(bE) <= 4294967293 {
		goto aE
	}
	Z = 0
	goto C
aC:
	Z = 8
	goto C
P:
	K = l1 + 4
	if l2-K < 12 {
		a3 = -1
		goto aF
	}
	h = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bP != 0 {
		f = K
		g = h
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bQ != 67 {
		f = K
		g = h
		goto b
	}
	ae = l1 + 6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if bR == 0 {
		goto aG
	}
	f = ae
	g = h
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	a3 = g
aF:
	return a3
Q:
	I = l1 + 4
	z = -1
	if l2-I < 2 {
		v = z
		goto i
	}
	s = 0
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bF != 0 {
		o = I
		p = s
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bG != 45 {
		o = I
		p = s
		goto d
	}
	aU = l1 + 6
	aV = l2 - aU
	if aV < 2 {
		v = z
		goto i
	}
	c = aU
	aa = aV
aH:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch aW + -216 {
	case 0, 1, 2, 3:
		goto D
	case 4, 5, 6, 7:
		o = c
		p = s
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto q
	case 39:
		goto aI
	default:
	}
	if aW != 0 {
		goto q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+bI))))
	switch bJ {
	case 0, 1, 8:
		o = c
		p = s
		goto d
	default:
	case 6:
		goto aJ
	case 7:
		goto D
	case 27:
		goto aK
	}
q:
	u = c + 2
l:
	aY = l2 - u
	if 1 < aY {
		c = u
		aa = aY
		goto aH
	}
	v = z
i:
	ad = v
E:
	return ad
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	v = p
	goto i
aL:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bO = base.B2i32(ac == 62)
	if ac == 62 {
		goto aM
	}
	aZ = ab
aN:
	if ac == 62 {
		goto aO
	}
	a0 = 0
aP:
	o = aZ
	p = a0
	goto d
aK:
	aX = 2
	J = c + aX
	if l2-J < aX {
		v = z
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if bL != 0 {
		u = J
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bM != 45 {
		u = J
		goto l
	}
	ab = c + 4
	if l2-ab < 2 {
		v = z
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if bN == 0 {
		goto aL
	}
	o = ab
	p = s
	goto d
D:
	if 4 <= uint32(aa) {
		goto aQ
	}
	ad = -2
	goto E
aI:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(bH) <= 253 {
		goto q
	}
	o = c
	p = s
	goto d
aJ:
	if aa == 2 {
		ad = -2
		goto E
	}
	u = c + 3
	goto l
aQ:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if bK&252 != 220 {
		o = c
		p = s
		goto d
	}
	u = c + 4
	goto l
aM:
	aZ = c + 6
	goto aN
aO:
	a0 = 13
	goto aP
aG:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bS != 68 {
		f = ae
		g = h
		goto b
	}
	af = l1 + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	if bT != 0 {
		f = af
		g = h
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bU != 65 {
		f = af
		g = h
		goto b
	}
	ag = l1 + 10
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	if bV != 0 {
		f = ag
		g = h
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bW != 84 {
		f = ag
		g = h
		goto b
	}
	ah = l1 + 12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	if bX != 0 {
		f = ah
		g = h
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bY != 65 {
		f = ah
		g = h
		goto b
	}
	ai = l1 + 14
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	if bZ != 0 {
		f = ai
		g = h
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b0 = base.B2i32(aj == 91)
	if aj == 91 {
		goto aR
	}
	a1 = 0
aS:
	if aj == 91 {
		goto aT
	}
	a2 = ai
aU:
	f = a2
	g = a1
	goto b
aR:
	a1 = 8
	goto aS
aT:
	a2 = l1 + 16
	goto aU
}
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dF, b, o, t, bE, bF, ab, bG, n, bH, aQ, bI, p, aR, aS, bJ int32
	var bK, dG, dH, bL, ac, ad, y, aT, ae, bM, B, bN, dI, aU, af, dJ int32
	var dK, dL, s, ag, aV, bO, dM, dN, aW, aX, aY, bP, bQ, bR, bS, bT int32
	var aZ, bU, ah, C, bV, dO, dP, a0, a1, a2, bW, bX, bY, bZ, b0, a3 int32
	var b1, D, dQ, f, b2, dR, dS, dT, ai, dU, b3, a4, b4, dV, b5, dW int32
	var dX, u, E, dY, j, b6, dZ, d0, d1, aj, d2, b7, F, d3, g, b8 int32
	var d4, d5, d6, ak, d7, b9, d8, G, a5, ca, d9, ea, eb, cb, cc, ec int32
	var al, ed, z, a6, cd, ee, ce, a7, ef, eg, eh, ei, ej, a8, cf, cg int32
	var a9, am, ch, an, ao, ek, c, ap, ba, bb, el, bc, ci, em, bd, aq int32
	var en, eo, ep, cj, ar, as, R, ck, eq, er, be, bf, bg, cl, cm, cn int32
	var co, cp, bh, cq, cr, es, cs, ct, H, et, k, cu, eu, ev, ew, at int32
	var ex, cv, bi, bj, bk, ey, S, cw, ez, cx, eA, cy, I, eB, h, cz int32
	var eC, eD, eE, au, eF, cA, cB, eG, v, bl, J, eH, i, cC, eI, eJ int32
	var eK, av, eL, cD, eM, K, bm, cE, eN, eO, eP, cF, cG, bn, L, eQ int32
	var eR, l, cH, eS, eT, eU, cI, aw, eV, cJ, eW, eX, eY, eZ, w, cK int32
	var ax, e0, d, bo, e1, cL, cM, e2, q, cN, cO, e3, cP, e4, ay, az int32
	var aA, T, aB, cQ, cR, bp, bq, e5, br, cS, e6, U, cT, V, A, N int32
	var O, cU, bs, bt, e7, bu, cV, e8, e9, cW, fa, bv, cX, cY, fb, cZ int32
	var c0, aC, W, aD, c1, aE, aF, c2, fc, fd, fe, ff, bw, bx, fg, fh int32
	var by, fi, r, c3, aG, c4, aH, X, aI, c5, c6, c7, bz, fj, fk, c8 int32
	var fl, fm, Y, c9, P, da, Q, db, aJ, aK, Z, dc, dd, de, bA, fn int32
	var fo, df, fp, fq, fr, dg, fs, bB, dh, di, ft, dj, x, aL, fu, e int32
	var dk, dl, fv, fw, fx, fy, fz, dm, bC, dn, do, fA, dp, dq, fB, aM int64
	var dr, ds, bD, dt, du, fC, dv, dw, fD, fE, fF, fG, fH, dx, dy, dz int64
	var fI, fJ, fK, fL, fM, dA, fN, aN, dB, dC, aO, fO, fP, fQ, fR, aa int64
	var aP, dD, dE int64
	dF = m.G0
	b = dF - 304
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2 == 0 {
		goto m
	}
	if uint32(o) < uint32(l3) {
		goto B
	}
	t = l3
C:
	if uint32(l6) < uint32(t) {
		goto D
	}
	bE = t << 2
	if bE == 0 {
		goto E
	}
	base.MemoryCopy(m, l5, l2, bE)
E:
	if uint32(l3) <= uint32(o) {
		goto m
	}
	bF = b + 16
	Fn8612(m, bF, l1, l3)
	a = m.M
	x = bF
c:
	fO = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	aa = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 304
	return
F:
	aL = 19592252
	fu = m.G0
	e = fu - 32
	m.G0 = e
	if uint32(l6) < uint32(o) {
		goto G
	}
	if uint32(l6) < uint32(l6) {
		goto H
	}
	aP = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(o) <= uint32(l6) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(w) <= uint32(l3) {
		goto n
	}
	if uint32(l6) < uint32(w) {
		goto J
	}
	cK = 2
	bo = l3 << (uint(cK) % 32)
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(l5+bo)))
	if e1 == 0 {
		goto L
	}
	cL = bo + 4
	if w<<(uint(cK)%32) == cL {
		goto n
	}
	bo = cL
	goto K
f:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eY == 0 {
		goto e
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn12726(m, eZ)
	a = m.M
	goto e
a:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eW == 0 {
		x = n
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn12726(m, eX)
	a = m.M
	x = n
	goto c
o:
	if bn == 0 {
		goto f
	}
	L = b + 56
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eR = m.G0
	l = eR - 48
	m.G0 = l
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cH == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cH
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eS
	dA = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dA | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dA | base.I64_extend_i32_u(l+24)
	Fn8591(m, l, 17040216, l+32)
	a = m.M
N:
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l)
	Fn8591(m, l+12, 17052684, l+32)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if eT == 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn12725(m, eU)
	a = m.M
O:
	cI = 12
	Fn11451(m, l+cI, eQ, bn)
	a = m.M
	aw = Fn12722(m, cI)
	a = m.M
	if aw != 0 {
		goto P
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = b + 272
	eH = m.G0
	i = eH - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bl
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cC == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cC
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eI
	dy = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = dy | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = dy | base.I64_extend_i32_u(i+40)
	Fn8591(m, i+16, 17040216, i+48)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 12
	dz = 32
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(dz)%64) | base.I64_extend_i32_u(i+40)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(dz)%64) | base.I64_extend_i32_u(i+16)
	Fn8591(m, i+28, 17051159, i+48)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if eJ == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, eK)
	a = m.M
S:
	av = Fn12722(m, 12)
	a = m.M
	if av != 0 {
		goto T
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eG = m.G0
	v = eG - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cB
	dx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dx | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dx | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19577780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = b + 272
	eB = m.G0
	h = eB - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cz == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cz
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = eC
	dv = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = dv | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = dv | base.I64_extend_i32_u(h+40)
	Fn8591(m, h+16, 17040216, h+48)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 12
	dw = 32
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(dw)%64) | base.I64_extend_i32_u(h+40)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(dw)%64) | base.I64_extend_i32_u(h+16)
	Fn8591(m, h+28, 17051159, h+48)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if eD == 0 {
		goto W
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, eE)
	a = m.M
W:
	au = Fn12722(m, 12)
	a = m.M
	if au != 0 {
		goto X
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bi = b + 184
	bj = *(*int32)(unsafe.Add(a, uint32(aR)))
	bk = 0
	ey = m.G0
	S = ey - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bk
	cw = Fn3114(m, bj, S+12)
	a = m.M
	if cw == bk {
		goto Z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cw
	cx = bk
aa:
	*(*int32)(unsafe.Add(a, uint32(bi))) = cx
	m.G0 = S + 16
	eA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eA != 0 {
		bl = bj
		goto g
	}
	cy = bj
	goto q
r:
	H = b + 56
	et = m.G0
	k = et - 64
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cu == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = cu
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = eu
	bD = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = bD | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bD | base.I64_extend_i32_u(k+40)
	Fn8591(m, k+16, 17040216, k+48)
	a = m.M
	du = bD
ac:
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = du | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(k+16)
	Fn8591(m, k+28, 17051118, k+48)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ev == 0 {
		goto ad
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn12725(m, ew)
	a = m.M
ad:
	at = Fn12722(m, 12)
	a = m.M
	if at != 0 {
		goto ae
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if aS == 0 {
		goto Y
	}
	ap = aQ
	ba = 0
ag:
	if ap == bI {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aR+ba<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	bc = Fn3114(m, bb, b+224)
	a = m.M
	if bc != 0 {
		goto ah
	}
	ci = b + 192
	em = m.G0
	bd = em - 16
	m.G0 = bd
	aq = Fn4125(m)
	a = m.M
	if aq == 0 {
		goto ai
	}
	en = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eo = *(*int32)(unsafe.Add(a, _consts[85]))
	if eo == 2 {
		goto aj
	}
	Fn8564(m, bd+15)
	a = m.M
aj:
	ep = *(*int32)(unsafe.Add(a, _consts[86]))
	if en == ep {
		goto ak
	}
	Fn8565(m, ci, aq)
	a = m.M
al:
	m.G0 = bd + 16
	bl = bb
	goto g
D:
	an = 0
	ao = 19577812
	ek = m.G0
	c = ek - 32
	m.G0 = c
	if uint32(l6) < uint32(an) {
		goto am
	}
	if uint32(l6) < uint32(t) {
		goto an
	}
	aM = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(an) <= uint32(t) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if l4 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 17179869184
	if ab == bG {
		goto e
	}
	n = b + 56
	bH = 2
	aQ = l2 + l3<<(uint(bH)%32)
	bI = aQ + ab<<(uint(bH)%32)
	p = b + 272
	aR = l4 + 16
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = aS * 12
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		goto af
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = 0
	ac = aQ
	ad = 4
	y = bL
	aT = bL
ap:
	if ac == bI {
		bn = y
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aR+aT<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	B = Fn3114(m, ae, b+224)
	a = m.M
	if B != 0 {
		goto aq
	}
	bN = b + 192
	dI = m.G0
	aU = dI - 16
	m.G0 = aU
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto ar
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dK = *(*int32)(unsafe.Add(a, _consts[85]))
	if dK == 2 {
		goto as
	}
	Fn8564(m, aU+15)
	a = m.M
as:
	dL = *(*int32)(unsafe.Add(a, _consts[86]))
	if dJ == dL {
		goto at
	}
	Fn8565(m, bN, af)
	a = m.M
au:
	m.G0 = aU + 16
	bl = ae
	goto g
B:
	t = o
	goto C
aq:
	s = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aS == 0 {
		goto av
	}
	ag = bK
	aV = 0
	bO = bJ
aw:
	dM = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if dM != s {
		goto ax
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ag)))
	aW = 0
	if s == aW {
		aZ = aW
		goto s
	}
	aX = dN
	aY = B
	bP = s
ay:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bQ != bR {
		goto az
	}
	bS = 1
	bT = bP + -1
	if bT != 0 {
		aX = aX + bS
		aY = aY + bS
		bP = bT
		goto ay
	}
	aZ = aW
s:
	if aZ == 0 {
		goto aA
	}
ax:
	bU = bO + -12
	if bU != 0 {
		ag = ag + 12
		aV = aV + 1
		bO = bU
		goto aw
	}
av:
	ah = dH
	C = 0
	bV = o << 3
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if dO != s {
		goto aC
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	a0 = 0
	if s == a0 {
		a3 = a0
		goto t
	}
	a1 = dP
	a2 = B
	bW = s
aD:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if bX != bY {
		goto aE
	}
	bZ = 1
	b0 = bW + -1
	if b0 != 0 {
		a1 = a1 + bZ
		a2 = a2 + bZ
		bW = b0
		goto aD
	}
	a3 = a0
t:
	if a3 == 0 {
		goto aF
	}
aC:
	b1 = bV + -8
	if b1 != 0 {
		ah = ah + 8
		C = C + 1
		bV = b1
		goto aB
	}
	D = b + 272
	dQ = m.G0
	f = dQ - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b2 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b2
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dR
	dk = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = dk | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dk | base.I64_extend_i32_u(f+40)
	Fn8591(m, f+16, 17040216, f+48)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 12
	dl = 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(dl)%64) | base.I64_extend_i32_u(f+40)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(dl)%64) | base.I64_extend_i32_u(f+16)
	Fn8591(m, f+28, 17051159, f+48)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dS == 0 {
		goto aI
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, dT)
	a = m.M
aI:
	ai = Fn12722(m, 12)
	a = m.M
	if ai != 0 {
		goto aJ
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8566(m, bN)
	a = m.M
	goto au
h:
	ch = aT + 1
	if ch != ab {
		ac = ac + 4
		ad = a9
		y = am
		aT = ch
		goto ap
	}
	bn = am
	goto o
aF:
	if uint32(C) < uint32(dG) {
		goto aK
	}
	if uint32(l6) <= uint32(C) {
		goto aL
	}
	b5 = l5 + C<<2
	dW = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = bM
	if dW != 0 {
		goto aM
	}
	a9 = ad
	am = y
	goto h
aA:
	a4 = aV + o
	if uint32(l6) <= uint32(a4) {
		cB = a4
		goto p
	}
	b4 = l5 + a4<<2
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = bM
	if dV == 0 {
		a9 = ad
		am = y
		goto h
	}
	cs = s
	ct = B
	goto r
az:
	aZ = bQ - bR
	goto s
aE:
	a3 = bX - bY
	goto t
aN:
	fw = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fz
	goto a
aG:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, f+16, 17040219, f+48)
	a = m.M
	goto aH
aJ:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dU
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(ai))) = fv
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(b3)
	m.G0 = f + 64
	goto aN
aK:
	F = b + 232
	d3 = m.G0
	g = d3 - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b8 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = b8
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = d4
	dp = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = dp | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = dp | base.I64_extend_i32_u(g+40)
	Fn8591(m, g+16, 17040216, g+48)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 12
	dq = 32
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(dq)%64) | base.I64_extend_i32_u(g+40)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(dq)%64) | base.I64_extend_i32_u(g+16)
	Fn8591(m, g+28, 17051159, g+48)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d5 == 0 {
		goto aQ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, d6)
	a = m.M
aQ:
	ak = Fn12722(m, 12)
	a = m.M
	if ak != 0 {
		goto aR
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	E = b + 56
	dY = m.G0
	j = dY - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b6 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = b6
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = dZ
	bC = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = bC | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bC | base.I64_extend_i32_u(j+40)
	Fn8591(m, j+16, 17040216, j+48)
	a = m.M
	do = bC
aT:
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = do | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(j+16)
	Fn8591(m, j+28, 17051118, j+48)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if d0 == 0 {
		goto aU
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, d1)
	a = m.M
aU:
	aj = Fn12722(m, 12)
	a = m.M
	if aj != 0 {
		goto aV
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dX = m.G0
	u = dX - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	dm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dm | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dm | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19577796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	goto a
aS:
	dn = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = dn | base.I64_extend_i32_u(l1)
	Fn8591(m, j+16, 17040219, j+48)
	a = m.M
	do = dn
	goto aT
aV:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d2
	fA = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(aj))) = fA
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b7)
	m.G0 = j + 64
	goto aW
aX:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if d8 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+256))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a5 == 0 {
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if ca == 0 {
		goto aZ
	}
	m.T0[ca].(func(*base.Module, int32))(m, a5)
	a = m.M
aZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if d9 != 0 {
		Fn12726(m, a5)
		a = m.M
	}
b:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y != ec {
		a8 = ad
		goto u
	}
	al = b + 172
	ed = m.G0
	z = ed - 16
	m.G0 = z
	a6 = 4
	cd = *(*int32)(unsafe.Add(a, uint32(al)))
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ce = cd << 1
	if uint32(a6) < uint32(ce) {
		goto a0
	}
	a7 = a6
a1:
	Fn11339(m, z+a6, cd, ee, a7, 4, 8)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ef != 1 {
		goto a2
	}
	eg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, eg, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, g+16, 17040219, g+48)
	a = m.M
	goto aP
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = d7
	fB = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(ak))) = fB
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b9)
	m.G0 = g + 64
	goto aX
aY:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(ea < eb) {
		Fn8601(m, G)
		a = m.M
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto b
	}
	Fn2144(m, G)
	a = m.M
	goto b
u:
	cf = a8 + y<<3
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(cf))) = B
	cg = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	a9 = a8
	am = cg
	goto h
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a8 = ej
	goto u
a0:
	a7 = ce
	goto a1
a2:
	ei = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ei
	m.G0 = z + 16
	goto a3
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	ds = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ds | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ds | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	dr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dr | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dr | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cj = ba + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+224))
	as = bK
	R = 0
	ck = bJ
a4:
	eq = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if eq != ar {
		goto a5
	}
	er = *(*int32)(unsafe.Add(a, uint32(as)))
	be = 0
	if ar == be {
		bh = be
		goto v
	}
	bf = er
	bg = bc
	cl = ar
a6:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cm != cn {
		goto a7
	}
	co = 1
	cp = cl + -1
	if cp != 0 {
		bf = bf + co
		bg = bg + co
		cl = cp
		goto a6
	}
	bh = be
v:
	if bh == 0 {
		goto a8
	}
a5:
	cq = ck + -12
	if cq != 0 {
		as = as + 12
		R = R + 1
		ck = cq
		goto a4
	}
	cy = bb
	goto q
ak:
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8566(m, ci)
	a = m.M
	goto al
a8:
	if uint32(l6) <= uint32(R) {
		cB = R
		goto p
	}
	cr = l5 + R<<2
	es = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = el
	if es != 0 {
		cs = ar
		ct = bc
		goto r
	}
	if cj != ab {
		ap = ap + 4
		ba = cj
		goto ag
	}
	goto f
a7:
	bh = cm - cn
	goto v
ab:
	dt = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = dt | base.I64_extend_i32_u(l1)
	Fn8591(m, k+16, 17040219, k+48)
	a = m.M
	du = dt
	goto ac
ae:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ex
	fC = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(at))) = fC
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cv)
	m.G0 = k + 64
	goto a
Z:
	Fn8616(m, b+192)
	a = m.M
	cx = 1
	goto aa
a9:
	fE = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fH
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, h+16, 17040219, h+48)
	a = m.M
	goto V
X:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = eF
	fD = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(au))) = fD
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cA)
	m.G0 = h + 64
	goto a9
ba:
	fJ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fM
	eM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if eM == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bm == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if cE == 0 {
		goto bc
	}
	m.T0[cE].(func(*base.Module, int32))(m, bm)
	a = m.M
bc:
	eN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eN == 0 {
		goto a
	}
	Fn12726(m, bm)
	a = m.M
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, i+16, 17040219, i+48)
	a = m.M
	goto R
T:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eL
	fI = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(av))) = fI
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cD)
	m.G0 = i + 64
	goto ba
bb:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(eO < eP) {
		Fn8601(m, K)
		a = m.M
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto a
	}
	Fn2144(m, K)
	a = m.M
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8591(m, l, 17040219, l+32)
	a = m.M
	goto N
P:
	eV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = eV
	fN = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(aw))) = fN
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cJ)
	m.G0 = l + 48
	goto a
n:
	if uint32(l6) < uint32(o) {
		goto F
	}
	aO = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = l6 - o
	if uint32(c0) < uint32(aC) {
		goto bd
	}
	W = aC
be:
	if W == 0 {
		aa = aO
		goto d
	}
	aD = l5 + o<<2
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 1 {
		bx = 0
		goto bf
	}
	aE = aD
	aF = c1 + 20
	c2 = 0
bg:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aF+-12))))
	if fc == 0 {
		goto bh
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fd == 0 {
		goto w
	}
bh:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if fe != 1 {
		goto bi
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ff == 0 {
		goto w
	}
bi:
	bw = c2 + 2
	if W&30 != bw {
		aE = aE + 8
		aF = aF + 24
		c2 = bw
		goto bg
	}
	if W&1 == 0 {
		aa = aO
		goto d
	}
	bx = bw
bf:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c1+bx*12)+8)))
	if fg != 1 {
		aa = aO
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD+bx<<2)))
	if fh != 0 {
		aa = aO
		goto d
	}
w:
	by = b + 136
	fi = m.G0
	r = fi - 16
	m.G0 = r
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c3) < uint32(aC) {
		goto bj
	}
	aG = aC
bk:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = 0
	X = c4 + 8
	aI = aD
x:
	if aG != aH {
		goto bl
	}
	Fn11452(m, by, l1, 19764908, 7, 4, 0)
	a = m.M
y:
	m.G0 = r + 16
	x = by
	goto c
J:
	ax = 19592268
	e0 = m.G0
	d = e0 - 32
	m.G0 = d
	if uint32(l6) < uint32(l3) {
		goto bm
	}
	if uint32(l6) < uint32(w) {
		goto bn
	}
	aN = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l3) <= uint32(w) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aN | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aN | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	dC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dC | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	dB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dB | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cM = b + 96
	e2 = m.G0
	q = e2 - 16
	m.G0 = q
	cN = l6 << 2
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cP = e3 << 3
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = l5
	az = e4
	aA = cN
	T = cO
	aB = cP
z:
	if az == 0 {
		goto i
	}
	if aB == 0 {
		goto i
	}
	if aA == 0 {
		goto i
	}
	cQ = aB + -8
	cR = aA + -4
	bp = T + 8
	bq = az + -1
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	br = ay + 4
	if e5 != 0 {
		ay = br
		az = bq
		aA = cR
		T = bp
		aB = cQ
		goto z
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if cS == 0 {
		ay = br
		az = bq
		aA = cR
		T = bp
		aB = cQ
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = Fn12722(m, 32)
	a = m.M
	if U == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4
	V = bq
	A = bp
	N = cT
	O = br
	cU = U
j:
	if V == 0 {
		goto k
	}
	if A == cO+cP {
		goto k
	}
	if O == l5+cN {
		goto k
	}
	bs = A + 8
	bt = V + -1
	e7 = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = O + 4
	if e7 != 0 {
		V = bt
		A = bs
		O = bu
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	if cV == 0 {
		V = bt
		A = bs
		O = bu
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if N != e9 {
		bv = cU
		goto bq
	}
	cW = 4
	Fn11437(m, q+cW, N, 1, cW, 8)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = fa
bq:
	cX = bv + N<<3
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(cX))) = cV
	cY = N + 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cY
	V = bt
	A = bs
	N = cY
	O = bu
	cU = bv
	goto j
br:
	x = b + 96
	goto c
bp:
	Fn8633(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = q + 16
	goto br
k:
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn11452(m, cM, l1, 19764915, 10, cZ, N)
	a = m.M
	if fb == 0 {
		goto l
	}
	Fn12725(m, cZ)
	a = m.M
	goto l
i:
	Fn11452(m, cM, l1, 19764915, 10, 4, 0)
	a = m.M
	goto l
bd:
	W = c0
	goto be
bj:
	aG = c3
	goto bk
bs:
	Fn8633(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	c8 = X + -8
	fl = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(c8)))
	Y = Fn12722(m, 32)
	a = m.M
	if Y == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(Y))) = fm
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 4
	P = bz
	da = Y
	Q = c9
bu:
	if uint32(aG) < uint32(P) {
		goto bv
	}
	db = aG
bw:
	aJ = P
	aK = aD + P<<2
	Z = c4 + 8 + P*12
A:
	if db == aJ {
		goto bx
	}
	dc = aK + 4
	dd = Z + 12
	de = 1
	bA = aJ + de
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if fn != de {
		aJ = bA
		aK = dc
		Z = dd
		goto A
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fo != 0 {
		aJ = bA
		aK = dc
		Z = dd
		goto A
	}
	df = Z + -8
	fp = *(*int32)(unsafe.Add(a, uint32(df)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(df)))
	fr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if Q != fr {
		bB = da
		goto by
	}
	dg = 4
	Fn11437(m, r+dg, Q, 1, dg, 8)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = fs
by:
	dh = bB + Q<<3
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(dh))) = fq
	di = Q + 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = di
	P = bA
	da = bB
	Q = di
	goto bu
bl:
	c5 = aI + 4
	c6 = X + 12
	c7 = 1
	bz = aH + c7
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if fj != c7 {
		aH = bz
		X = c6
		aI = c5
		goto x
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fk != 0 {
		aH = bz
		X = c6
		aI = c5
		goto x
	}
	goto bt
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn11452(m, by, l1, 19764908, 7, dj, Q)
	a = m.M
	if ft == 0 {
		goto y
	}
	Fn12725(m, dj)
	a = m.M
	goto y
bv:
	db = P
	goto bw
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	dE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dE | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	dD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dD | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8894(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, cO, b, aZ, cP, cQ, cR, cS, ak, a0, bi, cT, bj, bk, bl, bm int32
	var bn, bo, cU, a1, a2, bp, bq, br, cV, a3, bs, cW, cX, al, cY, bt int32
	var cZ, Q, am, an, R, bu, ao, ap, a4, c0, a5, c1, e, a6, aq, a7 int32
	var bv, bw, bx, a8, by, c2, r, s, t, S, h, i, bz, c3, c, bA int32
	var ar, c4, c5, c6, c7, as, c8, bB, c9, da, db, bC, bD, u, dc, dd int32
	var de, df, dg, T, U, V, dh, d, q, di, f, dj, a9, bE, dk, dl int32
	var dm, at, dn, g, bF, do, dp, dq, au, bG, bH, dr, A, ds, bI, bJ int32
	var av, bK, bL, dt, W, du, B, X, Y, Z, ba, aw, ax, bb, ay, C int32
	var D, E, F, G, bM, az, bN, aa, dv, dw, bc, aA, ab, ac, bO, H int32
	var dx, dy, bP, bQ, dz, ad, ae, af, dA, bR, dB, dC, bS, dD, ag, dE int32
	var aB, dF, bT, dG, I, bU, dH, bV, dI, bW, bX, bY, dJ, dK, dL, dM int32
	var bd, aC, j, aD, aE, aF, dN, dO, be, bZ, b0, k, l, n, o, p int32
	var aG, aH, b1, b2, b3, b4, b5, ah, v, w, x, y, z, b6, b7, J int32
	var K, L, N, O, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var aI, aJ, aK, aL, aM, ai, aN, ck, cl, aO, cm, cn, dP, aP, aQ, co int32
	var cp, cq, cr, cs, ct, cu, bf, cv, dQ, dR, bg, cw, dS, aR, cx, cy int32
	var aS, cz, cA, aT, aU, cB, cC, cD, cE, dT, dU, aV, cF, cG, aW, cH int32
	var cI, bh, aX, dV, dW, cJ, aY, cK, cL, dX, P, dY, dZ, cM, d0, d1 int32
	var d2, d3, cN, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek int64
	_, _ = cT, d0
	aj = 0
	cO = m.G0
	b = cO - 352
	m.G0 = b
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	if aZ <= -1 {
		goto O
	}
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aZ + 1
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cQ == cP {
		goto P
	}
	cR = 0
	cS = m.G0
	ak = cS - 16
	m.G0 = ak
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a0 == 1 {
		goto Q
	}
	bi = a0
R:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(bi)
	if a0 != 1 {
		goto j
	}
	cT = 0
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	bk = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(ak)+15)) = uint8(bj)
	if bj == bk {
		goto S
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[90]))
	if bm == bl {
		goto T
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[91]))
	cU = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, _consts[92])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[90])) = bn
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(bn)
	a1 = bl
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(bo+a1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = bq
	if bq != 0 {
		goto B
	}
	Fn2144(m, a2)
	a = m.M
B:
	br = a1 + 4
	if bm<<2 != br {
		a1 = br
		goto U
	}
	if cU == 0 {
		goto j
	}
	Fn12725(m, bo)
	a = m.M
j:
	m.G0 = ak + 16
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if a3 != 0 {
		goto V
	}
	bs = -1
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = bs
	if a3 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 304
	cW = Fn8815(m, b, 19766309, 16)
	a = m.M
	if cW != 0 {
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cX
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d2
	al = Fn12723(m, 12)
	a = m.M
	if al == 0 {
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cY
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(al))) = d3
	bh = al
	aX = 19765380
aa:
	if bh != 0 {
		goto ab
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = dW + 88
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aX
	if aY == dV {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cL
	if cL != 0 {
		goto e
	}
	Fn2144(m, aY)
	a = m.M
e:
	cM = 0
ac:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = d1 + -1
	m.G0 = b + 352
	return cM
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	Fn8567(m, bh, dY, dZ)
	a = m.M
	goto e
ad:
	dX = m.G0
	P = dX - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(P))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(P)
	Fn8594(m, 16780778, P+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	by = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= by {
		r = a8
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = by + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	r = c2
ae:
	s = bw
	t = aj
	S = bx
	h = aj
k:
	i = b + 256
	bz = 0
	c3 = m.G0
	c = c3 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	bA = Fn597(m, r, c+8)
	a = m.M
	if bA < bz {
		goto af
	}
	if bA != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
D:
	m.G0 = c + 96
	bB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bB == 2 {
		goto ah
	}
	if bB&1 == 0 {
		goto ai
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	da = *(*int32)(unsafe.Add(a, uint32(b)+284))
	db = *(*int32)(unsafe.Add(a, uint32(b)+280))
	J = da
	K = c9
	L = S
	N = 1
	O = db
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		cf = J
		cg = K
		ch = L
		ci = N
		cj = O
		goto aj
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		aI = N
		aJ = J
		aK = K
		aL = L
		aM = O
		goto m
	}
	ca = J
	cb = K
	cc = L
	cd = N
	ce = O
ak:
	Fn2144(m, r)
	a = m.M
	cf = ca
	cg = cb
	ch = cc
	ci = cd
	cj = ce
aj:
	aI = ci
	aJ = cf
	aK = cg
	aL = ch
	aM = cj
m:
	ai = b + 224
	aN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aN == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cl
	if cl != 0 {
		goto n
	}
	Fn2144(m, aN)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if aO == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn
	if cn != 0 {
		goto o
	}
	Fn2144(m, aO)
	a = m.M
o:
	dP = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if dP == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if aQ == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cp
	if cp != 0 {
		goto p
	}
	Fn2144(m, aQ)
	a = m.M
p:
	if aP == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cr
	if cr != 0 {
		goto f
	}
	Fn2144(m, aP)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ct == 0 {
		goto al
	}
	cu = ct
	bf = cs
am:
	Fn8798(m, bf)
	a = m.M
	cv = cu + -1
	if cv != 0 {
		cu = cv
		bf = bf + 36
		goto am
	}
al:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dQ == 0 {
		goto an
	}
	Fn12725(m, cs)
	a = m.M
an:
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if dR == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg == 0 {
		goto q
	}
	cw = bg << 3
	if cw+bg == -17 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, dS-cw+-8)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aR == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cy
	if cy != 0 {
		goto r
	}
	Fn2144(m, aR)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aS == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cA
	if cA != 0 {
		goto s
	}
	Fn2144(m, aS)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aU == 0 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cC
	if cC != 0 {
		goto t
	}
	Fn2144(m, aU)
	a = m.M
t:
	if aT == 0 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cE
	if cE != 0 {
		goto u
	}
	Fn2144(m, aT)
	a = m.M
u:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dT < 1 {
		goto ao
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn12725(m, dU)
	a = m.M
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aV == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cG
	if cG != 0 {
		goto v
	}
	Fn2144(m, aV)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aW == 0 {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI
	if cI != 0 {
		goto w
	}
	Fn2144(m, aW)
	a = m.M
w:
	if aI != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	cM = aL
	goto ac
x:
	if Q == 0 {
		a7 = a6
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		a7 = aq
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
	a7 = aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = a7
	bx = Q
	goto C
aq:
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	a6 = an
	goto x
Z:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c1 = m.G0
	e = c1 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 351
	cN = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cN)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cN)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c0 = m.G0
	a5 = c0 - 16
	m.G0 = a5
	if aZ != -1 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, a5+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bi = cR
	goto R
T:
	cV = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(cV)
	goto j
S:
	Fn10203(m, ak+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = a3
	goto W
X:
	Fn8895(m, b, l0+8)
	a = m.M
	bt = l0 + 224
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+252)))
	if cZ != 0 {
		goto as
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+164))
	am = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if am == 0 {
		a6 = aj
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 1073741824 {
		goto aq
	}
	a6 = an
	goto x
as:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if R == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bu + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ao == 0 {
		a4 = aj
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		a4 = ap
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	a4 = ap
G:
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	bw = a4
	bx = R
	goto C
ar:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		J = v
		K = w
		L = x
		N = y
		O = z
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		J = v
		K = w
		L = x
		N = y
		O = z
		goto l
	}
	Fn2144(m, u)
	a = m.M
	J = v
	K = w
	L = x
	N = y
	O = z
	goto l
at:
	b5 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	ah = 0
	if b5 == ah {
		ca = s
		cb = t
		cc = ah
		cd = ah
		ce = h
		goto ak
	}
	aI = ah
	aJ = s
	aK = t
	aL = ah
	aM = h
	goto m
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	aH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	if aH == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = b2
	if b2 != 0 {
		goto y
	}
	Fn2144(m, aH)
	a = m.M
y:
	if aG == 0 {
		v = k
		w = l
		x = n
		y = o
		z = p
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b3 {
		v = k
		w = l
		x = n
		y = o
		z = p
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4
	if b4 != 0 {
		v = k
		w = l
		x = n
		y = o
		z = p
		goto c
	}
	Fn2144(m, aG)
	a = m.M
	v = k
	w = l
	x = n
	y = o
	z = p
	goto c
au:
	j = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn8697(m, b+304, b+144)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+304))
	if ek != 1 {
		goto av
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[87]))
	if dN < dO {
		goto aw
	}
	Fn8601(m, j)
	a = m.M
	k = aE
	l = aD
	n = j
	o = 1
	p = aF
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	as = c + 56
	d4 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = eb
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = c8
	goto D
ax:
	Fn8566(m, c+56)
	a = m.M
	goto H
ay:
	Fn8565(m, c+56, ar)
	a = m.M
	goto H
ag:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto D
af:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto ax
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c5 == 2 {
		goto az
	}
	Fn8564(m, c+95)
	a = m.M
az:
	c6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if c4 != c6 {
		goto ay
	}
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	u = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	Fn8896(m, b+304, b+224, dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dd != 1 {
		goto aA
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+336))
	df = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+328))
	C = df
	D = de
	E = S
	F = 1
	G = dg
d:
	v = C
	w = D
	x = E
	y = F
	z = G
	goto c
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if bC <= 1073741823 {
		goto at
	}
	bD = 0
	aI = bD
	aJ = s
	aK = t
	aL = bD
	aM = h
	goto m
I:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = dA + bR
	if V&bR == 0 {
		goto aB
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	dC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	bS = b + 304
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	ag = b + 300
	dE = m.G0
	aB = dE - 16
	m.G0 = aB
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+198)))
	if dF != 0 {
		goto aC
	}
	Fn8828(m, bS, dD+8, ag, b)
	a = m.M
aD:
	m.G0 = aB + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dJ == 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	k = dL
	l = dK
	n = V
	o = 1
	p = dM
	goto a
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if az == 0 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aa == 0 {
		ab = h
		goto g
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[87]))
	if dv < dw {
		goto aF
	}
	Fn8601(m, aa)
	a = m.M
	ab = h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = az
	ac = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if ac == 0 {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
K:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if H == 0 {
		goto h
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[87]))
	if dx < dy {
		goto aG
	}
	Fn8601(m, H)
	a = m.M
h:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+252)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = ac
	ad = ac
	ae = H
	af = ab
	goto I
aA:
	T = *(*int32)(unsafe.Add(a, uint32(b)+316))
	U = *(*int32)(unsafe.Add(a, uint32(b)+312))
	V = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+252)))
	if dh != 0 {
		ad = s
		ae = t
		af = h
		goto I
	}
	d = b + 304
	q = b + 224
	di = m.G0
	f = di - 80
	m.G0 = f
	dj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dj != 1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 248
b:
	m.G0 = f + 80
	du = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if du == 0 {
		goto aE
	}
	B = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if V&B == 0 {
		C = Y
		D = X
		E = V
		F = B
		G = Z
		goto d
	}
	if U == 0 {
		ax = V
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		ax = ba
		goto z
	}
	aw = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	if aw != 0 {
		ax = aw
		goto z
	}
	Fn2144(m, U)
	a = m.M
	ax = aw
z:
	if T == 0 {
		C = Y
		D = X
		E = ax
		F = B
		G = Z
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bb {
		C = Y
		D = X
		E = bb
		F = B
		G = Z
		goto d
	}
	ay = bb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ay
	if ay != 0 {
		C = Y
		D = X
		E = ay
		F = B
		G = Z
		goto d
	}
	Fn2144(m, T)
	a = m.M
	C = Y
	D = X
	E = ay
	F = B
	G = Z
	goto d
aH:
	a9 = 0
	bE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bE == a9 {
		g = a9
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn8841(m, f, bE, dk, dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm&1 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	at = f + 8
	ec = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ef
	goto b
L:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bF == 0 {
		A = a9
		goto M
	}
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn8841(m, f+40, bF, do, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if dq&1 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	au = f + 48
	eg = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ej
	if g == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
aI:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = dn
	goto L
M:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ds != 1 {
		goto aK
	}
	if g == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto A
	}
	Fn2144(m, g)
	a = m.M
A:
	av = b + 248
	if A == 0 {
		W = av
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		W = av
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		W = av
		goto i
	}
	Fn2144(m, A)
	a = m.M
	W = av
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	goto b
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = dr
	goto M
aK:
	dt = Fn8842(m, b+244, g, A)
	a = m.M
	W = dt
	goto i
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		ab = bc
		goto g
	}
	aA = bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA
	if aA != 0 {
		ab = aA
		goto g
	}
	Fn2144(m, aa)
	a = m.M
	ab = aA
	goto g
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto h
	}
	Fn2144(m, H)
	a = m.M
	goto h
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		s = ad
		t = ae
		S = bd
		h = af
		goto k
	}
	aC = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		s = ad
		t = ae
		S = aC
		h = af
		goto k
	}
	Fn2144(m, u)
	a = m.M
	s = ad
	t = ae
	S = aC
	h = af
	goto k
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	I = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = I
	dH = Fn8694(m, bT, ag, aB+12)
	a = m.M
	bV = dH & 255
	if bV != 39 {
		bW = bV
		goto aM
	}
	dI = Fn8695(m, bT, ag)
	a = m.M
	bW = dI & 255
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto N
	}
	Fn2144(m, I)
	a = m.M
N:
	Fn8696(m, bS, bW, ag, b)
	a = m.M
	goto aD
av:
	k = ad
	l = ae
	n = j
	o = 0
	p = af
	goto a
aw:
	be = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bZ <= 1073741823) {
		k = aE
		l = aD
		n = j
		o = be
		p = aF
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		k = aE
		l = aD
		n = j
		o = be
		p = aF
		goto a
	}
	Fn2144(m, j)
	a = m.M
	k = aE
	l = aD
	n = j
	o = be
	p = aF
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	if aM != 1 {
		goto ad
	}
	bh = aJ
	aX = aK
	goto aa
}
func Fn8905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, Z, g, aT, aU, aV, aW, aa, aX, aY, ab, D, aZ, a0, a1 int32
	var a2, j, ac, ad, a3, a4, a5, a6, E, ae, a7, af, c, a8, k, F int32
	var ag, G, a9, ba, bb, bc, bd, ah, l, be, bf, ai, bg, bh, h, w int32
	var bi, bj, aj, ak, x, bk, bl, al, am, y, bm, bn, an, ao, bo, bp int32
	var bq, br, e, S, n, bs, T, bt, U, H, bu, bv, bw, bx, V, by int32
	var ap, bz, I, aq, ar, bA, as, at, bB, bC, au, J, bD, bE, bF, bG int32
	var o, av, aw, bH, bI, bJ, bK, K, ax, bL, ay, d, bM, p, L, az int32
	var N, bN, bO, bP, bQ, aA, q, bR, bS, aB, bT, bU, i, z, bV, bW int32
	var aC, aD, A, bX, bY, aE, aF, B, bZ, b0, aG, aH, b1, b2, b3, b4 int32
	var f, W, r, b5, X, b6, Y, O, b7, b8, b9, ca, cb, s, t, P int32
	var aI, cc, u, v, Q, aJ, aK, aL, aM, aN, R, cd, aO, aP, C int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, aQ, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, aR, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj int64
	aS = m.G0
	b = aS - 336
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	switch aT {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
k:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if aU != 0 {
		goto w
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aV != 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = Fn862(m, aW, g)
	a = m.M
	if aa != 0 {
		R = aa
		goto a
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aY + 88
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX
	if D == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a0 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a0 == 2 {
		goto z
	}
	a1 = 0
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = a1
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 335
	a3 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a3 != 2 {
		goto A
	}
	Fn4273(m, ad)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ac
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a5 == a4 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = j + 16
z:
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if aZ == a6 {
		goto B
	}
	E = b + 168
	ae = 0
	a7 = m.G0
	af = 48
	c = a7 - af
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ae)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a8)
	Fn11411(m, c+36, c+47)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = ch
	m.G0 = c + af
C:
	G = b + 168
	ci = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
b:
	C = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 336
	return
d:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= aO {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aP)
	C = aP
	goto c
u:
	if Z != -2147483647 {
		goto d
	}
	goto k
t:
	if g != 20198636 {
		goto k
	}
	goto d
v:
	if Z != -2147483647 {
		goto d
	}
	if g == 20198636 {
		goto d
	}
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cd)
	C = 0
	goto c
o:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	goto b
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if T != 0 {
		R = T
		goto a
	}
	goto o
q:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	goto b
m:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	if X != 0 {
		R = X
		goto a
	}
	goto q
E:
	v = b + 256
	Q = Fn12722(m, 8)
	a = m.M
	if Q != 0 {
		goto F
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cc = m.G0
	u = cc - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(u))) = 19580082
	Fn11408(m, b+296)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(u)
	Fn8594(m, 16963262, u+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8570(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	t = b + 256
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cb = m.G0
	s = cb - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(s))) = 19580082
	Fn11408(m, b+296)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(s)
	Fn8594(m, 16963262, s+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	goto b
w:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if V == 0 {
		goto N
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if by == 0 {
		goto O
	}
	ap = 1
	Fn9124(m, b+64, l3, ap)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bz == 0 {
		goto P
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	C = ap
	goto c
x:
	Fn9124(m, b+112, l3, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a9 != 0 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	cm = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if bc == 3 {
		ai = 20514976
		goto Q
	}
	bd = m.G0
	ah = 16
	l = bd - ah
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 19601908
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 19606600
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	Fn8573(m, b+288, 20514936, 4663, 19580082, 17, l+4)
	a = m.M
	m.G0 = l + ah
	be = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if be != 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ai = bf
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn8599(m, b+288, 20217688, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bh != 1 {
		goto R
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	h = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if w == 0 {
		goto e
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[87]))
	if bi < bj {
		goto S
	}
	Fn8601(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if x == 0 {
		goto f
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	if bk < bl {
		goto T
	}
	Fn8601(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if y == 0 {
		goto g
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[87]))
	if bm < bn {
		goto U
	}
	Fn8601(m, y)
	a = m.M
g:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bo < 1 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn12725(m, bp)
	a = m.M
V:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq < 1 {
		goto W
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12725(m, br)
	a = m.M
W:
	goto o
y:
	k = b + 168
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, j+4)
	a = m.M
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ag)
	goto C
R:
	e = *(*int32)(unsafe.Add(a, uint32(b)+292))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = S
	n = b + 112 | 4
	bs = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = S
	T = Fn859(m, bb, b+244, -2147483646, S)
	a = m.M
	if T != 0 {
		goto l
	}
	bt = m.G0
	U = bt - 16
	m.G0 = U
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		aQ = 0
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[85]))
	if bv == 2 {
		goto Z
	}
	Fn8564(m, U+15)
	a = m.M
Z:
	bw = *(*int32)(unsafe.Add(a, _consts[86]))
	if bu == bw {
		goto aa
	}
	Fn8565(m, b+296, H)
	a = m.M
	aQ = 1
Y:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = aQ
	m.G0 = U + 16
	bx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bx == 0 {
		goto J
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	goto l
S:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
	goto e
T:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
	goto f
U:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto g
	}
	Fn2144(m, y)
	a = m.M
	goto g
aa:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3 + 208
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if bP == 3 {
		aB = 20514976
		goto ab
	}
	bQ = m.G0
	aA = 16
	q = bQ - aA
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 19601908
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 19606600
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	Fn8573(m, b+288, 20514936, 4663, 19580082, 17, q+4)
	a = m.M
	m.G0 = q + aA
	bR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bR != 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aB = bS
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn8599(m, b+288, 20217688, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bU != 1 {
		goto ac
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	i = b + 20
	z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if z == 0 {
		goto h
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	if bV < bW {
		goto ad
	}
	Fn8601(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if A == 0 {
		goto i
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[87]))
	if bX < bY {
		goto ae
	}
	Fn8601(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if B == 0 {
		goto j
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if bZ < b0 {
		goto af
	}
	Fn8601(m, B)
	a = m.M
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b1 < 1 {
		goto ag
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn12725(m, b2)
	a = m.M
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3 < 1 {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn12725(m, b4)
	a = m.M
ah:
	goto q
O:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = Fn859(m, bA, b+16, -2147483646, as)
	a = m.M
	if at != 0 {
		R = at
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bC + 88
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bB
	if J == 0 {
		goto ai
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bE = *(*int32)(unsafe.Add(a, _consts[85]))
	if bE == 2 {
		goto aj
	}
	bF = 0
	bG = m.G0
	o = bG - 16
	m.G0 = o
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bF
	aw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 335
	bH = *(*int32)(unsafe.Add(a, _consts[85]))
	if bH != 2 {
		goto ak
	}
	Fn4273(m, aw)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = av
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bJ == bI {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = o + 16
aj:
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	if bD == bK {
		goto H
	}
	K = b + 208
	ax = 0
	bL = m.G0
	ay = 48
	d = bL - ay
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ax)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bM)
	Fn11411(m, d+36, d+47)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cL
	m.G0 = d + ay
al:
	N = b + 208
	cM = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	goto b
N:
	I = Fn12723(m, 8)
	a = m.M
	if I == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 103
	*(*int32)(unsafe.Add(a, uint32(I))) = 19590964
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19591068
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aq)
	C = ar
	goto c
ai:
	p = b + 208
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11406(m, o+4)
	a = m.M
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(az)
	goto al
ac:
	f = *(*int32)(unsafe.Add(a, uint32(b)+292))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = W
	r = b + 64 | 4
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b5
	cZ = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	X = Fn859(m, bO, b+244, -2147483645, W)
	a = m.M
	if X != 0 {
		goto m
	}
	b6 = m.G0
	Y = b6 - 16
	m.G0 = Y
	O = Fn4125(m)
	a = m.M
	if O == 0 {
		aR = 0
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b8 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b8 == 2 {
		goto ao
	}
	Fn8564(m, Y+15)
	a = m.M
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b7 == b9 {
		goto ap
	}
	Fn8565(m, b+296, O)
	a = m.M
	aR = 1
an:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = aR
	m.G0 = Y + 16
	ca = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ca == 0 {
		goto E
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c7
	goto m
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto h
	}
	Fn2144(m, z)
	a = m.M
	goto h
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
	goto i
af:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
	goto j
ap:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aI)
	goto aq
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765396
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aJ)
	goto m
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cl, b, d, u, cm, az, aA, aB, r, s, cn, i, aC, aD, co, cp int32
	var aE, H, aF, cq, n, cr, ai, aG, I, cs, ct, aH, cu, j, cv, aI int32
	var e, aJ, cw, cx, aK, aL, aj, aM, J, cy, cz, aN, aO, aP, cA, aQ int32
	var v, cB, cC, aR, aS, cD, cE, w, cF, cG, aT, aU, aV, K, L, aW int32
	var aX, ak, aY, cH, cI, f, cJ, aZ, N, O, x, k, cK, cL, g, a0 int32
	var cM, cN, a1, a2, al, a3, P, cO, cP, a4, a5, a6, cQ, a7, y, cR int32
	var cS, a8, a9, cT, cU, z, cV, cW, ba, bb, am, cX, Q, cY, o, an int32
	var bc, cZ, bd, ao, c0, c1, c2, c3, c4, A, c5, c, be, c6, bf, bg int32
	var c7, c8, bh, c9, bi, da, bj, db, dc, dd, de, df, R, dg, dh, di int32
	var dj, bk, dk, ap, S, dl, p, aq, bl, bm, dm, bn, bo, ar, as, dn int32
	var do, dp, dq, dr, at, ds, dt, du, bp, bq, dv, dw, br, T, U, bs int32
	var bt, bu, bv, bw, bx, by, V, W, bz, bA, bB, bC, bD, bE, bF, bG int32
	var t, bH, bI, au, X, B, l, dx, dy, h, bJ, dz, dA, bK, bL, av int32
	var bM, Y, dB, dC, bN, bO, bP, dD, bQ, C, dE, dF, bR, bS, dG, dH int32
	var D, dI, dJ, bT, bU, aw, dK, Z, dL, q, ax, bV, dM, bW, ay, dN int32
	var dO, dP, dQ, dR, E, dS, F, aa, bX, bY, ab, bZ, b0, dT, ac, ad int32
	var b1, b2, b3, b4, b5, b6, G, ae, b7, b8, af, b9, ca, dU, ag, ah int32
	var cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	_, _, _ = cK, dh, dx
	cl = m.G0
	b = cl - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if cm == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == az {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	ch = base.I64_extend_i32_u(int32(4630)) << 32
	aA = 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch | base.I64_extend_i32_u(b+aA)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch | base.I64_extend_i32_u(b+84)
	aB = 8
	Fn8591(m, b+44, 16777635, b+aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	r = l0 + aB
	s = b + 40
	cn = m.G0
	i = cn - 32
	m.G0 = i
	aC = Fn8818(m)
	a = m.M
	Fn8799(m, i+aA, s)
	a = m.M
	if aC == 2 {
		goto P
	}
	Fn4821(m, aC)
	a = m.M
P:
	aD = -1
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[87]))
	aE = cp + aD
	*(*int32)(unsafe.Add(a, _consts[87])) = aE
	H = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if H == co {
		goto m
	}
	if 0 < aE {
		goto Q
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
D:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aV {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
R:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if L == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
E:
	if K == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aX {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aX + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 28
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == ak {
		au = ak
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aZ = 0
	N = aZ
	O = aZ
	x = cI
S:
	if u != N {
		goto T
	}
	k = Fn12723(m, 47)
	a = m.M
	if k == 0 {
		goto U
	}
	cK = 0
	dX = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(k)+39)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(k))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967249
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if cL != 0 {
		goto V
	}
	g = b + 40
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a0 == 2 {
		goto n
	}
	if a0 != 0 {
		goto W
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cM == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = cN
X:
	Fn12725(m, a7)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if y == 0 {
		goto e
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[87]))
	if cR < cS {
		goto Y
	}
	Fn8601(m, y)
	a = m.M
e:
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cT < 1 {
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, cU)
	a = m.M
Z:
	z = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if z == 0 {
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[87]))
	if cV < cW {
		goto aa
	}
	Fn8601(m, z)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	F = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aa == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto o
	}
	Fn2144(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ab == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto p
	}
	Fn2144(m, ab)
	a = m.M
p:
	dT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dT == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if ad == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto q
	}
	Fn2144(m, ad)
	a = m.M
q:
	if ac == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4
	if b4 != 0 {
		goto g
	}
	Fn2144(m, ac)
	a = m.M
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
ab:
	Fn2144(m, d)
	a = m.M
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e = b + 40
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 2 {
		goto r
	}
	if aJ != 0 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = cx
ae:
	Fn12725(m, aQ)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if v == 0 {
		goto h
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[87]))
	if cB < cC {
		goto af
	}
	Fn8601(m, v)
	a = m.M
h:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cD < 1 {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, cE)
	a = m.M
ag:
	w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if w == 0 {
		goto i
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[87]))
	if cF < cG {
		goto ah
	}
	Fn8601(m, w)
	a = m.M
ai:
	goto a
m:
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cq != -1 {
		goto aj
	}
	aG = aD
	ck = ci
ak:
	I = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if I == 0 {
		goto s
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[87]))
	if cs < ct {
		goto al
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
	goto m
s:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cu
	dV = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dV
	j = Fn12722(m, 32)
	a = m.M
	if j == 0 {
		goto am
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cv
	dW = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dW
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	m.G0 = i + 32
	goto ac
an:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	n = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if n != 0 {
		goto ao
	}
	cj = 1
ap:
	aG = n
	ck = base.I64_extend_i32_u(n)<<32 | cj
	goto ak
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ai = Fn12722(m, n)
	a = m.M
	if ai == 0 {
		goto an
	}
	if n == 0 {
		goto aq
	}
	base.MemoryCopy(m, ai, cr, n)
aq:
	cj = base.I64_extend_i32_u(ai)
	goto ap
al:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
	goto s
am:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aL == 0 {
		goto ar
	}
	aj = aK
	aM = aL
as:
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cy < cz {
		goto at
	}
	Fn8601(m, J)
	a = m.M
t:
	aP = aM + -1
	if aP != 0 {
		aj = aj + 4
		aM = aP
		goto as
	}
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cA == 0 {
		goto r
	}
	aQ = aK
	goto ae
at:
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, J)
	a = m.M
	goto t
af:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
	goto h
i:
	goto ai
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
	goto i
b:
	G = b + 8
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ae == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto u
	}
	Fn2144(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if af == 0 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ca
	if ca != 0 {
		goto v
	}
	Fn2144(m, af)
	a = m.M
v:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if dU == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ah == 0 {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto w
	}
	Fn2144(m, ah)
	a = m.M
w:
	if ag == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		goto j
	}
	Fn2144(m, ag)
	a = m.M
j:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto a
	}
	goto ab
au:
	Fn8571(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if uint32(u) <= uint32(au) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+au<<2+16)))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = B + 1
	if B == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	if B != 0 {
		goto x
	}
	Fn2144(m, X)
	a = m.M
x:
	l = Fn12723(m, 45)
	a = m.M
	if l == 0 {
		goto au
	}
	dx = 0
	ec = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l)+37)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(l))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967251
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if dy != 0 {
		goto aw
	}
	h = b + 40
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ == 2 {
		goto y
	}
	if bJ != 0 {
		goto ax
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dz == 0 {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bQ = dA
ay:
	Fn12725(m, bQ)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if C == 0 {
		goto k
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[87]))
	if dE < dF {
		goto az
	}
	Fn8601(m, C)
	a = m.M
k:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dG < 1 {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, dH)
	a = m.M
aA:
	D = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if D == 0 {
		goto l
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[87]))
	if dI < dJ {
		goto aB
	}
	Fn8601(m, D)
	a = m.M
aC:
	goto d
aD:
	au = bH
	goto G
T:
	c = *(*int32)(unsafe.Add(a, uint32(d+O+16)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
aE:
	Fn8896(m, b+40, b+8, N)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c6 == 0 {
		goto aF
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bw = c
		goto H
	}
	goto b
V:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if am != cX {
		goto I
	}
	Q = l3 + 144
	cY = m.G0
	o = cY - 16
	m.G0 = o
	an = 4
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bd = bc << 1
	if uint32(an) < uint32(bd) {
		goto aG
	}
	ao = an
aH:
	Fn8635(m, o+an, bc, cZ, ao, 4, 36)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c0 != 1 {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, c1, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a2 == 0 {
		goto aJ
	}
	al = a1
	a3 = a2
aK:
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[87]))
	if cO < cP {
		goto aL
	}
	Fn8601(m, P)
	a = m.M
z:
	a6 = a3 + -1
	if a6 != 0 {
		al = al + 4
		a3 = a6
		goto aK
	}
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cQ == 0 {
		goto n
	}
	a7 = a1
	goto X
aL:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	if a5 != 0 {
		goto z
	}
	Fn2144(m, P)
	a = m.M
	goto z
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
	goto e
f:
	goto d
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = am + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	A = c4 + am*36
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(A))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d6
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = c5
	goto d
aG:
	ao = bd
	goto aH
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c3
	m.G0 = o + 16
	goto I
c:
	bH = N + 1
	bI = O + 4
	if aY<<2 != bI {
		N = bH
		O = bI
		x = t
		goto S
	}
	goto aD
J:
	Fn2144(m, bF)
	a = m.M
	t = bG
	goto c
aM:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bh
	W = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bi
	if W == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	if bA != 0 {
		goto A
	}
	Fn2144(m, W)
	a = m.M
A:
	bB = 2
	if V == 0 {
		t = bB
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		t = bB
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	bE = 2
	if bD != 0 {
		t = bE
		goto c
	}
	bF = V
	bG = bE
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		t = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by == 0 {
		bF = c
		bG = x
		goto J
	}
	t = x
	goto c
H:
	Fn2144(m, bw)
	a = m.M
	goto b
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c7 != 1 {
		goto aN
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	da = *(*int32)(unsafe.Add(a, uint32(cH+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	bj = da + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if db != 1 {
		bk = bj
		goto aO
	}
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if dc == 3 {
		goto K
	}
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch dd {
	default:
	case 2:
		goto aP
	case 3:
		goto K
	}
	de = 0
	df = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(df)
	R = Fn12722(m, 112)
	a = m.M
	if R == de {
		goto aQ
	}
	dg = 32
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	dh = 0
	di = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(di)
	*(*int32)(unsafe.Add(a, _consts[107])) = R
K:
	dj = *(*int32)(unsafe.Add(a, _consts[107]))
	bk = dj + 8
aO:
	if cJ&1 != 0 {
		goto av
	}
	if x&255 == 1 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dk != ap {
		at = ap
		goto M
	}
	S = 1
	dl = m.G0
	p = dl - 16
	m.G0 = p
	aq = S + ap
	if uint32(S) <= uint32(aq) {
		goto aR
	}
	bl = 0
	Fn8633(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(du)
	Fn8996(m, b+84, bk, b+40, f, l3)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto N
	}
	Fn2144(m, c)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dv == -1 {
		goto aM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dw
	eb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eb
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
	T = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bh
	U = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bi
	if U == br {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto B
	}
	Fn2144(m, U)
	a = m.M
B:
	if T == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		goto b
	}
	bw = T
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + 1
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = 44
	*(*uint8)(unsafe.Add(a, uint32(ds+at))) = uint8(dt)
	goto L
aS:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = dr
	goto M
aR:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = 8
	bo = bm << 1
	if uint32(aq) < uint32(bo) {
		goto aT
	}
	ar = aq
aU:
	if uint32(ar) < uint32(bn) {
		goto aV
	}
	as = ar
aW:
	Fn8635(m, p+4, bm, dm, as, S, S)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dn != 1 {
		goto aX
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, do, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ar = bo
	goto aU
aV:
	as = bn
	goto aW
aX:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dq
	m.G0 = p + 16
	goto aS
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aw != dK {
		goto O
	}
	Z = l3 + 144
	dL = m.G0
	q = dL - 16
	m.G0 = q
	ax = 4
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bW = bV << 1
	if uint32(ax) < uint32(bW) {
		goto aY
	}
	ay = ax
aZ:
	Fn8635(m, q+ax, bV, dM, ay, 4, 36)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN != 1 {
		goto a0
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dO, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bL == 0 {
		goto a1
	}
	av = bK
	bM = bL
a2:
	Y = *(*int32)(unsafe.Add(a, uint32(av)))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[87]))
	if dB < dC {
		goto a3
	}
	Fn8601(m, Y)
	a = m.M
C:
	bP = bM + -1
	if bP != 0 {
		av = av + 4
		bM = bP
		goto a2
	}
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dD == 0 {
		goto y
	}
	bQ = bK
	goto ay
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto C
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto C
	}
	Fn2144(m, Y)
	a = m.M
	goto C
az:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
	goto k
l:
	goto aC
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aw + 1
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	E = dR + aw*36
	ei = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = el
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = dS
	goto d
aY:
	ay = bW
	goto aZ
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dQ
	m.G0 = q + 16
	goto O
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, ay, b, az, aA, y, aB, aC, g, z, A, aD, aE, aF, aG, B int32
	var aH, aI, d, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, aS, C, aT int32
	var aU, h, D, E, aV, aW, aX, aY, F, aZ, a0, G, a1, a2, a3, c int32
	var a4, H, I, a5, a6, e, a7, a8, a9, J, ba, bb, i, K, L, bc int32
	var bd, be, bf, N, bg, bh, f, bi, O, P, bj, bk, bl, bm, q, bn int32
	var bo, bp, Q, R, bq, v, S, T, j, r, U, w, V, k, s, x int32
	var W, X, br, Y, Z, bs, aa, bt, ab, ac, n, ad, bu, t, bv, ae int32
	var af, ag, o, ah, ai, aj, bw, bx, u, ak, al, am, an, ao, p, ap int32
	var aq, ar, by, bz, as, at, au, av int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, aw, cd, ce, cf, cg int64
	_, _, _, _ = ax, aQ, a7, bo
	ax = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	bA = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bA
	az = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if az == 2 {
		B = 20513092
		goto s
	}
	aA = 20513088
	y = b + 240
	aB = 0
	aC = m.G0
	g = aC - 32
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aB
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	aD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	bB = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bB
	aE = *(*int32)(unsafe.Add(a, _consts[109]))
	if aE != 2 {
		goto t
	}
	Fn4273(m, A)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = z
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aG == aF {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 32
	B = 20513092
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+48, aH, B)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aI != 1 {
		goto u
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 256
	return
t:
	Fn8670(m, aA, g+8)
	a = m.M
	goto j
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9426(m, b+48, b+8)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ != 1 {
		goto v
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bI
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
a:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto b
	}
w:
	Fn2144(m, d)
	a = m.M
	goto b
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	Fn9427(m, b+160, b+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aO != 1 {
		goto x
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	bN = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	aQ = 0
	bO = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bO
	aR = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if aR == 2 {
		F = 20513124
		goto y
	}
	aS = 20513120
	C = b + 240
	aT = 0
	aU = m.G0
	h = aU - 32
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	aV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aV
	bP = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
	aW = *(*int32)(unsafe.Add(a, _consts[111]))
	if aW != 2 {
		goto z
	}
	Fn4273(m, E)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = D
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aY == aX {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = h + 32
	F = 20513124
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn9338(m, b+48, d, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a0 != 1 {
		goto A
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a5 == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12726(m, a6)
	a = m.M
	goto c
z:
	Fn8670(m, aS, h+8)
	a = m.M
	goto k
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	a7 = 0
	b2 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = b2
	a8 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if a8 == 2 {
		N = 20513108
		goto C
	}
	a9 = 20513104
	J = b + 240
	ba = 0
	bb = m.G0
	i = bb - 32
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ba
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bc
	b3 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b3
	bd = *(*int32)(unsafe.Add(a, _consts[113]))
	if bd != 2 {
		goto D
	}
	Fn4273(m, L)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bf == be {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 32
	N = 20513108
C:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn9338(m, b+48, d, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bh != 1 {
		goto E
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + -1
	if ao != 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn8868(m, p+8)
	a = m.M
	if p == -1 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap + -1
	if ap != 1 {
		goto g
	}
	Fn12725(m, p)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if by == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12726(m, bz)
	a = m.M
	goto c
A:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		c = G
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9429(m, b+48, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a2 == 0 {
		goto F
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn9226(m, b+48, b+28, l2, l3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a4 == 0 {
		goto B
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = a3
	goto n
D:
	Fn8670(m, a9, i+8)
	a = m.M
	goto l
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	Fn9226(m, b+48, b+240, l2, l3)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bi == 0 {
		goto H
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
	goto f
e:
	Fn9431(m, b, e+8)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	aw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4606))<<(uint(aw)%64) | base.I64_extend_i32_u(b+240)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(aw)%64) | base.I64_extend_i32_u(b+16)
	r = b + 36
	U = 16968366
	w = b + 48
	V = 1
	if w&V == 0 {
		goto I
	}
	k = int32(uint32(w) >> 1)
	if k == 0 {
		x = V
		goto o
	}
	s = Fn12722(m, k)
	a = m.M
	if s == 0 {
		goto J
	}
	if k == 0 {
		x = s
		goto o
	}
	base.MemoryCopy(m, s, U, k)
	x = s
o:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r))) = k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j
	aa = 0
	Fn9428(m, b+200, b+8, aa)
	a = m.M
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if bt == aa {
		goto L
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + -1
	if ac != ab {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+240)))
	Fn8868(m, n+8)
	a = m.M
	if n == -1 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad + -1
	if ad != 1 {
		goto h
	}
	Fn12725(m, n)
	a = m.M
h:
	if Y != 0 {
		Fn12726(m, Z)
		a = m.M
	}
	if W != 0 {
		Fn12726(m, X)
		a = m.M
	}
	bu = 0
	t = *(*int32)(unsafe.Add(a, uint32(b+156)))
	bv = *(*int32)(unsafe.Add(a, _consts[87]))
	if bu < bv {
		goto M
	}
	Fn8601(m, t)
	a = m.M
N:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + -1
	if ag != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+152)))
	Fn8868(m, o+8)
	a = m.M
	if o == -1 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ah + -1
	if ah != 1 {
		goto i
	}
	Fn12725(m, o)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
O:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		j = v
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		j = v
		goto e
	}
	Fn2144(m, f)
	a = m.M
	j = v
	goto e
G:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if bj == 3 {
		goto p
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch bk {
	default:
	case 2:
		goto P
	case 3:
		goto p
	}
	bl = 0
	bm = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bm)
	q = Fn12722(m, 112)
	a = m.M
	if q == bl {
		goto Q
	}
	bn = 32
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	bo = 0
	bp = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bp)
	*(*int32)(unsafe.Add(a, _consts[107])) = q
p:
	Q = *(*int32)(unsafe.Add(a, _consts[107]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R <= -1 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, _consts[107]))
	j = bq
	goto e
P:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8591(m, r, U, w)
	a = m.M
	goto K
L:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+201)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bx)
	u = Fn12722(m, 112)
	a = m.M
	if u != 0 {
		goto R
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto q
	}
	Fn2144(m, t)
	a = m.M
q:
	goto N
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto b
	}
	goto w
R:
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	base.MemoryCopy(m, u+8, b+48, int32(104))
	goto S
}
func Fn9380(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var c, d, a, b int32
	c = 37
	if l1 < 0 {
		d = l1 ^ -2147483648
	} else {
		d = 87
	}
	switch d {
	default:
		a = 19584280
		b = c
	case 1:
		a = 19584317
		b = 21
	case 2:
		a = 19584338
		b = 47
	case 3:
		a = 19584385
		b = 92
	case 4:
		a = 19584477
		b = 43
	case 5:
		a = 19584520
		b = 51
	case 6:
		a = 19584571
		b = 14
	case 7:
		a = 19584585
		b = 15
	case 8:
		a = 19584600
		b = 18
	case 9:
		a = 19584618
		b = 30
	case 10:
		a = 19584648
		b = 22
	case 11:
		a = 19584670
		b = 35
	case 12:
		a = 19584705
		b = 62
	case 13:
		a = 19584767
		b = 67
	case 14:
		a = 19584834
		b = 59
	case 15:
		a = 19584893
		b = 43
	case 16:
		a = 19584936
		b = 72
	case 17:
		a = 19585008
		b = 83
	case 18:
		a = 19585091
		b = 20
	case 19:
		a = 19585111
		b = 33
	case 20:
		a = 19585144
		b = 45
	case 21:
		a = 19585189
		b = 30
	case 22:
		a = 19585219
		b = 42
	case 23:
		a = 19585261
		b = 43
	case 24:
		a = 19585304
		b = 31
	case 25:
		a = 19585335
		b = 106
	case 26:
		a = 19585441
		b = 105
	case 27:
		a = 19585546
		b = 24
	case 28:
		a = 19585570
		b = 43
	case 29:
		a = 19585613
		b = 30
	case 30:
		a = 19585643
		b = 76
	case 31:
		a = 19585719
		b = 67
	case 32:
		a = 19585786
		b = 66
	case 33:
		a = 19585852
		b = 39
	case 34:
		a = 19585891
		b = 43
	case 35, 61:
		a = 19585934
		b = 26
	case 36:
		a = 19585960
		b = 34
	case 37:
		a = 19585994
		b = 34
	case 38:
		a = 19586028
		b = 35
	case 39:
		a = 19586063
		b = 31
	case 40:
		a = 19586094
		b = 47
	case 41:
		a = 19586141
		b = 28
	case 42:
		a = 19586169
		b = 29
	case 43:
		a = 19586198
		b = 29
	case 44:
		a = 19586227
		b = 27
	case 45:
		a = 19586254
		b = 28
	case 46:
		a = 19586282
		b = 31
	case 47:
		a = 19586313
		b = 58
	case 48:
		a = 19586371
		b = 31
	case 49:
		a = 19586402
		b = 69
	case 50:
		a = 19586471
		b = 65
	case 51:
		a = 19586536
		b = 68
	case 52:
		a = 19586604
		b = 30
	case 53:
		a = 19586634
		b = 66
	case 54:
		a = 19586700
		b = 29
	case 55:
		a = 19586729
		b = 60
	case 56:
		a = 19586789
		b = 59
	case 57:
		a = 19586848
		b = 49
	case 58:
		a = 19586897
		b = 20
	case 59:
		a = 19586917
		b = 25
	case 60:
		a = 1
		b = 0
	case 62:
		a = 19586942
		b = 38
	case 63:
		a = 19586980
		b = 38
	case 64:
		a = 19587018
		b = 28
	case 65:
		a = 19587046
		b = 62
	case 66:
		a = 19587108
		b = 49
	case 67:
		a = 19587157
		b = 71
	case 68:
		a = 19587228
		b = 26
	case 69:
		a = 19587254
		b = 28
	case 70:
		a = 19587282
		b = 28
	case 71:
		a = 19587310
		b = 47
	case 72:
		a = 19587357
		b = 32
	case 73:
		a = 19587389
		b = 41
	case 74:
		a = 19587430
		b = 36
	case 75:
		a = 19587466
		b = 49
	case 76:
		a = 19587515
		b = 27
	case 77:
		a = 19587542
		b = 29
	case 78:
		a = 19587571
		b = 35
	case 79:
		a = 19587606
		b = 31
	case 80:
		a = 19587637
		b = 58
	case 81:
		a = 19587695
		b = 33
	case 82:
		a = 19587728
		b = 42
	case 83:
		a = 19587770
		b = 33
	case 84:
		a = 19587803
		b = 38
	case 85:
		a = 19587841
		b = c
	case 86:
		a = 19587878
		b = 24
	case 87:
		a = 19587902
		b = 102
	case 88:
		a = 19588004
		b = 57
	case 89:
		a = 19588061
		b = 47
	case 90:
		a = 19588108
		b = 25
	case 91:
		a = 19588133
		b = 27
	case 92:
		a = 19588160
		b = 38
	case 93:
		a = 19588198
		b = 30
	case 94:
		a = 19588228
		b = 41
	case 95:
		a = 19588269
		b = 32
	case 96:
		a = 19588301
		b = 35
	case 97:
		a = 19588336
		b = 36
	case 98:
		a = 19588372
		b = 47
	case 99:
		a = 19588419
		b = 63
	case 100:
		a = 19588482
		b = 39
	case 101:
		a = 19588521
		b = 51
	case 102:
		a = 19588572
		b = c
	case 103:
		a = 19588609
		b = 40
	case 104:
		a = 19588649
		b = 67
	case 105:
		a = 19588716
		b = 31
	case 106:
		a = 19588747
		b = 83
	case 107:
		a = 19588830
		b = 86
	case 108:
		a = 19588916
		b = 101
	case 109:
		a = 19589017
		b = 69
	case 110:
		a = 19589086
		b = 29
	case 111:
		a = 19589115
		b = 162
	case 112:
		a = 19589277
		b = 118
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(e, uint32(l0))) = a
	return
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, bm, b, bn, bo, aa, bp, bq, k, ab, ac, br, bs, bt, bu, ad int32
	var Q, bv, bw, i, bx, ae, af, by, bz, bA, bB, C, bC, bD, bE, ag int32
	var ah, ai, D, aj, ak, l, bF, bG, bH, al, bI, bJ, n, am, an, bK int32
	var bL, bM, bN, ao, bO, bP, j, bQ, ap, aq, bR, bS, bT, bU, E, bV int32
	var bW, bX, ar, as, at, F, au, av, o, bY, bZ, b0, aw, b1, b2, p int32
	var ax, ay, b3, b4, b5, b6, az, b7, b8, e, aA, b9, ca, cb, aB, cc int32
	var cd, q, aC, aD, ce, cf, cg, ch, aE, w, R, ci, r, S, cj, ck int32
	var cl, aF, aG, u, cm, aH, aI, cn, aJ, co, aK, aL, cp, aM, aN, aO int32
	var cq, x, aP, aQ, aR, G, H, y, cr, f, cs, ct, cu, aS, cv, cw int32
	var s, aT, aU, cx, cy, cz, cA, aV, aW, t, cB, aX, cC, h, aY, aZ int32
	var I, cD, cE, cF, cG, J, T, cH, cI, U, K, cJ, cK, cL, v, L int32
	var a0, g, d, a1, a2, cM, c, cN, z, cO, V, a3, cP, cQ, cR, cS int32
	var cT, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, B, bd, W, X, be int32
	var bf, bg, bh, bi, bj, N, O, Y, cU, P int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, bk, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Z int64
	_, _, _, _, _, _, _, _ = bl, bD, bF, bW, bY, b9, cp, cs
	bl = 0
	bm = m.G0
	b = bm - 208
	m.G0 = b
	cV = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cV
	bn = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bn == 2 {
		ad = 20511260
		goto D
	}
	bo = 20511256
	aa = b + 40
	bp = 0
	bq = m.G0
	k = bq - 32
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bp
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	br = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = br
	cW = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cW
	bs = *(*int32)(unsafe.Add(a, _consts[115]))
	if bs != 2 {
		goto E
	}
	Fn4273(m, ac)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ab
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bu == bt {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = k + 32
	ad = 20511260
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn9338(m, b+64, Q, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw != 1 {
		goto F
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
E:
	Fn8670(m, bo, k+8)
	a = m.M
	goto o
G:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9226(m, b+64, b+40, l2, l3)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bx == 0 {
		goto I
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
c:
	Y = 8
	Fn9431(m, b+Y, l+Y)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	Fn9431(m, b, o+Y)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	Z = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z | base.I64_extend_i32_u(int32(19607900))
	Fn8591(m, b+64|4, 16968389, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	cU = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cU)
	P = Fn12723(m, 112)
	a = m.M
	if P == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	base.MemoryCopy(m, P+8, b+64, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if g == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		N = X
		O = W
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		N = X
		O = W
		goto c
	}
	Fn2144(m, e)
	a = m.M
	N = X
	O = W
	goto c
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bc + -1
	if bc != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn8868(m, B+8)
	a = m.M
	if B == -1 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bd + -1
	if bd != 1 {
		goto p
	}
	Fn12725(m, B)
	a = m.M
p:
	goto a
d:
	bY = 0
	df = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = df
	bZ = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bZ == 2 {
		az = 20511276
		goto K
	}
	b0 = 20511272
	aw = b + 40
	b1 = 0
	b2 = m.G0
	p = b2 - 32
	m.G0 = p
	ax = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = b1
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ax
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b3
	dg = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dg
	b4 = *(*int32)(unsafe.Add(a, _consts[119]))
	if b4 != 2 {
		goto L
	}
	Fn4273(m, ay)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ax
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if b6 == b5 {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = p + 32
	az = 20511276
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn9338(m, b+64, Q, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b8 == 0 {
		goto M
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + -1
	if ba != 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn8868(m, A+8)
	a = m.M
	if A == -1 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bb + -1
	if bb != 1 {
		goto r
	}
	Fn12725(m, A)
	a = m.M
r:
	goto b
s:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c5
	bG = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bG == 2 {
		ao = 20511324
		goto N
	}
	bH = 20511320
	al = b + 40
	bI = 0
	bJ = m.G0
	n = bJ - 32
	m.G0 = n
	am = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bI
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = am
	bK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bK
	c6 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c6
	bL = *(*int32)(unsafe.Add(a, _consts[117]))
	if bL != 2 {
		goto O
	}
	Fn4273(m, an)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = am
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bN == bM {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = n + 32
	ao = 20511324
N:
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9338(m, b+64, Q, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto P
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
I:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		l = D
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		l = D
		goto e
	}
	Fn2144(m, i)
	a = m.M
	l = D
	goto e
H:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if by == 3 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch bz {
	default:
	case 2:
		goto Q
	case 3:
		goto u
	}
	bA = 0
	bB = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bB)
	C = Fn12722(m, 112)
	a = m.M
	if C == bA {
		goto R
	}
	bC = 32
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	bD = 0
	bE = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bE)
	*(*int32)(unsafe.Add(a, _consts[107])) = C
u:
	ag = *(*int32)(unsafe.Add(a, _consts[107]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah <= -1 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	l = ai
	goto e
Q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8670(m, bH, n+8)
	a = m.M
	goto t
P:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9226(m, b+64, b+40, l2, l3)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bQ == 0 {
		goto T
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		o = F
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		o = F
		goto d
	}
	Fn2144(m, j)
	a = m.M
	o = F
	goto d
S:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if bR == 3 {
		goto v
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch bS {
	default:
	case 2:
		goto U
	case 3:
		goto v
	}
	bT = 0
	bU = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bU)
	E = Fn12722(m, 112)
	a = m.M
	if E == bT {
		goto V
	}
	bV = 32
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	bW = 0
	bX = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bX)
	*(*int32)(unsafe.Add(a, _consts[107])) = E
v:
	ar = *(*int32)(unsafe.Add(a, _consts[107]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as <= -1 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	o = at
	goto d
U:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8670(m, b0, p+8)
	a = m.M
	goto q
M:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		aA = 0
		N = aA
		O = aA
		goto c
	}
	b9 = 0
	dl = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dl
	ca = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 207
	if ca == 2 {
		aE = 20511292
		goto W
	}
	cb = 20511288
	aB = b + 64
	cc = 0
	cd = m.G0
	q = cd - 32
	m.G0 = q
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cc
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aC
	ce = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ce
	dm = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dm
	cf = *(*int32)(unsafe.Add(a, _consts[121]))
	if cf != 2 {
		goto X
	}
	Fn4273(m, aD)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aC
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ch == cg {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = q + 32
	aE = 20511292
W:
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	R = b + 40
	ci = m.G0
	r = ci - 16
	m.G0 = r
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if S == 20193232 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if cj&536870912 != 0 {
		goto j
	}
	ck = Fn2627(m, S, 20193232)
	a = m.M
	if ck != 0 {
		goto j
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	y = -1
x:
	m.G0 = r + 16
	if y < 0 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 0 {
		goto Z
	}
	f = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	cs = 0
	dn = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dn
	ct = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if ct == 2 {
		aV = 20511308
		goto ab
	}
	cu = 20511304
	aS = b + 40
	cv = 0
	cw = m.G0
	s = cw - 32
	m.G0 = s
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cv
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aT
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cx
	do = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = do
	cy = *(*int32)(unsafe.Add(a, _consts[123]))
	if cy != 2 {
		goto ac
	}
	Fn4273(m, aU)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cA == cz {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = s + 32
	aV = 20511308
ab:
	aW = 64
	t = b + aW
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	cC = m.G0
	h = cC - aW
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aX
	aY = Fn1799(m, e, cB, h+12)
	a = m.M
	if aY < aX {
		goto ad
	}
	if aY != 0 {
		goto ae
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aZ
	T = aZ
z:
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	m.G0 = h + 64
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH == 0 {
		goto af
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
ag:
	if f == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
	goto i
X:
	Fn8670(m, cb, q+8)
	a = m.M
	goto w
af:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = b + 64
	if y != 0 {
		goto ah
	}
	a1 = 0
ai:
	if g != 0 {
		goto aj
	}
	a2 = 0
ak:
	cM = m.G0
	c = cM - 48
	m.G0 = c
	Fn9535(m, c+8, a1)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cN != 1 {
		goto al
	}
	dG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
k:
	m.G0 = c + 48
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR != 1 {
		goto J
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dQ
	cS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cT
	if g == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	goto ag
Y:
	cI = m.G0
	U = cI - 16
	m.G0 = U
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		bk = 0
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, _consts[85]))
	if cK == 2 {
		goto an
	}
	Fn8564(m, U+15)
	a = m.M
an:
	cL = *(*int32)(unsafe.Add(a, _consts[86]))
	if cJ == cL {
		goto ao
	}
	Fn8565(m, b+72, K)
	a = m.M
	bk = 1
am:
	*(*int64)(unsafe.Add(a, uint32(b+64))) = bk
	m.G0 = U + 16
	dx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if dx != 1 {
		goto ap
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
aq:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	cl = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cl != 20225472 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if aF != -1 {
		aO = aF
		goto A
	}
ar:
	aG = Fn2165(m, w)
	a = m.M
	if aG != -1 {
		aO = aG
		goto A
	}
	u = Fn4125(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm == aH {
		goto as
	}
	Fn4105(m, u)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	y = -1
	goto x
A:
	cq = Fn1781(m, e, w, aO, r+12)
	a = m.M
	if cq != -3 {
		goto at
	}
	G = 0
	H = -1
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = G
	y = H
	goto x
as:
	aI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aI != 20193232 {
		goto au
	}
	aK = 17036955
	aL = aH
av:
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	cp = Fn4103(m, aL, aK, r)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto m
	}
	Fn2144(m, u)
	a = m.M
	goto m
au:
	cn = Fn2627(m, aI, 20193232)
	a = m.M
	if cn != 0 {
		goto aw
	}
	aJ = 17036996
ax:
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = aJ
	aL = co
	goto av
aw:
	aJ = 17036955
	goto ax
at:
	x = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if x == 0 {
		aP = 0
		G = aP
		H = aP
		goto n
	}
	aQ = 1
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		G = x
		H = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	G = x
	H = aQ
	goto n
Z:
	f = cr
	goto aa
ac:
	Fn8670(m, cu, s+8)
	a = m.M
	goto y
B:
	J = h + 24
	dp = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ds
	T = 1
	goto z
ay:
	Fn8566(m, h+24)
	a = m.M
	goto B
az:
	Fn8565(m, h+24, I)
	a = m.M
	goto B
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cG
	T = 0
	goto z
ad:
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cE = *(*int32)(unsafe.Add(a, _consts[85]))
	if cE == 2 {
		goto aA
	}
	Fn8564(m, h+63)
	a = m.M
aA:
	cF = *(*int32)(unsafe.Add(a, _consts[86]))
	if cD != cF {
		goto az
	}
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	v = b + 168
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto aB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	goto aq
aB:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a0)
	goto aC
ah:
	a1 = b + 24
	goto ai
aj:
	a2 = b + 32
	goto ak
al:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9535(m, c+8, a2)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO != 1 {
		goto aD
	}
	dK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if z == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if V == 0 {
		goto C
	}
	a3 = V << 2 & -8
	if a3+V == -17 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12725(m, cP-a3+-8)
	a = m.M
C:
	Fn12725(m, z)
	a = m.M
	goto k
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto k
}
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, bm, b, bn, bo, aa, bp, bq, k, ab, ac, br, bs, bt, bu, ad int32
	var Q, bv, bw, i, bx, ae, af, by, bz, bA, bB, C, bC, bD, bE, ag int32
	var ah, ai, D, aj, ak, l, bF, bG, bH, al, bI, bJ, n, am, an, bK int32
	var bL, bM, bN, ao, bO, bP, j, bQ, ap, aq, bR, bS, bT, bU, E, bV int32
	var bW, bX, ar, as, at, F, au, av, o, bY, bZ, b0, aw, b1, b2, p int32
	var ax, ay, b3, b4, b5, b6, az, b7, b8, e, aA, b9, ca, cb, aB, cc int32
	var cd, q, aC, aD, ce, cf, cg, ch, aE, w, R, ci, r, S, cj, ck int32
	var cl, aF, aG, u, cm, aH, aI, cn, aJ, co, aK, aL, cp, aM, aN, aO int32
	var cq, x, aP, aQ, aR, G, H, y, cr, f, cs, ct, cu, aS, cv, cw int32
	var s, aT, aU, cx, cy, cz, cA, aV, aW, t, cB, aX, cC, h, aY, aZ int32
	var I, cD, cE, cF, cG, J, T, cH, cI, U, K, cJ, cK, cL, v, L int32
	var a0, g, d, a1, a2, cM, c, cN, z, cO, V, a3, cP, cQ, cR, cS int32
	var cT, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, B, bd, W, X, be int32
	var bf, bg, bh, bi, bj, N, O, Y, cU, P int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, bk, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Z int64
	_, _, _, _, _, _, _, _ = bl, bD, bF, bW, bY, b9, cp, cs
	bl = 0
	bm = m.G0
	b = bm - 208
	m.G0 = b
	cV = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cV
	bn = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bn == 2 {
		ad = 20511596
		goto D
	}
	bo = 20511592
	aa = b + 40
	bp = 0
	bq = m.G0
	k = bq - 32
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bp
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	br = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = br
	cW = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cW
	bs = *(*int32)(unsafe.Add(a, _consts[125]))
	if bs != 2 {
		goto E
	}
	Fn4273(m, ac)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ab
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bu == bt {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = k + 32
	ad = 20511596
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn9338(m, b+64, Q, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw != 1 {
		goto F
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
E:
	Fn8670(m, bo, k+8)
	a = m.M
	goto o
G:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9226(m, b+64, b+40, l2, l3)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bx == 0 {
		goto I
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
c:
	Y = 8
	Fn9431(m, b+Y, l+Y)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	Fn9431(m, b, o+Y)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	Z = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z | base.I64_extend_i32_u(int32(19608080))
	Fn8591(m, b+64|4, 16968389, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	cU = 26
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cU)
	P = Fn12723(m, 112)
	a = m.M
	if P == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	base.MemoryCopy(m, P+8, b+64, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if g == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		N = X
		O = W
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		N = X
		O = W
		goto c
	}
	Fn2144(m, e)
	a = m.M
	N = X
	O = W
	goto c
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bc + -1
	if bc != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn8868(m, B+8)
	a = m.M
	if B == -1 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bd + -1
	if bd != 1 {
		goto p
	}
	Fn12725(m, B)
	a = m.M
p:
	goto a
d:
	bY = 0
	df = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = df
	bZ = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bZ == 2 {
		az = 20511612
		goto K
	}
	b0 = 20511608
	aw = b + 40
	b1 = 0
	b2 = m.G0
	p = b2 - 32
	m.G0 = p
	ax = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = b1
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ax
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b3
	dg = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dg
	b4 = *(*int32)(unsafe.Add(a, _consts[129]))
	if b4 != 2 {
		goto L
	}
	Fn4273(m, ay)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ax
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if b6 == b5 {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = p + 32
	az = 20511612
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn9338(m, b+64, Q, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b8 == 0 {
		goto M
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + -1
	if ba != 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn8868(m, A+8)
	a = m.M
	if A == -1 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bb + -1
	if bb != 1 {
		goto r
	}
	Fn12725(m, A)
	a = m.M
r:
	goto b
s:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c5
	bG = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bG == 2 {
		ao = 20511660
		goto N
	}
	bH = 20511656
	al = b + 40
	bI = 0
	bJ = m.G0
	n = bJ - 32
	m.G0 = n
	am = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bI
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = am
	bK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bK
	c6 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c6
	bL = *(*int32)(unsafe.Add(a, _consts[127]))
	if bL != 2 {
		goto O
	}
	Fn4273(m, an)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = am
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bN == bM {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = n + 32
	ao = 20511660
N:
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9338(m, b+64, Q, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto P
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
I:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		l = D
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		l = D
		goto e
	}
	Fn2144(m, i)
	a = m.M
	l = D
	goto e
H:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if by == 3 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch bz {
	default:
	case 2:
		goto Q
	case 3:
		goto u
	}
	bA = 0
	bB = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bB)
	C = Fn12722(m, 112)
	a = m.M
	if C == bA {
		goto R
	}
	bC = 32
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	bD = 0
	bE = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bE)
	*(*int32)(unsafe.Add(a, _consts[107])) = C
u:
	ag = *(*int32)(unsafe.Add(a, _consts[107]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah <= -1 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	l = ai
	goto e
Q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8670(m, bH, n+8)
	a = m.M
	goto t
P:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9226(m, b+64, b+40, l2, l3)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bQ == 0 {
		goto T
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		o = F
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		o = F
		goto d
	}
	Fn2144(m, j)
	a = m.M
	o = F
	goto d
S:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if bR == 3 {
		goto v
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	switch bS {
	default:
	case 2:
		goto U
	case 3:
		goto v
	}
	bT = 0
	bU = 2
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bU)
	E = Fn12722(m, 112)
	a = m.M
	if E == bT {
		goto V
	}
	bV = 32
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	bW = 0
	bX = 3
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(bX)
	*(*int32)(unsafe.Add(a, _consts[107])) = E
v:
	ar = *(*int32)(unsafe.Add(a, _consts[107]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as <= -1 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	o = at
	goto d
U:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8670(m, b0, p+8)
	a = m.M
	goto q
M:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		aA = 0
		N = aA
		O = aA
		goto c
	}
	b9 = 0
	dl = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dl
	ca = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 207
	if ca == 2 {
		aE = 20511628
		goto W
	}
	cb = 20511624
	aB = b + 64
	cc = 0
	cd = m.G0
	q = cd - 32
	m.G0 = q
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cc
	aD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aC
	ce = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ce
	dm = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dm
	cf = *(*int32)(unsafe.Add(a, _consts[131]))
	if cf != 2 {
		goto X
	}
	Fn4273(m, aD)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aC
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ch == cg {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = q + 32
	aE = 20511628
W:
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	R = b + 40
	ci = m.G0
	r = ci - 16
	m.G0 = r
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if S == 20193232 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if cj&536870912 != 0 {
		goto j
	}
	ck = Fn2627(m, S, 20193232)
	a = m.M
	if ck != 0 {
		goto j
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	y = -1
x:
	m.G0 = r + 16
	if y < 0 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 0 {
		goto Z
	}
	f = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	cs = 0
	dn = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dn
	ct = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if ct == 2 {
		aV = 20511644
		goto ab
	}
	cu = 20511640
	aS = b + 40
	cv = 0
	cw = m.G0
	s = cw - 32
	m.G0 = s
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cv
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aT
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cx
	do = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = do
	cy = *(*int32)(unsafe.Add(a, _consts[133]))
	if cy != 2 {
		goto ac
	}
	Fn4273(m, aU)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cA == cz {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = s + 32
	aV = 20511644
ab:
	aW = 64
	t = b + aW
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	cC = m.G0
	h = cC - aW
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aX
	aY = Fn1799(m, e, cB, h+12)
	a = m.M
	if aY < aX {
		goto ad
	}
	if aY != 0 {
		goto ae
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aZ
	T = aZ
z:
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	m.G0 = h + 64
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH == 0 {
		goto af
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
ag:
	if f == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
	goto i
X:
	Fn8670(m, cb, q+8)
	a = m.M
	goto w
af:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = b + 64
	if y != 0 {
		goto ah
	}
	a1 = 0
ai:
	if g != 0 {
		goto aj
	}
	a2 = 0
ak:
	cM = m.G0
	c = cM - 48
	m.G0 = c
	Fn9535(m, c+8, a1)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cN != 1 {
		goto al
	}
	dG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
k:
	m.G0 = c + 48
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR != 1 {
		goto J
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dQ
	cS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cT
	if g == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	goto ag
Y:
	cI = m.G0
	U = cI - 16
	m.G0 = U
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		bk = 0
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, _consts[85]))
	if cK == 2 {
		goto an
	}
	Fn8564(m, U+15)
	a = m.M
an:
	cL = *(*int32)(unsafe.Add(a, _consts[86]))
	if cJ == cL {
		goto ao
	}
	Fn8565(m, b+72, K)
	a = m.M
	bk = 1
am:
	*(*int64)(unsafe.Add(a, uint32(b+64))) = bk
	m.G0 = U + 16
	dx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if dx != 1 {
		goto ap
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
aq:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	cl = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cl != 20225472 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if aF != -1 {
		aO = aF
		goto A
	}
ar:
	aG = Fn2165(m, w)
	a = m.M
	if aG != -1 {
		aO = aG
		goto A
	}
	u = Fn4125(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm == aH {
		goto as
	}
	Fn4105(m, u)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	y = -1
	goto x
A:
	cq = Fn1781(m, e, w, aO, r+12)
	a = m.M
	if cq != -3 {
		goto at
	}
	G = 0
	H = -1
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = G
	y = H
	goto x
as:
	aI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aI != 20193232 {
		goto au
	}
	aK = 17036955
	aL = aH
av:
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	cp = Fn4103(m, aL, aK, r)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto m
	}
	Fn2144(m, u)
	a = m.M
	goto m
au:
	cn = Fn2627(m, aI, 20193232)
	a = m.M
	if cn != 0 {
		goto aw
	}
	aJ = 17036996
ax:
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = aJ
	aL = co
	goto av
aw:
	aJ = 17036955
	goto ax
at:
	x = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if x == 0 {
		aP = 0
		G = aP
		H = aP
		goto n
	}
	aQ = 1
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		G = x
		H = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	G = x
	H = aQ
	goto n
Z:
	f = cr
	goto aa
ac:
	Fn8670(m, cu, s+8)
	a = m.M
	goto y
B:
	J = h + 24
	dp = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ds
	T = 1
	goto z
ay:
	Fn8566(m, h+24)
	a = m.M
	goto B
az:
	Fn8565(m, h+24, I)
	a = m.M
	goto B
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cG
	T = 0
	goto z
ad:
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cE = *(*int32)(unsafe.Add(a, _consts[85]))
	if cE == 2 {
		goto aA
	}
	Fn8564(m, h+63)
	a = m.M
aA:
	cF = *(*int32)(unsafe.Add(a, _consts[86]))
	if cD != cF {
		goto az
	}
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	v = b + 168
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto aB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	goto aq
aB:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a0)
	goto aC
ah:
	a1 = b + 24
	goto ai
aj:
	a2 = b + 32
	goto ak
al:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9535(m, c+8, a2)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO != 1 {
		goto aD
	}
	dK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if z == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if V == 0 {
		goto C
	}
	a3 = V << 2 & -8
	if a3+V == -17 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12725(m, cP-a3+-8)
	a = m.M
C:
	Fn12725(m, z)
	a = m.M
	goto k
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto k
}
func Fn9805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, d, w, x, y, ae, af, ag, z, ah, ai, aj, ak, k, al, g int32
	var am, A, B, C, D, s, an, ao, ap, aq, ar, E, F, as, at, G int32
	var l, au, h, av, H, I, J, K, t, aw, ax, ay, az, aA, L, N int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, O, aL, aM, P, aN, aO int32
	var Q, R, aP, i, S, T, e, aQ, j, p, U, u, aR, V, W, X int32
	var f, aS, v, Y, aT, Z, aU, aV, aW, aX, aY, q, r, aa, ab, ac int32
	var n, o, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, b, c int32
	ad = m.G0
	d = ad - 32
	m.G0 = d
	w = 12
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < x {
		goto j
	}
	y = 44
k:
	switch y {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 27, 28, 29, 30, 31, 33, 52, 54, 57, 62:
		goto n
	case 5:
		b = 19593815
		c = w
		goto a
	case 6:
		goto o
	case 7, 8, 32, 47, 48, 53:
		goto f
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20, 22, 23, 24, 25, 45, 55:
		goto A
	case 21:
		goto B
	case 26:
		goto C
	case 34:
		goto D
	case 35, 36, 37, 38:
		goto E
	case 39:
		goto F
	case 40:
		goto G
	case 41:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 44:
		goto K
	case 46:
		goto L
	case 49:
		goto M
	case 50:
		goto N
	case 51:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 64:
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae != -1 {
		goto f
	}
	b = 19593734
	c = 10
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = d + 32
	return
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = a8
	c = a7
	goto a
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	Fn9805(m, d+24, a4+8)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = a6
	c = a5
	goto a
U:
	b = 19593727
	c = 7
	goto a
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = a2
	c = a1
	goto a
T:
	Q = d + 16
	R = l1 + 4
	aP = m.G0
	i = aP - 32
	m.G0 = i
	S = 19577860
	T = 3
	e = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if e == -1 {
		n = S
		o = T
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	j = aQ
W:
	if j == 0 {
		n = S
		o = T
		goto b
	}
	if j <= -1 {
		goto X
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == j {
		goto Y
	}
	U = p
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if p != j {
		j = p
		goto W
	}
	u = 3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aR == u {
		goto aa
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + -1
	W = 19577860
	if V == 1 {
		ab = W
		ac = u
		goto g
	}
	n = W
	o = u
b:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	m.G0 = i + 32
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = a0
	c = aZ
	goto a
S:
	b = 19581915
	c = 4
	goto a
R:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(P)+80))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+76))
	b = aO
	c = aN
	goto a
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(O)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(O)+76))
	b = aM
	c = aL
	goto a
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b = aK
	c = aJ
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = aI
	c = aH
	goto a
O:
	b = 19597471
	c = w
	goto a
N:
	b = 19764892
	c = 9
	goto a
M:
	b = 19593796
	c = 8
	goto a
L:
	b = 19593583
	c = 9
	goto a
K:
	b = 19593575
	c = 8
	goto a
J:
	b = 19590884
	c = 4
	goto a
I:
	b = 19593592
	c = 4
	goto a
H:
	b = 19611039
	c = 17
	goto a
G:
	b = 20088957
	c = 5
	goto a
F:
	b = 19830868
	c = 3
	goto a
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = aG
	c = aF
	goto a
D:
	b = 19593714
	c = 8
	goto a
C:
	b = 19760756
	c = 4
	goto a
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = aE
	c = aD
	goto a
z:
	G = d + 8
	l = l1 + 4
	au = m.G0
	h = au - 16
	m.G0 = h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	if av == 3 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if H != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	I = 19830868
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	t = I
ac:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if (aw^11822|(ax^46))&65535 != 0 {
		goto h
	}
	L = 19618204
	N = 10
ad:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	m.G0 = h + 16
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = aC
	c = aB
	goto a
y:
	k = l1 + 4
	al = m.G0
	g = al - 16
	m.G0 = g
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if am == 3 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if A != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	B = 19830868
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	s = B
af:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if (an^11822|(ao^46))&65535 != 0 {
		goto i
	}
	E = 19618176
	F = 9
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.G0 = g + 16
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	b = at
	c = as
	goto a
x:
	b = 19593564
	c = 8
	goto a
w:
	b = 19760452
	c = 7
	goto a
v:
	b = 19612567
	c = 17
	goto a
u:
	b = 19760852
	c = 5
	goto a
t:
	b = 19764077
	c = 4
	goto a
s:
	b = 19612501
	c = 15
	goto a
r:
	b = 19761052
	c = 3
	goto a
q:
	b = 19611240
	c = 15
	goto a
p:
	b = 19593572
	c = 3
	goto a
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b = ak
	c = aj
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+76))
	b = ai
	c = ah
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	b = ag
	c = af
	goto a
j:
	y = x + -3
	goto k
d:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+24))
	E = ar
	F = aq
	goto ag
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if ap == 3 {
		goto d
	}
	Fn10062(m, l1+24, g+8)
	a = m.M
	goto d
ae:
	Fn9805(m, g, A+8)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	if C != 3 {
		goto i
	}
	s = D
	goto af
c:
	az = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	L = aA
	N = az
	goto ad
h:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	if ay == 3 {
		goto c
	}
	Fn10063(m, l1+24, h+8)
	a = m.M
	goto c
ab:
	Fn9805(m, h, H+8)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	if J != 3 {
		goto h
	}
	t = K
	goto ac
g:
	Fn9754(m, e)
	a = m.M
	n = ab
	o = ac
	goto b
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + -1
	if aa != 1 {
		n = q
		o = r
		goto b
	}
	ab = q
	ac = r
	goto g
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = aY
	r = aX
	goto e
X:
	Fn8928(m, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	U = j + 1
	goto Z
aa:
	X = 3
	f = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aS == X {
		goto ah
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if v != 0 {
		goto ai
	}
	Y = 1
aj:
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(Y)
	if v != 0 {
		q = 19577860
		r = X
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aT == 3 {
		goto ak
	}
	Z = 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f + Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e + Z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 31
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 12
	Fn10064(m, f+20, i+24)
	a = m.M
ak:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = aW
	r = aV
	goto e
ai:
	Y = v
	goto aj
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cS, cT, b, cU, cV, aR, cW, cX, x, aS, aT, cY, cZ, c0, c1, aU int32
	var O, v, aC, c2, y, aD, c3, c4, c5, aV, aW, H, c6, aX, aY, c7 int32
	var aZ, c8, a0, a1, c9, a2, a3, a4, da, P, a5, a6, a7, T, U, V int32
	var db, dc, dd, a8, de, df, z, a9, ba, dg, dh, di, dj, bb, Q, aE int32
	var dk, A, aF, dl, dm, dn, bc, bd, I, do, be, bf, dp, bg, dq, bh int32
	var bi, dr, bj, bk, bl, ds, R, bm, bn, bo, W, X, Y, aG, bp, bq int32
	var dt, du, br, Z, dv, dw, dx, dy, J, bs, bt, dz, dA, dB, dC, aa int32
	var bu, dD, bv, k, dE, K, ab, bw, ac, dF, dG, bx, ad, dH, dI, dJ int32
	var dK, L, by, bz, dL, dM, dN, dO, ae, bA, dP, bB, l, dQ, aH, bC int32
	var bD, bE, N, af, bF, ag, dR, dS, dT, bG, dU, dV, B, bH, bI, dW int32
	var dX, dY, dZ, bJ, p, bK, bL, d0, g, bM, ah, d1, ai, d2, d3, d4 int32
	var d5, aj, d6, d7, bN, bO, bP, d8, aI, q, d9, bQ, ea, h, bR, ak int32
	var eb, al, ec, ed, ee, ef, am, eg, eh, bS, bT, bU, ei, ej, an, t int32
	var ek, c, el, em, en, bV, eo, ep, eq, aJ, C, bW, er, aK, bX, bY int32
	var es, bZ, b0, et, eu, b1, b2, aL, ev, ew, b3, ao, S, ex, ey, ez int32
	var b4, eA, eB, D, b5, b6, eC, eD, eE, eF, b7, r, b8, b9, eG, i int32
	var ca, ap, eH, aq, eI, eJ, eK, eL, ar, eM, eN, cb, cc, cd, eO, aM int32
	var s, eP, ce, eQ, j, cf, as, eR, at, eS, eT, eU, eV, au, eW, eX int32
	var cg, ch, ci, eY, eZ, av, u, e0, d, e1, e2, e3, cj, e4, e5, e6 int32
	var aN, E, ck, e7, aO, cl, cm, e8, cn, co, e9, fa, cp, cq, aP, fb int32
	var fc, fd, fe, ff, cr, fg, fh, F, cs, ct, fi, fj, fk, fl, cu, cv int32
	var n, fm, cw, fn, e, cx, aw, fo, fp, fq, ax, fr, fs, ft, ay, fu int32
	var cy, cz, cA, cB, fv, fw, fx, fy, fz, fA, fB, fC, cC, fD, fE, G int32
	var cD, cE, fF, fG, fH, fI, cF, cG, o, fJ, cH, fK, f, cI, az, fL int32
	var fM, fN, aA, fO, fP, fQ, aB, fR, cJ, cK, cL, cM, fS, fT, fU, fV int32
	var fW, w, cN int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, cO, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, aQ, cP int64
	var cQ, cR int64
	_, _, _, _, _, _, _, _, _, _ = cS, c9, db, dr, dR, el, ex, e1, fd, fA
	cS = 0
	cT = m.G0
	b = cT - 400
	m.G0 = b
	fX = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = fX
	cU = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if cU == 2 {
		aU = 20509572
		goto M
	}
	cV = 20509568
	aR = b + 8
	cW = 0
	cX = m.G0
	x = cX - 32
	m.G0 = x
	aS = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cW
	aT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aS
	cY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cY
	fY = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fY
	cZ = *(*int32)(unsafe.Add(a, _consts[135]))
	if cZ != 2 {
		goto N
	}
	Fn4273(m, aT)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aS
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if c1 == c0 {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = x + 32
	aU = 20509572
M:
	O = *(*int32)(unsafe.Add(a, uint32(aU)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aC = b + 8
	c2 = m.G0
	y = c2 - 16
	m.G0 = y
	aD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aD == 20193232 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if c3&536870912 != 0 {
		goto k
	}
	c4 = Fn2627(m, aD, 20193232)
	a = m.M
	if c4 != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	V = -1
r:
	m.G0 = y + 16
	if V < 0 {
		goto O
	}
	if V != 0 {
		goto P
	}
	db = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = fZ
	dc = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if dc == 2 {
		bb = 20509588
		goto Q
	}
	dd = 20509584
	a8 = b + 8
	de = 0
	df = m.G0
	z = df - 32
	m.G0 = z
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = de
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a9
	dg = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dg
	f0 = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = f0
	dh = *(*int32)(unsafe.Add(a, _consts[137]))
	if dh != 2 {
		goto R
	}
	Fn4273(m, ba)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a9
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dj == di {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = z + 32
	bb = 20509588
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aE = b + 8
	dk = m.G0
	A = dk - 16
	m.G0 = A
	aF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aF == 20193232 {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if dl&536870912 != 0 {
		goto l
	}
	dm = Fn2627(m, aF, 20193232)
	a = m.M
	if dm != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	Y = -1
t:
	m.G0 = A + 16
	if Y < 0 {
		goto S
	}
	if Y == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq
	if bq == 0 {
		bE = aG
		goto u
	}
b:
	ex = 0
	gY = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = gY
	ey = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if ey == 2 {
		b7 = 20506260
		goto U
	}
	ez = 20506256
	b4 = b + 8
	eA = 0
	eB = m.G0
	D = eB - 32
	m.G0 = D
	b5 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = eA
	b6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = b6
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = b5
	eC = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = eC
	gZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gZ
	eD = *(*int32)(unsafe.Add(a, _consts[139]))
	if eD != 2 {
		goto V
	}
	Fn4273(m, b6)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = b5
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if eF == eE {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = D + 32
	b7 = 20506260
U:
	r = b + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = 0
	eG = m.G0
	i = eG - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = b9
	ca = Fn1799(m, v, b8, i+44)
	a = m.M
	if ca < b9 {
		goto W
	}
	if ca == 0 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, ap)
	a = m.M
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eH == 0 {
		goto Y
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = g3
	cb = 1
Z:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cd
	if cd != 0 {
		goto c
	}
	Fn2144(m, ap)
	a = m.M
c:
	m.G0 = i + 96
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if eO != 1 {
		goto aa
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hb
ab:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	cP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+242)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+250)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+258)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+266)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 400
	return
N:
	Fn8670(m, cV, x+8)
	a = m.M
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gU = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gX
	goto a
x:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	gR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+242)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+250)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+258)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+266)) = cO
	S = b + 242
	goto w
ac:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 43
	if an&255 == 2 {
		goto ad
	}
	b3 = an
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(b3)
	ao = Fn12722(m, 112)
	a = m.M
	if ao != 0 {
		goto af
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dR = 0
	gh = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = gh
	dS = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if dS == 2 {
		bJ = 20506260
		goto ai
	}
	dT = 20506256
	bG = b + 352
	dU = 0
	dV = m.G0
	B = dV - 32
	m.G0 = B
	bH = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dU
	bI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bH
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dW
	gi = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = gi
	dX = *(*int32)(unsafe.Add(a, _consts[139]))
	if dX != 2 {
		goto aj
	}
	Fn4273(m, bI)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bH
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dZ == dY {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = B + 32
	bJ = 20506260
ai:
	p = b + 352
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = 0
	d0 = m.G0
	g = d0 - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bL
	bM = Fn1799(m, v, bK, g+44)
	a = m.M
	if bM < bL {
		goto ak
	}
	if bM == 0 {
		goto al
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, ah)
	a = m.M
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d1 == 0 {
		goto am
	}
	gj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gm
	bN = 1
an:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bP
	if bP != 0 {
		goto d
	}
	Fn2144(m, ah)
	a = m.M
d:
	m.G0 = g + 96
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if d8 != 1 {
		goto ao
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gv
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ag = b + 200
	gd = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	goto a
ap:
	N = b + 200
	af = Fn12722(m, 8)
	a = m.M
	if af != 0 {
		goto aq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2144(m, bE)
	a = m.M
	goto b
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD
	if bD != 0 {
		goto b
	}
	bE = aH
	goto u
S:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = dG + 88
	ad = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dF
	if ad == 0 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[85]))
	if dI == 2 {
		goto ar
	}
	dJ = 0
	dK = m.G0
	L = dK - 16
	m.G0 = L
	by = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dJ
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b + 399
	dL = *(*int32)(unsafe.Add(a, _consts[85]))
	if dL != 2 {
		goto as
	}
	Fn4273(m, bz)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = by
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dN == dM {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = L + 16
ar:
	dO = *(*int32)(unsafe.Add(a, _consts[86]))
	if dH == dO {
		goto ag
	}
	ae = b + 200
	bA = 0
	dP = m.G0
	bB = 48
	l = dP - bB
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(bA)
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(dQ)
	Fn11411(m, l+36, l+47)
	a = m.M
	f9 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = gc
	m.G0 = l + bB
	goto z
O:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	br = du + 88
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = dt
	if Z == 0 {
		goto at
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dw = *(*int32)(unsafe.Add(a, _consts[85]))
	if dw == 2 {
		goto au
	}
	dx = 0
	dy = m.G0
	J = dy - 16
	m.G0 = J
	bs = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dx
	bt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b + 399
	dz = *(*int32)(unsafe.Add(a, _consts[85]))
	if dz != 2 {
		goto av
	}
	Fn4273(m, bt)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bs
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dB == dA {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = J + 16
au:
	dC = *(*int32)(unsafe.Add(a, _consts[86]))
	if dv == dC {
		goto ah
	}
	aa = b + 160
	bu = 0
	dD = m.G0
	bv = 48
	k = dD - bv
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(bu)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(dE)
	Fn11411(m, k+36, k+47)
	a = m.M
	f1 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = f4
	m.G0 = k + bv
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ac = b + 160
	f5 = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	goto a
k:
	c5 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if c5 != 20225472 {
		goto ax
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if aV != -1 {
		a4 = aV
		goto C
	}
ax:
	aW = Fn2165(m, O)
	a = m.M
	if aW != -1 {
		a4 = aW
		goto C
	}
	H = Fn4125(m)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	if c6 == aX {
		goto ay
	}
	Fn4105(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	V = -1
	goto r
C:
	da = Fn1781(m, v, O, a4, y+12)
	a = m.M
	if da != -3 {
		goto az
	}
	T = 0
	U = -1
n:
	*(*int32)(unsafe.Add(a, uint32(aC))) = T
	V = U
	goto r
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aY != 20193232 {
		goto aA
	}
	a0 = 17036955
	a1 = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	c9 = Fn4103(m, a1, a0, y)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto m
	}
	Fn2144(m, H)
	a = m.M
	goto m
aA:
	c7 = Fn2627(m, aY, 20193232)
	a = m.M
	if c7 != 0 {
		goto aC
	}
	aZ = 17036996
aD:
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = aZ
	a1 = c8
	goto aB
aC:
	aZ = 17036955
	goto aD
az:
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if P == 0 {
		a5 = 0
		T = a5
		U = a5
		goto n
	}
	a6 = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		T = P
		U = a6
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
	T = P
	U = a6
	goto n
R:
	Fn8670(m, dd, z+8)
	a = m.M
	goto s
l:
	dn = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if dn != 20225472 {
		goto aE
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if bc != -1 {
		bl = bc
		goto D
	}
aE:
	bd = Fn2165(m, Q)
	a = m.M
	if bd != -1 {
		bl = bd
		goto D
	}
	I = Fn4125(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(I+4)))
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	if do == be {
		goto aF
	}
	Fn4105(m, I)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	Y = -1
	goto t
D:
	ds = Fn1781(m, v, Q, bl, A+12)
	a = m.M
	if ds != -3 {
		goto aG
	}
	W = 0
	X = -1
p:
	*(*int32)(unsafe.Add(a, uint32(aE))) = W
	Y = X
	goto t
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bf != 20193232 {
		goto aH
	}
	bh = 17036955
	bi = be
aI:
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = I
	dr = Fn4103(m, bi, bh, A)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto o
	}
	Fn2144(m, I)
	a = m.M
	goto o
aH:
	dp = Fn2627(m, bf, 20193232)
	a = m.M
	if dp != 0 {
		goto aJ
	}
	bg = 17036996
aK:
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = bg
	bi = dq
	goto aI
aJ:
	bg = 17036955
	goto aK
aG:
	R = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if R == 0 {
		bm = 0
		W = bm
		X = bm
		goto p
	}
	bn = 1
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		W = R
		X = bn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	W = R
	X = bn
	goto p
at:
	K = b + 160
	ab = Fn12722(m, 8)
	a = m.M
	if ab != 0 {
		goto aL
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn11406(m, J+4)
	a = m.M
	goto B
aL:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ab))) = 19765396
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bw)
	goto aw
as:
	Fn11406(m, L+4)
	a = m.M
	goto A
aq:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19765396
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bF)
	goto z
aj:
	Fn8670(m, dT, B+8)
	a = m.M
	goto y
aM:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(d7)
	bN = 0
	goto an
al:
	d6 = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(d6)
	goto d
ak:
	ai = Fn4125(m)
	a = m.M
	if ai == 0 {
		goto aN
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d3 = *(*int32)(unsafe.Add(a, _consts[85]))
	if d3 == 2 {
		goto aO
	}
	Fn8564(m, g+95)
	a = m.M
aO:
	d4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if d2 == d4 {
		goto aM
	}
	Fn8565(m, g+56, ai)
	a = m.M
aP:
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d5)
	aj = g + 56
	gn = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gr
	goto d
aN:
	Fn8566(m, g+56)
	a = m.M
	goto aP
ao:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	if l2 == 0 {
		an = aI
		goto E
	}
	if aI&255 != 2 {
		an = aI
		goto E
	}
	q = b + 312
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = 0
	ea = m.G0
	h = ea - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bQ
	bR = Fn1799(m, d9, bK, h+44)
	a = m.M
	if bR < bQ {
		goto aQ
	}
	if bR == 0 {
		goto aR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, ak)
	a = m.M
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eb == 0 {
		goto aS
	}
	gw = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gz
	bS = 1
aT:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bU
	if bU != 0 {
		goto e
	}
	Fn2144(m, ak)
	a = m.M
e:
	m.G0 = h + 96
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if ei != 0 {
		goto x
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	an = ej
E:
	t = b + 112
	ek = m.G0
	c = ek - 144
	m.G0 = c
	if l2 == 0 {
		goto aU
	}
	el = 0
	gE = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gE
	em = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 143
	if em == 2 {
		bV = 20505444
		goto aV
	}
	en = Fn8648(m, 20505440, c+84)
	a = m.M
	bV = en
aV:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	ep = *(*int32)(unsafe.Add(a, uint32(bV)))
	Fn9339(m, c, eo, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if eq == 0 {
		goto aW
	}
	gF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gI
aX:
	aL = 1
F:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aL)
	m.G0 = c + 144
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ev != 1 {
		goto ac
	}
	S = b + 120
	goto w
aY:
	Fn8570(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(eh)
	bS = 0
	goto aT
aR:
	eg = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eg)
	goto e
aQ:
	al = Fn4125(m)
	a = m.M
	if al == 0 {
		goto aZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ed = *(*int32)(unsafe.Add(a, _consts[85]))
	if ed == 2 {
		goto a0
	}
	Fn8564(m, h+95)
	a = m.M
a0:
	ee = *(*int32)(unsafe.Add(a, _consts[86]))
	if ec == ee {
		goto aY
	}
	Fn8565(m, h+56, al)
	a = m.M
a1:
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ef)
	am = h + 56
	gA = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gD
	goto e
aZ:
	Fn8566(m, h+56)
	a = m.M
	goto a1
aU:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(b2)
	aL = b2
	goto F
aW:
	aJ = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == aJ {
		b1 = aJ
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bW = Fn3114(m, C, c)
	a = m.M
	if bW != 0 {
		goto a3
	}
	Fn8616(m, c+104)
	a = m.M
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(er)
	gJ = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gJ
	aK = c + 112
	gK = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gM
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY == 0 {
		goto G
	}
f:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if et != 0 {
		goto a4
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	b1 = eu
a2:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(b1)
	aL = aJ
	goto F
a4:
	gN = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	goto aX
G:
	Fn2144(m, C)
	a = m.M
	goto f
a3:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn8701(m, c+40, bW, es)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto f
	}
	goto G
ad:
	b3 = 0
	goto ae
a5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4294967297
	base.MemoryCopy(m, ao+8, b+8, int32(104))
	goto a5
V:
	Fn8670(m, ez, D+8)
	a = m.M
	goto v
a6:
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(eN)
	cb = 0
	goto Z
X:
	eM = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eM)
	goto c
W:
	aq = Fn4125(m)
	a = m.M
	if aq == 0 {
		goto a7
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eJ = *(*int32)(unsafe.Add(a, _consts[85]))
	if eJ == 2 {
		goto a8
	}
	Fn8564(m, i+95)
	a = m.M
a8:
	eK = *(*int32)(unsafe.Add(a, _consts[86]))
	if eI == eK {
		goto a6
	}
	Fn8565(m, i+56, aq)
	a = m.M
a9:
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eL)
	ar = i + 56
	g4 = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = g7
	goto c
a7:
	Fn8566(m, i+56)
	a = m.M
	goto a9
aa:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l2 == 0 {
		av = aM
		goto H
	}
	if aM&255 != 2 {
		av = aM
		goto H
	}
	s = b + 352
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = 0
	eQ = m.G0
	j = eQ - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = ce
	cf = Fn1799(m, eP, b8, j+44)
	a = m.M
	if cf < ce {
		goto ba
	}
	if cf == 0 {
		goto bb
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, as)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eR == 0 {
		goto bc
	}
	hc = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hf
	cg = 1
bd:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ci
	if ci != 0 {
		goto g
	}
	Fn2144(m, as)
	a = m.M
g:
	m.G0 = j + 96
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if eY != 0 {
		goto ab
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	av = eZ
H:
	u = b + 312
	e0 = m.G0
	d = e0 - 144
	m.G0 = d
	if l2 == 0 {
		goto be
	}
	e1 = 0
	hk = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hk
	e2 = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = d + 143
	if e2 == 2 {
		cj = 20505444
		goto bf
	}
	e3 = Fn8648(m, 20505440, d+84)
	a = m.M
	cj = e3
bf:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn9339(m, d, e4, e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e6 == 0 {
		goto bg
	}
	hl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ho
bh:
	aP = 1
I:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aP)
	m.G0 = d + 144
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if fb != 1 {
		goto bi
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bj:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(eX)
	cg = 0
	goto bd
bb:
	eW = 512
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(eW)
	goto g
ba:
	at = Fn4125(m)
	a = m.M
	if at == 0 {
		goto bk
	}
	eS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eT = *(*int32)(unsafe.Add(a, _consts[85]))
	if eT == 2 {
		goto bl
	}
	Fn8564(m, j+95)
	a = m.M
bl:
	eU = *(*int32)(unsafe.Add(a, _consts[86]))
	if eS == eU {
		goto bj
	}
	Fn8565(m, j+56, at)
	a = m.M
bm:
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(eV)
	au = j + 56
	hg = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hj
	goto g
bk:
	Fn8566(m, j+56)
	a = m.M
	goto bm
be:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cq)
	aP = cq
	goto I
bg:
	aN = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E == aN {
		cp = aN
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ck = Fn3114(m, E, d)
	a = m.M
	if ck != 0 {
		goto bo
	}
	Fn8616(m, d+104)
	a = m.M
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(e7)
	hp = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hp
	aO = d + 112
	hq = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hs
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm == 0 {
		goto J
	}
h:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if e9 != 0 {
		goto bp
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	cp = fa
bn:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cp)
	aP = aN
	goto I
bp:
	ht = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hw
	goto bh
J:
	Fn2144(m, E)
	a = m.M
	goto h
bo:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn8701(m, d+40, ck, e8)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		goto h
	}
	goto J
bi:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	fd = 0
	hB = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hB
	fe = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if fe == 2 {
		cu = 20505380
		goto bq
	}
	ff = 20505376
	cr = b + 352
	fg = 0
	fh = m.G0
	F = fh - 32
	m.G0 = F
	cs = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = fg
	ct = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cs
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fi
	hC = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = hC
	fj = *(*int32)(unsafe.Add(a, _consts[143]))
	if fj != 2 {
		goto br
	}
	Fn4273(m, ct)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cs
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if fl == fk {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = F + 32
	cu = 20505380
bq:
	cv = 8
	n = b + cv
	fm = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = 0
	fn = m.G0
	e = fn - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cw
	cx = Fn1799(m, v, fm, e+cv)
	a = m.M
	if cx < cw {
		goto bs
	}
	if cx == 0 {
		goto bt
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn8860(m, e+8, aw)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fo == 0 {
		goto bu
	}
	hD = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = hF
	fp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = fq
	cz = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cB
	if cB != 0 {
		goto i
	}
	Fn2144(m, aw)
	a = m.M
i:
	m.G0 = e + 96
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fv != 1 {
		goto bw
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hM
	fw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
br:
	Fn8670(m, ff, F+8)
	a = m.M
	goto K
bx:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	fu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	cy = fu
	cz = 0
	goto bv
bt:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
bs:
	ax = Fn4125(m)
	a = m.M
	if ax == 0 {
		goto by
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fs = *(*int32)(unsafe.Add(a, _consts[85]))
	if fs == 2 {
		goto bz
	}
	Fn8564(m, e+95)
	a = m.M
bz:
	ft = *(*int32)(unsafe.Add(a, _consts[86]))
	if fr == ft {
		goto bx
	}
	Fn8565(m, e+56, ax)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ay = e + 56
	hG = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hJ
	goto i
by:
	Fn8566(m, e+56)
	a = m.M
	goto bA
bw:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fA = 0
	hN = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hN
	fB = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if fB == 2 {
		cF = 20505396
		goto bB
	}
	fC = 20505392
	cC = b + 352
	fD = 0
	fE = m.G0
	G = fE - 32
	m.G0 = G
	cD = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = fD
	cE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cD
	fF = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = fF
	hO = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = hO
	fG = *(*int32)(unsafe.Add(a, _consts[145]))
	if fG != 2 {
		goto bC
	}
	Fn4273(m, cE)
	a = m.M
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cD
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if fI == fH {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = G + 32
	cF = 20505396
bB:
	cG = 8
	o = b + cG
	fJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = 0
	fK = m.G0
	f = fK - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cH
	cI = Fn1799(m, v, fJ, f+cG)
	a = m.M
	if cI < cH {
		goto bD
	}
	if cI == 0 {
		goto bE
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn8860(m, f+8, az)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 0 {
		goto bF
	}
	hP = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = hR
	fM = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cJ = fN
	cK = 1
bG:
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cJ
	cL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cL {
		goto j
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cM
	if cM != 0 {
		goto j
	}
	Fn2144(m, az)
	a = m.M
j:
	m.G0 = f + 96
	fS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fS != 1 {
		goto bH
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hY
	fT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bC:
	Fn8670(m, fC, G+8)
	a = m.M
	goto L
bI:
	Fn8570(m, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	cJ = fR
	cK = 0
	goto bG
bE:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
bD:
	aA = Fn4125(m)
	a = m.M
	if aA == 0 {
		goto bJ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fP = *(*int32)(unsafe.Add(a, _consts[85]))
	if fP == 2 {
		goto bK
	}
	Fn8564(m, f+95)
	a = m.M
bK:
	fQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if fO == fQ {
		goto bI
	}
	Fn8565(m, f+56, aA)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	aB = f + 56
	hS = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hV
	goto j
bJ:
	Fn8566(m, f+56)
	a = m.M
	goto bL
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn12723(m, 112)
	a = m.M
	if w == 0 {
		goto bM
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+29)) = uint8(fc)
	if av&255 == 2 {
		goto bN
	}
	cN = av
bO:
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = fy
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = fz
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = fV
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 44
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bM:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	cN = 0
	goto bO
}
func Fn10059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, f, g, h, i, e, o, p, q, d, r, c, s, t int32
	var u, v, w, x, j, k int32
	var y int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if n == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = 19830868
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = g
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (o^11822|(p^46))&65535 != 0 {
		goto b
	}
	j = 19618176
	k = 9
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 16
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = x
	k = w
	goto e
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if q == 3 {
		goto a
	}
	d = l1 + 20
	r = m.G0
	c = r - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch s + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, c+12, 16967947, c+24)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	v = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(v)
g:
	m.G0 = c + 32
	goto a
c:
	Fn9805(m, b, f+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if h != 3 {
		goto b
	}
	e = i
	goto d
f:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, f, g, h, i, e, o, p, q, d, r, c, s, t int32
	var u, v, w, x, j, k int32
	var y int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if n == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = 19830868
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = g
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if (o^11822|(p^46))&65535 != 0 {
		goto b
	}
	j = 19618204
	k = 10
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 16
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = x
	k = w
	goto e
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if q == 3 {
		goto a
	}
	d = l1 + 20
	r = m.G0
	c = r - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch s + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, c+12, 16968062, c+24)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	v = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(v)
g:
	m.G0 = c + 32
	goto a
c:
	Fn9805(m, b, f+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if h != 3 {
		goto b
	}
	e = i
	goto d
f:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, u, v, b, Q, f, j, w, o, R, x, y, z, c, S int32
	var p, A, T, B, q, U, g, C, V, r, D, E, s, F, W, e int32
	var X, k, t, Y, Z, aa, ab, ac, ad, l, n, G, H, I, J, K int32
	var L, N, O, h, i int32
	P = m.G0
	d = P - 32
	m.G0 = d
	u = 19577860
	v = 3
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		h = u
		i = v
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Q
i:
	if f == 0 {
		h = u
		i = v
		goto a
	}
	if f <= -1 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == f {
		goto k
	}
	w = j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if j != f {
		f = j
		goto i
	}
	o = 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if R == o {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + -1
	y = 19577860
	if x == 1 {
		H = y
		I = o
		goto d
	}
	h = y
	i = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = d + 32
	return
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(J) < 2 {
		goto b
	}
	switch J + -2 {
	default:
	case 1:
		goto n
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + -1
	if G != 1 {
		h = l
		i = n
		goto a
	}
	H = l
	I = n
	goto d
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = ad
	n = ac
	goto c
j:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = f + 1
	goto l
m:
	z = 3
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if S == z {
		goto o
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p != 0 {
		goto p
	}
	A = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(A)
	if p != 0 {
		l = 19577860
		n = z
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if T == 3 {
		goto e
	}
	B = 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 31
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 12
	q = c + 20
	U = m.G0
	g = U - 16
	m.G0 = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(C) < 2 {
		goto r
	}
	switch C + -2 {
	default:
	case 1:
		goto f
	}
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	A = p
	goto q
e:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = ab
	n = aa
	goto c
s:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8624(m, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = g + 16
	goto e
r:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	r = *(*int32)(unsafe.Add(a, uint32(d+24)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if D == E {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = 8
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn9805(m, g+F, W+F)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e != 0 {
		goto u
	}
	t = 1
g:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	Y = 3
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Y)
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = Fn12722(m, e)
	a = m.M
	if k == 0 {
		goto s
	}
	if e == 0 {
		t = k
		goto g
	}
	base.MemoryCopy(m, k, X, e)
	t = k
	goto g
v:
	h = H
	i = I
	goto a
b:
	if b == -1 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + -1
	if O != 1 {
		goto h
	}
	Fn12725(m, b)
	a = m.M
h:
	goto v
n:
	K = b + 8
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + -1
	if N != 1 {
		goto b
	}
	Fn9750(m, K)
	a = m.M
	goto b
}
func Fn10064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, i, o, f, j, k, g, l, p, c, q, e, h, r, s int32
	var b, t int32
	n = m.G0
	d = n - 16
	m.G0 = d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(i) < 2 {
		goto c
	}
	switch i + -2 {
	default:
	case 1:
		goto a
	}
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19763090
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8672(m, 19631636, 43, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
c:
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if j == k {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = 8
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn9805(m, d+l, p+l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	r = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Fn12723(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	if c == 0 {
		h = e
		goto b
	}
	base.MemoryCopy(m, e, q, c)
	h = e
	goto b
}
func Fn10069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ci, cj, b, ck, cl, a8, cm, cn, A, a9, ba, co, cp, cq, cr, bb int32
	var h, as, cs, bc, ct, d, bd, ay, cu, az, cv, cw, cx, aA, cy, be int32
	var bf, bg, cz, F, e, i, cA, cB, cC, bh, cD, cE, B, bi, bj, cF int32
	var cG, cH, cI, bk, cJ, cK, f, cL, cM, bl, bm, cN, cO, cP, cQ, cR int32
	var aB, cS, k, bn, bo, aC, bp, bq, br, cT, aV, bs, aD, bt, bu, cU int32
	var cV, aW, aX, aY, bv, bw, bx, by, bz, aZ, bA, cW, cX, cY, bB, cZ int32
	var c0, C, bC, bD, c1, c2, c3, c4, a0, j, bE, c5, c, c6, bF, aE int32
	var c7, aF, c8, c9, da, aG, db, bG, bH, bI, dc, bJ, bK, dd, de, df int32
	var bL, dg, dh, D, bM, bN, di, dj, dk, dl, bO, dm, a1, dn, do, dp int32
	var bP, dq, dr, bQ, aH, ds, dt, du, dv, G, bR, bS, dw, dx, dy, dz int32
	var aI, bT, dA, bU, g, dB, dC, H, aJ, bV, bW, bX, aK, a2, bY, bZ int32
	var b0, a3 int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, a4, b1, b2, d3, d4, d5 int64
	var d6, aL, aM, at, au, I, J, K, L, N, O, P, av, aw, u, d7 int64
	var d8, d9, n, Q, R, S, T, U, V, W, ea, eb, o, v, ec, b3 int64
	var ed, p, X, Y, Z, aa, ab, ac, ad, b4, ee, q, w, b5, b6, ef int64
	var r, ae, af, ag, ah, ai, aj, ak, eg, s, x, b7, E, ax, aN, aO int64
	var aP, aQ, aR, aS, aT, y, t, al, am, an, ao, ap, aq, ar, l, z int64
	var b8, a5, b9, ca, aU, cb, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var a6, cc, cd, ce, a7, cf, cg, ch int64
	_, _, _, _, _ = ci, cA, cS, cW, dd
	ci = 0
	cj = m.G0
	b = cj - 208
	m.G0 = b
	dD = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dD
	ck = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if ck == 2 {
		bb = 20504788
		goto t
	}
	cl = 20504784
	a8 = b + 40
	cm = 0
	cn = m.G0
	A = cn - 32
	m.G0 = A
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cm
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a9
	co = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = co
	dE = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dE
	cp = *(*int32)(unsafe.Add(a, _consts[147]))
	if cp != 2 {
		goto u
	}
	Fn4273(m, ba)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a9
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cr == cq {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = A + 32
	bb = 20504788
t:
	h = b + 160
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 0
	ct = m.G0
	d = ct - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bc
	bd = Fn1799(m, as, cs, d+44)
	a = m.M
	if bd < bc {
		goto v
	}
	if bd == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8810(m, d, ay)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu == 0 {
		goto x
	}
	dF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dI
	be = 1
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	if bg != 0 {
		goto c
	}
	Fn2144(m, ay)
	a = m.M
c:
	m.G0 = d + 96
	cz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cz != 1 {
		goto z
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
a:
	m.G0 = b + 208
	return
u:
	Fn8670(m, cl, A+8)
	a = m.M
	goto h
A:
	Fn8570(m, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cy
	dN = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = dN
	be = 0
	goto y
w:
	*(*int64)(unsafe.Add(a, uint32(h))) = -4294967296
	goto c
v:
	az = Fn4125(m)
	a = m.M
	if az == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cw = *(*int32)(unsafe.Add(a, _consts[85]))
	if cw == 2 {
		goto C
	}
	Fn8564(m, d+95)
	a = m.M
C:
	cx = *(*int32)(unsafe.Add(a, _consts[86]))
	if cv == cx {
		goto A
	}
	Fn8565(m, d+56, az)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	aA = d + 56
	dJ = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dM
	goto c
B:
	Fn8566(m, d+56)
	a = m.M
	goto D
E:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if F == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cA = 0
	dS = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dS
	cB = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if cB == 2 {
		bk = 20504836
		goto G
	}
	cC = 20504832
	bh = b + 40
	cD = 0
	cE = m.G0
	B = cE - 32
	m.G0 = B
	bi = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cD
	bj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bi
	cF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cF
	dT = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dT
	cG = *(*int32)(unsafe.Add(a, _consts[149]))
	if cG != 2 {
		goto H
	}
	Fn4273(m, bj)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bi
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cI == cH {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = B + 32
	bk = 20504836
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	Fn9338(m, b+160, as, cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cK == 0 {
		goto I
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
b:
	if F == 0 {
		goto a
	}
j:
	Fn12726(m, i)
	a = m.M
	goto a
H:
	Fn8670(m, cC, B+8)
	a = m.M
	goto i
I:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cL = *(*int32)(unsafe.Add(a, _consts[150]))
	if cL == 2 {
		goto k
	}
	cM = 0
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cM
	bm = Fn4272(m)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[150]))
	if cN != 2 {
		goto J
	}
	Fn4273(m, bm)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bl
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cP == cO {
		goto l
	}
	Fn8563(m)
	a = m.M
k:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[151]))
	if cR == cQ {
		goto m
	}
	aB = b + 128
	cS = 0
	dY = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	k = b + 160
	d2 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	a4 = (d2 + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	b1 = 0
	if e != 1 {
		aL = b1
		aM = b1
		goto f
	}
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	aL = b2
	aM = b2
f:
	at = *(*int64)(unsafe.Add(a, uint32(k)))
	au = at ^ aL
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aw = av ^ aM
	u = (au<<(uint(I)%64) | au&J<<(uint(K)%64) | (au&L<<(uint(N)%64) | au&O<<(uint(P)%64)) | (int64(uint64(at)>>(uint(P)%64))&O | int64(uint64(at)>>(uint(N)%64))&L | (int64(uint64(at)>>(uint(K)%64))&J | int64(uint64(at)>>(uint(I)%64))))) * (aw ^ -1)
	d7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	E = base.I64_rotl(u<<(uint(I)%64)|u&J<<(uint(K)%64)|(u&L<<(uint(N)%64)|u&O<<(uint(P)%64))|(int64(uint64(u)>>(uint(P)%64))&O|int64(uint64(u)>>(uint(N)%64))&L|(int64(uint64(u)>>(uint(K)%64))&J|int64(uint64(u)>>(uint(I)%64))))^(d7+a4)^(aw<<(uint(I)%64)|aw&J<<(uint(K)%64)|(aw&L<<(uint(N)%64)|aw&O<<(uint(P)%64))|(int64(uint64(av)>>(uint(P)%64))&O|int64(uint64(av)>>(uint(N)%64))&L|(int64(uint64(av)>>(uint(K)%64))&J|int64(uint64(av)>>(uint(I)%64)))))*au, int64(23))
n:
	ax = E ^ 255
	aN = 56
	aO = 65280
	aP = 40
	aQ = 16711680
	aR = 24
	aS = 4278190080
	aT = 8
	y = (ax<<(uint(aN)%64) | ax&aO<<(uint(aP)%64) | (ax&aQ<<(uint(aR)%64) | ax&aS<<(uint(aT)%64)) | (int64(uint64(E)>>(uint(aT)%64))&aS | int64(uint64(E)>>(uint(aR)%64))&aQ | (int64(uint64(E)>>(uint(aP)%64))&aO | int64(uint64(E)>>(uint(aN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = y<<(uint(aN)%64) | y&aO<<(uint(aP)%64) | (y&aQ<<(uint(aR)%64) | y&aS<<(uint(aT)%64)) | (int64(uint64(y)>>(uint(aT)%64))&aS | int64(uint64(y)>>(uint(aR)%64))&aQ | (int64(uint64(y)>>(uint(aP)%64))&aO | int64(uint64(y)>>(uint(aN)%64)))) ^ ax*3278503208170049880
	cT = 0
	aV = *(*int32)(unsafe.Add(a, _consts[156]))
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	l = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = (l<<(uint(al)%64) | l&am<<(uint(an)%64) | (l&ao<<(uint(ap)%64) | l&aq<<(uint(ar)%64)) | (int64(uint64(l)>>(uint(ar)%64))&aq | int64(uint64(l)>>(uint(ap)%64))&ao | (int64(uint64(l)>>(uint(an)%64))&am | int64(uint64(l)>>(uint(al)%64))))) * (t ^ -1)
	b8 = base.I64_rotl((t<<(uint(al)%64)|t&am<<(uint(an)%64)|(t&ao<<(uint(ap)%64)|t&aq<<(uint(ar)%64))|(int64(uint64(t)>>(uint(ar)%64))&aq|int64(uint64(t)>>(uint(ap)%64))&ao|(int64(uint64(t)>>(uint(an)%64))&am|int64(uint64(t)>>(uint(al)%64)))))*l^(z<<(uint(al)%64)|z&am<<(uint(an)%64)|(z&ao<<(uint(ap)%64)|z&aq<<(uint(ar)%64))|(int64(uint64(z)>>(uint(ar)%64))&aq|int64(uint64(z)>>(uint(ap)%64))&ao|(int64(uint64(z)>>(uint(an)%64))&am|int64(uint64(z)>>(uint(al)%64))))), l)
	bs = *(*int32)(unsafe.Add(a, _consts[157]))
	aD = aV & base.I32_wrap_i64(b8)
	bt = cT
M:
	a5 = *(*int64)(unsafe.Add(a, uint32(bs+aD)))
	b9 = a5 ^ int64(uint64(b8)>>25)&127*72340172838076673
	ca = (b9 ^ -1) & (b9 + -72340172838076673) & -9187201950435737472
	if ca == 0 {
		goto N
	}
	aU = ca
O:
	bu = bs + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aU)))>>3)+aD)&aV)*56
	cU = *(*int32)(unsafe.Add(a, uint32(bu+-48)))
	if e != cU {
		goto P
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bu+-52)))
	aW = 0
	if e == aW {
		aZ = aW
		goto o
	}
	aX = i
	aY = cV
	bv = e
Q:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bw != bx {
		goto R
	}
	by = 1
	bz = bv + -1
	if bz != 0 {
		aX = aX + by
		aY = aY + by
		bv = bz
		goto Q
	}
	aZ = aW
o:
	if aZ == 0 {
		goto S
	}
P:
	cb = (aU + -1) & aU
	if cb != 0 {
		aU = cb
		goto O
	}
N:
	if a5&(a5<<1)&-9187201950435737472 != 0 {
		goto m
	}
	bA = bt + 8
	aD = (aD + bA) & aV
	bt = bA
	goto M
l:
	goto k
J:
	Fn9705(m, bl, bm)
	a = m.M
	goto l
T:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = a7
	cf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto b
d:
	if F != 0 {
		goto j
	}
	goto a
U:
	Fn9689(m, b+160, i, e, f)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b0 == -1 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	cc = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cd
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
	goto d
V:
	aK = Fn12723(m, 8)
	a = m.M
	if aK == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 88
	*(*int32)(unsafe.Add(a, uint32(aK))) = 19582652
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	if f == a2 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	if F != 0 {
		goto j
	}
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	eD = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	if f == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
W:
	H = b + 128
	aJ = Fn12722(m, 8)
	a = m.M
	if aJ != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dC
	eC = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
S:
	dd = 0
	ew = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ew
	de = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if de == 2 {
		bO = 20504804
		goto Z
	}
	df = 20504800
	bL = b + 160
	dg = 0
	dh = m.G0
	D = dh - 32
	m.G0 = D
	bM = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dg
	bN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bM
	di = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = di
	ex = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ex
	dj = *(*int32)(unsafe.Add(a, _consts[159]))
	if dj != 2 {
		goto aa
	}
	Fn4273(m, bN)
	a = m.M
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bM
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dl == dk {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = D + 32
	bO = 20504804
Z:
	dm = *(*int32)(unsafe.Add(a, uint32(bO)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if a1 == 20193232 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a1+84)))
	if dn&536870912 != 0 {
		goto g
	}
	do = Fn2627(m, a1, 20193232)
	a = m.M
	if do != 0 {
		goto g
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	bP = -1
ab:
	switch bP {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = dr + 88
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dq
	if aH == 0 {
		goto W
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dt = *(*int32)(unsafe.Add(a, _consts[85]))
	if dt == 2 {
		goto ac
	}
	du = 0
	dv = m.G0
	G = dv - 16
	m.G0 = G
	bR = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = du
	bS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 207
	dw = *(*int32)(unsafe.Add(a, _consts[85]))
	if dw != 2 {
		goto ad
	}
	Fn4273(m, bS)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bR
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dy == dx {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = G + 16
ac:
	dz = *(*int32)(unsafe.Add(a, _consts[86]))
	if ds == dz {
		goto F
	}
	aI = b + 128
	bT = 0
	dA = m.G0
	bU = 48
	g = dA - bU
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bT)
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dB)
	Fn11411(m, g+36, g+47)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eB
	m.G0 = g + bU
	goto p
m:
	cW = 0
	eh = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eh
	cX = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if cX == 2 {
		a0 = 20504820
		goto ae
	}
	cY = 20504816
	bB = b + 160
	cZ = 0
	c0 = m.G0
	C = c0 - 32
	m.G0 = C
	bC = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cZ
	bD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bC
	c1 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c1
	ei = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ei
	c2 = *(*int32)(unsafe.Add(a, _consts[161]))
	if c2 != 2 {
		goto af
	}
	Fn4273(m, bD)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bC
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if c4 == c3 {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = C + 32
	a0 = 20504820
ae:
	j = b + 80
	bE = 0
	c5 = m.G0
	c = c5 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	bF = Fn1799(m, as, c6, c+8)
	a = m.M
	if bF < bE {
		goto ag
	}
	if bF == 0 {
		goto ah
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8810(m, c+8, aE)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c7 == 0 {
		goto ai
	}
	ej = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = em
	bG = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bI
	if bI != 0 {
		goto e
	}
	Fn2144(m, aE)
	a = m.M
e:
	m.G0 = c + 96
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dc == 0 {
		goto Y
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	if F != 0 {
		Fn12726(m, i)
		a = m.M
	}
	if f == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
K:
	if 16 < uint32(e) {
		goto ak
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(k)))
	d9 = *(*int64)(unsafe.Add(a, uint32(i)))
	n = d8 ^ d9
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	ea = *(*int64)(unsafe.Add(a, uint32(k)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(i+e+-8)))
	o = ea ^ eb
	v = (n<<(uint(Q)%64) | n&R<<(uint(S)%64) | (n&T<<(uint(U)%64) | n&V<<(uint(W)%64)) | (int64(uint64(n)>>(uint(W)%64))&V | int64(uint64(n)>>(uint(U)%64))&T | (int64(uint64(n)>>(uint(S)%64))&R | int64(uint64(n)>>(uint(Q)%64))))) * (o ^ -1)
	ec = *(*int64)(unsafe.Add(a, uint32(k)+24))
	E = base.I64_rotl(v<<(uint(Q)%64)|v&R<<(uint(S)%64)|(v&T<<(uint(U)%64)|v&V<<(uint(W)%64))|(int64(uint64(v)>>(uint(W)%64))&V|int64(uint64(v)>>(uint(U)%64))&T|(int64(uint64(v)>>(uint(S)%64))&R|int64(uint64(v)>>(uint(Q)%64))))^(ec+a4)^(o<<(uint(Q)%64)|o&R<<(uint(S)%64)|(o&T<<(uint(U)%64)|o&V<<(uint(W)%64))|(int64(uint64(o)>>(uint(W)%64))&V|int64(uint64(o)>>(uint(U)%64))&T|(int64(uint64(o)>>(uint(S)%64))&R|int64(uint64(o)>>(uint(Q)%64)))))*n, int64(23))
	goto n
L:
	bn = i + e
	if !(3 < uint32(e)) {
		d3 = int64(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
		d4 = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
		aL = d4
		aM = d3
		goto f
	}
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(bn+-4))))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	aL = d6
	aM = d5
	goto f
ak:
	b3 = *(*int64)(unsafe.Add(a, uint32(k)))
	bo = i + e + -16
	ed = *(*int64)(unsafe.Add(a, uint32(bo)))
	p = b3 ^ ed
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	q = b4 ^ ee
	w = (p<<(uint(X)%64) | p&Y<<(uint(Z)%64) | (p&aa<<(uint(ab)%64) | p&ac<<(uint(ad)%64)) | (int64(uint64(p)>>(uint(ad)%64))&ac | int64(uint64(p)>>(uint(ab)%64))&aa | (int64(uint64(p)>>(uint(Z)%64))&Y | int64(uint64(p)>>(uint(X)%64))))) * (q ^ -1)
	b5 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	aC = i
	bp = e
	b6 = base.I64_rotl(w<<(uint(X)%64)|w&Y<<(uint(Z)%64)|(w&aa<<(uint(ab)%64)|w&ac<<(uint(ad)%64))|(int64(uint64(w)>>(uint(ad)%64))&ac|int64(uint64(w)>>(uint(ab)%64))&aa|(int64(uint64(w)>>(uint(Z)%64))&Y|int64(uint64(w)>>(uint(X)%64))))^(b5+a4)^(q<<(uint(X)%64)|q&Y<<(uint(Z)%64)|(q&aa<<(uint(ab)%64)|q&ac<<(uint(ad)%64))|(int64(uint64(q)>>(uint(ad)%64))&ac|int64(uint64(q)>>(uint(ab)%64))&aa|(int64(uint64(q)>>(uint(Z)%64))&Y|int64(uint64(q)>>(uint(X)%64)))))*p, int64(23))
al:
	ef = *(*int64)(unsafe.Add(a, uint32(aC)))
	r = b3 ^ ef
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	eg = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	s = b4 ^ eg
	x = (r<<(uint(ae)%64) | r&af<<(uint(ag)%64) | (r&ah<<(uint(ai)%64) | r&aj<<(uint(ak)%64)) | (int64(uint64(r)>>(uint(ak)%64))&aj | int64(uint64(r)>>(uint(ai)%64))&ah | (int64(uint64(r)>>(uint(ag)%64))&af | int64(uint64(r)>>(uint(ae)%64))))) * (s ^ -1)
	b7 = base.I64_rotl(x<<(uint(ae)%64)|x&af<<(uint(ag)%64)|(x&ah<<(uint(ai)%64)|x&aj<<(uint(ak)%64))|(int64(uint64(x)>>(uint(ak)%64))&aj|int64(uint64(x)>>(uint(ai)%64))&ah|(int64(uint64(x)>>(uint(ag)%64))&af|int64(uint64(x)>>(uint(ae)%64))))^(b6+b5)^(s<<(uint(ae)%64)|s&af<<(uint(ag)%64)|(s&ah<<(uint(ai)%64)|s&aj<<(uint(ak)%64))|(int64(uint64(s)>>(uint(ak)%64))&aj|int64(uint64(s)>>(uint(ai)%64))&ah|(int64(uint64(s)>>(uint(ag)%64))&af|int64(uint64(s)>>(uint(ae)%64)))))*r, int64(23))
	bq = 16
	br = bp + -16
	if uint32(bq) < uint32(br) {
		aC = aC + bq
		bp = br
		b6 = b7
		goto al
	}
	E = b7
	goto n
R:
	aZ = bw - bx
	goto o
af:
	Fn8670(m, cY, C+8)
	a = m.M
	goto s
am:
	Fn8570(m, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = db
	er = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = er
	bG = 0
	goto aj
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+88, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto e
ag:
	aF = Fn4125(m)
	a = m.M
	if aF == 0 {
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c9 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c9 == 2 {
		goto ao
	}
	Fn8564(m, c+95)
	a = m.M
ao:
	da = *(*int32)(unsafe.Add(a, _consts[86]))
	if c8 == da {
		goto am
	}
	Fn8565(m, c+56, aF)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	aG = c + 56
	en = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eq
	goto e
an:
	Fn8566(m, c+56)
	a = m.M
	goto ap
aa:
	Fn8670(m, df, D+8)
	a = m.M
	goto q
g:
	dp = Fn1831(m, as, dm)
	a = m.M
	bP = dp
	goto ab
ad:
	Fn11406(m, G+4)
	a = m.M
	goto r
X:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 19765396
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bV)
	goto p
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b2, b, b3, b4, aw, ax, ay, az, aA, ac, n, o, aB, b5, b6 int32
	var b7, ad, aC, A, aD, aE, aF, p, aG, b8, b9, N, ca, cb, aH, aI int32
	var aJ, cc, aK, aL, aM, aN, B, aO, aP, aQ, q, aR, cd, ce, O, cf int32
	var cg, aS, aT, aU, ch, aV, ci, cj, ck, ae, P, cl, cm, aW, Q, af int32
	var aX, cn, ag, co, C, cp, cq, cr, aY, aZ, ah, D, cs, ct, a0, a1 int32
	var a2, r, a3, cu, cv, R, cw, cx, a4, a5, a6, cy, a7, cz, cA, a8 int32
	var a9, ai, aj, ak, ba, bb, cB, al, g, s, bc, E, d, S, e, f int32
	var c, cC, cD, cE, am, x, an, ao, F, cF, cG, bd, be, bf, bg, bh int32
	var t, bi, cH, cI, T, cJ, cK, bj, bk, bl, cL, cM, cN, cO, ap, y int32
	var cP, cQ, bm, U, aq, bn, cR, ar, cS, G, cT, cU, cV, bo, as, bp int32
	var H, cW, cX, bq, br, bs, u, bt, cY, cZ, V, c0, c1, bu, bv, bw int32
	var c2, c3, c4, bx, by, c5, c6, at, W, h, i, j, k, l, c7, bz int32
	var bA, bB, bC, bD, bE, X, I, au, Y, J, Z, bF, bG, bH, c8, c9 int32
	var av, bI, K, bJ, bK, bL, v, bM, da, db, aa, dc, dd, bN, bO, bP int32
	var de, bQ, bR, bS, bT, L, bU, bV, bW, w, bX, df, dg, ab, dh, di int32
	var bY, bZ, b0, dj, b1 int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	z = 0
	b2 = m.G0
	b = b2 - 288
	m.G0 = b
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if b3 != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 == -2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ax = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ay == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aA = 4
	ac = b + 44
	n = b | aA
	o = az
	aB = z
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10267(m, b, b5+8, l2, l3)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 == 0 {
		goto z
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 == 2 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(ad) {
		goto A
	}
	if ad == 0 {
		goto a
	}
	aC = ad
	A = ac
B:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aE == 0 {
		goto C
	}
	aF = aE
	p = aD
D:
	Fn9357(m, p+16)
	a = m.M
	aG = p + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b8 == -1 {
		goto E
	}
	Fn9358(m, aG)
	a = m.M
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 != -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if ca < cb {
		goto G
	}
	Fn8601(m, N)
	a = m.M
e:
	aJ = aF + -1
	if aJ != 0 {
		aF = aJ
		p = p + 72
		goto D
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if cc == 0 {
		goto H
	}
	Fn12725(m, aD)
	a = m.M
H:
	aK = aC + -1
	if aK != 0 {
		aC = aK
		A = A + 24
		goto B
	}
a:
	m.G0 = b + 288
	return
v:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cA == -2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	a9 = 2
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ba == 0 {
		goto n
	}
	bb = 4
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	al = b + 188
	g = b + 144 | bb
	s = cB
	bc = ba << (uint(bb) % 32)
	E = 0
	d = 2
	S = z
	e = z
	f = z
	c = z
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn10267(m, b+144, cD+8, l2, l3)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch cE + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
O:
	if d == 2 {
		goto c
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c3 < c4 {
		goto P
	}
	Fn8601(m, c)
	a = m.M
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c9 == 2 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(av) {
		goto Q
	}
	if av == 0 {
		goto a
	}
	bI = av
	K = al
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bK == 0 {
		goto S
	}
	bL = bK
	v = bJ
T:
	Fn9357(m, v+16)
	a = m.M
	bM = v + 56
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if da == -1 {
		goto U
	}
	Fn9358(m, bM)
	a = m.M
U:
	db = *(*int32)(unsafe.Add(a, uint32(v)))
	if db != -1 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[87]))
	if dc < dd {
		goto W
	}
	Fn8601(m, aa)
	a = m.M
f:
	bP = bL + -1
	if bP != 0 {
		bL = bP
		v = v + 72
		goto T
	}
S:
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if de == 0 {
		goto X
	}
	Fn12725(m, bJ)
	a = m.M
X:
	bQ = bI + -1
	if bQ != 0 {
		bI = bQ
		K = K + 24
		goto R
	}
	goto a
w:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = aw
	goto x
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10353(m, l0, b+40, cz)
	a = m.M
	goto a
z:
	ci = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ci != -1 {
		goto Y
	}
	ae = 0
	P = aB
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl == 2 {
		goto aa
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = cm + 8
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(Q) < 5 {
		goto ab
	}
	af = b + 44
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX != Q {
		ag = aX
		goto ac
	}
	Fn10352(m, b+40)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cn
ac:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = co + ag*24
	dp = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = dp
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
o:
	a7 = o + 16
	if a7 != az+ay<<(uint(aA)%32) {
		o = a7
		aB = P
		goto y
	}
	goto m
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM == 0 {
		goto ad
	}
	aN = aM
	B = aL
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	q = aO
ag:
	Fn9357(m, q+16)
	a = m.M
	aR = q + 56
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd == -1 {
		goto ah
	}
	Fn9358(m, aR)
	a = m.M
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce != -1 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[87]))
	if cf < cg {
		goto aj
	}
	Fn8601(m, O)
	a = m.M
g:
	aU = aQ + -1
	if aU != 0 {
		aQ = aU
		q = q + 72
		goto ag
	}
af:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		goto ak
	}
	Fn12725(m, aO)
	a = m.M
ak:
	aV = aN + -1
	if aV != 0 {
		aN = aV
		B = B + 24
		goto ae
	}
ad:
	Fn12726(m, aL)
	a = m.M
	goto a
F:
	Fn9645(m, p)
	a = m.M
	goto e
G:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto e
	}
	Fn2144(m, N)
	a = m.M
	goto e
ai:
	Fn9645(m, q)
	a = m.M
	goto g
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ae = ck
	P = cj
	goto Z
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == 0 {
		goto al
	}
	a2 = a1
	r = a0
am:
	Fn9357(m, r+16)
	a = m.M
	a3 = r + 56
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cu == -1 {
		goto an
	}
	Fn9358(m, a3)
	a = m.M
an:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv != -1 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	if cw < cx {
		goto ap
	}
	Fn8601(m, R)
	a = m.M
h:
	a6 = a2 + -1
	if a6 != 0 {
		a2 = a6
		r = r + 72
		goto am
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy == 0 {
		goto aq
	}
	Fn12725(m, a0)
	a = m.M
aq:
	goto o
ab:
	if Q != 4 {
		aY = Q
		aZ = ac
		ah = b + 140
		goto ar
	}
	Fn10352(m, b+40)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b+44)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = cq
	aZ = cr
	ah = ac
ar:
	D = aZ + aY*24
	cs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cs
	dq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(D))) = dq
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aW
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	goto o
ao:
	Fn9645(m, r)
	a = m.M
	goto h
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, R)
	a = m.M
	goto h
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a8
	a9 = a8
	goto J
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10353(m, l0, b+184, c8)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	if I == 2 {
		goto au
	}
	switch ai {
	default:
	case 1:
		goto av
	case 2:
		bG = J
		goto p
	}
q:
	if I&1 == 0 {
		goto aw
	}
	if ak != 0 {
		bH = aj
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	bH = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bH + Y
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto c
l:
	bF = bc + -16
	if bF != 0 {
		s = s + 16
		bc = bF
		E = X
		d = I
		S = au
		e = Y
		f = J
		c = Z
		goto K
	}
	goto at
r:
	Fn9637(m, b+144)
	a = m.M
	X = bz
	I = bA
	au = bB
	Y = bC
	J = bD
	Z = bE
	goto l
b:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c7 < 1 {
		X = E
		I = h
		au = i
		Y = j
		J = k
		Z = l
		goto l
	}
	bz = E
	bA = h
	bB = i
	bC = j
	bD = k
	bE = l
	goto r
d:
	h = am
	i = F
	j = F
	k = ao
	l = x
	goto b
s:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c5 < c6 {
		goto ay
	}
	Fn8601(m, x)
	a = m.M
	h = d
	i = F
	j = e
	k = f
	l = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto O
N:
	bz = base.B2i32(d == 2) | E
	bA = d
	bB = S
	bC = e
	bD = f
	bE = c
	goto r
M:
	if d == 2 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bg == 0 {
		goto aB
	}
	bh = bg
	t = bf
aC:
	Fn9357(m, t+16)
	a = m.M
	bi = t + 56
	cH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cH == -1 {
		goto aD
	}
	Fn9358(m, bi)
	a = m.M
aD:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if cI != -1 {
		goto aE
	}
	T = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[87]))
	if cJ < cK {
		goto aF
	}
	Fn8601(m, T)
	a = m.M
i:
	bl = bh + -1
	if bl != 0 {
		bh = bl
		t = t + 72
		goto aC
	}
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL == 0 {
		goto aG
	}
	Fn12725(m, bf)
	a = m.M
aG:
	X = E
	I = d
	au = S
	Y = e
	J = f
	Z = c
	goto l
L:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if an != 2 {
		goto aH
	}
	if am == 0 {
		goto az
	}
aH:
	if an == 255 {
		goto aI
	}
	ao = an
aJ:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if am&d == 0 {
		goto t
	}
	if e == F {
		goto t
	}
	if uint32(e) < uint32(F) {
		goto u
	}
	goto s
aI:
	ao = 0
	goto aJ
u:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[87]))
	if cF < cG {
		goto aK
	}
	Fn8601(m, c)
	a = m.M
	goto d
t:
	if uint32(ao) <= uint32(f&255) {
		goto s
	}
	goto u
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cM != -1 {
		goto aL
	}
	ap = 0
	y = S
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cP == 2 {
		goto aN
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = cQ + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(U) < 5 {
		goto aO
	}
	aq = b + 188
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != U {
		ar = bn
		goto aP
	}
	Fn10352(m, b+184)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cR
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G = cS + ar*24
	dw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dw
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aE:
	Fn9645(m, t)
	a = m.M
	goto i
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto i
	}
	Fn2144(m, T)
	a = m.M
	goto i
aL:
	cN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cO = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ap = cO
	y = cN
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br == 0 {
		goto aQ
	}
	bs = br
	u = bq
aR:
	Fn9357(m, u+16)
	a = m.M
	bt = u + 56
	cY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cY == -1 {
		goto aS
	}
	Fn9358(m, bt)
	a = m.M
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ != -1 {
		goto aT
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c0 < c1 {
		goto aU
	}
	Fn8601(m, V)
	a = m.M
j:
	bw = bs + -1
	if bw != 0 {
		bs = bw
		u = u + 72
		goto aR
	}
aQ:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c2 == 0 {
		goto aV
	}
	Fn12725(m, bq)
	a = m.M
aV:
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aO:
	if U != 4 {
		bo = U
		as = b + 284
		bp = al
		goto aW
	}
	Fn10352(m, b+184)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bo = cU
	as = al
	bp = cV
aW:
	H = bp + bo*24
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cW
	dx = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dx
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cX + 1
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aT:
	Fn9645(m, u)
	a = m.M
	goto j
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto j
	}
	Fn2144(m, V)
	a = m.M
	goto j
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
ay:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		h = d
		i = at
		j = e
		k = f
		l = c
		goto b
	}
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		h = d
		i = W
		j = e
		k = f
		l = c
		goto b
	}
	Fn2144(m, x)
	a = m.M
	h = d
	i = W
	j = e
	k = f
	l = c
	goto b
au:
	if X&1 != 0 {
		goto as
	}
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bG)
	goto q
av:
	if J&255 != 0 {
		goto q
	}
	bG = 0
	goto p
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bS = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if bS == 0 {
		goto aX
	}
	bT = bS
	L = bR
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bV == 0 {
		goto aZ
	}
	bW = bV
	w = bU
a0:
	Fn9357(m, w+16)
	a = m.M
	bX = w + 56
	df = *(*int32)(unsafe.Add(a, uint32(bX)))
	if df == -1 {
		goto a1
	}
	Fn9358(m, bX)
	a = m.M
a1:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if dg != -1 {
		goto a2
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[87]))
	if dh < di {
		goto a3
	}
	Fn8601(m, ab)
	a = m.M
k:
	b0 = bW + -1
	if b0 != 0 {
		bW = b0
		w = w + 72
		goto a0
	}
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if dj == 0 {
		goto a4
	}
	Fn12725(m, bU)
	a = m.M
a4:
	b1 = bT + -1
	if b1 != 0 {
		bT = b1
		L = L + 24
		goto aY
	}
aX:
	Fn12726(m, bR)
	a = m.M
	goto a
V:
	Fn9645(m, v)
	a = m.M
	goto f
W:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto f
	}
	Fn2144(m, aa)
	a = m.M
	goto f
a2:
	Fn9645(m, w)
	a = m.M
	goto k
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto k
	}
	Fn2144(m, ab)
	a = m.M
	goto k
}
func Fn10496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b2, b, b3, b4, aw, ax, ay, az, aA, ac, n, o, aB, b5, b6 int32
	var b7, ad, aC, A, aD, aE, aF, p, aG, b8, b9, N, ca, cb, aH, aI int32
	var aJ, cc, aK, aL, aM, aN, B, aO, aP, aQ, q, aR, cd, ce, O, cf int32
	var cg, aS, aT, aU, ch, aV, ci, cj, ck, ae, P, cl, cm, aW, Q, af int32
	var aX, cn, ag, co, C, cp, cq, cr, aY, aZ, ah, D, cs, ct, a0, a1 int32
	var a2, r, a3, cu, cv, R, cw, cx, a4, a5, a6, cy, a7, cz, a8, a9 int32
	var ai, aj, ak, ba, bb, cA, al, g, s, bc, E, d, S, e, f, c int32
	var cB, cC, cD, am, x, an, ao, F, cE, cF, bd, be, bf, bg, bh, t int32
	var bi, cG, cH, T, cI, cJ, bj, bk, bl, cK, cL, cM, cN, ap, y, cO int32
	var cP, bm, U, aq, bn, cQ, ar, cR, G, cS, cT, cU, bo, as, bp, H int32
	var cV, cW, bq, br, bs, u, bt, cX, cY, V, cZ, c0, bu, bv, bw, c1 int32
	var c2, c3, bx, by, c4, c5, at, W, h, i, j, k, l, c6, bz, bA int32
	var bB, bC, bD, bE, X, I, au, Y, J, Z, bF, bG, bH, c7, av, bI int32
	var K, bJ, bK, bL, v, bM, c8, c9, aa, da, db, bN, bO, bP, dc, bQ int32
	var bR, bS, bT, L, bU, bV, bW, w, bX, dd, de, ab, df, dg, bY, bZ int32
	var b0, dh, b1 int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	z = 0
	b2 = m.G0
	b = b2 - 288
	m.G0 = b
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if b3 != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 == -2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ax = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ay == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aA = 4
	ac = b + 44
	n = b | aA
	o = az
	aB = z
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10249(m, b, b5+8, l2, l3)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 == 0 {
		goto z
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 == 2 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(ad) {
		goto A
	}
	if ad == 0 {
		goto a
	}
	aC = ad
	A = ac
B:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aE == 0 {
		goto C
	}
	aF = aE
	p = aD
D:
	Fn9357(m, p+16)
	a = m.M
	aG = p + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b8 == -1 {
		goto E
	}
	Fn9358(m, aG)
	a = m.M
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 != -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if ca < cb {
		goto G
	}
	Fn8601(m, N)
	a = m.M
e:
	aJ = aF + -1
	if aJ != 0 {
		aF = aJ
		p = p + 72
		goto D
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if cc == 0 {
		goto H
	}
	Fn12725(m, aD)
	a = m.M
H:
	aK = aC + -1
	if aK != 0 {
		aC = aK
		A = A + 24
		goto B
	}
a:
	m.G0 = b + 288
	return
v:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz == -2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	a9 = 2
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ba == 0 {
		goto n
	}
	bb = 4
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	al = b + 188
	g = b + 144 | bb
	s = cA
	bc = ba << (uint(bb) % 32)
	E = 0
	d = 2
	S = z
	e = z
	f = z
	c = z
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn10249(m, b+144, cC+8, l2, l3)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch cD + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
O:
	if d == 2 {
		goto c
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c2 < c3 {
		goto P
	}
	Fn8601(m, c)
	a = m.M
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c7 == 2 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(av) {
		goto Q
	}
	if av == 0 {
		goto a
	}
	bI = av
	K = al
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bK == 0 {
		goto S
	}
	bL = bK
	v = bJ
T:
	Fn9357(m, v+16)
	a = m.M
	bM = v + 56
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if c8 == -1 {
		goto U
	}
	Fn9358(m, bM)
	a = m.M
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c9 != -1 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+4)))
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[87]))
	if da < db {
		goto W
	}
	Fn8601(m, aa)
	a = m.M
f:
	bP = bL + -1
	if bP != 0 {
		bL = bP
		v = v + 72
		goto T
	}
S:
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if dc == 0 {
		goto X
	}
	Fn12725(m, bJ)
	a = m.M
X:
	bQ = bI + -1
	if bQ != 0 {
		bI = bQ
		K = K + 24
		goto R
	}
	goto a
w:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = aw
	goto x
m:
	Fn10565(m, l0, b+40, l2)
	a = m.M
	goto a
z:
	ci = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ci != -1 {
		goto Y
	}
	ae = 0
	P = aB
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl == 2 {
		goto aa
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = cm + 8
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(Q) < 5 {
		goto ab
	}
	af = b + 44
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX != Q {
		ag = aX
		goto ac
	}
	Fn10352(m, b+40)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cn
ac:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = co + ag*24
	dn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = dn
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
o:
	a7 = o + 16
	if a7 != az+ay<<(uint(aA)%32) {
		o = a7
		aB = P
		goto y
	}
	goto m
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM == 0 {
		goto ad
	}
	aN = aM
	B = aL
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	q = aO
ag:
	Fn9357(m, q+16)
	a = m.M
	aR = q + 56
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd == -1 {
		goto ah
	}
	Fn9358(m, aR)
	a = m.M
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce != -1 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[87]))
	if cf < cg {
		goto aj
	}
	Fn8601(m, O)
	a = m.M
g:
	aU = aQ + -1
	if aU != 0 {
		aQ = aU
		q = q + 72
		goto ag
	}
af:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		goto ak
	}
	Fn12725(m, aO)
	a = m.M
ak:
	aV = aN + -1
	if aV != 0 {
		aN = aV
		B = B + 24
		goto ae
	}
ad:
	Fn12726(m, aL)
	a = m.M
	goto a
F:
	Fn9645(m, p)
	a = m.M
	goto e
G:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto e
	}
	Fn2144(m, N)
	a = m.M
	goto e
ai:
	Fn9645(m, q)
	a = m.M
	goto g
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ae = ck
	P = cj
	goto Z
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == 0 {
		goto al
	}
	a2 = a1
	r = a0
am:
	Fn9357(m, r+16)
	a = m.M
	a3 = r + 56
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cu == -1 {
		goto an
	}
	Fn9358(m, a3)
	a = m.M
an:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv != -1 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	if cw < cx {
		goto ap
	}
	Fn8601(m, R)
	a = m.M
h:
	a6 = a2 + -1
	if a6 != 0 {
		a2 = a6
		r = r + 72
		goto am
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy == 0 {
		goto aq
	}
	Fn12725(m, a0)
	a = m.M
aq:
	goto o
ab:
	if Q != 4 {
		aY = Q
		aZ = ac
		ah = b + 140
		goto ar
	}
	Fn10352(m, b+40)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b+44)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = cq
	aZ = cr
	ah = ac
ar:
	D = aZ + aY*24
	cs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cs
	do = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(D))) = do
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aW
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	goto o
ao:
	Fn9645(m, r)
	a = m.M
	goto h
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, R)
	a = m.M
	goto h
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a8
	a9 = a8
	goto J
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
n:
	Fn10565(m, l0, b+184, l2)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	if I == 2 {
		goto au
	}
	switch ai {
	default:
	case 1:
		goto av
	case 2:
		bG = J
		goto p
	}
q:
	if I&1 == 0 {
		goto aw
	}
	if ak != 0 {
		bH = aj
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	bH = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bH + Y
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto c
l:
	bF = bc + -16
	if bF != 0 {
		s = s + 16
		bc = bF
		E = X
		d = I
		S = au
		e = Y
		f = J
		c = Z
		goto K
	}
	goto at
r:
	Fn9637(m, b+144)
	a = m.M
	X = bz
	I = bA
	au = bB
	Y = bC
	J = bD
	Z = bE
	goto l
b:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c6 < 1 {
		X = E
		I = h
		au = i
		Y = j
		J = k
		Z = l
		goto l
	}
	bz = E
	bA = h
	bB = i
	bC = j
	bD = k
	bE = l
	goto r
d:
	h = am
	i = F
	j = F
	k = ao
	l = x
	goto b
s:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c4 < c5 {
		goto ay
	}
	Fn8601(m, x)
	a = m.M
	h = d
	i = F
	j = e
	k = f
	l = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto O
N:
	bz = base.B2i32(d == 2) | E
	bA = d
	bB = S
	bC = e
	bD = f
	bE = c
	goto r
M:
	if d == 2 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bg == 0 {
		goto aB
	}
	bh = bg
	t = bf
aC:
	Fn9357(m, t+16)
	a = m.M
	bi = t + 56
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG == -1 {
		goto aD
	}
	Fn9358(m, bi)
	a = m.M
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if cH != -1 {
		goto aE
	}
	T = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[87]))
	if cI < cJ {
		goto aF
	}
	Fn8601(m, T)
	a = m.M
i:
	bl = bh + -1
	if bl != 0 {
		bh = bl
		t = t + 72
		goto aC
	}
aB:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if cK == 0 {
		goto aG
	}
	Fn12725(m, bf)
	a = m.M
aG:
	X = E
	I = d
	au = S
	Y = e
	J = f
	Z = c
	goto l
L:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if an != 2 {
		goto aH
	}
	if am == 0 {
		goto az
	}
aH:
	if an == 255 {
		goto aI
	}
	ao = an
aJ:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if am&d == 0 {
		goto t
	}
	if e == F {
		goto t
	}
	if uint32(e) < uint32(F) {
		goto u
	}
	goto s
aI:
	ao = 0
	goto aJ
u:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[87]))
	if cE < cF {
		goto aK
	}
	Fn8601(m, c)
	a = m.M
	goto d
t:
	if uint32(ao) <= uint32(f&255) {
		goto s
	}
	goto u
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cL != -1 {
		goto aL
	}
	ap = 0
	y = S
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cO == 2 {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = cP + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(U) < 5 {
		goto aO
	}
	aq = b + 188
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != U {
		ar = bn
		goto aP
	}
	Fn10352(m, b+184)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cQ
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G = cR + ar*24
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(G))) = du
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aE:
	Fn9645(m, t)
	a = m.M
	goto i
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto i
	}
	Fn2144(m, T)
	a = m.M
	goto i
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ap = cN
	y = cM
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br == 0 {
		goto aQ
	}
	bs = br
	u = bq
aR:
	Fn9357(m, u+16)
	a = m.M
	bt = u + 56
	cX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cX == -1 {
		goto aS
	}
	Fn9358(m, bt)
	a = m.M
aS:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if cY != -1 {
		goto aT
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if cZ < c0 {
		goto aU
	}
	Fn8601(m, V)
	a = m.M
j:
	bw = bs + -1
	if bw != 0 {
		bs = bw
		u = u + 72
		goto aR
	}
aQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 == 0 {
		goto aV
	}
	Fn12725(m, bq)
	a = m.M
aV:
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aO:
	if U != 4 {
		bo = U
		as = b + 284
		bp = al
		goto aW
	}
	Fn10352(m, b+184)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bo = cT
	as = al
	bp = cU
aW:
	H = bp + bo*24
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cV
	dv = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dv
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cW + 1
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aT:
	Fn9645(m, u)
	a = m.M
	goto j
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto j
	}
	Fn2144(m, V)
	a = m.M
	goto j
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
ay:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		h = d
		i = at
		j = e
		k = f
		l = c
		goto b
	}
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		h = d
		i = W
		j = e
		k = f
		l = c
		goto b
	}
	Fn2144(m, x)
	a = m.M
	h = d
	i = W
	j = e
	k = f
	l = c
	goto b
au:
	if X&1 != 0 {
		goto as
	}
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bG)
	goto q
av:
	if J&255 != 0 {
		goto q
	}
	bG = 0
	goto p
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bS = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if bS == 0 {
		goto aX
	}
	bT = bS
	L = bR
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bV == 0 {
		goto aZ
	}
	bW = bV
	w = bU
a0:
	Fn9357(m, w+16)
	a = m.M
	bX = w + 56
	dd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dd == -1 {
		goto a1
	}
	Fn9358(m, bX)
	a = m.M
a1:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if de != -1 {
		goto a2
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[87]))
	if df < dg {
		goto a3
	}
	Fn8601(m, ab)
	a = m.M
k:
	b0 = bW + -1
	if b0 != 0 {
		bW = b0
		w = w + 72
		goto a0
	}
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if dh == 0 {
		goto a4
	}
	Fn12725(m, bU)
	a = m.M
a4:
	b1 = bT + -1
	if b1 != 0 {
		bT = b1
		L = L + 24
		goto aY
	}
aX:
	Fn12726(m, bR)
	a = m.M
	goto a
V:
	Fn9645(m, v)
	a = m.M
	goto f
W:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto f
	}
	Fn2144(m, aa)
	a = m.M
	goto f
a2:
	Fn9645(m, w)
	a = m.M
	goto k
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto k
	}
	Fn2144(m, ab)
	a = m.M
	goto k
}
func Fn10563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, J, K, au, o, p, av, aw, j, ax, L, q, B, N, O int32
	var C, r, D, i, ay, s, E, az, aA, t, aB, P, k, F, aC, u int32
	var v, aD, aE, Q, f, R, S, T, U, V, G, W, aF, X, aG, w int32
	var Y, Z, aa, ab, aH, x, ac, aI, aJ, ad, H, aK, aL, ae, aM, aN int32
	var aO, l, af, ag, aP, aQ, aR, n, d, aS, c, aT, aU, g, aV, ah int32
	var ai, aW, y, aX, z, aY, aZ, a0, A, aj, ak, al, am, a1, an, a2 int32
	var e int32
	var h, ao, ap, I, aq, a3, a4, a5, a6, a7, a8, a9, ba, ar, bb, bc int64
	var bd, be, as, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn float64
	_ = ax
	at = m.G0
	b = at - 80
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < 0 {
		goto i
	}
	K = 3
j:
	switch K {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741824 <= ab {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ab + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
a:
	m.G0 = b + 80
	return
s:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
u:
	Fn8544(m, 19763332)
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
	Fn8544(m, 19763332)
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
y:
	n = aa
z:
	d = b + 8
	aS = m.G0
	c = aS - 96
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	g = Fn3049(m, aT, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	Fn10563(m, c+8, n+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 1 {
		goto B
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai == 0 {
		goto f
	}
b:
	m.G0 = c + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 != 0 {
		goto C
	}
	an = n + 32
	if an == aa+Z<<5 {
		goto e
	}
	n = an
	goto z
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(af)+16))
	Fn11358(m, b+8, ag, ag+aP<<4, 19761192)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ != 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if -1 < H {
		goto D
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aL, 16907809)
	a = m.M
	l = aK
d:
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto a
m:
	Fn8835(m, b+8, l1)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto a
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aH != 0 {
		goto E
	}
	x = 20150632
F:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
q:
	aC = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	if v == aC {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163]))) = aE + -1
	Fn2197(m, v)
	a = m.M
	f = v
I:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	G = f + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = G
	W = f + -4
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aF&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = R
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = R
	X = S + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = G
	w = f
J:
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	goto y
n:
	bn = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ay = 0
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	E = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	if E == ay {
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165]))) = aA + -1
	k = E
g:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = bn
	F = k
L:
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto a
l:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1029 < uint64(h+5) {
		goto M
	}
	i = base.I32_wrap_i64(h)<<4 + 20252432
c:
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
i:
	K = J ^ -2147483648
	goto j
M:
	if 2147483646 < uint64(h+1073741823) {
		goto N
	}
	au = 0
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if p == au {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = aw + -1
	Fn2197(m, p)
	a = m.M
	q = p
P:
	B = base.I32_wrap_i64(h)
	N = B >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = B ^ N - N
	O = 8
	*(*int32)(unsafe.Add(a, uint32(q+O))) = int32(uint32(B)>>30)&2 | O
	i = q
	goto c
N:
	ao = h >> 63
	ap = h ^ ao - ao
	if uint64(ap) < 1152921504606846976 {
		goto Q
	}
	C = 3
R:
	r = Fn1646(m, C)
	a = m.M
	if r != 0 {
		goto S
	}
	i = 0
	goto c
O:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		ax = Fn4137(m)
		a = m.M
		i = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = L + 1
T:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	q = j
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = C<<3 | base.I32_wrap_i64(int64(uint64(h)>>62))&2
	D = r + 12
	I = ap
U:
	*(*int32)(unsafe.Add(a, uint32(D))) = base.I32_wrap_i64(I) & 1073741823
	aq = int64(uint64(I) >> 30)
	if aq != 0 {
		D = D + 4
		I = aq
		goto U
	}
	i = r
	goto c
Q:
	C = 2
	goto R
K:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		aB = Fn4137(m)
		a = m.M
		F = aB
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20182860
	P = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < P {
		k = t
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = P + 1
	k = t
	goto g
H:
	Q = Fn4220(m, 20190240)
	a = m.M
	if Q != 0 {
		f = Q
		goto I
	}
	Fn1777(m, 20193444)
	a = m.M
	w = 0
	goto J
E:
	x = 20150616
	goto F
D:
	if ad != 0 {
		ae = 0
		aM = Fn3050(m, ad, H, 1, ae, ae)
		a = m.M
		l = aM
		goto d
	}
	if H == 0 {
		l = 20275416
		goto d
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aO, 16907861)
	a = m.M
	l = aN
	goto d
C:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759560
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 48
	as = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(as)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(as)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19761208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8570(m, z)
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
f:
	Fn2144(m, g)
	a = m.M
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = Fn1807(m, aW, g, y)
	a = m.M
	if -1 < aX {
		ar = 0
		goto W
	}
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if aZ == 2 {
		goto Y
	}
	Fn8564(m, c+95)
	a = m.M
Y:
	a0 = *(*int32)(unsafe.Add(a, _consts[86]))
	if aY == a0 {
		goto V
	}
	Fn8565(m, c+56, z)
	a = m.M
Z:
	A = c + 56
	a7 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
	ar = 1
W:
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto b
	}
	goto f
X:
	Fn8566(m, c+56)
	a = m.M
	goto Z
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ch, b, ci, cj, G, ck, ah, c, aR, aS, cl, cm, P, cn, Q, R int32
	var ai, aT, x, aU, co, aj, ak, al, am, aV, an, aW, aX, cp, aY, cq int32
	var o, cr, aZ, cs, ct, g, a0, a1, cu, a2, cv, a3, cw, a4, cx, a5 int32
	var cy, cz, a6, cA, a7, cB, cC, a8, S, cD, cE, cF, cG, B, a9, ba int32
	var cH, cI, cJ, cK, T, bb, cL, bc, f, cM, cN, bd, C, U, be, cO int32
	var cP, q, ao, cQ, cR, bf, cS, cT, cU, bg, cV, cW, cX, cY, H, h int32
	var bh, cZ, l, c0, n, c1, bi, c2, c3, c4, bj, bk, c5, c6, ap, c7 int32
	var aq, bl, I, bm, bn, c8, c9, da, db, dc, dd, de, df, dg, bo, dh int32
	var p, bp, ar, di, bq, as, at, dj, V, dk, br, dl, J, bs, bt, K int32
	var W, bu, bv, bw, au, bx, dm, dn, by, bz, do, L, dp, dq, dr, ds int32
	var dt, r, X, bA, bB, bC, bD, av, bE, aw, bF, ax, bG, bH, Y, ay int32
	var du, dv, dw, s, dx, dy, dz, dA, bI, dB, D, bJ, dC, bK, bL, bM int32
	var bN, bO, dD, dE, i, az, d, bP, bQ, dF, dG, Z, dH, aa, ab, aA int32
	var bR, y, bS, dI, aB, aC, aD, aE, bT, aF, bU, bV, dJ, j, aG, e int32
	var bW, bX, dK, dL, ac, dM, ad, ae, aH, bY, z, bZ, dN, aI, aJ, aK int32
	var aL, b0, aM, b1, b2, dO, t, A, af, dP, E, aN, b3, dQ, N, dR int32
	var b4, b5, dS, F, aO, b6, dT, dU, dV, b7, b8, dW, dX, u, v, w int32
	var dY, dZ, ag, k, d0, O, b9, ca, d1, aP, cb, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, cc, cd, ce, cf, ep, eq, er, es, et, eu, ev, ew int64
	var aQ, cg, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO int64
	var eP, eQ, eR float64
	_, _, _, _, _ = cp, dJ, dO, d2, d3
	ch = m.G0
	b = ch - 160
	m.G0 = b
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&16 != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, _consts[167]))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = G + 1
	if G == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, 20225472)
	a = m.M
g:
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19582843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = 19582834
	cq = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 159
	if cq != 2 {
		goto J
	}
	a6 = 20539236
K:
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = Fn862(m, cA, l1)
	a = m.M
	if a7 != 0 {
		goto L
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = cC + 88
	S = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cB
	if S == 0 {
		goto M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cE = *(*int32)(unsafe.Add(a, _consts[85]))
	if cE == 2 {
		goto N
	}
	cF = 0
	cG = m.G0
	B = cG - 16
	m.G0 = B
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cF
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b + 159
	cH = *(*int32)(unsafe.Add(a, _consts[85]))
	if cH != 2 {
		goto O
	}
	Fn4273(m, ba)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a9
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cJ == cI {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = B + 16
N:
	cK = *(*int32)(unsafe.Add(a, _consts[86]))
	if cD == cK {
		goto P
	}
	T = b + 88
	bb = 0
	cL = m.G0
	bc = 48
	f = cL - bc
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bb)
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cM)
	Fn11411(m, f+36, f+47)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = ek
	m.G0 = f + bc
	el = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
Q:
	et = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	cO = 0
	cP = m.G0
	q = cP - 16
	m.G0 = q
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	if cO < ao {
		goto R
	}
	if ao == -1 {
		goto S
	}
	cQ = Fn4712(m)
	a = m.M
	cR = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if cQ == cR {
		goto T
	}
	if bf&255 == 3 {
		goto U
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+14)) = uint8(cS)
	Fn11401(m, q+14)
	a = m.M
U:
	cT = Fn4710(m)
	a = m.M
	if cT != 0 {
		goto V
	}
W:
	cY = Fn11403(m)
	a = m.M
	H = cY
i:
	m.G0 = q + 16
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
X:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cZ == 3 {
		goto Y
	}
	l = b + 40
	c0 = m.G0
	n = c0 - 16
	m.G0 = n
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bi)
	if c1 != bi {
		goto p
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = c2
	c4 = Fn4272(m)
	a = m.M
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bj)
	if bj == bk {
		goto Z
	}
	Fn4273(m, c4)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = c3
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if c6 == c5 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if aQ == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = aQ
	ap = *(*int32)(unsafe.Add(a, _consts[170]))
	if 2 < uint32(ap) {
		goto ab
	}
	c7 = Fn11390(m, ap)
	a = m.M
	I = c7
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bm + -1
	cg = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bm != 1 {
		goto ad
	}
	Fn11391(m, I)
	a = m.M
ad:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cg
	if aQ == cg {
		goto ae
	}
aa:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bn)
	c8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bn
	c9 = Fn4272(m)
	a = m.M
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if da == 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	Fn11404(m, b+68, n+8)
	a = m.M
af:
	Fn4273(m, c9)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = c8
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dc == db {
		goto ag
	}
	Fn8563(m)
	a = m.M
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if dd != 1 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if de != 0 {
		goto q
	}
	m.G0 = n + 16
	bo = b + 64
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(bo)))
	p = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
ai:
	ar = 0
	if p == ar {
		r = ar
		goto a
	}
	if h == 0 {
		r = ar
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(di+84)))
	if bq&67108864 == 0 {
		goto aj
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = Fn3721(m, at, 2)
	a = m.M
	if dj == as {
		goto ak
	}
	V = at + 88
	dk = *(*int32)(unsafe.Add(a, uint32(V)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	dl = *(*int32)(unsafe.Add(a, _consts[76]))
	J = Fn3052(m, 16924155)
	a = m.M
	if J == br {
		goto j
	}
	Fn4107(m, at, dl, J)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto j
	}
	Fn2144(m, J)
	a = m.M
j:
	K = 0
	Fn4119(m, 16924106, K)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dk
	if W == K {
		r = K
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		r = K
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	if bv != 0 {
		r = K
		goto a
	}
	Fn2144(m, W)
	a = m.M
	X = 0
k:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto r
	}
	Fn2144(m, p)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	if X != 0 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, _consts[57]))
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
am:
	aw = *(*int32)(unsafe.Add(a, _consts[171]))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
an:
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	bH = b + 80
	Y = b + 40
	ay = b + 8
	du = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = Fn2567(m, 3)
	a = m.M
	if s == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = du
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dv
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if dx == 3 {
		goto aq
	}
	dy = Fn8991(m, Y)
	a = m.M
	bI = dy
ar:
	dB = *(*int32)(unsafe.Add(a, uint32(bI)))
	D = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ + 1
as:
	dC = Fn4118(m, D, s)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto t
	}
	Fn2144(m, D)
	a = m.M
t:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(bH)+1)) = uint8(base.B2i32(dC != bM))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto u
	}
	Fn2144(m, s)
	a = m.M
u:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if dD != 0 {
		goto at
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if dE != 0 {
		goto au
	}
b:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	dW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = dX
	v = 1
	w = dW
c:
	if H == 2 {
		goto av
	}
	dY = 0
	dZ = m.G0
	ag = dZ - 16
	m.G0 = ag
	k = *(*int32)(unsafe.Add(a, _consts[172]))
	if k == dY {
		goto aw
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != d0 {
		goto ax
	}
	O = k + 100
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	Fn4760(m, k)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = d1 + -1
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	*(*int32)(unsafe.Add(a, _consts[44])) = aP
	Fn4763(m, k, 1, aP)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if k != cb+114856 {
		goto az
	}
	base.MemoryCopy(m, k, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(cb+3700))) = k
l:
	m.G0 = ag + 16
av:
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	eM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eO
m:
	m.G0 = b + 160
	return
I:
	ck = Fn10183(m, l1)
	a = m.M
	if ck == 0 {
		goto g
	}
	ah = Fn12723(m, 72)
	a = m.M
	if ah == 0 {
		goto aA
	}
	c = b + 40
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR < 0 {
		goto aB
	}
	aS = 3
aC:
	switch aS {
	default:
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	aX = b + 80
	Fn10560(m, aX, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	cp = 0
	d6 = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	base.MemoryCopy(m, ah, aX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
aA:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	goto d
v:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8633(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8633(m, 4, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
	if aW < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	goto d
aI:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
	if 0 <= aV {
		goto aK
	}
	goto v
aH:
	aT = -1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if co != aT {
		goto aN
	}
	ak = aU
	al = aT
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	eP = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = eP
	goto d
aF:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 0 {
		goto aO
	}
	ai = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto d
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d5
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cl)
	goto d
aB:
	aS = aR ^ -2147483648
	goto aC
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = P << 2
	R = Fn12722(m, Q)
	a = m.M
	if R == 0 {
		goto aM
	}
	if Q == 0 {
		ai = R
		goto x
	}
	base.MemoryCopy(m, R, cn, Q)
	ai = R
	goto x
aN:
	if x == 0 {
		ak = 1
		al = 0
		goto w
	}
	aj = Fn12722(m, x)
	a = m.M
	if aj == 0 {
		goto aL
	}
	if x == 0 {
		goto aP
	}
	base.MemoryCopy(m, aj, aU, x)
aP:
	ak = aj
	al = x
	goto w
aQ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	goto m
M:
	bd = 8
	C = b + bd
	U = Fn12722(m, bd)
	a = m.M
	if U != 0 {
		goto aS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cf
	ep = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ce
	eq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cd
	er = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cc
	es = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = es
	cN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cN
	goto m
J:
	o = b + 80
	cr = 20539232
	aZ = b + 40
	cs = 0
	ct = m.G0
	g = ct - 64
	m.G0 = g
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cs
	a1 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	eb = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eb
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cu
	a2 = 20539236
	cv = *(*int32)(unsafe.Add(a, _consts[168]))
	if cv != 2 {
		goto aU
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a2
	Fn4273(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = a0
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cw == a3 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = g + 64
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != 0 {
		goto aT
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = cz
	goto K
aU:
	Fn9145(m, g+24, cr, g)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if ec == 1 {
		ed = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = ed
		ee = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ee
		ef = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = eg
		*(*int32)(unsafe.Add(a, uint32(o))) = 1
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	cx = *(*int32)(unsafe.Add(a, _consts[178]))
	if cx != 0 {
		goto aV
	}
	a5 = a4
aW:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a5
	goto n
aV:
	a5 = a2
	goto aW
O:
	Fn11406(m, B+4)
	a = m.M
	goto o
aS:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(U))) = 19765396
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(be)
	goto Q
V:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if bf&255 == 3 {
		goto W
	}
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(cW)
	Fn11402(m, q+15)
	a = m.M
	cX = Fn11403(m)
	a = m.M
	H = cX
	goto i
S:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, q, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ao + 1
	bg = 2
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cV == cU {
		H = bg
		goto i
	}
	Fn8563(m)
	a = m.M
	H = bg
	goto i
Y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if df != 1 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dg != 0 {
		goto y
	}
	bo = b + 64
	goto ah
q:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto z
ab:
	aq = ap + -8
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl + 1
	if bl <= -1 {
		goto z
	}
	I = aq
	goto ac
a:
	X = r
	goto k
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(p+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if do&64 != 0 {
		goto aX
	}
	L = p
aY:
	dp = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+84)))
	if -1 < dq {
		goto h
	}
	if -1 < bq {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if dr&1073741824 == 0 {
		goto h
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if ds&64 == 0 {
		goto h
	}
	dt = Fn2627(m, L, h)
	a = m.M
	X = dt
	goto k
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bw < 1 {
		r = as
		goto a
	}
	au = h + 16
	bx = bw
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	dn = Fn4118(m, p, dm)
	a = m.M
	if dn != 0 {
		goto a0
	}
	by = bx + -1
	if by == 0 {
		r = as
		goto a
	}
	au = au + 4
	bx = by
	goto aZ
a0:
	X = 1
	goto k
h:
	r = base.B2i32(L == h)
	goto a
aX:
	L = bz
	goto aY
at:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dS == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto a1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b6 == 0 {
		goto a2
	}
	m.T0[b6].(func(*base.Module, int32))(m, aO)
	a = m.M
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dT == 0 {
		goto b
	}
	Fn12726(m, aO)
	a = m.M
	goto b
A:
	A = 1
	af = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dP == af {
		u = t
		v = af
		w = A
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		goto a3
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b3 == 0 {
		goto a4
	}
	m.T0[b3].(func(*base.Module, int32))(m, aN)
	a = m.M
a4:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dQ == 0 {
		u = t
		v = af
		w = A
		goto c
	}
	Fn12726(m, aN)
	a = m.M
	u = t
	v = af
	w = A
	goto c
au:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = Fn12723(m, 72)
	a = m.M
	if aG == 0 {
		goto aQ
	}
	e = b + 8
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if bW < 0 {
		goto a5
	}
	bX = 3
a6:
	switch bX {
	default:
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
e:
	b2 = b + 80
	Fn10560(m, b2, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	dO = 0
	eE = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	base.MemoryCopy(m, aG, b2, int32(72))
	t = aG
	goto A
al:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = Fn12723(m, 72)
	a = m.M
	if az == 0 {
		goto aR
	}
	d = b + 8
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP < 0 {
		goto be
	}
	bQ = 3
bf:
	switch bQ {
	default:
	case 1:
		goto bg
	case 2:
		goto bh
	case 3:
		goto bi
	case 4:
		goto bj
	case 5:
		goto bk
	case 6:
		goto bl
	case 7:
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
f:
	bV = b + 80
	Fn10560(m, bV, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	dJ = 0
	ey = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	ez = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	base.MemoryCopy(m, az, bV, int32(72))
	t = az
	goto A
B:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dz != 1 {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if dA != 0 {
		goto B
	}
	bI = b + 64
	goto ar
bn:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	goto f
C:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8633(m, 4, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
	if bU < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	goto f
bl:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT + 1
	if 0 <= bT {
		goto bn
	}
	goto C
bk:
	bR = -1
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dI != bR {
		goto bq
	}
	aC = bS
	aD = bR
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto f
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	eQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = eQ
	goto f
bi:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z != 0 {
		goto br
	}
	aA = 4
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	goto f
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	ex = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ex
	goto f
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dF)
	goto f
be:
	bQ = bP ^ -2147483648
	goto bf
br:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = Z << 2
	ab = Fn12722(m, aa)
	a = m.M
	if ab == 0 {
		goto bp
	}
	if aa == 0 {
		aA = ab
		goto E
	}
	base.MemoryCopy(m, ab, dH, aa)
	aA = ab
	goto E
bq:
	if y == 0 {
		aC = 1
		aD = 0
		goto D
	}
	aB = Fn12722(m, y)
	a = m.M
	if aB == 0 {
		goto bo
	}
	if y == 0 {
		goto bs
	}
	base.MemoryCopy(m, aB, bS, y)
bs:
	aC = aB
	aD = y
	goto D
bt:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aL
	goto e
F:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn8633(m, 4, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b1 + 1
	if b1 < 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM
	goto e
bc:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
	if 0 <= b0 {
		goto bt
	}
	goto F
bb:
	bY = -1
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dN != bY {
		goto bw
	}
	aJ = bZ
	aK = bY
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto e
ba:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	eR = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = eR
	goto e
a9:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != 0 {
		goto bx
	}
	aH = 4
H:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	eD = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eD
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dK)
	goto e
a5:
	bX = bW ^ -2147483648
	goto a6
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = ac << 2
	ae = Fn12722(m, ad)
	a = m.M
	if ae == 0 {
		goto bv
	}
	if ad == 0 {
		aH = ae
		goto H
	}
	base.MemoryCopy(m, ae, dM, ad)
	aH = ae
	goto H
bw:
	if z == 0 {
		aJ = 1
		aK = 0
		goto G
	}
	aI = Fn12722(m, z)
	a = m.M
	if aI == 0 {
		goto bu
	}
	if z == 0 {
		goto by
	}
	base.MemoryCopy(m, aI, bZ, z)
by:
	aJ = aI
	aK = z
	goto G
a3:
	N = 0
	dR = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(N < dR) {
		Fn8601(m, E)
		a = m.M
		u = t
		v = N
		w = A
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		u = t
		v = N
		w = A
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		u = t
		v = N
		w = A
		goto c
	}
	Fn2144(m, E)
	a = m.M
	u = t
	v = N
	w = A
	goto c
a1:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(dU < dV) {
		Fn8601(m, F)
		a = m.M
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b7 {
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b8
	if b8 != 0 {
		goto b
	}
	Fn2144(m, F)
	a = m.M
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(ag))) = k
	Fn4738(m, 16915629, 16901368, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if H != 1 {
		goto l
	}
	d2 = Fn4272(m)
	a = m.M
	goto l
az:
	Fn2361(m, k)
	a = m.M
	goto l
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b2, b, b3, b4, aw, ax, ay, az, aA, ac, n, o, aB, b5, b6 int32
	var b7, ad, aC, A, aD, aE, aF, p, aG, b8, b9, N, ca, cb, aH, aI int32
	var aJ, cc, aK, aL, aM, aN, B, aO, aP, aQ, q, aR, cd, ce, O, cf int32
	var cg, aS, aT, aU, ch, aV, ci, cj, ck, ae, P, cl, cm, aW, Q, af int32
	var aX, cn, ag, co, C, cp, cq, cr, aY, aZ, ah, D, cs, ct, a0, a1 int32
	var a2, r, a3, cu, cv, R, cw, cx, a4, a5, a6, cy, a7, cz, a8, a9 int32
	var ai, aj, ak, ba, bb, cA, al, g, s, bc, E, d, S, e, f, c int32
	var cB, cC, cD, am, x, an, ao, F, cE, cF, bd, be, bf, bg, bh, t int32
	var bi, cG, cH, T, cI, cJ, bj, bk, bl, cK, cL, cM, cN, ap, y, cO int32
	var cP, bm, U, aq, bn, cQ, ar, cR, G, cS, cT, cU, bo, as, bp, H int32
	var cV, cW, bq, br, bs, u, bt, cX, cY, V, cZ, c0, bu, bv, bw, c1 int32
	var c2, c3, bx, by, c4, c5, at, W, h, i, j, k, l, c6, bz, bA int32
	var bB, bC, bD, bE, X, I, au, Y, J, Z, bF, bG, bH, c7, av, bI int32
	var K, bJ, bK, bL, v, bM, c8, c9, aa, da, db, bN, bO, bP, dc, bQ int32
	var bR, bS, bT, L, bU, bV, bW, w, bX, dd, de, ab, df, dg, bY, bZ int32
	var b0, dh, b1 int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	z = 0
	b2 = m.G0
	b = b2 - 288
	m.G0 = b
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if b3 != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 == -2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ax = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ay == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aA = 4
	ac = b + 44
	n = b | aA
	o = az
	aB = z
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10592(m, b, b5+8, l2, l3, l4)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 == 0 {
		goto z
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 == 2 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(ad) {
		goto A
	}
	if ad == 0 {
		goto a
	}
	aC = ad
	A = ac
B:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aE == 0 {
		goto C
	}
	aF = aE
	p = aD
D:
	Fn9357(m, p+16)
	a = m.M
	aG = p + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b8 == -1 {
		goto E
	}
	Fn9358(m, aG)
	a = m.M
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 != -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if ca < cb {
		goto G
	}
	Fn8601(m, N)
	a = m.M
e:
	aJ = aF + -1
	if aJ != 0 {
		aF = aJ
		p = p + 72
		goto D
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if cc == 0 {
		goto H
	}
	Fn12725(m, aD)
	a = m.M
H:
	aK = aC + -1
	if aK != 0 {
		aC = aK
		A = A + 24
		goto B
	}
a:
	m.G0 = b + 288
	return
v:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz == -2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	a9 = 2
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ba == 0 {
		goto n
	}
	bb = 4
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	al = b + 188
	g = b + 144 | bb
	s = cA
	bc = ba << (uint(bb) % 32)
	E = 0
	d = 2
	S = z
	e = z
	f = z
	c = z
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn10592(m, b+144, cC+8, l2, l3, l4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch cD + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
O:
	if d == 2 {
		goto c
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c2 < c3 {
		goto P
	}
	Fn8601(m, c)
	a = m.M
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c7 == 2 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(av) {
		goto Q
	}
	if av == 0 {
		goto a
	}
	bI = av
	K = al
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bK == 0 {
		goto S
	}
	bL = bK
	v = bJ
T:
	Fn9357(m, v+16)
	a = m.M
	bM = v + 56
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if c8 == -1 {
		goto U
	}
	Fn9358(m, bM)
	a = m.M
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c9 != -1 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+4)))
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[87]))
	if da < db {
		goto W
	}
	Fn8601(m, aa)
	a = m.M
f:
	bP = bL + -1
	if bP != 0 {
		bL = bP
		v = v + 72
		goto T
	}
S:
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if dc == 0 {
		goto X
	}
	Fn12725(m, bJ)
	a = m.M
X:
	bQ = bI + -1
	if bQ != 0 {
		bI = bQ
		K = K + 24
		goto R
	}
	goto a
w:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = aw
	goto x
m:
	Fn10716(m, l0, b+40, l2, l3)
	a = m.M
	goto a
z:
	ci = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ci != -1 {
		goto Y
	}
	ae = 0
	P = aB
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl == 2 {
		goto aa
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = cm + 8
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(Q) < 5 {
		goto ab
	}
	af = b + 44
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX != Q {
		ag = aX
		goto ac
	}
	Fn10352(m, b+40)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cn
ac:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = co + ag*24
	dn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = dn
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
o:
	a7 = o + 16
	if a7 != az+ay<<(uint(aA)%32) {
		o = a7
		aB = P
		goto y
	}
	goto m
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM == 0 {
		goto ad
	}
	aN = aM
	B = aL
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	q = aO
ag:
	Fn9357(m, q+16)
	a = m.M
	aR = q + 56
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd == -1 {
		goto ah
	}
	Fn9358(m, aR)
	a = m.M
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce != -1 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[87]))
	if cf < cg {
		goto aj
	}
	Fn8601(m, O)
	a = m.M
g:
	aU = aQ + -1
	if aU != 0 {
		aQ = aU
		q = q + 72
		goto ag
	}
af:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		goto ak
	}
	Fn12725(m, aO)
	a = m.M
ak:
	aV = aN + -1
	if aV != 0 {
		aN = aV
		B = B + 24
		goto ae
	}
ad:
	Fn12726(m, aL)
	a = m.M
	goto a
F:
	Fn9645(m, p)
	a = m.M
	goto e
G:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto e
	}
	Fn2144(m, N)
	a = m.M
	goto e
ai:
	Fn9645(m, q)
	a = m.M
	goto g
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ae = ck
	P = cj
	goto Z
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == 0 {
		goto al
	}
	a2 = a1
	r = a0
am:
	Fn9357(m, r+16)
	a = m.M
	a3 = r + 56
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cu == -1 {
		goto an
	}
	Fn9358(m, a3)
	a = m.M
an:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv != -1 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	if cw < cx {
		goto ap
	}
	Fn8601(m, R)
	a = m.M
h:
	a6 = a2 + -1
	if a6 != 0 {
		a2 = a6
		r = r + 72
		goto am
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy == 0 {
		goto aq
	}
	Fn12725(m, a0)
	a = m.M
aq:
	goto o
ab:
	if Q != 4 {
		aY = Q
		aZ = ac
		ah = b + 140
		goto ar
	}
	Fn10352(m, b+40)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b+44)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = cq
	aZ = cr
	ah = ac
ar:
	D = aZ + aY*24
	cs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cs
	do = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(D))) = do
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aW
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	goto o
ao:
	Fn9645(m, r)
	a = m.M
	goto h
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, R)
	a = m.M
	goto h
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a8
	a9 = a8
	goto J
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
n:
	Fn10716(m, l0, b+184, l2, l3)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ai)
	if I == 2 {
		goto au
	}
	switch ai {
	default:
	case 1:
		goto av
	case 2:
		bG = J
		goto p
	}
q:
	if I&1 == 0 {
		goto aw
	}
	if ak != 0 {
		bH = aj
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	bH = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bH + Y
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto c
l:
	bF = bc + -16
	if bF != 0 {
		s = s + 16
		bc = bF
		E = X
		d = I
		S = au
		e = Y
		f = J
		c = Z
		goto K
	}
	goto at
r:
	Fn9637(m, b+144)
	a = m.M
	X = bz
	I = bA
	au = bB
	Y = bC
	J = bD
	Z = bE
	goto l
b:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c6 < 1 {
		X = E
		I = h
		au = i
		Y = j
		J = k
		Z = l
		goto l
	}
	bz = E
	bA = h
	bB = i
	bC = j
	bD = k
	bE = l
	goto r
d:
	h = am
	i = F
	j = F
	k = ao
	l = x
	goto b
s:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c4 < c5 {
		goto ay
	}
	Fn8601(m, x)
	a = m.M
	h = d
	i = F
	j = e
	k = f
	l = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l4))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto O
N:
	bz = base.B2i32(d == 2) | E
	bA = d
	bB = S
	bC = e
	bD = f
	bE = c
	goto r
M:
	if d == 2 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bg == 0 {
		goto aB
	}
	bh = bg
	t = bf
aC:
	Fn9357(m, t+16)
	a = m.M
	bi = t + 56
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG == -1 {
		goto aD
	}
	Fn9358(m, bi)
	a = m.M
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if cH != -1 {
		goto aE
	}
	T = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[87]))
	if cI < cJ {
		goto aF
	}
	Fn8601(m, T)
	a = m.M
i:
	bl = bh + -1
	if bl != 0 {
		bh = bl
		t = t + 72
		goto aC
	}
aB:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if cK == 0 {
		goto aG
	}
	Fn12725(m, bf)
	a = m.M
aG:
	X = E
	I = d
	au = S
	Y = e
	J = f
	Z = c
	goto l
L:
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if an != 2 {
		goto aH
	}
	if am == 0 {
		goto az
	}
aH:
	if an == 255 {
		goto aI
	}
	ao = an
aJ:
	F = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if d == 2 {
		goto d
	}
	if am&d == 0 {
		goto t
	}
	if e == F {
		goto t
	}
	if uint32(e) < uint32(F) {
		goto u
	}
	goto s
aI:
	ao = 0
	goto aJ
u:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[87]))
	if cE < cF {
		goto aK
	}
	Fn8601(m, c)
	a = m.M
	goto d
t:
	if uint32(ao) <= uint32(f&255) {
		goto s
	}
	goto u
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cL != -1 {
		goto aL
	}
	ap = 0
	y = S
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cO == 2 {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = cP + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(U) < 5 {
		goto aO
	}
	aq = b + 188
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != U {
		ar = bn
		goto aP
	}
	Fn10352(m, b+184)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cQ
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G = cR + ar*24
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(G))) = du
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aE:
	Fn9645(m, t)
	a = m.M
	goto i
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto i
	}
	Fn2144(m, T)
	a = m.M
	goto i
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ap = cN
	y = cM
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br == 0 {
		goto aQ
	}
	bs = br
	u = bq
aR:
	Fn9357(m, u+16)
	a = m.M
	bt = u + 56
	cX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cX == -1 {
		goto aS
	}
	Fn9358(m, bt)
	a = m.M
aS:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if cY != -1 {
		goto aT
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if cZ < c0 {
		goto aU
	}
	Fn8601(m, V)
	a = m.M
j:
	bw = bs + -1
	if bw != 0 {
		bs = bw
		u = u + 72
		goto aR
	}
aQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 == 0 {
		goto aV
	}
	Fn12725(m, bq)
	a = m.M
aV:
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aO:
	if U != 4 {
		bo = U
		as = b + 284
		bp = al
		goto aW
	}
	Fn10352(m, b+184)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bo = cT
	as = al
	bp = cU
aW:
	H = bp + bo*24
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cV
	dv = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dv
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cW + 1
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aT:
	Fn9645(m, u)
	a = m.M
	goto j
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto j
	}
	Fn2144(m, V)
	a = m.M
	goto j
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
ay:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		h = d
		i = at
		j = e
		k = f
		l = c
		goto b
	}
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		h = d
		i = W
		j = e
		k = f
		l = c
		goto b
	}
	Fn2144(m, x)
	a = m.M
	h = d
	i = W
	j = e
	k = f
	l = c
	goto b
au:
	if X&1 != 0 {
		goto as
	}
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bG)
	goto q
av:
	if J&255 != 0 {
		goto q
	}
	bG = 0
	goto p
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bS = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if bS == 0 {
		goto aX
	}
	bT = bS
	L = bR
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bV == 0 {
		goto aZ
	}
	bW = bV
	w = bU
a0:
	Fn9357(m, w+16)
	a = m.M
	bX = w + 56
	dd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dd == -1 {
		goto a1
	}
	Fn9358(m, bX)
	a = m.M
a1:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if de != -1 {
		goto a2
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[87]))
	if df < dg {
		goto a3
	}
	Fn8601(m, ab)
	a = m.M
k:
	b0 = bW + -1
	if b0 != 0 {
		bW = b0
		w = w + 72
		goto a0
	}
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if dh == 0 {
		goto a4
	}
	Fn12725(m, bU)
	a = m.M
a4:
	b1 = bT + -1
	if b1 != 0 {
		bT = b1
		L = L + 24
		goto aY
	}
aX:
	Fn12726(m, bR)
	a = m.M
	goto a
V:
	Fn9645(m, v)
	a = m.M
	goto f
W:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto f
	}
	Fn2144(m, aa)
	a = m.M
	goto f
a2:
	Fn9645(m, w)
	a = m.M
	goto k
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto k
	}
	Fn2144(m, ab)
	a = m.M
	goto k
}
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b2, b, b3, b4, aw, ax, ay, az, aA, ac, n, o, aB, b5, b6 int32
	var b7, ad, aC, A, aD, aE, aF, p, aG, b8, b9, N, ca, cb, aH, aI int32
	var aJ, cc, aK, aL, aM, aN, B, aO, aP, aQ, q, aR, cd, ce, O, cf int32
	var cg, aS, aT, aU, ch, aV, ci, cj, ck, ae, P, cl, cm, aW, Q, af int32
	var aX, cn, ag, co, C, cp, cq, cr, aY, aZ, ah, D, cs, ct, a0, a1 int32
	var a2, r, a3, cu, cv, R, cw, cx, a4, a5, a6, cy, a7, cz, cA, a8 int32
	var a9, ai, aj, ak, ba, bb, cB, al, g, s, bc, E, d, S, e, f int32
	var c, cC, cD, cE, am, x, an, ao, F, cF, cG, bd, be, bf, bg, bh int32
	var t, bi, cH, cI, T, cJ, cK, bj, bk, bl, cL, cM, cN, cO, ap, y int32
	var cP, cQ, bm, U, aq, bn, cR, ar, cS, G, cT, cU, cV, bo, as, bp int32
	var H, cW, cX, bq, br, bs, u, bt, cY, cZ, V, c0, c1, bu, bv, bw int32
	var c2, c3, c4, bx, by, c5, c6, at, W, h, i, j, k, l, c7, bz int32
	var bA, bB, bC, bD, bE, X, I, au, Y, J, Z, bF, bG, bH, c8, c9 int32
	var av, bI, K, bJ, bK, bL, v, bM, da, db, aa, dc, dd, bN, bO, bP int32
	var de, bQ, bR, bS, bT, L, bU, bV, bW, w, bX, df, dg, ab, dh, di int32
	var bY, bZ, b0, dj, b1 int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	z = 0
	b2 = m.G0
	b = b2 - 288
	m.G0 = b
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if b3 != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 == -2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ax = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ay == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aA = 4
	ac = b + 44
	n = b | aA
	o = az
	aB = z
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10252(m, b, b5+8, l2, l3)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 == 0 {
		goto z
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 == 2 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(ad) {
		goto A
	}
	if ad == 0 {
		goto a
	}
	aC = ad
	A = ac
B:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aE == 0 {
		goto C
	}
	aF = aE
	p = aD
D:
	Fn9357(m, p+16)
	a = m.M
	aG = p + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b8 == -1 {
		goto E
	}
	Fn9358(m, aG)
	a = m.M
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 != -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if ca < cb {
		goto G
	}
	Fn8601(m, N)
	a = m.M
e:
	aJ = aF + -1
	if aJ != 0 {
		aF = aJ
		p = p + 72
		goto D
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if cc == 0 {
		goto H
	}
	Fn12725(m, aD)
	a = m.M
H:
	aK = aC + -1
	if aK != 0 {
		aC = aK
		A = A + 24
		goto B
	}
a:
	m.G0 = b + 288
	return
v:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cA == -2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	a9 = 2
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ba == 0 {
		goto n
	}
	bb = 4
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	al = b + 188
	g = b + 144 | bb
	s = cB
	bc = ba << (uint(bb) % 32)
	E = 0
	d = 2
	S = z
	e = z
	f = z
	c = z
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn10252(m, b+144, cD+8, l2, l3)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch cE + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
O:
	if d == 2 {
		goto c
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c3 < c4 {
		goto P
	}
	Fn8601(m, c)
	a = m.M
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c9 == 2 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(av) {
		goto Q
	}
	if av == 0 {
		goto a
	}
	bI = av
	K = al
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bK == 0 {
		goto S
	}
	bL = bK
	v = bJ
T:
	Fn9357(m, v+16)
	a = m.M
	bM = v + 56
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if da == -1 {
		goto U
	}
	Fn9358(m, bM)
	a = m.M
U:
	db = *(*int32)(unsafe.Add(a, uint32(v)))
	if db != -1 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[87]))
	if dc < dd {
		goto W
	}
	Fn8601(m, aa)
	a = m.M
f:
	bP = bL + -1
	if bP != 0 {
		bL = bP
		v = v + 72
		goto T
	}
S:
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if de == 0 {
		goto X
	}
	Fn12725(m, bJ)
	a = m.M
X:
	bQ = bI + -1
	if bQ != 0 {
		bI = bQ
		K = K + 24
		goto R
	}
	goto a
w:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = aw
	goto x
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10353(m, l0, b+40, cz)
	a = m.M
	goto a
z:
	ci = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ci != -1 {
		goto Y
	}
	ae = 0
	P = aB
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl == 2 {
		goto aa
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = cm + 8
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(Q) < 5 {
		goto ab
	}
	af = b + 44
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX != Q {
		ag = aX
		goto ac
	}
	Fn10352(m, b+40)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = cn
ac:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = co + ag*24
	dp = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = dp
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
o:
	a7 = o + 16
	if a7 != az+ay<<(uint(aA)%32) {
		o = a7
		aB = P
		goto y
	}
	goto m
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM == 0 {
		goto ad
	}
	aN = aM
	B = aL
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	q = aO
ag:
	Fn9357(m, q+16)
	a = m.M
	aR = q + 56
	cd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cd == -1 {
		goto ah
	}
	Fn9358(m, aR)
	a = m.M
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce != -1 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[87]))
	if cf < cg {
		goto aj
	}
	Fn8601(m, O)
	a = m.M
g:
	aU = aQ + -1
	if aU != 0 {
		aQ = aU
		q = q + 72
		goto ag
	}
af:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		goto ak
	}
	Fn12725(m, aO)
	a = m.M
ak:
	aV = aN + -1
	if aV != 0 {
		aN = aV
		B = B + 24
		goto ae
	}
ad:
	Fn12726(m, aL)
	a = m.M
	goto a
F:
	Fn9645(m, p)
	a = m.M
	goto e
G:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto e
	}
	Fn2144(m, N)
	a = m.M
	goto e
ai:
	Fn9645(m, q)
	a = m.M
	goto g
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ae = ck
	P = cj
	goto Z
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == 0 {
		goto al
	}
	a2 = a1
	r = a0
am:
	Fn9357(m, r+16)
	a = m.M
	a3 = r + 56
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cu == -1 {
		goto an
	}
	Fn9358(m, a3)
	a = m.M
an:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv != -1 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	if cw < cx {
		goto ap
	}
	Fn8601(m, R)
	a = m.M
h:
	a6 = a2 + -1
	if a6 != 0 {
		a2 = a6
		r = r + 72
		goto am
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy == 0 {
		goto aq
	}
	Fn12725(m, a0)
	a = m.M
aq:
	goto o
ab:
	if Q != 4 {
		aY = Q
		aZ = ac
		ah = b + 140
		goto ar
	}
	Fn10352(m, b+40)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b+44)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = cq
	aZ = cr
	ah = ac
ar:
	D = aZ + aY*24
	cs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cs
	dq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(D))) = dq
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aW
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	goto o
ao:
	Fn9645(m, r)
	a = m.M
	goto h
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, R)
	a = m.M
	goto h
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a8
	a9 = a8
	goto J
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10353(m, l0, b+184, c8)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	if I == 2 {
		goto au
	}
	switch ai {
	default:
	case 1:
		goto av
	case 2:
		bG = J
		goto p
	}
q:
	if I&1 == 0 {
		goto aw
	}
	if ak != 0 {
		bH = aj
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	bH = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bH + Y
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto c
l:
	bF = bc + -16
	if bF != 0 {
		s = s + 16
		bc = bF
		E = X
		d = I
		S = au
		e = Y
		f = J
		c = Z
		goto K
	}
	goto at
r:
	Fn9637(m, b+144)
	a = m.M
	X = bz
	I = bA
	au = bB
	Y = bC
	J = bD
	Z = bE
	goto l
b:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c7 < 1 {
		X = E
		I = h
		au = i
		Y = j
		J = k
		Z = l
		goto l
	}
	bz = E
	bA = h
	bB = i
	bC = j
	bD = k
	bE = l
	goto r
d:
	h = am
	i = F
	j = F
	k = ao
	l = x
	goto b
s:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c5 < c6 {
		goto ay
	}
	Fn8601(m, x)
	a = m.M
	h = d
	i = F
	j = e
	k = f
	l = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto O
N:
	bz = base.B2i32(d == 2) | E
	bA = d
	bB = S
	bC = e
	bD = f
	bE = c
	goto r
M:
	if d == 2 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bg == 0 {
		goto aB
	}
	bh = bg
	t = bf
aC:
	Fn9357(m, t+16)
	a = m.M
	bi = t + 56
	cH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cH == -1 {
		goto aD
	}
	Fn9358(m, bi)
	a = m.M
aD:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if cI != -1 {
		goto aE
	}
	T = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[87]))
	if cJ < cK {
		goto aF
	}
	Fn8601(m, T)
	a = m.M
i:
	bl = bh + -1
	if bl != 0 {
		bh = bl
		t = t + 72
		goto aC
	}
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL == 0 {
		goto aG
	}
	Fn12725(m, bf)
	a = m.M
aG:
	X = E
	I = d
	au = S
	Y = e
	J = f
	Z = c
	goto l
L:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if an != 2 {
		goto aH
	}
	if am == 0 {
		goto az
	}
aH:
	if an == 255 {
		goto aI
	}
	ao = an
aJ:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if am&d == 0 {
		goto t
	}
	if e == F {
		goto t
	}
	if uint32(e) < uint32(F) {
		goto u
	}
	goto s
aI:
	ao = 0
	goto aJ
u:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[87]))
	if cF < cG {
		goto aK
	}
	Fn8601(m, c)
	a = m.M
	goto d
t:
	if uint32(ao) <= uint32(f&255) {
		goto s
	}
	goto u
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cM != -1 {
		goto aL
	}
	ap = 0
	y = S
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cP == 2 {
		goto aN
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = cQ + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(U) < 5 {
		goto aO
	}
	aq = b + 188
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != U {
		ar = bn
		goto aP
	}
	Fn10352(m, b+184)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cR
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G = cS + ar*24
	dw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dw
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aE:
	Fn9645(m, t)
	a = m.M
	goto i
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	if bk != 0 {
		goto i
	}
	Fn2144(m, T)
	a = m.M
	goto i
aL:
	cN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cO = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ap = cO
	y = cN
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br == 0 {
		goto aQ
	}
	bs = br
	u = bq
aR:
	Fn9357(m, u+16)
	a = m.M
	bt = u + 56
	cY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cY == -1 {
		goto aS
	}
	Fn9358(m, bt)
	a = m.M
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ != -1 {
		goto aT
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c0 < c1 {
		goto aU
	}
	Fn8601(m, V)
	a = m.M
j:
	bw = bs + -1
	if bw != 0 {
		bs = bw
		u = u + 72
		goto aR
	}
aQ:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c2 == 0 {
		goto aV
	}
	Fn12725(m, bq)
	a = m.M
aV:
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aO:
	if U != 4 {
		bo = U
		as = b + 284
		bp = al
		goto aW
	}
	Fn10352(m, b+184)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bo = cU
	as = al
	bp = cV
aW:
	H = bp + bo*24
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cW
	dx = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dx
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cX + 1
	h = 2
	i = y
	j = e
	k = f
	l = c
	goto b
aT:
	Fn9645(m, u)
	a = m.M
	goto j
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto j
	}
	Fn2144(m, V)
	a = m.M
	goto j
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
ay:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		h = d
		i = at
		j = e
		k = f
		l = c
		goto b
	}
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		h = d
		i = W
		j = e
		k = f
		l = c
		goto b
	}
	Fn2144(m, x)
	a = m.M
	h = d
	i = W
	j = e
	k = f
	l = c
	goto b
au:
	if X&1 != 0 {
		goto as
	}
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bG)
	goto q
av:
	if J&255 != 0 {
		goto q
	}
	bG = 0
	goto p
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bS = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if bS == 0 {
		goto aX
	}
	bT = bS
	L = bR
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bV == 0 {
		goto aZ
	}
	bW = bV
	w = bU
a0:
	Fn9357(m, w+16)
	a = m.M
	bX = w + 56
	df = *(*int32)(unsafe.Add(a, uint32(bX)))
	if df == -1 {
		goto a1
	}
	Fn9358(m, bX)
	a = m.M
a1:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if dg != -1 {
		goto a2
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[87]))
	if dh < di {
		goto a3
	}
	Fn8601(m, ab)
	a = m.M
k:
	b0 = bW + -1
	if b0 != 0 {
		bW = b0
		w = w + 72
		goto a0
	}
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if dj == 0 {
		goto a4
	}
	Fn12725(m, bU)
	a = m.M
a4:
	b1 = bT + -1
	if b1 != 0 {
		bT = b1
		L = L + 24
		goto aY
	}
aX:
	Fn12726(m, bR)
	a = m.M
	goto a
V:
	Fn9645(m, v)
	a = m.M
	goto f
W:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto f
	}
	Fn2144(m, aa)
	a = m.M
	goto f
a2:
	Fn9645(m, w)
	a = m.M
	goto k
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto k
	}
	Fn2144(m, ab)
	a = m.M
	goto k
}
func Fn10868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, aJ, U, V, aK, aL, aM, u, L, v, aN, D, N, d, W int32
	var X, aO, Y, aP, O, E, Z, aa, P, ab, aQ, q, ac, aR, ad, Q int32
	var ae, af, ag, aS, ah, aT, F, aU, aV, ai, G, aW, aX, aY, aZ, x int32
	var aj, ak, a0, a1, a2, a3, H, al, a4, am, c, a5, y, I, an, J int32
	var ao, ap, aq, r, z, ar, a6, a7, a8, a9, as, ba, A, at, bb, au int32
	var av, aw, ax, bc, B, R, bd, w, be, K, S, e, ay, az, aA, aB int32
	var bf, bg, bh, aC, aD int32
	var bi, aE, o, f, g, h, i, j, k, l, s, n, p, t, aF, T int64
	var aG, C, bj, aH, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD int64
	aI = m.G0
	b = aI - 128
	m.G0 = b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if U == 2 {
		goto j
	}
	V = U
k:
	if V&1 == 0 {
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if aK&255 == 0 {
		goto m
	}
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((aL+-1)&255) {
		goto n
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aM)
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if L != 0 {
		goto o
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ah {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah + 1
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = Fn862(m, aT, l3)
	a = m.M
	if F == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	ao = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	if aq != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
c:
	if F != 0 {
		goto s
	}
	r = b + 48
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
t:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if a6 == 3 {
		goto u
	}
	a7 = Fn8991(m, r)
	a = m.M
	as = a7
v:
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	A = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
w:
	bb = Fn4118(m, A, z)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	if av != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto e
	}
	Fn2144(m, z)
	a = m.M
e:
	if bb != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bD
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
a:
	m.G0 = b + 128
	return
y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10904(m, b+40, l2, l3)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO != -1 {
		goto C
	}
	Fn10596(m, b, b+48)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != -1 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if aP == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bi = *(*int64)(unsafe.Add(a, uint32(u)+40))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = bi ^ aE
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	s = (o<<(uint(f)%64) | o&g<<(uint(h)%64) | (o&i<<(uint(j)%64) | o&k<<(uint(l)%64)) | (int64(uint64(o)>>(uint(l)%64))&k | int64(uint64(o)>>(uint(j)%64))&i | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))))) * -6364136223846793006
	n = s<<(uint(f)%64) | s&g<<(uint(h)%64) | (s&i<<(uint(j)%64) | s&k<<(uint(l)%64)) | (int64(uint64(s)>>(uint(l)%64))&k | int64(uint64(s)>>(uint(j)%64))&i | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64)))) ^ o*3278503208170049880
	p = *(*int64)(unsafe.Add(a, uint32(u)+32))
	t = (n<<(uint(f)%64) | n&g<<(uint(h)%64) | (n&i<<(uint(j)%64) | n&k<<(uint(l)%64)) | (int64(uint64(n)>>(uint(l)%64))&k | int64(uint64(n)>>(uint(j)%64))&i | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))))) * (p ^ -1)
	aF = base.I64_rotl(t<<(uint(f)%64)|t&g<<(uint(h)%64)|(t&i<<(uint(j)%64)|t&k<<(uint(l)%64))|(int64(uint64(t)>>(uint(l)%64))&k|int64(uint64(t)>>(uint(j)%64))&i|(int64(uint64(t)>>(uint(h)%64))&g|int64(uint64(t)>>(uint(f)%64))))^n*(p<<(uint(f)%64)|p&g<<(uint(h)%64)|(p&i<<(uint(j)%64)|p&k<<(uint(l)%64))|(int64(uint64(p)>>(uint(l)%64))&k|int64(uint64(p)>>(uint(j)%64))&i|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))))), n)
	E = O & base.I32_wrap_i64(aF)
	Z = 0
E:
	T = *(*int64)(unsafe.Add(a, uint32(L+E)))
	aG = T ^ int64(uint64(aF)>>25)&127*72340172838076673
	C = (aG ^ -1) & (aG + -72340172838076673) & -9187201950435737472
F:
	if C == 0 {
		goto G
	}
	aa = L - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(C)))>>3)+E)&O<<4
	bj = *(*int64)(unsafe.Add(a, uint32(aa+-16)))
	if aE != bj {
		C = (C + -1) & C
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa+-8)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if uint32(P) < uint32(ab) {
		goto H
	}
	aQ = m.G0
	q = aQ - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	aH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aH | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aH | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19575940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v != 0 {
		goto I
	}
	N = 1
f:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = W + 1
J:
	X = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
j:
	V = aJ
	goto k
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = Fn12723(m, v)
	a = m.M
	if D == 0 {
		goto B
	}
	if v == 0 {
		N = D
		goto f
	}
	base.MemoryCopy(m, D, aN, v)
	N = D
	goto f
D:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto a
H:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+116))
	ad = aR + P<<2
	Q = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= ae {
		ag = Q
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	if af == 0 {
		goto b
	}
	ag = af
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
C:
	Fn9637(m, b+40)
	a = m.M
	goto b
G:
	if T&(T<<1)&-9187201950435737472 != 0 {
		goto b
	}
	ac = Z + 8
	E = (E + ac) & O
	Z = ac
	goto E
q:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = aV + 88
	G = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	if G == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[85]))
	if aX == 2 {
		goto M
	}
	aY = 0
	aZ = m.G0
	x = aZ - 16
	m.G0 = x
	aj = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aY
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b + 127
	a0 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a0 != 2 {
		goto N
	}
	Fn4273(m, ak)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aj
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a2 == a1 {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = x + 16
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[86]))
	if aW == a3 {
		goto O
	}
	H = b + 88
	al = 0
	a4 = m.G0
	am = 48
	c = a4 - am
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(al)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a5)
	Fn11411(m, c+36, c+47)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = br
	m.G0 = c + am
P:
	J = b + 88
	bs = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	ao = 1
	goto r
O:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	y = b + 88
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, x+4)
	a = m.M
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(an)
	goto P
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto R
	}
	S = 1
h:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay + 1
S:
	az = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if bd == aA {
		goto a
	}
	if R == 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto U
	}
	m.T0[aB].(func(*base.Module, int32))(m, R)
	a = m.M
U:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bf == 0 {
		goto a
	}
	Fn12726(m, R)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto a
i:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a8 != 1 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a9 != 0 {
		goto i
	}
	as = b + 72
	goto v
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = Fn12723(m, w)
	a = m.M
	if K == 0 {
		goto z
	}
	if w == 0 {
		S = K
		goto h
	}
	base.MemoryCopy(m, K, be, w)
	S = K
	goto h
T:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(bg < bh) {
		Fn8601(m, B)
		a = m.M
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, f, C, n, o, al, am, D, e, E, F, G, an, H, I int32
	var J, K, L, t, N, ao, O, ap, d, p, P, u, v, w, aq, x int32
	var ar, as, y, z, g, A, at, h, au, av, Q, aw, R, B, ax, ay int32
	var q, az, aA, S, r, aB, aC, aD, aE, i, T, U, aF, aG, aH, aI int32
	var V, aJ, W, c, aK, j, s, X, Y, Z, aa, ab, ac, aL, l, ad int32
	var k, ae, af int32
	var ag, ah, ai, aj, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1 int64
	ak = m.G0
	b = ak - 160
	m.G0 = b
	f = int32(uint32(l2-l1) >> 4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if -1 < f {
		goto m
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
c:
	if d == 0 {
		goto n
	}
	if l2 == l1 {
		z = l1
		goto d
	}
	p = b + 120
	P = 0
	u = l1
	v = P
	w = P
o:
	Fn10563(m, b+112, u)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 1 {
		goto p
	}
	ag = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	k = b + 48
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aY = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 160
	return
q:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = 8
	ac = 12
	aL = m.G0
	l = aL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + ac
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + ab
	ad = 20102848
	Fn9160(m, 0, l+ab, ad, l+ac, ad, 19759108, 205, l3)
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
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	if o == C {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = am + -1
	Fn2197(m, o)
	a = m.M
	e = o
t:
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
v:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = e + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	N = e + -4
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | ao&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = f
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	O = I + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	d = e
	goto c
f:
	d = H
	goto c
s:
	D = Fn4220(m, 20187664)
	a = m.M
	if D == 0 {
		H = C
		goto f
	}
	e = D
	goto t
u:
	E = Fn2363(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = E
	if E != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	an = Fn4137(m)
	a = m.M
	H = an
	goto f
d:
	if z == l2 {
		goto b
	}
	g = b + 120
	A = z
w:
	Fn10563(m, b+112, A)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 1 {
		goto x
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	k = b + 16
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if f != y {
		goto r
	}
	z = x
	goto d
p:
	x = u + 16
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(ar+w))) = as
	y = v + 1
	if f+-1 == v {
		goto z
	}
	if x != l2 {
		u = x
		v = y
		w = w + 4
		goto o
	}
z:
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
x:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if av&33554432 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
A:
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = d + 8
	B = *(*int32)(unsafe.Add(a, uint32(R)))
	if aw <= B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = B + 1
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ax+B<<2))) = h
	q = 0
i:
	if -1 < q {
		goto j
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aA + 88
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = az
	if r == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[85]))
	if aC == 2 {
		goto D
	}
	aD = 0
	aE = m.G0
	i = aE - 16
	m.G0 = i
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aD
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 159
	aF = *(*int32)(unsafe.Add(a, _consts[85]))
	if aF != 2 {
		goto E
	}
	Fn4273(m, U)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = T
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aH == aG {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = i + 16
D:
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	if aB == aI {
		goto q
	}
	V = 0
	aJ = m.G0
	W = 48
	c = aJ - W
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(V)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aK)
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
	m.G0 = c + W
	aU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
j:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if 0 <= q {
		goto F
	}
	k = b + 16
	goto e
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	q = -1
	goto i
B:
	ay = Fn1566(m, d, h)
	a = m.M
	q = ay
	goto i
C:
	j = b + 16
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
E:
	Fn11406(m, i+4)
	a = m.M
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(X)
	goto j
F:
	aa = A + 16
	if aa != l2 {
		A = aa
		goto w
	}
	goto b
	goto b
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, p, l, I, J, q, K, L, N, d, O, r, s, t, e int32
	var n, P, Q, R, u, v, S, o, T, U, w, h, V, W, X, Y int32
	var f, x, y, Z, aa, ab, ac, i, z, ad, A, b, ae, g, j, B int32
	var k, C, D, E, F int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, G int64
	H = m.G0
	c = H - 96
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if -1 < l {
		goto g
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, J, 16907809)
	a = m.M
	d = I
b:
	if d == 0 {
		goto h
	}
	Fn10563(m, c+8, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 1 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		goto c
	}
a:
	m.G0 = c + 96
	return
j:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if p != 0 {
		q = 0
		K = Fn3050(m, p, l, 1, q, q)
		a = m.M
		d = K
		goto b
	}
	if l == 0 {
		d = 20275416
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, N, 16907861)
	a = m.M
	d = L
	goto b
c:
	Fn2144(m, d)
	a = m.M
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(t+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if P&32 != 0 {
		goto k
	}
	if n == 20193232 {
		goto l
	}
	Q = Fn2627(m, n, 20193232)
	a = m.M
	if Q == 0 {
		goto m
	}
l:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, R, 16792923)
	a = m.M
	o = -1
d:
	if -1 < o {
		G = 0
		goto n
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	w = U + 88
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if h == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	if W == 2 {
		goto p
	}
	X = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = X
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	if Z != 2 {
		goto q
	}
	Fn4273(m, y)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = x
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ab == aa {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 16
p:
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	if V == ac {
		goto j
	}
	i = c + 56
	z = 0
	ad = m.G0
	A = 48
	b = ad - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ae)
	Fn11411(m, b+36, b+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	m.G0 = b + A
r:
	k = c + 56
	an = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	G = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
t:
	S = Fn1792(m, t, d, e)
	a = m.M
	o = S
	goto d
m:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto d
o:
	g = c + 56
	j = Fn12722(m, 8)
	a = m.M
	if j != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, f+4)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	goto r
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dx, d, e, v, f, c, w, x, dy, y, N, ax, dz, j, dA, ad int32
	var O, dB, bL, ay, dC, bM, dD, ae, dE, z, P, az, dF, k, dG, af int32
	var Q, dH, bN, aA, dI, bO, dJ, b, bP, dK, dL, bQ, bR, aB, bS, dM int32
	var aC, bT, dN, aD, bU, dO, aE, bV, bW, dP, aF, bX, dQ, aG, bY, dR int32
	var bZ, b0, b1, aH, aI, dS, aJ, dT, b2, b3, dU, b4, aK, b5, ag, dV int32
	var b6, aL, aM, b7, aN, b8, dW, aO, b9, dX, aP, ca, dY, aQ, cb, cc int32
	var dZ, aR, cd, d0, aS, ce, d1, cf, cg, ch, aT, aU, d2, aV, d3, ci int32
	var cj, d4, ck, aW, cl, ah, d5, cm, aX, aY, cn, aZ, co, d6, a0, cp int32
	var d7, a1, cq, d8, a2, cr, d9, a3, cs, ea, a4, ct, eb, cu, cv, cw int32
	var a5, a6, ec, a7, ed, cx, cy, ee, cz, a8, cA, ai, ef, cB, a9, ba int32
	var eg, A, R, bb, eh, l, ei, aj, S, ej, cC, bc, ek, cD, el, B int32
	var cE, ak, cF, cG, em, en, C, T, bd, eo, n, ep, al, U, eq, cH int32
	var be, er, cI, es, V, et, am, bf, cJ, eu, cK, ev, cL, D, cM, E int32
	var cN, bg, ew, cO, cP, cQ, bh, cR, bi, o, bj, ex, cS, ey, an, i int32
	var ez, F, W, bk, eA, p, eB, ao, X, eC, cT, bl, eD, cU, eE, Y int32
	var G, cV, H, cW, bm, eF, cX, cY, cZ, bn, c0, bo, q, bp, eG, eH int32
	var I, eI, eJ, c1, eK, ap, bq, c2, c3, eL, J, c4, g, t, eM, eN int32
	var c5, Z, br, bs, c6, c7, c8, eO, bt, bu, bv, bw, bx, c9, da, db int32
	var dc, dd, aq, de, by, df, aa, ab, eP, bz, bA, bB, bC, bD, dg, dh int32
	var di, dj, dk, ar, bE, K, bF, L, eQ, as, eR, u, bG, dl, eS, dm int32
	var bH, eT, eU, eV, eW, eX, h, dn, do, eY, eZ, ac, e0, e1, dp, e2 int32
	var at, e3, dq, dr, e4, r, au, bI, e5, av, e6, s, ds, e7, aw, bJ int32
	var e8, bK, dt, e9, fa, fb, fc, fd, fe, ff, fg, fh, du, dv, dw, fi int64
	var fj, fk int64
	_ = eM
	dx = m.G0
	d = dx - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = e + 80
	f = *(*int32)(unsafe.Add(a, uint32(e)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		goto I
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	x = *(*int32)(unsafe.Add(a, uint32(e)+84))
J:
	dy = m.G0
	y = dy - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(dz)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	if j == 0 {
		goto f
	}
	if uint32(j) < uint32(N) {
		goto K
	}
	if j == N {
		goto f
	}
L:
	Fn8634(m, ax, N, j, N, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	return
I:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ds
	dw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dw
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	if f != 0 {
		goto N
	}
	bJ = 1
t:
	fi = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto b
O:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e6 = m.G0
	s = e6 - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	dv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dv | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dv | base.I64_extend_i32_u(s+8)
	Fn8594(m, 17041686, s+16, 19779736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	e5 = m.G0
	av = e5 - 16
	m.G0 = av
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(av+15)
	Fn8594(m, 16780778, av, 19779752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if i == c {
		goto Y
	}
	bK = *(*int64)(unsafe.Add(a, uint32(e)+84))
	ez = m.G0
	F = ez - 16
	m.G0 = F
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(eA)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	if p == 0 {
		goto g
	}
	if uint32(p) < uint32(W) {
		goto Z
	}
	if p == W {
		goto g
	}
aa:
	Fn8634(m, bk, W, p, W, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto u
ac:
	if ae == 62 {
		goto u
	}
	dE = m.G0
	z = dE - 16
	m.G0 = z
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(dF)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	if k == 0 {
		goto h
	}
	if uint32(k) < uint32(P) {
		goto ad
	}
	if k == P {
		goto h
	}
ae:
	Fn8634(m, az, P, k, P, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if j == N {
		goto af
	}
	ad = ax + j
	O = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if O <= -1 {
		goto ag
	}
	ae = O & 255
i:
	m.G0 = y + 16
	goto ac
K:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(ax+j))))
	if dA < -64 {
		goto L
	}
	goto f
ah:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	ae = bM<<6 | dD&63 | ay<<18&1835008
	goto i
af:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bL = dB & 63
	ay = O & 31
	if !(4294967263 < uint32(O)) {
		ae = ay<<6 | bL
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	bM = bL<<6 | dC&63
	if 4294967280 <= uint32(O) {
		goto ah
	}
	ae = bM | ay<<12
	goto i
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bP != f {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if dK != x {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if dL == w {
		goto aj
	}
v:
	bQ = b + -91
	if uint32(bQ) <= 4 {
		goto ak
	}
al:
	if b == 46 {
		goto a
	}
	if uint32(b&2097119+-65) < 26 {
		goto a
	}
	if uint32(b+-48) < 10 {
		goto a
	}
	if uint32(b) < 170 {
		goto c
	}
	b7 = 0
	if uint32(b) < 101595 {
		goto am
	}
	aN = 27
an:
	b8 = aN + 13
	dW = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dW&2097151) {
		goto ao
	}
	aO = b8
ap:
	b9 = aO + 7
	dX = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dX&2097151) {
		goto aq
	}
	aP = b9
ar:
	ca = aP + 3
	dY = *(*int32)(unsafe.Add(a, uint32(ca<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dY&2097151) {
		goto as
	}
	aQ = ca
at:
	cb = 2
	cc = aQ + cb
	dZ = *(*int32)(unsafe.Add(a, uint32(cc<<(uint(cb)%32))+uint32(_consts[184])))
	if uint32(b) < uint32(dZ&2097151) {
		goto au
	}
	aR = cc
av:
	cd = aR + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(d0&2097151) {
		goto aw
	}
	aS = cd
ax:
	ce = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(ce)%32))+uint32(_consts[184])))
	cf = 11
	cg = d1 << (uint(cf) % 32)
	ch = b << (uint(cf) % 32)
	aT = base.B2i32(cg == ch) + base.B2i32(uint32(cg) < uint32(ch)) + aS
	aU = aT << (uint(ce) % 32)
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[184])))
	aV = int32(uint32(d2) >> 21)
	if 52 < uint32(aT) {
		cj = 1547
		goto ay
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[185])))
	ci = int32(uint32(d3) >> 21)
	if aT == 0 {
		ck = b7
		aW = ci
		goto az
	}
	cj = ci
ay:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[186])))
	ck = d4 & 2097151
	aW = cj
az:
	if aW+(aV^-1) == 0 {
		aY = aV
		goto w
	}
	cl = 0
	ah = aV
aA:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[187]))))
	cm = cl + d5
	if uint32(b-ck) < uint32(cm) {
		aY = ah
		goto w
	}
	aX = ah + 1
	if aW+-1 != aX {
		cl = cm
		ah = aX
		goto aA
	}
	aY = aX
w:
	if aY&1 != 0 {
		goto a
	}
	if uint32(b) < 178 {
		goto c
	}
	cn = 0
	if uint32(b) < 71248 {
		goto aB
	}
	aZ = 22
aC:
	co = aZ + 11
	d6 = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[188])))
	if uint32(b) < uint32(d6&2097151) {
		goto aD
	}
	a0 = co
aE:
	cp = a0 + 5
	d7 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[188])))
	if uint32(b) < uint32(d7&2097151) {
		goto aF
	}
	a1 = cp
aG:
	cq = a1 + 3
	d8 = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[188])))
	if uint32(b) < uint32(d8&2097151) {
		goto aH
	}
	a2 = cq
aI:
	cr = a2 + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[188])))
	if uint32(b) < uint32(d9&2097151) {
		goto aJ
	}
	a3 = cr
aK:
	cs = a3 + 1
	ea = *(*int32)(unsafe.Add(a, uint32(cs<<2)+uint32(_consts[188])))
	if uint32(b) < uint32(ea&2097151) {
		goto aL
	}
	a4 = cs
aM:
	ct = 2
	eb = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(ct)%32))+uint32(_consts[188])))
	cu = 11
	cv = eb << (uint(cu) % 32)
	cw = b << (uint(cu) % 32)
	a5 = base.B2i32(cv == cw) + base.B2i32(uint32(cv) < uint32(cw)) + a4
	a6 = a5 << (uint(ct) % 32)
	ec = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[188])))
	a7 = int32(uint32(ec) >> 21)
	if 42 < uint32(a5) {
		cy = 295
		goto aN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[189])))
	cx = int32(uint32(ed) >> 21)
	if a5 == 0 {
		cz = cn
		a8 = cx
		goto aO
	}
	cy = cx
aN:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[190])))
	cz = ee & 2097151
	a8 = cy
aO:
	if a8+(a7^-1) == 0 {
		ba = a7
		goto x
	}
	cA = 0
	ai = a7
aP:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[191]))))
	cB = cA + ef
	if uint32(b-cz) < uint32(cB) {
		ba = ai
		goto x
	}
	a9 = ai + 1
	if a8+-1 != a9 {
		cA = cB
		ai = a9
		goto aP
	}
	ba = a9
x:
	if ba&1 != 0 {
		goto a
	}
c:
	eg = m.G0
	A = eg - 16
	m.G0 = A
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(eh)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	if l == 0 {
		goto j
	}
	if uint32(l) < uint32(R) {
		goto aQ
	}
	if l == R {
		goto j
	}
aR:
	Fn8634(m, bb, R, l, R, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k == P {
		goto aS
	}
	af = az + k
	Q = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if Q <= -1 {
		goto aT
	}
	b = Q & 255
k:
	m.G0 = z + 16
	goto ai
ad:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(az+k))))
	if dG < -64 {
		goto ae
	}
	goto h
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	b = bO<<6 | dJ&63 | aA<<18&1835008
	goto k
aS:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16778016, z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bN = dH & 63
	aA = Q & 31
	if !(4294967263 < uint32(Q)) {
		b = aA<<6 | bN
		goto k
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bO = bN<<6 | dI&63
	if 4294967280 <= uint32(Q) {
		goto aU
	}
	b = bO | aA<<12
	goto k
a:
	cL = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+80))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cM == E {
		an = cL
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(D)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+84))
	ew = Fn11568(m, l1)
	a = m.M
	if ew != 10 {
		goto aV
	}
	if bg == -1 {
		goto aW
	}
	cO = 1
	cP = cO
	cQ = bg + cO
aX:
	bh = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bh) {
		goto aY
	}
	bi = 1
y:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cP
	*(*int32)(unsafe.Add(a, uint32(D)+84)) = cQ
	o = bi + cM
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto l
	}
	if uint32(o) < uint32(E) {
		goto aZ
	}
	if o == E {
		goto l
	}
a0:
	Fn8634(m, bj, E, o, E, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if int32(1)<<(uint(bQ)%32)&21 != 0 {
		goto a
	}
	goto al
aj:
	if b == 95 {
		goto a
	}
	if uint32(b&2097119+-65) < 26 {
		goto a
	}
	if uint32(b) < 170 {
		goto c
	}
	bR = 0
	if uint32(b) < 101595 {
		goto a1
	}
	aB = 27
a2:
	bS = aB + 13
	dM = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dM&2097151) {
		goto a3
	}
	aC = bS
a4:
	bT = aC + 7
	dN = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dN&2097151) {
		goto a5
	}
	aD = bT
a6:
	bU = aD + 3
	dO = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dO&2097151) {
		goto a7
	}
	aE = bU
a8:
	bV = 2
	bW = aE + bV
	dP = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(bV)%32))+uint32(_consts[184])))
	if uint32(b) < uint32(dP&2097151) {
		goto a9
	}
	aF = bW
ba:
	bX = aF + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(bX<<2)+uint32(_consts[184])))
	if uint32(b) < uint32(dQ&2097151) {
		goto bb
	}
	aG = bX
bc:
	bY = 2
	dR = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(bY)%32))+uint32(_consts[184])))
	bZ = 11
	b0 = dR << (uint(bZ) % 32)
	b1 = b << (uint(bZ) % 32)
	aH = base.B2i32(b0 == b1) + base.B2i32(uint32(b0) < uint32(b1)) + aG
	aI = aH << (uint(bY) % 32)
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[184])))
	aJ = int32(uint32(dS) >> 21)
	if 52 < uint32(aH) {
		b3 = 1547
		goto bd
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	b2 = int32(uint32(dT) >> 21)
	if aH == 0 {
		b4 = bR
		aK = b2
		goto be
	}
	b3 = b2
bd:
	dU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[186])))
	b4 = dU & 2097151
	aK = b3
be:
	if aK+(aJ^-1) == 0 {
		aM = aJ
		goto z
	}
	b5 = 0
	ag = aJ
bf:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[187]))))
	b6 = b5 + dV
	if uint32(b-b4) < uint32(b6) {
		aM = ag
		goto z
	}
	aL = ag + 1
	if aK+-1 != aL {
		b5 = b6
		ag = aL
		goto bf
	}
	aM = aL
z:
	if aM&1 != 0 {
		goto a
	}
	goto c
a1:
	aB = bR
	goto a2
a3:
	aC = aB
	goto a4
a5:
	aD = aC
	goto a6
a7:
	aE = aD
	goto a8
a9:
	aF = aE
	goto ba
bb:
	aG = aF
	goto bc
am:
	aN = b7
	goto an
ao:
	aO = aN
	goto ap
aq:
	aP = aO
	goto ar
as:
	aQ = aP
	goto at
au:
	aR = aQ
	goto av
aw:
	aS = aR
	goto ax
aB:
	aZ = cn
	goto aC
aD:
	a0 = aZ
	goto aE
aF:
	a1 = a0
	goto aG
aH:
	a2 = a1
	goto aI
aJ:
	a3 = a2
	goto aK
aL:
	a4 = a3
	goto aM
m:
	cF = ak + bP
	if uint32(cF) < uint32(ak) {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if cG == -1 {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+84))
	en = m.G0
	C = en - 16
	m.G0 = C
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(eo)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	if n == 0 {
		goto n
	}
	if uint32(n) < uint32(T) {
		goto bg
	}
	if n == T {
		goto n
	}
bh:
	Fn8634(m, bd, T, n, T, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if 2048 <= uint32(B) {
		goto bj
	}
	ak = 2
	goto m
bk:
	if 128 <= uint32(B) {
		goto bi
	}
	ak = 1
	goto m
j:
	if l == R {
		goto bl
	}
	aj = bb + l
	S = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if S <= -1 {
		goto bm
	}
	B = S & 255
o:
	m.G0 = A + 16
	goto bk
aQ:
	ei = int32(*(*int8)(unsafe.Add(a, uint32(bb+l))))
	if ei < -64 {
		goto aR
	}
	goto j
bn:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	B = cD<<6 | el&63 | bc<<18&1835008
	goto o
bl:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(A+4)
	Fn8594(m, 16778016, A+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	cC = ej & 63
	bc = S & 31
	if !(4294967263 < uint32(S)) {
		B = bc<<6 | cC
		goto o
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	cD = cC<<6 | ek&63
	if 4294967280 <= uint32(S) {
		goto bn
	}
	B = cD | bc<<12
	goto o
bj:
	if uint32(B) < 65536 {
		goto bo
	}
	cE = 4
bp:
	ak = cE
	goto m
bo:
	cE = 3
	goto bp
bq:
	if c == 0 {
		bf = 1
		goto A
	}
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn12723(m, c)
	a = m.M
	if am == 0 {
		goto V
	}
	if c == 0 {
		bf = am
		goto A
	}
	base.MemoryCopy(m, am, et, c)
	bf = am
A:
	cJ = 1
	eu = base.B2i32(V == 10)
	if V == 10 {
		goto br
	}
	cK = cG + cJ
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = em + eu
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19
	ev = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ev
	e8 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e8
	goto b
n:
	if n == T {
		goto bt
	}
	al = bd + n
	U = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if U <= -1 {
		goto bu
	}
	V = U & 255
p:
	m.G0 = C + 16
	goto bq
bg:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(bd+n))))
	if ep < -64 {
		goto bh
	}
	goto n
bv:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	V = cI<<6 | es&63 | be<<18&1835008
	goto p
bt:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(C+4)
	Fn8594(m, 16778016, C+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	cH = eq & 63
	be = U & 31
	if !(4294967263 < uint32(U)) {
		V = be<<6 | cH
		goto p
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	cI = cH<<6 | er&63
	if 4294967280 <= uint32(U) {
		goto bv
	}
	V = cI | be<<12
	goto p
br:
	cK = cJ
	goto bs
bw:
	if an != 0 {
		goto J
	}
	goto ab
d:
	goto bw
aW:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if cN != -1 {
		cP = cN + 1
		cQ = bg
		goto aX
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if !(2048 <= uint32(bh)) {
		bi = 2
		goto y
	}
	if uint32(bh) < 65536 {
		goto bx
	}
	cR = 4
by:
	bi = cR
	goto y
bx:
	cR = 3
	goto by
l:
	if o == E {
		an = cL
		goto d
	}
	cS = 1
	ey = int32(*(*int8)(unsafe.Add(a, uint32(bj+o))))
	if -1 < ey {
		an = cS
		goto d
	}
	an = cS
	goto d
aZ:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(bj+o))))
	if ex < -64 {
		goto a0
	}
	goto l
bz:
	if i == f {
		goto bA
	}
	g = i - f
	t = Fn12723(m, g)
	a = m.M
	if t == 0 {
		goto T
	}
	eM = base.B2i32(g == 0)
	if g == 0 {
		goto bB
	}
	base.MemoryCopy(m, t, I+f, g)
bB:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if eN != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = -1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+60))
	switch Z {
	case 0:
		K = Z
		goto bC
	case 1:
		aa = 0
		goto bD
	default:
	}
	br = 0
	bs = Z
bE:
	c6 = int32(uint32(bs) >> 1)
	c7 = c6 + br
	c8 = c5 + c7*40
	eO = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	if uint32(bt) < uint32(g) {
		goto bF
	}
	bu = g
bG:
	bv = 0
	if bu == bv {
		aq = bv
		goto B
	}
	bw = eO
	bx = t
	c9 = bu
bH:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if da != db {
		goto bI
	}
	dc = 1
	dd = c9 + -1
	if dd != 0 {
		bw = bw + dc
		bx = bx + dc
		c9 = dd
		goto bH
	}
	aq = bv
B:
	if aq != 0 {
		goto bJ
	}
	de = bt - g
bK:
	if 0 < de {
		goto bL
	}
	by = c7
bM:
	df = bs - c6
	if 1 < uint32(df) {
		br = by
		bs = df
		goto bE
	}
	aa = by
bD:
	ab = c5 + aa*40
	eP = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if uint32(bz) < uint32(g) {
		goto bN
	}
	bA = g
bO:
	bB = 0
	if bA == bB {
		ar = bB
		goto C
	}
	bC = eP
	bD = t
	dg = bA
bP:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dh != di {
		goto bQ
	}
	dj = 1
	dk = dg + -1
	if dk != 0 {
		bC = bC + dj
		bD = bD + dj
		dg = dk
		goto bP
	}
	ar = bB
C:
	if ar != 0 {
		goto bR
	}
	bE = bz - g
bS:
	if bE == 0 {
		goto bT
	}
	K = int32(uint32(bE)>>31) + aa
bC:
	bF = Fn12723(m, g)
	a = m.M
	if bF == 0 {
		goto R
	}
	if g == 0 {
		goto bU
	}
	base.MemoryCopy(m, bF, t, g)
bU:
	L = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(L) < uint32(K) {
		goto Q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if L != eQ {
		goto D
	}
	as = e + 52
	eR = m.G0
	u = eR - 16
	m.G0 = u
	bG = 4
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	eS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dm = dl << 1
	if uint32(bG) < uint32(dm) {
		goto bV
	}
	bH = bG
bW:
	Fn12063(m, u+bG, dl, eS, bH, 4, 40)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eT != 1 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, eU, eV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	c2 = 8
	c3 = 0
	eL = m.G0
	J = eL - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 19781172
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d + c2
	c4 = 19778732
	Fn9160(m, c3, J+c2, c4, J+12, c4, c3, J, 19781192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c1
	dt = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dt
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c1
	if c != 0 {
		goto bZ
	}
	bq = 1
E:
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fb
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto b
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	if Y != 62 {
		goto bY
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+80))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cV == H {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+84))
	eF = Fn11568(m, l1)
	a = m.M
	if eF != 10 {
		goto b1
	}
	if bm == -1 {
		goto b2
	}
	cX = 1
	cY = cX
	cZ = bm + cX
b3:
	bn = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bn) {
		goto b4
	}
	bo = 1
F:
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cY
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = cZ
	q = bo + cV
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = q
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto q
	}
	if uint32(q) < uint32(H) {
		goto b5
	}
	if q == H {
		goto q
	}
b6:
	Fn8634(m, bp, H, q, H, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if p == W {
		goto b7
	}
	ao = bk + p
	X = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if X <= -1 {
		goto b8
	}
	Y = X & 255
r:
	m.G0 = F + 16
	goto b0
Z:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(bk+p))))
	if eB < -64 {
		goto aa
	}
	goto g
b9:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	Y = cU<<6 | eE&63 | bl<<18&1835008
	goto r
b7:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(F+4)
	Fn8594(m, 16778016, F+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	cT = eC & 63
	bl = X & 31
	if !(4294967263 < uint32(X)) {
		Y = bl<<6 | cT
		goto r
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	cU = cT<<6 | eD&63
	if 4294967280 <= uint32(X) {
		goto b9
	}
	Y = cU | bl<<12
	goto r
ca:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(f) {
		goto s
	}
	if uint32(c) < uint32(i) {
		goto s
	}
	if f == 0 {
		goto cb
	}
	eI = int32(*(*int8)(unsafe.Add(a, uint32(I+f))))
	if eI < -64 {
		goto s
	}
cb:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(I+i))))
	if -65 < eJ {
		goto bz
	}
s:
	Fn11158(m, I, c, f, i, 19781176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ca
b2:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	if cW != -1 {
		cY = cW + 1
		cZ = bm
		goto b3
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	if !(2048 <= uint32(bn)) {
		bo = 2
		goto F
	}
	if uint32(bn) < 65536 {
		goto cc
	}
	c0 = 4
cd:
	bo = c0
	goto F
cc:
	c0 = 3
	goto cd
q:
	if q == H {
		goto e
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(bp+q))))
	if -1 < eH {
		goto e
	}
	goto e
b5:
	eG = int32(*(*int8)(unsafe.Add(a, uint32(bp+q))))
	if eG < -64 {
		goto b6
	}
	goto q
bZ:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn12723(m, c)
	a = m.M
	if ap == 0 {
		goto U
	}
	if c == 0 {
		bq = ap
		goto E
	}
	base.MemoryCopy(m, ap, eK, c)
	bq = ap
	goto E
bA:
	if c != 0 {
		goto ce
	}
	bI = 1
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto b
bT:
	if uint32(Z) <= uint32(aa) {
		goto cf
	}
	fc = *(*int64)(unsafe.Add(a, uint32(ab)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(ab)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(ab)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fe
	if c != 0 {
		goto cg
	}
	dq = 1
	dr = 0
ch:
	ff = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fh
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dr
	Fn12726(m, t)
	a = m.M
	goto b
bF:
	bu = bt
	goto bG
bI:
	aq = da - db
	goto B
bJ:
	de = aq
	goto bK
bL:
	by = br
	goto bM
bN:
	bA = bz
	goto bO
bQ:
	ar = dh - di
	goto C
bR:
	bE = ar
	goto bS
D:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = eX + K*40
	if uint32(L) <= uint32(K) {
		goto H
	}
	dn = (L - K) * 40
	if dn == 0 {
		goto H
	}
	base.MemoryCopy(m, h+40, h, dn)
H:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l2
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	do = 1
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = L + do
	eY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eY + do
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
bV:
	bH = dm
	goto bW
bX:
	eW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bH
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = eW
	m.G0 = u + 16
	goto D
cf:
	e4 = m.G0
	r = e4 - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	du = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = du | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = du | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19779720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	eZ = m.G0
	ac = eZ - 16
	m.G0 = ac
	if 1 <= uint32(c) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	e0 = Fn12730(m, ac+12, 4, c)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if e0 != 0 {
		goto cj
	}
	dp = e1
ck:
	at = dp
cl:
	m.G0 = ac + 16
	if at == 0 {
		goto P
	}
	if c == 0 {
		goto cm
	}
	base.MemoryCopy(m, at, I, c)
cm:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dq = at
	dr = e3 + 1
	goto ch
ci:
	e2 = Fn12722(m, c)
	a = m.M
	at = e2
	goto cl
cj:
	dp = 0
	goto ck
ce:
	au = Fn12723(m, c)
	a = m.M
	if au == 0 {
		goto O
	}
	if c == 0 {
		bI = au
		goto G
	}
	base.MemoryCopy(m, au, I, c)
	bI = au
	goto G
N:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = Fn12723(m, f)
	a = m.M
	if aw == 0 {
		goto M
	}
	if f == 0 {
		bJ = aw
		goto t
	}
	base.MemoryCopy(m, aw, e7, f)
	bJ = aw
	goto t
}
func Fn12294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bN, b, d, E, bO, aD, Q, bP, aE, bQ, k, F, aF, bR, bS, l int32
	var K, bT, n, R, aG, aH, bU, aI, aJ, S, T, bV, bW, bX, bY, G int32
	var c, bZ, b0, H, aK, b1, b2, b3, U, aL, aM, aN, aO, aP, aQ, b4 int32
	var V, aR, aS, b5, aT, aU, I, aV, aW, aX, b6, b7, o, y, z, W int32
	var L, b8, aY, p, aZ, X, a0, b9, ca, e, cb, a1, f, Y, Z, aa int32
	var cc, a2, cd, q, ab, a3, a4, ce, a5, a6, ac, ad, cf, cg, ch, ci int32
	var cj, ck, ae, af, a7, a8, a9, ba, cl, cm, cn, co, cp, bb, r, A int32
	var B, ag, N, cq, bc, s, bd, ah, be, cr, cs, g, ct, bf, h, ai int32
	var aj, ak, cu, bg, cv, t, al, bh, bi, cw, bj, bk, am, an, cx, cy int32
	var cz, cA, cB, cC, ao, ap, bl, bm, bn, cD, cE, bo, bp, C, bq, br int32
	var cF, O, cG, u, aq, bs, bt, cH, bu, bv, ar, as, cI, cJ, cK, cL int32
	var bw, bx, cM, by, bz, bA, cN, J, v, D, at, P, cO, bB, w, bC int32
	var au, bD, cP, cQ, i, cR, bE, j, av, aw, ax, cS, bF, cT, x, ay int32
	var bG, bH, cU, bI, bJ, az, aA, cV, cW, cX, cY, cZ, c0, aB, aC, bK int32
	var bL, bM int32
	var c1, c2 int64
	bN = m.G0
	b = bN - 64
	m.G0 = b
	if l4 == l5 {
		goto d
	}
	d = l4
z:
	E = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if E <= -1 {
		goto A
	}
	k = d + 1
	F = E & 255
c:
	switch F + -9 {
	case 0, 1, 4:
		goto B
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto C
	case 26:
		goto D
	default:
	}
	if F == 63 {
		goto E
	}
C:
	Fn8594(m, 20106180, 135, 20106248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+bL))) = bM
	m.G0 = b + 64
	return
f:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cF != C {
		goto g
	}
	O = 1
	cG = m.G0
	u = cG - 16
	m.G0 = u
	aq = O + C
	if uint32(O) <= uint32(aq) {
		goto F
	}
	bs = 0
	Fn8633(m, bs, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11158(m, c, G, 0, l3, 20105228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = cE
	bp = cD
	C = bn
	bq = 1
	br = l
	goto f
j:
	bL = 8
	bM = bm
	goto e
E:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bS != l {
		goto k
	}
	K = 1
	bT = m.G0
	n = bT - 16
	m.G0 = n
	R = K + l
	if uint32(K) <= uint32(R) {
		goto G
	}
	aG = 0
	Fn8633(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = k
	bp = l5
	C = bR
	bq = 0
	br = 0
	goto f
d:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	bm = aF
	goto j
A:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aD = bO & 63
	Q = E & 31
	if !(4294967263 < uint32(E)) {
		k = d + 2
		F = Q<<6 | aD
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aE = aD<<6 | bP&63
	if !(4294967280 <= uint32(E)) {
		k = d + 3
		F = aE | Q<<12
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	k = d + 4
	F = aE<<6 | bQ&63 | Q<<18&1835008
	goto c
B:
	if k != l5 {
		d = k
		goto z
	}
	goto d
k:
	G = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = 63
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(base.B2i32(b0 == 0))
	if l2&255 == 2 {
		goto H
	}
	H = 20105796
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aK == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(l3) <= uint32(l) {
		goto J
	}
	if l3 == G {
		goto l
	}
	goto h
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = 8
	aJ = aH << 1
	if uint32(R) < uint32(aJ) {
		goto K
	}
	S = R
L:
	if uint32(S) < uint32(aI) {
		goto M
	}
	T = S
N:
	Fn12274(m, n+4, aH, bU, T, K, K)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bV != 1 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bW, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	S = aJ
	goto L
M:
	T = aI
	goto N
O:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bY
	m.G0 = n + 16
	goto k
H:
	H = 20105780
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bm = 0
	goto j
n:
	a8 = G
	a9 = c
P:
	Fn12298(m, b+40, b+20)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ba == 2 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	m.T0[cn].(func(*base.Module, int32, int32, int32, int32))(m, b+52, aK, cl, cm)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = co
	A = bb
	B = a8
	ag = a9
Q:
	if r == 0 {
		goto R
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.I32_extend8_s(N) <= -1 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(N)>>3)&28)))
	if int32(uint32(cq)>>(uint(N)%32))&1 != 0 {
		goto o
	}
	bc = 1
	s = bc
S:
	if r != s {
		goto T
	}
	h = r
	ai = 0
	aj = A
	ak = bc
p:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= uint32(cu-B) {
		ao = B
		ap = ag
		goto q
	}
	bg = 1
	cv = m.G0
	t = cv - 16
	m.G0 = t
	al = h + B
	if uint32(h) <= uint32(al) {
		goto U
	}
	bh = 0
	Fn8633(m, bh, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = G
	aW = c
V:
	Fn12298(m, b+40, b+20)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aX == 2 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = b6
	y = b7
	z = aV
	W = aW
W:
	if o == 0 {
		goto X
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.I32_extend8_s(L) <= -1 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(L)>>3)&28)))
	if int32(uint32(b8)>>(uint(L)%32))&1 != 0 {
		goto r
	}
	aY = 1
	p = aY
Y:
	if o != p {
		goto Z
	}
	f = o
	Y = 0
	Z = y
	aa = aY
s:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) <= uint32(cc-z) {
		ae = z
		af = W
		goto t
	}
	a2 = 1
	cd = m.G0
	q = cd - 16
	m.G0 = q
	ab = f + z
	if uint32(f) <= uint32(ab) {
		goto aa
	}
	a3 = 0
	Fn8633(m, a3, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	switch l3 + -3 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		goto b
	}
J:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c+l3))))
	if b2 < -64 {
		goto h
	}
	goto l
a:
	if I == 0 {
		goto n
	}
	goto b
ae:
	if uint32(aQ) < 26228 {
		goto af
	}
	aU = 1
ag:
	I = aU
	goto a
ad:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = 8
	aS = int32(uint32((V^base.I32_rotr(V, int32(16)))&-16711936)>>(uint(aR)%32)) ^ base.I32_rotr(V, aR)
	if aS != 1752462448 {
		goto ah
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	I = b5 + -115
	goto a
ab:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aP = 8
	aQ = (aO<<(uint(aP)%32) | int32(uint32(aO)>>(uint(aP)%32))) & 65535
	if aQ != 26228 {
		goto ae
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	I = b4 + -112
	goto a
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b3 == 1886680168 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = 8
	aM = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(aL)%32)) ^ base.I32_rotr(U, aL)
	aN = 1718185061
	I = base.B2i32(uint32(aN) < uint32(aM)) - base.B2i32(uint32(aM) < uint32(aN))
	goto a
ah:
	if uint32(aS) < 1752462448 {
		goto ai
	}
	aT = 1
aj:
	I = aT
	goto a
ai:
	aT = -1
	goto aj
af:
	aU = -1
	goto ag
r:
	a1 = 3
	f = a1
	Y = o + -1
	Z = L*a1 + 19762264
	aa = y + 1
	goto s
u:
	if uint32(o) <= uint32(p+-1) {
		goto ak
	}
	f = p
	Y = o - p
	Z = y
	aa = aZ
	goto s
X:
	if aX&1 == 0 {
		aV = z
		aW = W
		goto V
	}
	bn = z
	goto i
Z:
	aZ = y + p
	X = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if X <= -1 {
		goto u
	}
	a0 = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(X)>>3)&536870908)))
	if int32(uint32(b9)>>(uint(X)%32))&a0 == 0 {
		p = p + a0
		goto Y
	}
	goto u
ak:
	ca = m.G0
	e = ca - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if f == 0 {
		goto al
	}
	base.MemoryCopy(m, af+ae, Z, f)
al:
	a7 = ae + f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7
	o = Y
	y = aa
	z = a7
	W = af
	goto W
am:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = ck
	af = cj
	goto t
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = 8
	a6 = a4 << 1
	if uint32(ab) < uint32(a6) {
		goto an
	}
	ac = ab
ao:
	if uint32(ac) < uint32(a5) {
		goto ap
	}
	ad = ac
aq:
	Fn12274(m, q+4, a4, ce, ad, a2, a2)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cf != 1 {
		goto ar
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, cg, ch)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = a6
	goto ao
ap:
	ad = a5
	goto aq
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ci
	m.G0 = q + 16
	goto am
o:
	bf = 3
	h = bf
	ai = r + -1
	aj = N*bf + 19762264
	ak = A + 1
	goto p
v:
	if uint32(r) <= uint32(s+-1) {
		goto as
	}
	h = s
	ai = r - s
	aj = A
	ak = bd
	goto p
R:
	if !(cp < 1) {
		Fn12726(m, bb)
		a = m.M
	}
	if ba&1 == 0 {
		a8 = B
		a9 = ag
		goto P
	}
	bn = B
	goto i
T:
	bd = A + s
	ah = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	if ah <= -1 {
		goto v
	}
	be = 1
	cr = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(ah)>>3)&536870908)))
	if int32(uint32(cr)>>(uint(ah)%32))&be == 0 {
		s = s + be
		goto S
	}
	goto v
as:
	cs = m.G0
	g = cs - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19778828
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if h == 0 {
		goto at
	}
	base.MemoryCopy(m, ap+ao, aj, h)
at:
	bl = ao + h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	r = ai
	A = ak
	B = bl
	ag = ap
	goto Q
au:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = cC
	ap = cB
	goto q
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = 8
	bk = bi << 1
	if uint32(al) < uint32(bk) {
		goto av
	}
	am = al
aw:
	if uint32(am) < uint32(bj) {
		goto ax
	}
	an = am
ay:
	Fn12274(m, t+4, bi, cw, an, bg, bg)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cx != 1 {
		goto az
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, cy, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	am = bk
	goto aw
ax:
	an = bj
	goto ay
az:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA
	m.G0 = t + 16
	goto au
g:
	bw = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = 35
	*(*uint8)(unsafe.Add(a, uint32(bx+C))) = uint8(cM)
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	by = bw
	bz = bx
aA:
	Fn12296(m, b+8, b+20)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bA == 0 {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = by
	v = cN
	D = bA
	at = bz
aC:
	if v == 0 {
		by = J
		bz = at
		goto aA
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.I32_extend8_s(P) <= -1 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>3)&28)+uint32(_consts[192])))
	if int32(uint32(cO)>>(uint(P)%32))&1 != 0 {
		goto w
	}
	bB = 1
	w = bB
aD:
	if v != w {
		goto aE
	}
	j = v
	av = 0
	aw = D
	ax = bB
x:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(cS-J) {
		aB = J
		aC = at
		goto y
	}
	bF = 1
	cT = m.G0
	x = cT - 16
	m.G0 = x
	ay = j + J
	if uint32(j) <= uint32(ay) {
		goto aF
	}
	bG = 0
	Fn8633(m, bG, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	goto g
F:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = 8
	bv = bt << 1
	if uint32(aq) < uint32(bv) {
		goto aH
	}
	ar = aq
aI:
	if uint32(ar) < uint32(bu) {
		goto aJ
	}
	as = ar
aK:
	Fn12274(m, u+4, bt, cH, as, O, O)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cI != 1 {
		goto aL
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, cJ, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ar = bv
	goto aI
aJ:
	as = bu
	goto aK
aL:
	cL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cL
	m.G0 = u + 16
	goto aG
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = bq
	bL = 12
	bM = C
	goto e
w:
	bE = 3
	j = bE
	av = v + -1
	aw = P*bE + 19762264
	ax = D + 1
	goto x
aM:
	if uint32(v) <= uint32(w+-1) {
		goto aN
	}
	j = w
	av = v - w
	aw = D
	ax = bC
	goto x
aE:
	bC = D + w
	au = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if au <= -1 {
		goto aO
	}
	bD = 1
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>3)&536870908)+uint32(_consts[192])))
	if int32(uint32(cP)>>(uint(au)%32))&bD == 0 {
		w = w + bD
		goto aD
	}
aO:
	goto aM
aN:
	cQ = m.G0
	i = cQ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19778828
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if j == 0 {
		goto aP
	}
	base.MemoryCopy(m, aC+aB, aw, j)
aP:
	bK = aB + j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bK
	J = bK
	v = av
	D = ax
	at = aC
	goto aC
aQ:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = c0
	aC = cZ
	goto y
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = 8
	bJ = bH << 1
	if uint32(ay) < uint32(bJ) {
		goto aR
	}
	az = ay
aS:
	if uint32(az) < uint32(bI) {
		goto aT
	}
	aA = az
aU:
	Fn12274(m, x+4, bH, cU, aA, bF, bF)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cV != 1 {
		goto aV
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	az = bJ
	goto aS
aT:
	aA = bI
	goto aU
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cY
	m.G0 = x + 16
	goto aQ
}
func Fn12417(m *base.Module, l0 float64) float64 {
	return base.F64_sqrt(l0)
}
