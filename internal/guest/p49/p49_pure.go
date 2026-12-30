//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48"
	"unsafe"
)

func Fn64(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, b, bc, Y, Z, E, aa, bd, be, F, u, bf, bg, bh, ab, ac int32
	var bi, ad, G, H, bj, bk, ae, I, af, ag, ah, J, bl, ai, bm, aj int32
	var K, L, ak, bn, al, j, v, bo, bp, am, bq, N, an, O, P, ao int32
	var Q, w, br, bs, ap, bt, aq, ar, bu, as, at, e, bv, bw, x, bx int32
	var by, R, bz, au, y, av, aw, ax, S, k, T, l, ay, az, aA, aB int32
	var z, A, aC, aD, bA, aE, aF, g, n, bB, f, bC, bD, bE, bF, bG int32
	var h, aG, bH, aH, o, U, c, bI, bJ, aI, aJ, aK, V, aL, W, aM int32
	var aN, p, bK, bL, aO, aP, aQ, B, aR, X, aS, aT, bM, bN, bO, aU int32
	var bP, bQ, bR, aV, aW, bS, aX, bT, bU, bV, bW, C, bX, bY, q, i int32
	var bZ, aY, aZ, a0, a1, b0, a2, b1, a3, b2, a4, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, a5, a6, a7, ce, r, s, t, a8, cf, cg int32
	var D, a9, ba, d int32
	var ch int64
	_, _, _, _, _, _ = bg, bV, b2, b4, b7, cg
	bb = m.G0
	b = bb - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = Fn451(m, bc, b)
	a = m.M
	if Y != 56 {
		J = Y
		goto q
	}
	Z = l0 + 76
	E = l0 + 80
	aa = l0 + 72
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = bd - be
	u = Fn2362(m, F+1)
	a = m.M
	if u == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = Fn12688(m, u, bf, F)
	a = m.M
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(u+F))) = uint8(bh)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(ac+464)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ad) < uint32(G) {
		ae = ab
		I = ad
		af = ac
		goto s
	}
	H = Fn2364(m, ab, G<<4)
	a = m.M
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = G << 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = H
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = H
	I = bj
	af = bk
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
	ag = ae + I<<3
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = u
	ah = Fn451(m, af, b)
	a = m.M
	if ah == 56 {
		goto r
	}
	J = ah
q:
	if J != 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bl != 256 {
		goto g
	}
	ai = l0 + 44
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bm == 0 {
		goto g
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if ak == aj {
		j = K
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	if bn&2 != 0 {
		j = K
		goto h
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(L+44))) = al
	*(*int32)(unsafe.Add(a, uint32(L+452))) = al - ak
	j = K
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if v == bo {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = v
	at = bp
u:
	e = *(*int32)(unsafe.Add(a, uint32(at+as<<2)))
	if j != 1 {
		g = j
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = bv - bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if x < bx {
		goto v
	}
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = bB - n
	if -1 < f {
		goto w
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bD, 16907759)
	a = m.M
	c = bC
d:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	if c == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	aI = Fn1567(m, bJ, c)
	a = m.M
	if aI < 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if -1 < aI {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		d = -1
		goto a
	}
	W = -1
	aM = aL + W
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		d = W
		goto a
	}
	Fn2144(m, V)
	a = m.M
	d = W
a:
	m.G0 = b + 32
	return d
n:
	d = -1
	goto a
e:
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = Fn1132(m, cf)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if D == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 1
	j = J
	goto h
t:
	am = l0 + 4
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	N = Fn2364(m, bq, v<<3)
	a = m.M
	if N == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	an = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	P = v << 1
	if P <= O {
		ar = N
		goto o
	}
	ao = l0 + 4
	Q = O
	w = O << 2
y:
	br = Fn2363(m, 1, 36)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(bs+w))) = br
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap+w)))
	if bt != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Q
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(an))) = P
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	as = bu
	at = ar
	goto u
A:
	ar = ap
	goto o
z:
	aq = Q + 1
	if P != aq {
		Q = aq
		w = w + 4
		goto y
	}
	goto A
v:
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	R = *(*int32)(unsafe.Add(a, uint32(by+x<<2)))
	if R == 0 {
		g = 1
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if bz == -1 {
		g = 1
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = R
B:
	av = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if av != -1 {
		goto C
	}
	g = 1
	goto c
D:
	g = 1
	goto c
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != 0 {
		goto E
	}
	aE = 0
F:
	if aE == 0 {
		g = av
		goto c
	}
	aF = y + 8
	if aF != 0 {
		y = aF
		goto B
	}
	goto D
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax != 0 {
		goto G
	}
	aC = au
	aD = 0
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = aD - bA
	goto F
G:
	S = aw + 1
	k = au
	T = x + -1
	l = ax
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l&255 != ay {
		z = k
		A = l
		goto k
	}
	if ay == 0 {
		z = k
		A = l
		goto k
	}
	if T == 0 {
		z = k
		A = l
		goto k
	}
	az = 1
	aA = k + az
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aB != 0 {
		S = S + az
		k = aA
		T = T + -1
		l = aB
		goto I
	}
	z = aA
	A = 0
k:
	aC = z
	aD = A & 255
	goto H
w:
	if n == 0 {
		goto J
	}
	if f == 1 {
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		c = bE*24 + 20268852
		goto d
	}
J:
	if f == 0 {
		c = 20268832
		goto d
	}
	if !(uint32(f) < 2147483631) {
		bF = 0
		bG = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bG, 16928966)
		a = m.M
		c = bF
		goto d
	}
	h = Fn2372(m, f+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aG + 1
L:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = f
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f+16))) = uint8(bH)
	o = h
M:
	if n == 0 {
		U = o
		goto l
	}
	if f == 0 {
		U = o
		goto l
	}
	base.MemoryCopy(m, o+16, n, f)
	c = o
	goto d
l:
	c = U
	goto d
K:
	aH = Fn4137(m)
	a = m.M
	if aH != 0 {
		o = aH
		goto M
	}
	U = 0
	goto l
x:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aN
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == aN {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aO = Fn1567(m, bL, p)
	a = m.M
	if aO < 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < aO {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		d = -1
		goto a
	}
	X = -1
	aS = aR + X
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		d = X
		goto a
	}
	Fn2144(m, B)
	a = m.M
	d = X
	goto a
p:
	ch = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = ch
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(aT+464)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bM != bN {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = bO + aU
	aW = bP + aU
P:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aV
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bS
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aW
	aX = l0 + 12
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bT + 1
	if j == 67 {
		goto Q
	}
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto p
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = bQ
	aW = bR
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(aT+32)))
	if bU == 22 {
		bV = Fn91(m, l0, 0)
		a = m.M
		d = -1
		goto a
	}
	bW = m.G0
	C = bW - 16
	m.G0 = C
	bX = Fn4117(m)
	a = m.M
	if bX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bY = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i+32)))
	switch bZ + -11 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		r = q
		s = 16890089
		t = bY
		goto f
	default:
	case 4:
		goto T
	case 7:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 14:
		goto X
	case 18:
		goto Y
	}
	r = q
	s = 16862623
	t = 0
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+464)))
	Fn87(m, l0, r, a8, t, a8, -1, s, 0)
	a = m.M
b:
	m.G0 = C + 16
	d = -1
	goto a
Y:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ce, 16905300)
	a = m.M
	goto b
X:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a5 = cc ^ -1 + cd
	a6 = 0
	if a6 < a5 {
		goto Z
	}
	a7 = a6
aa:
	r = q
	s = 16866770
	t = a7
	goto f
V:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	r = cb
	s = 16881221
	t = ca
	goto f
U:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	r = b9
	s = 16881170
	t = b8
	goto f
T:
	b7 = Fn4137(m)
	a = m.M
	goto b
S:
	b5 = Fn4117(m)
	a = m.M
	if b5 != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4114(m, b6)
	a = m.M
	goto b
W:
	a4 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	b4 = Fn88(m, l0, b3, a4, 16893685, a4)
	a = m.M
	goto b
R:
	aY = *(*int32)(unsafe.Add(a, uint32(i+480)))
	if aY != 0 {
		aZ = -1
		a0 = aY + aZ
		a1 = i + a0<<2
		b0 = *(*int32)(unsafe.Add(a, uint32(a1+1484)))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1+684)))
		b1 = int32(*(*int8)(unsafe.Add(a, uint32(i+a0+484))))
		*(*int32)(unsafe.Add(a, uint32(C))) = b1
		Fn87(m, l0, q, a2, b0, a2, aZ, 16950761, C)
		a = m.M
		goto b
	}
	a3 = 0
	b2 = Fn88(m, l0, q, a3, 16901317, a3)
	a = m.M
	goto b
Z:
	a7 = a5
	goto aa
}
func Fn86(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, ai, e, aj, z, ak, A, al, c, b, am, B, C, D, E, F int32
	var an, ao, q, G, H, ap, f, I, aq, l, ar, as, J, r, at, K int32
	var au, av, g, L, s, t, N, aw, n, ax, ay, az, O, P, aA, h int32
	var Q, R, aB, o, aC, aD, S, u, aE, T, aF, aG, i, U, v, w int32
	var V, aH, p, aI, aJ, aK, W, X, aL, Y, aM, Z, aN, aa, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, ab, ac, ad, aZ, j, k, d int32
	var ae, af, a0, x, ag, ah, a1 int32
	_, _, _, _, _, _, _ = ap, at, aA, aE, aL, aS, a1
	y = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if z == y {
		A = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ak
g:
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(b+32)))
	switch am + -11 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		j = c
		k = 16890089
		d = al
		goto b
	default:
	case 4:
		goto j
	case 7:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 14:
		goto n
	case 18:
		goto o
	}
	j = c
	k = 16862623
	d = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b+464)))
	af = 0
	a0 = m.G0
	x = a0 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = af
	ag = -5
	if d == ag {
		goto p
	}
	ah = d + 1
q:
	a1 = Fn89(m, l0, j, ae, ah, ae, 0, k, af)
	a = m.M
	m.G0 = x + 16
a:
	m.G0 = e + 16
	return -1
o:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aZ, 16905300)
	a = m.M
	goto a
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = aX ^ -1 + aY
	ac = 0
	if ac < ab {
		goto r
	}
	ad = ac
s:
	j = c
	k = 16866770
	d = ad
	goto b
l:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	j = aW
	k = 16881221
	d = aV
	goto b
k:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	j = aU
	k = 16881170
	d = aT
	goto b
j:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn1132(m, aR)
	a = m.M
	goto a
i:
	Y = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if Z == Y {
		aa = Y
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aN
t:
	if aa != 0 {
		goto a
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aQ, aP, aO)
	a = m.M
	goto a
m:
	h = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = 16893685
	aB = m.G0
	o = aB - 16
	m.G0 = o
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC == h {
		goto u
	}
	aD = Fn4117(m)
	a = m.M
	if aD != 0 {
		goto e
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	u = 0
	aE = Fn89(m, l0, Q, u, u, u, -1, R, h)
	a = m.M
e:
	m.G0 = o + 16
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(b+480)))
	if B == 0 {
		goto w
	}
	C = B + -1
	D = b + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D+1484)))
	F = *(*int32)(unsafe.Add(a, uint32(D+684)))
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+C+484))))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = m.G0
	q = ao - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	G = -5
	if E == G {
		goto x
	}
	H = E + 1
y:
	ap = Fn89(m, l0, c, F, H, F, 0, 16950761, e)
	a = m.M
	m.G0 = q + 16
	goto a
w:
	f = 0
	I = 16901317
	aq = m.G0
	l = aq - 16
	m.G0 = l
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == f {
		goto z
	}
	as = Fn4117(m)
	a = m.M
	if as != 0 {
		goto f
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	r = 0
	at = Fn89(m, l0, c, r, r, r, -1, I, f)
	a = m.M
f:
	m.G0 = l + 16
	goto a
x:
	H = G
	goto y
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if K != 0 {
		g = K
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+(J+-1)<<2)))
	g = av
B:
	L = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if L != -1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != N {
		goto D
	}
	n = 0
c:
	ax = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	az = *(*int32)(unsafe.Add(a, uint32(g+20)))
	O = ax + 1
	if O != 0 {
		goto E
	}
	P = -1
F:
	aA = Fn89(m, l0, c, ay, n, az, P, I, f)
	a = m.M
	goto f
C:
	n = L + 1
	goto c
D:
	if N == 0 {
		n = t - 0
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s+2708)))
	n = t - aw
	goto c
E:
	P = O
	goto F
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if T != 0 {
		i = T
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+(S+-1)<<2)))
	i = aG
G:
	U = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if U != -1 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != V {
		goto I
	}
	p = 0
d:
	aI = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	aJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	W = aI + 1
	if W != 0 {
		goto J
	}
	X = -1
K:
	aL = Fn89(m, l0, Q, aJ, p, aK, X, R, h)
	a = m.M
	goto e
H:
	p = U + 1
	goto d
I:
	if V == 0 {
		p = w - 0
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	p = w - aH
	goto d
J:
	X = W
	goto K
r:
	ad = ab
	goto s
p:
	ah = ag
	goto q
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, c, u, i, v, j, w, k, e, f, x, y, z, l, n, A int32
	var o, B, C, b, p, g, h, q, D, d, E, F, G, r, s, H int32
	_, _ = x, H
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		goto f
	}
	i = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if j == i {
		k = i
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = w
g:
	if k != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	f = 0
	x = Fn89(m, l0, l1, f, f, f, -1, l3, l4)
	a = m.M
a:
	m.G0 = c + 16
	return 0
h:
	if l2 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != e {
		goto d
	}
	z = Fn64(m, l0)
	a = m.M
	if -1 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if p != -1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != q {
		goto k
	}
	d = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = E + 1
	if r != 0 {
		goto l
	}
	s = -1
m:
	H = Fn89(m, l0, l1, F, d, G, s, l3, l4)
	a = m.M
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+o<<2)))
	b = C
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if n != 0 {
		b = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = A
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if l != 0 {
		b = l
		goto b
	}
	o = e + -1
	goto e
j:
	d = p + 1
	goto c
k:
	if q == 0 {
		d = h - 0
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+2708)))
	d = h - D
	goto c
l:
	s = r
	goto m
}
func Fn90(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn91(m, l0, 0)
	return -1
}
func Fn91(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aD, b, aE, aF, D, aG, E, aH, F, aI, aJ, G, aK, H, aL int32
	var d, I, J, aM, aN, K, g, L, r, N, aO, aP, c, aQ, s, O int32
	var aR, P, aS, Q, aT, t, R, S, T, U, aU, V, h, aV, i, aW int32
	var aX, W, u, aY, X, aZ, a0, e, Y, v, w, Z, a1, j, a2, a3 int32
	var a4, aa, ab, a5, ac, ad, ae, a6, af, k, ag, ah, a7, x, ai, a8 int32
	var aj, a9, ak, al, ba, y, am, an, ao, ap, bb, aq, bc, l, bd, be int32
	var ar, z, bf, as, bg, bh, f, at, A, B, au, bi, n, bj, bk, bl int32
	var av, aw, bm, o, ax, ay, p, az, aA, q, aB, aC int32
	_, _, _, _, _, _ = aU, aY, a5, bb, bf, bm
	C = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if D == C {
		E = C
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aG
j:
	aH = Fn4118(m, E, aE)
	a = m.M
	if aH == 0 {
		goto k
	}
	d = 16862793
l:
	I = b + 76
	J = b + 68
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aN + 88
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(b+72))) = g
	if g != 0 {
		goto m
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = L
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = Fn2152(m, aP)
	a = m.M
	if c == 0 {
		goto o
	}
	aQ = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == aQ {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Q = b + 48
	aT = m.G0
	t = aT - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	R = -5
	if P == R {
		goto q
	}
	S = P + 1
r:
	T = -5
	if O == T {
		goto s
	}
	U = O + 1
t:
	aU = Fn89(m, l0, s, aS, S, aR, U, 16971048, Q)
	a = m.M
	m.G0 = t + 16
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
b:
	m.G0 = b + 80
	return -1
k:
	F = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if G == F {
		H = F
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aK
v:
	aL = Fn4118(m, H, aI)
	a = m.M
	if aL == 0 {
		goto b
	}
	d = 16862675
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	aO = Fn1098(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	goto n
o:
	ae = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = a6 + 88
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if k == ae {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	a7 = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == a7 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ak = 16
	al = b + ak
	ba = m.G0
	y = ba - ak
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = al
	am = -5
	if aj == am {
		goto y
	}
	an = aj + 1
z:
	ao = -5
	if ai == ao {
		goto A
	}
	ap = ai + 1
B:
	bb = Fn89(m, l0, x, a9, an, a8, ap, 16862471, al)
	a = m.M
	m.G0 = y + 16
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	V = 16971048
	h = b + 32
	aV = m.G0
	i = aV - 16
	m.G0 = i
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW == 0 {
		goto C
	}
	aX = Fn4117(m)
	a = m.M
	if aX != 0 {
		goto h
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	u = 0
	aY = Fn89(m, l0, s, u, u, u, -1, V, h)
	a = m.M
h:
	m.G0 = i + 16
	goto u
q:
	S = R
	goto r
s:
	U = T
	goto t
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if X != 0 {
		e = X
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(W+-1)<<2)))
	e = a0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if Y != -1 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != Z {
		goto G
	}
	j = 0
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = a2 + 1
	if aa != 0 {
		goto H
	}
	ab = -1
I:
	a5 = Fn89(m, l0, s, a3, j, a4, ab, V, h)
	a = m.M
	goto h
F:
	j = Y + 1
	goto f
G:
	if Z == 0 {
		j = w - 0
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	j = w - a1
	goto f
H:
	ab = aa
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aq = 16862471
	bc = m.G0
	l = bc - 16
	m.G0 = l
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd == 0 {
		goto J
	}
	be = Fn4117(m)
	a = m.M
	if be != 0 {
		goto i
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	z = 0
	bf = Fn89(m, l0, x, z, z, z, -1, aq, b)
	a = m.M
i:
	m.G0 = l + 16
	goto a
y:
	an = am
	goto z
A:
	ap = ao
	goto B
K:
	as = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if as != 0 {
		f = as
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+(ar+-1)<<2)))
	f = bh
L:
	at = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if at != -1 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != au {
		goto N
	}
	n = 0
g:
	bj = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	bk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	av = bj + 1
	if av != 0 {
		goto O
	}
	aw = -1
P:
	bm = Fn89(m, l0, x, bk, n, bl, aw, aq, b)
	a = m.M
	goto i
M:
	n = at + 1
	goto g
N:
	if au == 0 {
		n = B - 0
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A+2708)))
	n = B - bi
	goto g
O:
	aw = av
	goto P
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var kF, b, dV, N, kG, J, b1, dW, kH, dX, dY, dZ, P, kI, K, b2 int32
	var d0, kJ, d1, d2, d3, d4, kK, kL, c, b3, d5, d6, kM, kN, kO, kP int32
	var d7, kQ, d8, kR, kS, d9, ea, kT, eb, b4, ec, kU, d, b5, ed, ee int32
	var kV, kW, kX, kY, ef, kZ, eg, k0, k1, eh, ei, k2, ej, O, ek, k3 int32
	var L, b6, el, k4, em, en, eo, ep, k5, k6, e, b7, eq, er, k7, k8 int32
	var k9, la, es, lb, et, lc, ld, eu, ev, le, lf, lg, f, b8, ew, ex int32
	var lh, li, lj, lk, ey, ll, ez, lm, ln, eA, eB, lo, lp, lq, g, b9 int32
	var eC, eD, lr, ls, lt, lu, eE, lv, eF, lw, lx, eG, eH, ly, eI, ca int32
	var eJ, lz, h, cb, eK, eL, lA, lB, lC, lD, eM, lE, eN, lF, lG, eO int32
	var eP, lH, lI, lJ, i, cc, eQ, eR, lK, lL, lM, lN, eS, lO, eT, lP int32
	var lQ, eU, eV, lR, lS, lT, j, cd, eW, eX, lU, lV, lW, lX, eY, lY int32
	var eZ, lZ, l3, e0, e1, l4, e2, ce, e3, l5, k, cf, e4, e5, l6, l7 int32
	var l8, l9, e6, ma, e7, mb, mc, e8, e9, md, me, mf, l, cg, fa, fb int32
	var mg, mh, mi, mj, fc, mk, fd, ml, mm, fe, ff, mn, mo, mp, n, ch int32
	var fg, fh, mq, mr, ms, mt, fi, mu, fj, mv, mw, fk, fl, mx, fm, ci int32
	var fn, my, o, cj, fo, fp, mz, mA, mB, mC, fq, mD, fr, mE, mF, fs int32
	var ft, mG, mH, mI, p, ck, fu, fv, mJ, mK, mL, mM, fw, mN, fx, mO int32
	var mP, fy, fz, mQ, mR, mS, q, cl, fA, fB, mT, mU, mV, mW, fC, mX int32
	var fD, mY, mZ, fE, fF, m0, fG, cm, fH, fI, m1, r, cn, fJ, fK, m2 int32
	var m3, m4, m5, fL, m6, fM, m7, m8, fN, fO, m9, na, nb, s, co, fP int32
	var fQ, nc, nd, ne, nf, fR, ng, fS, nh, ni, fT, fU, nj, nk, nl, t int32
	var cp, fV, fW, nm, nn, no, np, fX, nq, fY, nr, ns, fZ, f0, nt, f1 int32
	var cq, f2, nu, u, cr, f3, f4, nv, nw, nx, ny, f5, nz, f6, nA, nB int32
	var f7, f8, nC, f9, cs, ga, nD, v, ct, gb, gc, nE, nF, nG, nH, gd int32
	var nI, ge, nJ, nK, gf, gg, nL, gh, cu, gi, nM, w, cv, gj, gk, nN int32
	var nO, nP, nQ, gl, nR, gm, nS, nT, gn, gp, nU, gq, cw, gr, nV, x int32
	var cx, gs, gt, nW, nX, nY, nZ, gu, n0, gv, n1, n2, gw, gx, n3, gy int32
	var cy, gz, n4, y, cz, gA, gB, n5, n6, n7, n8, gC, n9, gD, oa, ob int32
	var gE, gF, oc, gG, cA, gH, od, z, cB, gI, gJ, oe, of, og, oh, gK int32
	var oi, gL, oj, ok, gM, gN, ol, gO, cC, gP, om, A, cD, gQ, gR, on int32
	var oo, op, oq, gS, or, gT, os, ot, gU, gV, ou, gW, cE, gX, ov, B int32
	var cF, gY, gZ, ow, ox, oy, oz, g0, oA, g1, oB, oC, g2, g3, oD, g4 int32
	var cG, g5, g6, oE, C, cH, g7, g8, oF, oG, oH, oI, g9, oJ, ha, oK int32
	var oL, hb, hc, oM, hd, cI, he, oN, D, cJ, hf, hg, oO, oP, oQ, oR int32
	var hh, oS, hi, oT, oU, hj, hk, oV, oW, oX, E, cK, hl, hm, oY, oZ int32
	var o0, o1, hn, o2, ho, o3, o4, hp, hq, o5, o6, o7, F, cL, hr, hs int32
	var o8, o9, pa, pb, ht, pc, hu, pd, pe, hv, hw, pf, hx, pg, ph, hy int32
	var aZ, hz, pi, cM, pj, a0, pk, hA, hB, hC, pl, pm, pn, po, hD, aY int32
	var pp, pq, pr, hE, hF, hG, hH, hI, cN, ps, G, cO, hJ, hK, pt, pu int32
	var pv, pw, hL, px, hM, py, pz, hN, hO, pA, hP, hQ, pB, H, cP, hR int32
	var hS, pC, pD, pE, pF, hT, pG, hU, pH, pI, hV, hW, pJ int32
	var pK, cQ, pL, pM, pN, pO, cR, pP, pQ, pR, av, hX, Q, cS, a1, cT int64
	var a2, hY, hZ, h0, h1, aw, h2, R, cU, a3, cV, a4, h3, h4, h5, h6 int64
	var pS, cW, pT, pU, pV, ax, h7, S, cX, a5, cY, a6, h8, h9, ia, ib int64
	var ay, ic, T, cZ, a7, c0, a8, id, ie, ig, ih, az, ii, U, c1, a9 int64
	var c2, ba, ij, ik, il, im, aA, in, V, c3, bb, c4, bc, io, ip, iq int64
	var ir, aB, is, W, c5, bd, c6, be, it, iu, iv, iw, aC, ix, X, c7 int64
	var bf, c8, bg, iy, iz, iA, iB, aD, iC, Y, c9, bh, da, bi, iD, iE int64
	var iF, iG, aE, iH, Z, db, bj, dc, bk, iI, iJ, iK, iL, aF, iM, aa int64
	var dd, bl, de, bm, iN, iO, iP, iQ, aG, iR, ab, df, bn, dg, bo, iS int64
	var iT, iU, iV, aH, iW, ac, dh, bp, di, bq, iX, iY, iZ, i0, aI, i1 int64
	var ad, dj, br, dk, bs, i2, i3, i4, i5, aJ, i6, ae, dl, bt, dm, bu int64
	var i7, i8, i9, ja, aK, jb, af, dn, bv, do, bw, jc, jd, je, jf, aL int64
	var jg, ag, dp, bx, dq, by, jh, ji, jj, jk, aM, jl, ah, dr, bz, ds int64
	var bA, jm, jn, jo, jp, aN, jq, ai, dt, bB, du, bC, jr, js, jt, ju int64
	var aO, jv, aj, dv, bD, dw, bE, jw, jx, jy, jz, aP, jA, ak, dx, bF int64
	var dy, bG, jB, jC, jD, jE, aQ, jF, al, dz, bH, dA, bI, jG, jH, jI int64
	var jJ, aR, jK, am, dB, bJ, dC, bK, jL, jM, jN, jO, aS, jP, an, dD int64
	var bL, dE, bM, jQ, jR, jS, jT, aT, jU, ao, dF, bN, dG, bO, jV, jW int64
	var jX, jY, aU, jZ, ap, dH, bP, dI, bQ, j0, j1, j2, j3, aV, j4, aq int64
	var dJ, bR, dK, bS, j5, j6, j7, j8, aW, j9, ar, dL, bT, dM, bU, ka int64
	var kb, kc, kd, aX, ke, as, dN, bV, dO, bW, kf, kg, kh, ki, kj, pW int64
	var pX, dP, kk, kl, pY, km, kn, ko, pZ, p0, p1, p2, p3, kp, p4, kq int64
	var kr, dQ, ks, kt, I, ku, kv, at, dR, bX, dS, bY, kw, kx, ky, kz int64
	var kA, au, dT, bZ, dU, b0, kB, kC, kD, kE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kM, kO, kP, kQ, kR, kT, kV, kX, kY, kZ, k0, k2, k7, k9, la, lb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lc, le, lh, lj, lk, ll, lm, lo, lr, lt, lu, lv, lw, ly, lA, lC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lD, lE, lF, lH, lK, lM, lN, lO, lP, lR, lU, lW, lX, lY, lZ, l4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l6, l8, l9, ma, mb, md, mg, mi, mj, mk, ml, mn, mq, ms, mt, mu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mv, mx, mz, mB, mC, mD, mE, mG, mJ, mL, mM, mN, mO, mQ, mT, mV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mW, mX, mY, m0, m2, m4, m5, m6, m7, m9, nc, ne, nf, ng, nh, nj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nm, no, np, nq, nr, nt, nv, nx, ny, nz, nA, nC, nE, nG, nH, nI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nJ, nL, nN, nP, nQ, nR, nS, nU, nW, nY, nZ, n0, n1, n3, n5, n7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n8, n9, oa, oc, oe, og, oh, oi, oj, ol, on, op, oq, or, os, ou
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ow, oy, oz, oA, oB, oD, oF, oH, oI, oJ, oK, oM, oO, oQ, oR, oS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oT, oV, oY, o0, o1, o2, o3, o5, o8, pa, pb, pc, pd, pf, ph, pn
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pp, pt, pv, pw, px, py, pA, pC, pE, pF, pG, pH, pJ
	kF = m.G0
	b = kF - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+400))) = 17053385
	*(*int32)(unsafe.Add(a, uint32(b+404))) = 17053402
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 16808867
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 17053394
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 17053376
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 17053365
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 432
	dV = 992
	N = b + 412
	Fn2297(m, dV, N, 17054187, b+384)
	a = m.M
	kG = m.G0
	J = kG - 96
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = 16947835
	Fn2297(m, dV, N, 16999299, J+48)
	a = m.M
	pK = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	cQ = 1
	b1 = 1
	Fn2319(m, pK, cQ, N, b1)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	Fn2319(m, pL, cQ, N, b1)
	a = m.M
	dW = l0 + 48
	pM = *(*int64)(unsafe.Add(a, uint32(dW)))
	Fn2319(m, pM, cQ, N, b1)
	a = m.M
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+64)) = uint8(kH)
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = J + 64
	dX = 992
	dY = 16847871
	Fn2297(m, dX, N, dY, J+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 17053428
	Fn2297(m, dX, N, dY, J+16)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(dW)))
	if pN == 0 {
		Fn2297(m, 992, N, 17055138, 0)
		a = m.M
	} else {
		Fn2297(m, 992, N, 17053420, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = 17063712
		dZ = 992
		Fn2297(m, dZ, N, 16859377, J)
		a = m.M
		Fn2297(m, dZ, N, 17063705, 0)
		a = m.M
	}
	m.G0 = J + 96
	P = b + 412
	kI = m.G0
	K = kI - 96
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = 16947903
	Fn2297(m, 992, P, 16999299, K+48)
	a = m.M
	pO = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	cR = 1
	b2 = 1
	Fn2319(m, pO, cR, P, b2)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	Fn2319(m, pP, cR, P, b2)
	a = m.M
	d0 = l0 + 72
	pQ = *(*int64)(unsafe.Add(a, uint32(d0)))
	Fn2319(m, pQ, cR, P, b2)
	a = m.M
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+64)) = uint8(kJ)
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = K + 64
	d1 = 992
	d2 = 16847871
	Fn2297(m, d1, P, d2, K+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 17053428
	Fn2297(m, d1, P, d2, K+16)
	a = m.M
	pR = *(*int64)(unsafe.Add(a, uint32(d0)))
	if pR == 0 {
		Fn2297(m, 992, P, 17055138, 0)
		a = m.M
	} else {
		Fn2297(m, 992, P, 17053420, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(K))) = 17063712
		d3 = 992
		Fn2297(m, d3, P, 16859377, K)
		a = m.M
		Fn2297(m, d3, P, 17063705, 0)
		a = m.M
	}
	m.G0 = K + 96
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 16796954
	d4 = b + 412
	Fn2297(m, 992, d4, 16999299, b+368)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	kK = 0
	kL = m.G0
	c = kL - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(kK)
	b3 = 16993976
	hX = av >> 63
	Q = av ^ hX - hX
	cS = 1024
	if cS <= Q {
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = b3
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16898522
		a1 = 1048576
		kP = base.B2i32(uint64(Q) < uint64(a1))
		if uint64(Q) < uint64(a1) {
			d7 = 16987488
		} else {
			d7 = 16986138
		}
		if uint64(Q) < uint64(a1) {
			cT = cS
		} else {
			cT = a1
		}
		a2 = cT * cS
		kQ = base.B2i32(uint64(Q) < uint64(a2))
		if uint64(Q) < uint64(a2) {
			d8 = d7
		} else {
			d8 = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = d8
		kR = Fn2295(m, c+88, 8, 16856597, c+64)
		a = m.M
		if uint64(Q) < uint64(a2) {
			hY = cT
		} else {
			hY = a2
		}
		kS = base.I32_div_u_s(base.I32_wrap_i64(hY), int32(10))
		hZ = base.I64_div_s(av, base.I64_extend_i32_u(kS))
		h0 = 10
		h1 = base.I64_div_s(hZ, h0)
		*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(h1)
		d9 = base.I32_wrap_i64(hZ - h1*h0)
		ea = d9 >> 31
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = d9 ^ ea - ea
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 88
		kT = Fn2295(m, c+96, 32, 16847830, c+48)
		a = m.M
	} else {
		if av == 1 {
			kN = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
			if kN == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
				kO = Fn2295(m, c+96, 32, 16847843, c+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
			if av == 0 {
				d5 = 17063712
			} else {
				d5 = b3
			}
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
			d6 = 32
			kM = Fn2295(m, c+96, d6, 16847843, c+d6)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 96
	Fn2297(m, 992, d4, 16847871, c)
	a = m.M
	m.G0 = c + 128
	eb = 992
	b4 = b + 412
	ec = 0
	Fn2297(m, eb, b4, 17063705, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 16954244
	Fn2297(m, eb, b4, 16999299, b+352)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	kU = m.G0
	d = kU - 128
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ec)
	b5 = 16993976
	h2 = aw >> 63
	R = aw ^ h2 - h2
	cU = 1024
	if cU <= R {
		*(*int32)(unsafe.Add(a, uint32(d)+72)) = b5
		*(*int32)(unsafe.Add(a, uint32(d)+68)) = 16898522
		a3 = 1048576
		kY = base.B2i32(uint64(R) < uint64(a3))
		if uint64(R) < uint64(a3) {
			ef = 16987488
		} else {
			ef = 16986138
		}
		if uint64(R) < uint64(a3) {
			cV = cU
		} else {
			cV = a3
		}
		a4 = cV * cU
		kZ = base.B2i32(uint64(R) < uint64(a4))
		if uint64(R) < uint64(a4) {
			eg = ef
		} else {
			eg = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = eg
		k0 = Fn2295(m, d+88, 8, 16856597, d+64)
		a = m.M
		if uint64(R) < uint64(a4) {
			h3 = cV
		} else {
			h3 = a4
		}
		k1 = base.I32_div_u_s(base.I32_wrap_i64(h3), int32(10))
		h4 = base.I64_div_s(aw, base.I64_extend_i32_u(k1))
		h5 = 10
		h6 = base.I64_div_s(h4, h5)
		*(*uint32)(unsafe.Add(a, uint32(d)+48)) = uint32(h6)
		eh = base.I32_wrap_i64(h4 - h6*h5)
		ei = eh >> 31
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = eh ^ ei - ei
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 88
		k2 = Fn2295(m, d+96, 32, 16847830, d+48)
		a = m.M
	} else {
		if aw == 1 {
			kW = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
			if kW == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+24)) = b5
				*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
				kX = Fn2295(m, d+96, 32, 16847843, d+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
			if aw == 0 {
				ed = 17063712
			} else {
				ed = b5
			}
			*(*int32)(unsafe.Add(a, uint32(d)+40)) = ed
			ee = 32
			kV = Fn2295(m, d+96, ee, 16847843, d+ee)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
	Fn2297(m, 992, b4, 16847871, d)
	a = m.M
	m.G0 = d + 128
	ej = 992
	O = b + 412
	Fn2297(m, ej, O, 17063705, 0)
	a = m.M
	ek = 96
	k3 = m.G0
	L = k3 - ek
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = 16953999
	Fn2297(m, ej, O, 16999299, L+48)
	a = m.M
	pS = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	cW = 1
	b6 = 1
	Fn2319(m, pS, cW, O, b6)
	a = m.M
	pT = *(*int64)(unsafe.Add(a, uint32(l0+ek)))
	Fn2319(m, pT, cW, O, b6)
	a = m.M
	el = l0 + 112
	pU = *(*int64)(unsafe.Add(a, uint32(el)))
	Fn2319(m, pU, cW, O, b6)
	a = m.M
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+64)) = uint8(k4)
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = L + 64
	em = 992
	en = 16847871
	Fn2297(m, em, O, en, L+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 17053428
	Fn2297(m, em, O, en, L+16)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(el)))
	if pV == 0 {
		Fn2297(m, 992, O, 17055138, 0)
		a = m.M
	} else {
		Fn2297(m, 992, O, 17053420, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(L))) = 17063712
		eo = 992
		Fn2297(m, eo, O, 16859377, L)
		a = m.M
		Fn2297(m, eo, O, 17063705, 0)
		a = m.M
	}
	m.G0 = L + 96
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 16807299
	ep = b + 412
	Fn2297(m, 992, ep, 16999299, b+336)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(l0+360)))
	k5 = 0
	k6 = m.G0
	e = k6 - 128
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(k5)
	b7 = 17053428
	h7 = ax >> 63
	S = ax ^ h7 - h7
	cX = 1000
	if cX <= S {
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = b7
		*(*int32)(unsafe.Add(a, uint32(e)+68)) = 17063712
		a5 = 1000000
		la = base.B2i32(uint64(S) < uint64(a5))
		if uint64(S) < uint64(a5) {
			es = 16987488
		} else {
			es = 16986138
		}
		if uint64(S) < uint64(a5) {
			cY = cX
		} else {
			cY = a5
		}
		a6 = cY * cX
		lb = base.B2i32(uint64(S) < uint64(a6))
		if uint64(S) < uint64(a6) {
			et = es
		} else {
			et = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = et
		lc = Fn2295(m, e+88, 8, 16856597, e+64)
		a = m.M
		if uint64(S) < uint64(a6) {
			h8 = cY
		} else {
			h8 = a6
		}
		ld = base.I32_div_u_s(base.I32_wrap_i64(h8), int32(10))
		h9 = base.I64_div_s(ax, base.I64_extend_i32_u(ld))
		ia = 10
		ib = base.I64_div_s(h9, ia)
		*(*uint32)(unsafe.Add(a, uint32(e)+48)) = uint32(ib)
		eu = base.I32_wrap_i64(h9 - ib*ia)
		ev = eu >> 31
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = eu ^ ev - ev
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 88
		le = Fn2295(m, e+96, 32, 16847830, e+48)
		a = m.M
	} else {
		if ax == 1 {
			k8 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if k8 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+24)) = b7
				*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
				k9 = Fn2295(m, e+96, 32, 16847843, e+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
			if ax == 0 {
				eq = 17063712
			} else {
				eq = b7
			}
			*(*int32)(unsafe.Add(a, uint32(e)+40)) = eq
			er = 32
			k7 = Fn2295(m, e+96, er, 16847843, e+er)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 96
	Fn2297(m, 992, ep, 16847871, e)
	a = m.M
	m.G0 = e + 128
	ay = *(*int64)(unsafe.Add(a, uint32(l0+352)))
	lf = 0
	lg = m.G0
	f = lg - 128
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(lf)
	b8 = 17053428
	ic = ay >> 63
	T = ay ^ ic - ic
	cZ = 1000
	if cZ <= T {
		*(*int32)(unsafe.Add(a, uint32(f)+72)) = b8
		*(*int32)(unsafe.Add(a, uint32(f)+68)) = 17063712
		a7 = 1000000
		lk = base.B2i32(uint64(T) < uint64(a7))
		if uint64(T) < uint64(a7) {
			ey = 16987488
		} else {
			ey = 16986138
		}
		if uint64(T) < uint64(a7) {
			c0 = cZ
		} else {
			c0 = a7
		}
		a8 = c0 * cZ
		ll = base.B2i32(uint64(T) < uint64(a8))
		if uint64(T) < uint64(a8) {
			ez = ey
		} else {
			ez = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = ez
		lm = Fn2295(m, f+88, 8, 16856597, f+64)
		a = m.M
		if uint64(T) < uint64(a8) {
			id = c0
		} else {
			id = a8
		}
		ln = base.I32_div_u_s(base.I32_wrap_i64(id), int32(10))
		ie = base.I64_div_s(ay, base.I64_extend_i32_u(ln))
		ig = 10
		ih = base.I64_div_s(ie, ig)
		*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(ih)
		eA = base.I32_wrap_i64(ie - ih*ig)
		eB = eA >> 31
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = eA ^ eB - eB
		*(*int32)(unsafe.Add(a, uint32(f)+56)) = f + 88
		lo = Fn2295(m, f+96, 32, 16847830, f+48)
		a = m.M
	} else {
		if ay == 1 {
			li = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if li == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = b8
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
				lj = Fn2295(m, f+96, 32, 16847843, f+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(f)+32)) = ay
			if ay == 0 {
				ew = 17063712
			} else {
				ew = b8
			}
			*(*int32)(unsafe.Add(a, uint32(f)+40)) = ew
			ex = 32
			lh = Fn2295(m, f+96, ex, 16847843, f+ex)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 96
	Fn2297(m, 992, b+412, 16847871, f)
	a = m.M
	m.G0 = f + 128
	az = *(*int64)(unsafe.Add(a, uint32(l0+368)))
	lp = 0
	lq = m.G0
	g = lq - 128
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+96)) = uint8(lp)
	b9 = 17053428
	ii = az >> 63
	U = az ^ ii - ii
	c1 = 1000
	if c1 <= U {
		*(*int32)(unsafe.Add(a, uint32(g)+72)) = b9
		*(*int32)(unsafe.Add(a, uint32(g)+68)) = 17063712
		a9 = 1000000
		lu = base.B2i32(uint64(U) < uint64(a9))
		if uint64(U) < uint64(a9) {
			eE = 16987488
		} else {
			eE = 16986138
		}
		if uint64(U) < uint64(a9) {
			c2 = c1
		} else {
			c2 = a9
		}
		ba = c2 * c1
		lv = base.B2i32(uint64(U) < uint64(ba))
		if uint64(U) < uint64(ba) {
			eF = eE
		} else {
			eF = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(g)+64)) = eF
		lw = Fn2295(m, g+88, 8, 16856597, g+64)
		a = m.M
		if uint64(U) < uint64(ba) {
			ij = c2
		} else {
			ij = ba
		}
		lx = base.I32_div_u_s(base.I32_wrap_i64(ij), int32(10))
		ik = base.I64_div_s(az, base.I64_extend_i32_u(lx))
		il = 10
		im = base.I64_div_s(ik, il)
		*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(im)
		eG = base.I32_wrap_i64(ik - im*il)
		eH = eG >> 31
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = eG ^ eH - eH
		*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 88
		ly = Fn2295(m, g+96, 32, 16847830, g+48)
		a = m.M
	} else {
		if az == 1 {
			ls = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if ls == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(g)+24)) = b9
				*(*int64)(unsafe.Add(a, uint32(g)+16)) = 1
				lt = Fn2295(m, g+96, 32, 16847843, g+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(g)+32)) = az
			if az == 0 {
				eC = 17063712
			} else {
				eC = b9
			}
			*(*int32)(unsafe.Add(a, uint32(g)+40)) = eC
			eD = 32
			lr = Fn2295(m, g+96, eD, 16847843, g+eD)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 96
	Fn2297(m, 992, b+412, 16847871, g)
	a = m.M
	m.G0 = g + 128
	eI = 992
	ca = b + 412
	eJ = 0
	Fn2297(m, eI, ca, 17063705, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 16951947
	Fn2297(m, eI, ca, 16999299, b+320)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	lz = m.G0
	h = lz - 128
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+96)) = uint8(eJ)
	cb = 17053428
	in = aA >> 63
	V = aA ^ in - in
	c3 = 1000
	if c3 <= V {
		*(*int32)(unsafe.Add(a, uint32(h)+72)) = cb
		*(*int32)(unsafe.Add(a, uint32(h)+68)) = 17063712
		bb = 1000000
		lD = base.B2i32(uint64(V) < uint64(bb))
		if uint64(V) < uint64(bb) {
			eM = 16987488
		} else {
			eM = 16986138
		}
		if uint64(V) < uint64(bb) {
			c4 = c3
		} else {
			c4 = bb
		}
		bc = c4 * c3
		lE = base.B2i32(uint64(V) < uint64(bc))
		if uint64(V) < uint64(bc) {
			eN = eM
		} else {
			eN = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(h)+64)) = eN
		lF = Fn2295(m, h+88, 8, 16856597, h+64)
		a = m.M
		if uint64(V) < uint64(bc) {
			io = c4
		} else {
			io = bc
		}
		lG = base.I32_div_u_s(base.I32_wrap_i64(io), int32(10))
		ip = base.I64_div_s(aA, base.I64_extend_i32_u(lG))
		iq = 10
		ir = base.I64_div_s(ip, iq)
		*(*uint32)(unsafe.Add(a, uint32(h)+48)) = uint32(ir)
		eO = base.I32_wrap_i64(ip - ir*iq)
		eP = eO >> 31
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = eO ^ eP - eP
		*(*int32)(unsafe.Add(a, uint32(h)+56)) = h + 88
		lH = Fn2295(m, h+96, 32, 16847830, h+48)
		a = m.M
	} else {
		if aA == 1 {
			lB = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if lB == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h)+24)) = cb
				*(*int64)(unsafe.Add(a, uint32(h)+16)) = 1
				lC = Fn2295(m, h+96, 32, 16847843, h+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(h)+32)) = aA
			if aA == 0 {
				eK = 17063712
			} else {
				eK = cb
			}
			*(*int32)(unsafe.Add(a, uint32(h)+40)) = eK
			eL = 32
			lA = Fn2295(m, h+96, eL, 16847843, h+eL)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 96
	Fn2297(m, 992, ca, 16847871, h)
	a = m.M
	m.G0 = h + 128
	aB = *(*int64)(unsafe.Add(a, uint32(l0+376)))
	lI = 0
	lJ = m.G0
	i = lJ - 128
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+96)) = uint8(lI)
	cc = 17053428
	is = aB >> 63
	W = aB ^ is - is
	c5 = 1000
	if c5 <= W {
		*(*int32)(unsafe.Add(a, uint32(i)+72)) = cc
		*(*int32)(unsafe.Add(a, uint32(i)+68)) = 17063712
		bd = 1000000
		lN = base.B2i32(uint64(W) < uint64(bd))
		if uint64(W) < uint64(bd) {
			eS = 16987488
		} else {
			eS = 16986138
		}
		if uint64(W) < uint64(bd) {
			c6 = c5
		} else {
			c6 = bd
		}
		be = c6 * c5
		lO = base.B2i32(uint64(W) < uint64(be))
		if uint64(W) < uint64(be) {
			eT = eS
		} else {
			eT = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(i)+64)) = eT
		lP = Fn2295(m, i+88, 8, 16856597, i+64)
		a = m.M
		if uint64(W) < uint64(be) {
			it = c6
		} else {
			it = be
		}
		lQ = base.I32_div_u_s(base.I32_wrap_i64(it), int32(10))
		iu = base.I64_div_s(aB, base.I64_extend_i32_u(lQ))
		iv = 10
		iw = base.I64_div_s(iu, iv)
		*(*uint32)(unsafe.Add(a, uint32(i)+48)) = uint32(iw)
		eU = base.I32_wrap_i64(iu - iw*iv)
		eV = eU >> 31
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = eU ^ eV - eV
		*(*int32)(unsafe.Add(a, uint32(i)+56)) = i + 88
		lR = Fn2295(m, i+96, 32, 16847830, i+48)
		a = m.M
	} else {
		if aB == 1 {
			lL = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if lL == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(i)+24)) = cc
				*(*int64)(unsafe.Add(a, uint32(i)+16)) = 1
				lM = Fn2295(m, i+96, 32, 16847843, i+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = aB
			if aB == 0 {
				eQ = 17063712
			} else {
				eQ = cc
			}
			*(*int32)(unsafe.Add(a, uint32(i)+40)) = eQ
			eR = 32
			lK = Fn2295(m, i+96, eR, 16847843, i+eR)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 96
	Fn2297(m, 992, b+412, 16847871, i)
	a = m.M
	m.G0 = i + 128
	aC = *(*int64)(unsafe.Add(a, uint32(l0+392)))
	lS = 0
	lT = m.G0
	j = lT - 128
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+96)) = uint8(lS)
	cd = 17053428
	ix = aC >> 63
	X = aC ^ ix - ix
	c7 = 1000
	if c7 <= X {
		*(*int32)(unsafe.Add(a, uint32(j)+72)) = cd
		*(*int32)(unsafe.Add(a, uint32(j)+68)) = 17063712
		bf = 1000000
		lX = base.B2i32(uint64(X) < uint64(bf))
		if uint64(X) < uint64(bf) {
			eY = 16987488
		} else {
			eY = 16986138
		}
		if uint64(X) < uint64(bf) {
			c8 = c7
		} else {
			c8 = bf
		}
		bg = c8 * c7
		lY = base.B2i32(uint64(X) < uint64(bg))
		if uint64(X) < uint64(bg) {
			eZ = eY
		} else {
			eZ = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(j)+64)) = eZ
		lZ = Fn2295(m, j+88, 8, 16856597, j+64)
		a = m.M
		if uint64(X) < uint64(bg) {
			iy = c8
		} else {
			iy = bg
		}
		l3 = base.I32_div_u_s(base.I32_wrap_i64(iy), int32(10))
		iz = base.I64_div_s(aC, base.I64_extend_i32_u(l3))
		iA = 10
		iB = base.I64_div_s(iz, iA)
		*(*uint32)(unsafe.Add(a, uint32(j)+48)) = uint32(iB)
		e0 = base.I32_wrap_i64(iz - iB*iA)
		e1 = e0 >> 31
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = e0 ^ e1 - e1
		*(*int32)(unsafe.Add(a, uint32(j)+56)) = j + 88
		l4 = Fn2295(m, j+96, 32, 16847830, j+48)
		a = m.M
	} else {
		if aC == 1 {
			lV = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if lV == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(j)+24)) = cd
				*(*int64)(unsafe.Add(a, uint32(j)+16)) = 1
				lW = Fn2295(m, j+96, 32, 16847843, j+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(j)+32)) = aC
			if aC == 0 {
				eW = 17063712
			} else {
				eW = cd
			}
			*(*int32)(unsafe.Add(a, uint32(j)+40)) = eW
			eX = 32
			lU = Fn2295(m, j+96, eX, 16847843, j+eX)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 96
	Fn2297(m, 992, b+412, 16847871, j)
	a = m.M
	m.G0 = j + 128
	e2 = 992
	ce = b + 412
	e3 = 0
	Fn2297(m, e2, ce, 17063705, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 16954236
	Fn2297(m, e2, ce, 16999299, b+304)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(l0+408)))
	l5 = m.G0
	k = l5 - 128
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+96)) = uint8(e3)
	cf = 17053428
	iC = aD >> 63
	Y = aD ^ iC - iC
	c9 = 1000
	if c9 <= Y {
		*(*int32)(unsafe.Add(a, uint32(k)+72)) = cf
		*(*int32)(unsafe.Add(a, uint32(k)+68)) = 17063712
		bh = 1000000
		l9 = base.B2i32(uint64(Y) < uint64(bh))
		if uint64(Y) < uint64(bh) {
			e6 = 16987488
		} else {
			e6 = 16986138
		}
		if uint64(Y) < uint64(bh) {
			da = c9
		} else {
			da = bh
		}
		bi = da * c9
		ma = base.B2i32(uint64(Y) < uint64(bi))
		if uint64(Y) < uint64(bi) {
			e7 = e6
		} else {
			e7 = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(k)+64)) = e7
		mb = Fn2295(m, k+88, 8, 16856597, k+64)
		a = m.M
		if uint64(Y) < uint64(bi) {
			iD = da
		} else {
			iD = bi
		}
		mc = base.I32_div_u_s(base.I32_wrap_i64(iD), int32(10))
		iE = base.I64_div_s(aD, base.I64_extend_i32_u(mc))
		iF = 10
		iG = base.I64_div_s(iE, iF)
		*(*uint32)(unsafe.Add(a, uint32(k)+48)) = uint32(iG)
		e8 = base.I32_wrap_i64(iE - iG*iF)
		e9 = e8 >> 31
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = e8 ^ e9 - e9
		*(*int32)(unsafe.Add(a, uint32(k)+56)) = k + 88
		md = Fn2295(m, k+96, 32, 16847830, k+48)
		a = m.M
	} else {
		if aD == 1 {
			l7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if l7 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k)+24)) = cf
				*(*int64)(unsafe.Add(a, uint32(k)+16)) = 1
				l8 = Fn2295(m, k+96, 32, 16847843, k+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(k)+32)) = aD
			if aD == 0 {
				e4 = 17063712
			} else {
				e4 = cf
			}
			*(*int32)(unsafe.Add(a, uint32(k)+40)) = e4
			e5 = 32
			l6 = Fn2295(m, k+96, e5, 16847843, k+e5)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 96
	Fn2297(m, 992, ce, 16847871, k)
	a = m.M
	m.G0 = k + 128
	aE = *(*int64)(unsafe.Add(a, uint32(l0+400)))
	me = 0
	mf = m.G0
	l = mf - 128
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+96)) = uint8(me)
	cg = 17053428
	iH = aE >> 63
	Z = aE ^ iH - iH
	db = 1000
	if db <= Z {
		*(*int32)(unsafe.Add(a, uint32(l)+72)) = cg
		*(*int32)(unsafe.Add(a, uint32(l)+68)) = 17063712
		bj = 1000000
		mj = base.B2i32(uint64(Z) < uint64(bj))
		if uint64(Z) < uint64(bj) {
			fc = 16987488
		} else {
			fc = 16986138
		}
		if uint64(Z) < uint64(bj) {
			dc = db
		} else {
			dc = bj
		}
		bk = dc * db
		mk = base.B2i32(uint64(Z) < uint64(bk))
		if uint64(Z) < uint64(bk) {
			fd = fc
		} else {
			fd = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(l)+64)) = fd
		ml = Fn2295(m, l+88, 8, 16856597, l+64)
		a = m.M
		if uint64(Z) < uint64(bk) {
			iI = dc
		} else {
			iI = bk
		}
		mm = base.I32_div_u_s(base.I32_wrap_i64(iI), int32(10))
		iJ = base.I64_div_s(aE, base.I64_extend_i32_u(mm))
		iK = 10
		iL = base.I64_div_s(iJ, iK)
		*(*uint32)(unsafe.Add(a, uint32(l)+48)) = uint32(iL)
		fe = base.I32_wrap_i64(iJ - iL*iK)
		ff = fe >> 31
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = fe ^ ff - ff
		*(*int32)(unsafe.Add(a, uint32(l)+56)) = l + 88
		mn = Fn2295(m, l+96, 32, 16847830, l+48)
		a = m.M
	} else {
		if aE == 1 {
			mh = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if mh == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l)+24)) = cg
				*(*int64)(unsafe.Add(a, uint32(l)+16)) = 1
				mi = Fn2295(m, l+96, 32, 16847843, l+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(l)+32)) = aE
			if aE == 0 {
				fa = 17063712
			} else {
				fa = cg
			}
			*(*int32)(unsafe.Add(a, uint32(l)+40)) = fa
			fb = 32
			mg = Fn2295(m, l+96, fb, 16847843, l+fb)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 96
	Fn2297(m, 992, b+412, 16847871, l)
	a = m.M
	m.G0 = l + 128
	aF = *(*int64)(unsafe.Add(a, uint32(l0+416)))
	mo = 0
	mp = m.G0
	n = mp - 128
	m.G0 = n
	*(*uint8)(unsafe.Add(a, uint32(n)+96)) = uint8(mo)
	ch = 17053428
	iM = aF >> 63
	aa = aF ^ iM - iM
	dd = 1000
	if dd <= aa {
		*(*int32)(unsafe.Add(a, uint32(n)+72)) = ch
		*(*int32)(unsafe.Add(a, uint32(n)+68)) = 17063712
		bl = 1000000
		mt = base.B2i32(uint64(aa) < uint64(bl))
		if uint64(aa) < uint64(bl) {
			fi = 16987488
		} else {
			fi = 16986138
		}
		if uint64(aa) < uint64(bl) {
			de = dd
		} else {
			de = bl
		}
		bm = de * dd
		mu = base.B2i32(uint64(aa) < uint64(bm))
		if uint64(aa) < uint64(bm) {
			fj = fi
		} else {
			fj = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(n)+64)) = fj
		mv = Fn2295(m, n+88, 8, 16856597, n+64)
		a = m.M
		if uint64(aa) < uint64(bm) {
			iN = de
		} else {
			iN = bm
		}
		mw = base.I32_div_u_s(base.I32_wrap_i64(iN), int32(10))
		iO = base.I64_div_s(aF, base.I64_extend_i32_u(mw))
		iP = 10
		iQ = base.I64_div_s(iO, iP)
		*(*uint32)(unsafe.Add(a, uint32(n)+48)) = uint32(iQ)
		fk = base.I32_wrap_i64(iO - iQ*iP)
		fl = fk >> 31
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = fk ^ fl - fl
		*(*int32)(unsafe.Add(a, uint32(n)+56)) = n + 88
		mx = Fn2295(m, n+96, 32, 16847830, n+48)
		a = m.M
	} else {
		if aF == 1 {
			mr = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if mr == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(n)+24)) = ch
				*(*int64)(unsafe.Add(a, uint32(n)+16)) = 1
				ms = Fn2295(m, n+96, 32, 16847843, n+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(n)+32)) = aF
			if aF == 0 {
				fg = 17063712
			} else {
				fg = ch
			}
			*(*int32)(unsafe.Add(a, uint32(n)+40)) = fg
			fh = 32
			mq = Fn2295(m, n+96, fh, 16847843, n+fh)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 96
	Fn2297(m, 992, b+412, 16847871, n)
	a = m.M
	m.G0 = n + 128
	fm = 992
	ci = b + 412
	fn = 0
	Fn2297(m, fm, ci, 17063705, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16845421
	Fn2297(m, fm, ci, 16999299, b+288)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	my = m.G0
	o = my - 128
	m.G0 = o
	*(*uint8)(unsafe.Add(a, uint32(o)+96)) = uint8(fn)
	cj = 17053428
	iR = aG >> 63
	ab = aG ^ iR - iR
	df = 1000
	if df <= ab {
		*(*int32)(unsafe.Add(a, uint32(o)+72)) = cj
		*(*int32)(unsafe.Add(a, uint32(o)+68)) = 17063712
		bn = 1000000
		mC = base.B2i32(uint64(ab) < uint64(bn))
		if uint64(ab) < uint64(bn) {
			fq = 16987488
		} else {
			fq = 16986138
		}
		if uint64(ab) < uint64(bn) {
			dg = df
		} else {
			dg = bn
		}
		bo = dg * df
		mD = base.B2i32(uint64(ab) < uint64(bo))
		if uint64(ab) < uint64(bo) {
			fr = fq
		} else {
			fr = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(o)+64)) = fr
		mE = Fn2295(m, o+88, 8, 16856597, o+64)
		a = m.M
		if uint64(ab) < uint64(bo) {
			iS = dg
		} else {
			iS = bo
		}
		mF = base.I32_div_u_s(base.I32_wrap_i64(iS), int32(10))
		iT = base.I64_div_s(aG, base.I64_extend_i32_u(mF))
		iU = 10
		iV = base.I64_div_s(iT, iU)
		*(*uint32)(unsafe.Add(a, uint32(o)+48)) = uint32(iV)
		fs = base.I32_wrap_i64(iT - iV*iU)
		ft = fs >> 31
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = fs ^ ft - ft
		*(*int32)(unsafe.Add(a, uint32(o)+56)) = o + 88
		mG = Fn2295(m, o+96, 32, 16847830, o+48)
		a = m.M
	} else {
		if aG == 1 {
			mA = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if mA == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(o)+24)) = cj
				*(*int64)(unsafe.Add(a, uint32(o)+16)) = 1
				mB = Fn2295(m, o+96, 32, 16847843, o+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(o)+32)) = aG
			if aG == 0 {
				fo = 17063712
			} else {
				fo = cj
			}
			*(*int32)(unsafe.Add(a, uint32(o)+40)) = fo
			fp = 32
			mz = Fn2295(m, o+96, fp, 16847843, o+fp)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 96
	Fn2297(m, 992, ci, 16847871, o)
	a = m.M
	m.G0 = o + 128
	aH = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	mH = 0
	mI = m.G0
	p = mI - 128
	m.G0 = p
	*(*uint8)(unsafe.Add(a, uint32(p)+96)) = uint8(mH)
	ck = 17053428
	iW = aH >> 63
	ac = aH ^ iW - iW
	dh = 1000
	if dh <= ac {
		*(*int32)(unsafe.Add(a, uint32(p)+72)) = ck
		*(*int32)(unsafe.Add(a, uint32(p)+68)) = 17063712
		bp = 1000000
		mM = base.B2i32(uint64(ac) < uint64(bp))
		if uint64(ac) < uint64(bp) {
			fw = 16987488
		} else {
			fw = 16986138
		}
		if uint64(ac) < uint64(bp) {
			di = dh
		} else {
			di = bp
		}
		bq = di * dh
		mN = base.B2i32(uint64(ac) < uint64(bq))
		if uint64(ac) < uint64(bq) {
			fx = fw
		} else {
			fx = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(p)+64)) = fx
		mO = Fn2295(m, p+88, 8, 16856597, p+64)
		a = m.M
		if uint64(ac) < uint64(bq) {
			iX = di
		} else {
			iX = bq
		}
		mP = base.I32_div_u_s(base.I32_wrap_i64(iX), int32(10))
		iY = base.I64_div_s(aH, base.I64_extend_i32_u(mP))
		iZ = 10
		i0 = base.I64_div_s(iY, iZ)
		*(*uint32)(unsafe.Add(a, uint32(p)+48)) = uint32(i0)
		fy = base.I32_wrap_i64(iY - i0*iZ)
		fz = fy >> 31
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = fy ^ fz - fz
		*(*int32)(unsafe.Add(a, uint32(p)+56)) = p + 88
		mQ = Fn2295(m, p+96, 32, 16847830, p+48)
		a = m.M
	} else {
		if aH == 1 {
			mK = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if mK == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(p)+24)) = ck
				*(*int64)(unsafe.Add(a, uint32(p)+16)) = 1
				mL = Fn2295(m, p+96, 32, 16847843, p+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(p)+32)) = aH
			if aH == 0 {
				fu = 17063712
			} else {
				fu = ck
			}
			*(*int32)(unsafe.Add(a, uint32(p)+40)) = fu
			fv = 32
			mJ = Fn2295(m, p+96, fv, 16847843, p+fv)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 96
	Fn2297(m, 992, b+412, 16847871, p)
	a = m.M
	m.G0 = p + 128
	aI = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	mR = 0
	mS = m.G0
	q = mS - 128
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+96)) = uint8(mR)
	cl = 17053428
	i1 = aI >> 63
	ad = aI ^ i1 - i1
	dj = 1000
	if dj <= ad {
		*(*int32)(unsafe.Add(a, uint32(q)+72)) = cl
		*(*int32)(unsafe.Add(a, uint32(q)+68)) = 17063712
		br = 1000000
		mW = base.B2i32(uint64(ad) < uint64(br))
		if uint64(ad) < uint64(br) {
			fC = 16987488
		} else {
			fC = 16986138
		}
		if uint64(ad) < uint64(br) {
			dk = dj
		} else {
			dk = br
		}
		bs = dk * dj
		mX = base.B2i32(uint64(ad) < uint64(bs))
		if uint64(ad) < uint64(bs) {
			fD = fC
		} else {
			fD = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(q)+64)) = fD
		mY = Fn2295(m, q+88, 8, 16856597, q+64)
		a = m.M
		if uint64(ad) < uint64(bs) {
			i2 = dk
		} else {
			i2 = bs
		}
		mZ = base.I32_div_u_s(base.I32_wrap_i64(i2), int32(10))
		i3 = base.I64_div_s(aI, base.I64_extend_i32_u(mZ))
		i4 = 10
		i5 = base.I64_div_s(i3, i4)
		*(*uint32)(unsafe.Add(a, uint32(q)+48)) = uint32(i5)
		fE = base.I32_wrap_i64(i3 - i5*i4)
		fF = fE >> 31
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = fE ^ fF - fF
		*(*int32)(unsafe.Add(a, uint32(q)+56)) = q + 88
		m0 = Fn2295(m, q+96, 32, 16847830, q+48)
		a = m.M
	} else {
		if aI == 1 {
			mU = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if mU == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(q)+24)) = cl
				*(*int64)(unsafe.Add(a, uint32(q)+16)) = 1
				mV = Fn2295(m, q+96, 32, 16847843, q+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(q)+32)) = aI
			if aI == 0 {
				fA = 17063712
			} else {
				fA = cl
			}
			*(*int32)(unsafe.Add(a, uint32(q)+40)) = fA
			fB = 32
			mT = Fn2295(m, q+96, fB, 16847843, q+fB)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 96
	Fn2297(m, 992, b+412, 16847871, q)
	a = m.M
	m.G0 = q + 128
	fG = 992
	cm = b + 412
	fH = 0
	Fn2297(m, fG, cm, 17063705, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 16951947
	Fn2297(m, fG, cm, 16999299, b+272)
	a = m.M
	fI = 128
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+fI)))
	m1 = m.G0
	r = m1 - fI
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+96)) = uint8(fH)
	cn = 17053428
	i6 = aJ >> 63
	ae = aJ ^ i6 - i6
	dl = 1000
	if dl <= ae {
		*(*int32)(unsafe.Add(a, uint32(r)+72)) = cn
		*(*int32)(unsafe.Add(a, uint32(r)+68)) = 17063712
		bt = 1000000
		m5 = base.B2i32(uint64(ae) < uint64(bt))
		if uint64(ae) < uint64(bt) {
			fL = 16987488
		} else {
			fL = 16986138
		}
		if uint64(ae) < uint64(bt) {
			dm = dl
		} else {
			dm = bt
		}
		bu = dm * dl
		m6 = base.B2i32(uint64(ae) < uint64(bu))
		if uint64(ae) < uint64(bu) {
			fM = fL
		} else {
			fM = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(r)+64)) = fM
		m7 = Fn2295(m, r+88, 8, 16856597, r+64)
		a = m.M
		if uint64(ae) < uint64(bu) {
			i7 = dm
		} else {
			i7 = bu
		}
		m8 = base.I32_div_u_s(base.I32_wrap_i64(i7), int32(10))
		i8 = base.I64_div_s(aJ, base.I64_extend_i32_u(m8))
		i9 = 10
		ja = base.I64_div_s(i8, i9)
		*(*uint32)(unsafe.Add(a, uint32(r)+48)) = uint32(ja)
		fN = base.I32_wrap_i64(i8 - ja*i9)
		fO = fN >> 31
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = fN ^ fO - fO
		*(*int32)(unsafe.Add(a, uint32(r)+56)) = r + 88
		m9 = Fn2295(m, r+96, 32, 16847830, r+48)
		a = m.M
	} else {
		if aJ == 1 {
			m3 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if m3 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(r)+24)) = cn
				*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
				m4 = Fn2295(m, r+96, 32, 16847843, r+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(r)+32)) = aJ
			if aJ == 0 {
				fJ = 17063712
			} else {
				fJ = cn
			}
			*(*int32)(unsafe.Add(a, uint32(r)+40)) = fJ
			fK = 32
			m2 = Fn2295(m, r+96, fK, 16847843, r+fK)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 96
	Fn2297(m, 992, cm, 16847871, r)
	a = m.M
	m.G0 = r + 128
	aK = *(*int64)(unsafe.Add(a, uint32(l0+120)))
	na = 0
	nb = m.G0
	s = nb - 128
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+96)) = uint8(na)
	co = 17053428
	jb = aK >> 63
	af = aK ^ jb - jb
	dn = 1000
	if dn <= af {
		*(*int32)(unsafe.Add(a, uint32(s)+72)) = co
		*(*int32)(unsafe.Add(a, uint32(s)+68)) = 17063712
		bv = 1000000
		nf = base.B2i32(uint64(af) < uint64(bv))
		if uint64(af) < uint64(bv) {
			fR = 16987488
		} else {
			fR = 16986138
		}
		if uint64(af) < uint64(bv) {
			do = dn
		} else {
			do = bv
		}
		bw = do * dn
		ng = base.B2i32(uint64(af) < uint64(bw))
		if uint64(af) < uint64(bw) {
			fS = fR
		} else {
			fS = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(s)+64)) = fS
		nh = Fn2295(m, s+88, 8, 16856597, s+64)
		a = m.M
		if uint64(af) < uint64(bw) {
			jc = do
		} else {
			jc = bw
		}
		ni = base.I32_div_u_s(base.I32_wrap_i64(jc), int32(10))
		jd = base.I64_div_s(aK, base.I64_extend_i32_u(ni))
		je = 10
		jf = base.I64_div_s(jd, je)
		*(*uint32)(unsafe.Add(a, uint32(s)+48)) = uint32(jf)
		fT = base.I32_wrap_i64(jd - jf*je)
		fU = fT >> 31
		*(*int32)(unsafe.Add(a, uint32(s)+52)) = fT ^ fU - fU
		*(*int32)(unsafe.Add(a, uint32(s)+56)) = s + 88
		nj = Fn2295(m, s+96, 32, 16847830, s+48)
		a = m.M
	} else {
		if aK == 1 {
			nd = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nd == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(s)+24)) = co
				*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
				ne = Fn2295(m, s+96, 32, 16847843, s+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(s)+32)) = aK
			if aK == 0 {
				fP = 17063712
			} else {
				fP = co
			}
			*(*int32)(unsafe.Add(a, uint32(s)+40)) = fP
			fQ = 32
			nc = Fn2295(m, s+96, fQ, 16847843, s+fQ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 96
	Fn2297(m, 992, b+412, 16847871, s)
	a = m.M
	m.G0 = s + 128
	aL = *(*int64)(unsafe.Add(a, uint32(l0+136)))
	nk = 0
	nl = m.G0
	t = nl - 128
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+96)) = uint8(nk)
	cp = 17053428
	jg = aL >> 63
	ag = aL ^ jg - jg
	dp = 1000
	if dp <= ag {
		*(*int32)(unsafe.Add(a, uint32(t)+72)) = cp
		*(*int32)(unsafe.Add(a, uint32(t)+68)) = 17063712
		bx = 1000000
		np = base.B2i32(uint64(ag) < uint64(bx))
		if uint64(ag) < uint64(bx) {
			fX = 16987488
		} else {
			fX = 16986138
		}
		if uint64(ag) < uint64(bx) {
			dq = dp
		} else {
			dq = bx
		}
		by = dq * dp
		nq = base.B2i32(uint64(ag) < uint64(by))
		if uint64(ag) < uint64(by) {
			fY = fX
		} else {
			fY = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(t)+64)) = fY
		nr = Fn2295(m, t+88, 8, 16856597, t+64)
		a = m.M
		if uint64(ag) < uint64(by) {
			jh = dq
		} else {
			jh = by
		}
		ns = base.I32_div_u_s(base.I32_wrap_i64(jh), int32(10))
		ji = base.I64_div_s(aL, base.I64_extend_i32_u(ns))
		jj = 10
		jk = base.I64_div_s(ji, jj)
		*(*uint32)(unsafe.Add(a, uint32(t)+48)) = uint32(jk)
		fZ = base.I32_wrap_i64(ji - jk*jj)
		f0 = fZ >> 31
		*(*int32)(unsafe.Add(a, uint32(t)+52)) = fZ ^ f0 - f0
		*(*int32)(unsafe.Add(a, uint32(t)+56)) = t + 88
		nt = Fn2295(m, t+96, 32, 16847830, t+48)
		a = m.M
	} else {
		if aL == 1 {
			nn = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nn == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(t)+24)) = cp
				*(*int64)(unsafe.Add(a, uint32(t)+16)) = 1
				no = Fn2295(m, t+96, 32, 16847843, t+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(t)+32)) = aL
			if aL == 0 {
				fV = 17063712
			} else {
				fV = cp
			}
			*(*int32)(unsafe.Add(a, uint32(t)+40)) = fV
			fW = 32
			nm = Fn2295(m, t+96, fW, 16847843, t+fW)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 96
	Fn2297(m, 992, b+412, 16847871, t)
	a = m.M
	m.G0 = t + 128
	f1 = 992
	cq = b + 412
	f2 = 0
	Fn2297(m, f1, cq, 17063705, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16954411
	Fn2297(m, f1, cq, 16999299, b+256)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(l0+320)))
	nu = m.G0
	u = nu - 128
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+96)) = uint8(f2)
	cr = 17053428
	jl = aM >> 63
	ah = aM ^ jl - jl
	dr = 1000
	if dr <= ah {
		*(*int32)(unsafe.Add(a, uint32(u)+72)) = cr
		*(*int32)(unsafe.Add(a, uint32(u)+68)) = 17063712
		bz = 1000000
		ny = base.B2i32(uint64(ah) < uint64(bz))
		if uint64(ah) < uint64(bz) {
			f5 = 16987488
		} else {
			f5 = 16986138
		}
		if uint64(ah) < uint64(bz) {
			ds = dr
		} else {
			ds = bz
		}
		bA = ds * dr
		nz = base.B2i32(uint64(ah) < uint64(bA))
		if uint64(ah) < uint64(bA) {
			f6 = f5
		} else {
			f6 = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(u)+64)) = f6
		nA = Fn2295(m, u+88, 8, 16856597, u+64)
		a = m.M
		if uint64(ah) < uint64(bA) {
			jm = ds
		} else {
			jm = bA
		}
		nB = base.I32_div_u_s(base.I32_wrap_i64(jm), int32(10))
		jn = base.I64_div_s(aM, base.I64_extend_i32_u(nB))
		jo = 10
		jp = base.I64_div_s(jn, jo)
		*(*uint32)(unsafe.Add(a, uint32(u)+48)) = uint32(jp)
		f7 = base.I32_wrap_i64(jn - jp*jo)
		f8 = f7 >> 31
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = f7 ^ f8 - f8
		*(*int32)(unsafe.Add(a, uint32(u)+56)) = u + 88
		nC = Fn2295(m, u+96, 32, 16847830, u+48)
		a = m.M
	} else {
		if aM == 1 {
			nw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nw == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(u)+24)) = cr
				*(*int64)(unsafe.Add(a, uint32(u)+16)) = 1
				nx = Fn2295(m, u+96, 32, 16847843, u+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(u)+32)) = aM
			if aM == 0 {
				f3 = 17063712
			} else {
				f3 = cr
			}
			*(*int32)(unsafe.Add(a, uint32(u)+40)) = f3
			f4 = 32
			nv = Fn2295(m, u+96, f4, 16847843, u+f4)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 96
	Fn2297(m, 992, cq, 16847871, u)
	a = m.M
	m.G0 = u + 128
	f9 = 992
	cs = b + 412
	ga = 0
	Fn2297(m, f9, cs, 17063705, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 16916351
	Fn2297(m, f9, cs, 16999299, b+240)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(l0+328)))
	nD = m.G0
	v = nD - 128
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+96)) = uint8(ga)
	ct = 17053428
	jq = aN >> 63
	ai = aN ^ jq - jq
	dt = 1000
	if dt <= ai {
		*(*int32)(unsafe.Add(a, uint32(v)+72)) = ct
		*(*int32)(unsafe.Add(a, uint32(v)+68)) = 17063712
		bB = 1000000
		nH = base.B2i32(uint64(ai) < uint64(bB))
		if uint64(ai) < uint64(bB) {
			gd = 16987488
		} else {
			gd = 16986138
		}
		if uint64(ai) < uint64(bB) {
			du = dt
		} else {
			du = bB
		}
		bC = du * dt
		nI = base.B2i32(uint64(ai) < uint64(bC))
		if uint64(ai) < uint64(bC) {
			ge = gd
		} else {
			ge = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(v)+64)) = ge
		nJ = Fn2295(m, v+88, 8, 16856597, v+64)
		a = m.M
		if uint64(ai) < uint64(bC) {
			jr = du
		} else {
			jr = bC
		}
		nK = base.I32_div_u_s(base.I32_wrap_i64(jr), int32(10))
		js = base.I64_div_s(aN, base.I64_extend_i32_u(nK))
		jt = 10
		ju = base.I64_div_s(js, jt)
		*(*uint32)(unsafe.Add(a, uint32(v)+48)) = uint32(ju)
		gf = base.I32_wrap_i64(js - ju*jt)
		gg = gf >> 31
		*(*int32)(unsafe.Add(a, uint32(v)+52)) = gf ^ gg - gg
		*(*int32)(unsafe.Add(a, uint32(v)+56)) = v + 88
		nL = Fn2295(m, v+96, 32, 16847830, v+48)
		a = m.M
	} else {
		if aN == 1 {
			nF = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nF == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(v)+24)) = ct
				*(*int64)(unsafe.Add(a, uint32(v)+16)) = 1
				nG = Fn2295(m, v+96, 32, 16847843, v+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(v)+32)) = aN
			if aN == 0 {
				gb = 17063712
			} else {
				gb = ct
			}
			*(*int32)(unsafe.Add(a, uint32(v)+40)) = gb
			gc = 32
			nE = Fn2295(m, v+96, gc, 16847843, v+gc)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 96
	Fn2297(m, 992, cs, 16847871, v)
	a = m.M
	m.G0 = v + 128
	gh = 992
	cu = b + 412
	gi = 0
	Fn2297(m, gh, cu, 17063705, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16847144
	Fn2297(m, gh, cu, 16999299, b+224)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(l0+272)))
	nM = m.G0
	w = nM - 128
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+96)) = uint8(gi)
	cv = 17053428
	jv = aO >> 63
	aj = aO ^ jv - jv
	dv = 1000
	if dv <= aj {
		*(*int32)(unsafe.Add(a, uint32(w)+72)) = cv
		*(*int32)(unsafe.Add(a, uint32(w)+68)) = 17063712
		bD = 1000000
		nQ = base.B2i32(uint64(aj) < uint64(bD))
		if uint64(aj) < uint64(bD) {
			gl = 16987488
		} else {
			gl = 16986138
		}
		if uint64(aj) < uint64(bD) {
			dw = dv
		} else {
			dw = bD
		}
		bE = dw * dv
		nR = base.B2i32(uint64(aj) < uint64(bE))
		if uint64(aj) < uint64(bE) {
			gm = gl
		} else {
			gm = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(w)+64)) = gm
		nS = Fn2295(m, w+88, 8, 16856597, w+64)
		a = m.M
		if uint64(aj) < uint64(bE) {
			jw = dw
		} else {
			jw = bE
		}
		nT = base.I32_div_u_s(base.I32_wrap_i64(jw), int32(10))
		jx = base.I64_div_s(aO, base.I64_extend_i32_u(nT))
		jy = 10
		jz = base.I64_div_s(jx, jy)
		*(*uint32)(unsafe.Add(a, uint32(w)+48)) = uint32(jz)
		gn = base.I32_wrap_i64(jx - jz*jy)
		gp = gn >> 31
		*(*int32)(unsafe.Add(a, uint32(w)+52)) = gn ^ gp - gp
		*(*int32)(unsafe.Add(a, uint32(w)+56)) = w + 88
		nU = Fn2295(m, w+96, 32, 16847830, w+48)
		a = m.M
	} else {
		if aO == 1 {
			nO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nO == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(w)+24)) = cv
				*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1
				nP = Fn2295(m, w+96, 32, 16847843, w+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(w)+32)) = aO
			if aO == 0 {
				gj = 17063712
			} else {
				gj = cv
			}
			*(*int32)(unsafe.Add(a, uint32(w)+40)) = gj
			gk = 32
			nN = Fn2295(m, w+96, gk, 16847843, w+gk)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 96
	Fn2297(m, 992, cu, 16847871, w)
	a = m.M
	m.G0 = w + 128
	gq = 992
	cw = b + 412
	gr = 0
	Fn2297(m, gq, cw, 17063705, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 16897017
	Fn2297(m, gq, cw, 16999299, b+208)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(l0+304)))
	nV = m.G0
	x = nV - 128
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+96)) = uint8(gr)
	cx = 17053428
	jA = aP >> 63
	ak = aP ^ jA - jA
	dx = 1000
	if dx <= ak {
		*(*int32)(unsafe.Add(a, uint32(x)+72)) = cx
		*(*int32)(unsafe.Add(a, uint32(x)+68)) = 17063712
		bF = 1000000
		nZ = base.B2i32(uint64(ak) < uint64(bF))
		if uint64(ak) < uint64(bF) {
			gu = 16987488
		} else {
			gu = 16986138
		}
		if uint64(ak) < uint64(bF) {
			dy = dx
		} else {
			dy = bF
		}
		bG = dy * dx
		n0 = base.B2i32(uint64(ak) < uint64(bG))
		if uint64(ak) < uint64(bG) {
			gv = gu
		} else {
			gv = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(x)+64)) = gv
		n1 = Fn2295(m, x+88, 8, 16856597, x+64)
		a = m.M
		if uint64(ak) < uint64(bG) {
			jB = dy
		} else {
			jB = bG
		}
		n2 = base.I32_div_u_s(base.I32_wrap_i64(jB), int32(10))
		jC = base.I64_div_s(aP, base.I64_extend_i32_u(n2))
		jD = 10
		jE = base.I64_div_s(jC, jD)
		*(*uint32)(unsafe.Add(a, uint32(x)+48)) = uint32(jE)
		gw = base.I32_wrap_i64(jC - jE*jD)
		gx = gw >> 31
		*(*int32)(unsafe.Add(a, uint32(x)+52)) = gw ^ gx - gx
		*(*int32)(unsafe.Add(a, uint32(x)+56)) = x + 88
		n3 = Fn2295(m, x+96, 32, 16847830, x+48)
		a = m.M
	} else {
		if aP == 1 {
			nX = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if nX == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(x)+24)) = cx
				*(*int64)(unsafe.Add(a, uint32(x)+16)) = 1
				nY = Fn2295(m, x+96, 32, 16847843, x+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(x)+32)) = aP
			if aP == 0 {
				gs = 17063712
			} else {
				gs = cx
			}
			*(*int32)(unsafe.Add(a, uint32(x)+40)) = gs
			gt = 32
			nW = Fn2295(m, x+96, gt, 16847843, x+gt)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = x + 96
	Fn2297(m, 992, cw, 16847871, x)
	a = m.M
	m.G0 = x + 128
	gy = 992
	cy = b + 412
	gz = 0
	Fn2297(m, gy, cy, 17063705, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16834525
	Fn2297(m, gy, cy, 16999299, b+192)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(l0+240)))
	n4 = m.G0
	y = n4 - 128
	m.G0 = y
	*(*uint8)(unsafe.Add(a, uint32(y)+96)) = uint8(gz)
	cz = 17053428
	jF = aQ >> 63
	al = aQ ^ jF - jF
	dz = 1000
	if dz <= al {
		*(*int32)(unsafe.Add(a, uint32(y)+72)) = cz
		*(*int32)(unsafe.Add(a, uint32(y)+68)) = 17063712
		bH = 1000000
		n8 = base.B2i32(uint64(al) < uint64(bH))
		if uint64(al) < uint64(bH) {
			gC = 16987488
		} else {
			gC = 16986138
		}
		if uint64(al) < uint64(bH) {
			dA = dz
		} else {
			dA = bH
		}
		bI = dA * dz
		n9 = base.B2i32(uint64(al) < uint64(bI))
		if uint64(al) < uint64(bI) {
			gD = gC
		} else {
			gD = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(y)+64)) = gD
		oa = Fn2295(m, y+88, 8, 16856597, y+64)
		a = m.M
		if uint64(al) < uint64(bI) {
			jG = dA
		} else {
			jG = bI
		}
		ob = base.I32_div_u_s(base.I32_wrap_i64(jG), int32(10))
		jH = base.I64_div_s(aQ, base.I64_extend_i32_u(ob))
		jI = 10
		jJ = base.I64_div_s(jH, jI)
		*(*uint32)(unsafe.Add(a, uint32(y)+48)) = uint32(jJ)
		gE = base.I32_wrap_i64(jH - jJ*jI)
		gF = gE >> 31
		*(*int32)(unsafe.Add(a, uint32(y)+52)) = gE ^ gF - gF
		*(*int32)(unsafe.Add(a, uint32(y)+56)) = y + 88
		oc = Fn2295(m, y+96, 32, 16847830, y+48)
		a = m.M
	} else {
		if aQ == 1 {
			n6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if n6 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(y)+24)) = cz
				*(*int64)(unsafe.Add(a, uint32(y)+16)) = 1
				n7 = Fn2295(m, y+96, 32, 16847843, y+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(y)+32)) = aQ
			if aQ == 0 {
				gA = 17063712
			} else {
				gA = cz
			}
			*(*int32)(unsafe.Add(a, uint32(y)+40)) = gA
			gB = 32
			n5 = Fn2295(m, y+96, gB, 16847843, y+gB)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 96
	Fn2297(m, 992, cy, 16847871, y)
	a = m.M
	m.G0 = y + 128
	gG = 992
	cA = b + 412
	gH = 0
	Fn2297(m, gG, cA, 17063705, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 16807803
	Fn2297(m, gG, cA, 16999299, b+176)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l0+248)))
	od = m.G0
	z = od - 128
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(z)+96)) = uint8(gH)
	cB = 17053428
	jK = aR >> 63
	am = aR ^ jK - jK
	dB = 1000
	if dB <= am {
		*(*int32)(unsafe.Add(a, uint32(z)+72)) = cB
		*(*int32)(unsafe.Add(a, uint32(z)+68)) = 17063712
		bJ = 1000000
		oh = base.B2i32(uint64(am) < uint64(bJ))
		if uint64(am) < uint64(bJ) {
			gK = 16987488
		} else {
			gK = 16986138
		}
		if uint64(am) < uint64(bJ) {
			dC = dB
		} else {
			dC = bJ
		}
		bK = dC * dB
		oi = base.B2i32(uint64(am) < uint64(bK))
		if uint64(am) < uint64(bK) {
			gL = gK
		} else {
			gL = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(z)+64)) = gL
		oj = Fn2295(m, z+88, 8, 16856597, z+64)
		a = m.M
		if uint64(am) < uint64(bK) {
			jL = dC
		} else {
			jL = bK
		}
		ok = base.I32_div_u_s(base.I32_wrap_i64(jL), int32(10))
		jM = base.I64_div_s(aR, base.I64_extend_i32_u(ok))
		jN = 10
		jO = base.I64_div_s(jM, jN)
		*(*uint32)(unsafe.Add(a, uint32(z)+48)) = uint32(jO)
		gM = base.I32_wrap_i64(jM - jO*jN)
		gN = gM >> 31
		*(*int32)(unsafe.Add(a, uint32(z)+52)) = gM ^ gN - gN
		*(*int32)(unsafe.Add(a, uint32(z)+56)) = z + 88
		ol = Fn2295(m, z+96, 32, 16847830, z+48)
		a = m.M
	} else {
		if aR == 1 {
			of = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if of == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(z)+24)) = cB
				*(*int64)(unsafe.Add(a, uint32(z)+16)) = 1
				og = Fn2295(m, z+96, 32, 16847843, z+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(z)+32)) = aR
			if aR == 0 {
				gI = 17063712
			} else {
				gI = cB
			}
			*(*int32)(unsafe.Add(a, uint32(z)+40)) = gI
			gJ = 32
			oe = Fn2295(m, z+96, gJ, 16847843, z+gJ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 96
	Fn2297(m, 992, cA, 16847871, z)
	a = m.M
	m.G0 = z + 128
	gO = 992
	cC = b + 412
	gP = 0
	Fn2297(m, gO, cC, 17063705, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16808362
	Fn2297(m, gO, cC, 16999299, b+160)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(l0+256)))
	om = m.G0
	A = om - 128
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+96)) = uint8(gP)
	cD = 17053428
	jP = aS >> 63
	an = aS ^ jP - jP
	dD = 1000
	if dD <= an {
		*(*int32)(unsafe.Add(a, uint32(A)+72)) = cD
		*(*int32)(unsafe.Add(a, uint32(A)+68)) = 17063712
		bL = 1000000
		oq = base.B2i32(uint64(an) < uint64(bL))
		if uint64(an) < uint64(bL) {
			gS = 16987488
		} else {
			gS = 16986138
		}
		if uint64(an) < uint64(bL) {
			dE = dD
		} else {
			dE = bL
		}
		bM = dE * dD
		or = base.B2i32(uint64(an) < uint64(bM))
		if uint64(an) < uint64(bM) {
			gT = gS
		} else {
			gT = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(A)+64)) = gT
		os = Fn2295(m, A+88, 8, 16856597, A+64)
		a = m.M
		if uint64(an) < uint64(bM) {
			jQ = dE
		} else {
			jQ = bM
		}
		ot = base.I32_div_u_s(base.I32_wrap_i64(jQ), int32(10))
		jR = base.I64_div_s(aS, base.I64_extend_i32_u(ot))
		jS = 10
		jT = base.I64_div_s(jR, jS)
		*(*uint32)(unsafe.Add(a, uint32(A)+48)) = uint32(jT)
		gU = base.I32_wrap_i64(jR - jT*jS)
		gV = gU >> 31
		*(*int32)(unsafe.Add(a, uint32(A)+52)) = gU ^ gV - gV
		*(*int32)(unsafe.Add(a, uint32(A)+56)) = A + 88
		ou = Fn2295(m, A+96, 32, 16847830, A+48)
		a = m.M
	} else {
		if aS == 1 {
			oo = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if oo == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(A)+24)) = cD
				*(*int64)(unsafe.Add(a, uint32(A)+16)) = 1
				op = Fn2295(m, A+96, 32, 16847843, A+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(A)+32)) = aS
			if aS == 0 {
				gQ = 17063712
			} else {
				gQ = cD
			}
			*(*int32)(unsafe.Add(a, uint32(A)+40)) = gQ
			gR = 32
			on = Fn2295(m, A+96, gR, 16847843, A+gR)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = A + 96
	Fn2297(m, 992, cC, 16847871, A)
	a = m.M
	m.G0 = A + 128
	gW = 992
	cE = b + 412
	gX = 0
	Fn2297(m, gW, cE, 17063705, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 16845331
	Fn2297(m, gW, cE, 16999299, b+144)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l0+264)))
	ov = m.G0
	B = ov - 128
	m.G0 = B
	*(*uint8)(unsafe.Add(a, uint32(B)+96)) = uint8(gX)
	cF = 17053428
	jU = aT >> 63
	ao = aT ^ jU - jU
	dF = 1000
	if dF <= ao {
		*(*int32)(unsafe.Add(a, uint32(B)+72)) = cF
		*(*int32)(unsafe.Add(a, uint32(B)+68)) = 17063712
		bN = 1000000
		oz = base.B2i32(uint64(ao) < uint64(bN))
		if uint64(ao) < uint64(bN) {
			g0 = 16987488
		} else {
			g0 = 16986138
		}
		if uint64(ao) < uint64(bN) {
			dG = dF
		} else {
			dG = bN
		}
		bO = dG * dF
		oA = base.B2i32(uint64(ao) < uint64(bO))
		if uint64(ao) < uint64(bO) {
			g1 = g0
		} else {
			g1 = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(B)+64)) = g1
		oB = Fn2295(m, B+88, 8, 16856597, B+64)
		a = m.M
		if uint64(ao) < uint64(bO) {
			jV = dG
		} else {
			jV = bO
		}
		oC = base.I32_div_u_s(base.I32_wrap_i64(jV), int32(10))
		jW = base.I64_div_s(aT, base.I64_extend_i32_u(oC))
		jX = 10
		jY = base.I64_div_s(jW, jX)
		*(*uint32)(unsafe.Add(a, uint32(B)+48)) = uint32(jY)
		g2 = base.I32_wrap_i64(jW - jY*jX)
		g3 = g2 >> 31
		*(*int32)(unsafe.Add(a, uint32(B)+52)) = g2 ^ g3 - g3
		*(*int32)(unsafe.Add(a, uint32(B)+56)) = B + 88
		oD = Fn2295(m, B+96, 32, 16847830, B+48)
		a = m.M
	} else {
		if aT == 1 {
			ox = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if ox == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(B)+24)) = cF
				*(*int64)(unsafe.Add(a, uint32(B)+16)) = 1
				oy = Fn2295(m, B+96, 32, 16847843, B+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(B)+32)) = aT
			if aT == 0 {
				gY = 17063712
			} else {
				gY = cF
			}
			*(*int32)(unsafe.Add(a, uint32(B)+40)) = gY
			gZ = 32
			ow = Fn2295(m, B+96, gZ, 16847843, B+gZ)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = B + 96
	Fn2297(m, 992, cE, 16847871, B)
	a = m.M
	m.G0 = B + 128
	g4 = 992
	cG = b + 412
	g5 = 0
	Fn2297(m, g4, cG, 17063705, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16954358
	g6 = 128
	Fn2297(m, g4, cG, 16999299, b+g6)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(l0+296)))
	oE = m.G0
	C = oE - g6
	m.G0 = C
	*(*uint8)(unsafe.Add(a, uint32(C)+96)) = uint8(g5)
	cH = 17053428
	jZ = aU >> 63
	ap = aU ^ jZ - jZ
	dH = 1000
	if dH <= ap {
		*(*int32)(unsafe.Add(a, uint32(C)+72)) = cH
		*(*int32)(unsafe.Add(a, uint32(C)+68)) = 17063712
		bP = 1000000
		oI = base.B2i32(uint64(ap) < uint64(bP))
		if uint64(ap) < uint64(bP) {
			g9 = 16987488
		} else {
			g9 = 16986138
		}
		if uint64(ap) < uint64(bP) {
			dI = dH
		} else {
			dI = bP
		}
		bQ = dI * dH
		oJ = base.B2i32(uint64(ap) < uint64(bQ))
		if uint64(ap) < uint64(bQ) {
			ha = g9
		} else {
			ha = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(C)+64)) = ha
		oK = Fn2295(m, C+88, 8, 16856597, C+64)
		a = m.M
		if uint64(ap) < uint64(bQ) {
			j0 = dI
		} else {
			j0 = bQ
		}
		oL = base.I32_div_u_s(base.I32_wrap_i64(j0), int32(10))
		j1 = base.I64_div_s(aU, base.I64_extend_i32_u(oL))
		j2 = 10
		j3 = base.I64_div_s(j1, j2)
		*(*uint32)(unsafe.Add(a, uint32(C)+48)) = uint32(j3)
		hb = base.I32_wrap_i64(j1 - j3*j2)
		hc = hb >> 31
		*(*int32)(unsafe.Add(a, uint32(C)+52)) = hb ^ hc - hc
		*(*int32)(unsafe.Add(a, uint32(C)+56)) = C + 88
		oM = Fn2295(m, C+96, 32, 16847830, C+48)
		a = m.M
	} else {
		if aU == 1 {
			oG = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if oG == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(C)+24)) = cH
				*(*int64)(unsafe.Add(a, uint32(C)+16)) = 1
				oH = Fn2295(m, C+96, 32, 16847843, C+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(C)+32)) = aU
			if aU == 0 {
				g7 = 17063712
			} else {
				g7 = cH
			}
			*(*int32)(unsafe.Add(a, uint32(C)+40)) = g7
			g8 = 32
			oF = Fn2295(m, C+96, g8, 16847843, C+g8)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = C + 96
	Fn2297(m, 992, cG, 16847871, C)
	a = m.M
	m.G0 = C + 128
	hd = 992
	cI = b + 412
	he = 0
	Fn2297(m, hd, cI, 17063705, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16846781
	Fn2297(m, hd, cI, 16999299, b+112)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(l0+152)))
	oN = m.G0
	D = oN - 128
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+96)) = uint8(he)
	cJ = 17053428
	j4 = aV >> 63
	aq = aV ^ j4 - j4
	dJ = 1000
	if dJ <= aq {
		*(*int32)(unsafe.Add(a, uint32(D)+72)) = cJ
		*(*int32)(unsafe.Add(a, uint32(D)+68)) = 17063712
		bR = 1000000
		oR = base.B2i32(uint64(aq) < uint64(bR))
		if uint64(aq) < uint64(bR) {
			hh = 16987488
		} else {
			hh = 16986138
		}
		if uint64(aq) < uint64(bR) {
			dK = dJ
		} else {
			dK = bR
		}
		bS = dK * dJ
		oS = base.B2i32(uint64(aq) < uint64(bS))
		if uint64(aq) < uint64(bS) {
			hi = hh
		} else {
			hi = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(D)+64)) = hi
		oT = Fn2295(m, D+88, 8, 16856597, D+64)
		a = m.M
		if uint64(aq) < uint64(bS) {
			j5 = dK
		} else {
			j5 = bS
		}
		oU = base.I32_div_u_s(base.I32_wrap_i64(j5), int32(10))
		j6 = base.I64_div_s(aV, base.I64_extend_i32_u(oU))
		j7 = 10
		j8 = base.I64_div_s(j6, j7)
		*(*uint32)(unsafe.Add(a, uint32(D)+48)) = uint32(j8)
		hj = base.I32_wrap_i64(j6 - j8*j7)
		hk = hj >> 31
		*(*int32)(unsafe.Add(a, uint32(D)+52)) = hj ^ hk - hk
		*(*int32)(unsafe.Add(a, uint32(D)+56)) = D + 88
		oV = Fn2295(m, D+96, 32, 16847830, D+48)
		a = m.M
	} else {
		if aV == 1 {
			oP = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if oP == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(D)+24)) = cJ
				*(*int64)(unsafe.Add(a, uint32(D)+16)) = 1
				oQ = Fn2295(m, D+96, 32, 16847843, D+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(D)+32)) = aV
			if aV == 0 {
				hf = 17063712
			} else {
				hf = cJ
			}
			*(*int32)(unsafe.Add(a, uint32(D)+40)) = hf
			hg = 32
			oO = Fn2295(m, D+96, hg, 16847843, D+hg)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = D + 96
	Fn2297(m, 992, cI, 16847871, D)
	a = m.M
	m.G0 = D + 128
	aW = *(*int64)(unsafe.Add(a, uint32(l0+144)))
	oW = 0
	oX = m.G0
	E = oX - 128
	m.G0 = E
	*(*uint8)(unsafe.Add(a, uint32(E)+96)) = uint8(oW)
	cK = 17053428
	j9 = aW >> 63
	ar = aW ^ j9 - j9
	dL = 1000
	if dL <= ar {
		*(*int32)(unsafe.Add(a, uint32(E)+72)) = cK
		*(*int32)(unsafe.Add(a, uint32(E)+68)) = 17063712
		bT = 1000000
		o1 = base.B2i32(uint64(ar) < uint64(bT))
		if uint64(ar) < uint64(bT) {
			hn = 16987488
		} else {
			hn = 16986138
		}
		if uint64(ar) < uint64(bT) {
			dM = dL
		} else {
			dM = bT
		}
		bU = dM * dL
		o2 = base.B2i32(uint64(ar) < uint64(bU))
		if uint64(ar) < uint64(bU) {
			ho = hn
		} else {
			ho = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(E)+64)) = ho
		o3 = Fn2295(m, E+88, 8, 16856597, E+64)
		a = m.M
		if uint64(ar) < uint64(bU) {
			ka = dM
		} else {
			ka = bU
		}
		o4 = base.I32_div_u_s(base.I32_wrap_i64(ka), int32(10))
		kb = base.I64_div_s(aW, base.I64_extend_i32_u(o4))
		kc = 10
		kd = base.I64_div_s(kb, kc)
		*(*uint32)(unsafe.Add(a, uint32(E)+48)) = uint32(kd)
		hp = base.I32_wrap_i64(kb - kd*kc)
		hq = hp >> 31
		*(*int32)(unsafe.Add(a, uint32(E)+52)) = hp ^ hq - hq
		*(*int32)(unsafe.Add(a, uint32(E)+56)) = E + 88
		o5 = Fn2295(m, E+96, 32, 16847830, E+48)
		a = m.M
	} else {
		if aW == 1 {
			oZ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if oZ == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(E)+24)) = cK
				*(*int64)(unsafe.Add(a, uint32(E)+16)) = 1
				o0 = Fn2295(m, E+96, 32, 16847843, E+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(E)+32)) = aW
			if aW == 0 {
				hl = 17063712
			} else {
				hl = cK
			}
			*(*int32)(unsafe.Add(a, uint32(E)+40)) = hl
			hm = 32
			oY = Fn2295(m, E+96, hm, 16847843, E+hm)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 96
	Fn2297(m, 992, b+412, 16847871, E)
	a = m.M
	m.G0 = E + 128
	aX = *(*int64)(unsafe.Add(a, uint32(l0+160)))
	o6 = 0
	o7 = m.G0
	F = o7 - 128
	m.G0 = F
	*(*uint8)(unsafe.Add(a, uint32(F)+96)) = uint8(o6)
	cL = 17053428
	ke = aX >> 63
	as = aX ^ ke - ke
	dN = 1000
	if dN <= as {
		*(*int32)(unsafe.Add(a, uint32(F)+72)) = cL
		*(*int32)(unsafe.Add(a, uint32(F)+68)) = 17063712
		bV = 1000000
		pb = base.B2i32(uint64(as) < uint64(bV))
		if uint64(as) < uint64(bV) {
			ht = 16987488
		} else {
			ht = 16986138
		}
		if uint64(as) < uint64(bV) {
			dO = dN
		} else {
			dO = bV
		}
		bW = dO * dN
		pc = base.B2i32(uint64(as) < uint64(bW))
		if uint64(as) < uint64(bW) {
			hu = ht
		} else {
			hu = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(F)+64)) = hu
		pd = Fn2295(m, F+88, 8, 16856597, F+64)
		a = m.M
		if uint64(as) < uint64(bW) {
			kf = dO
		} else {
			kf = bW
		}
		pe = base.I32_div_u_s(base.I32_wrap_i64(kf), int32(10))
		kg = base.I64_div_s(aX, base.I64_extend_i32_u(pe))
		kh = 10
		ki = base.I64_div_s(kg, kh)
		*(*uint32)(unsafe.Add(a, uint32(F)+48)) = uint32(ki)
		hv = base.I32_wrap_i64(kg - ki*kh)
		hw = hv >> 31
		*(*int32)(unsafe.Add(a, uint32(F)+52)) = hv ^ hw - hw
		*(*int32)(unsafe.Add(a, uint32(F)+56)) = F + 88
		pf = Fn2295(m, F+96, 32, 16847830, F+48)
		a = m.M
	} else {
		if aX == 1 {
			o9 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
			if o9 == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(F)+24)) = cL
				*(*int64)(unsafe.Add(a, uint32(F)+16)) = 1
				pa = Fn2295(m, F+96, 32, 16847843, F+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(F)+32)) = aX
			if aX == 0 {
				hr = 17063712
			} else {
				hr = cL
			}
			*(*int32)(unsafe.Add(a, uint32(F)+40)) = hr
			hs = 32
			o8 = Fn2295(m, F+96, hs, 16847843, F+hs)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 96
	Fn2297(m, 992, b+412, 16847871, F)
	a = m.M
	m.G0 = F + 128
	Fn2297(m, 992, b+412, 17063705, 0)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(l0+344)))
	if kj == 0 {
		dP = 0
	} else {
		pW = *(*int64)(unsafe.Add(a, uint32(l0+336)))
		pX = base.I64_div_s(pW*10, kj)
		dP = pX
	}
	kk = 10
	kl = base.I64_div_s(dP, kk)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kl
	*(*int64)(unsafe.Add(a, uint32(b+96))) = dP - kl*kk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16845273
	Fn2297(m, 992, b+412, 17055273, b+80)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[12]))
	if hx != 0 {
		hz = hx
	} else {
		pg = *(*int32)(unsafe.Add(a, _consts[13]))
		if pg != 0 {
		} else {
			Fn2216(m, 20205664)
			a = m.M
		}
		ph = 0
		hy = *(*int32)(unsafe.Add(a, _consts[14]))
		if uint32(hy+-1) < 2147483646 {
			aZ = hy
		} else {
			aZ = 1
		}
		*(*int32)(unsafe.Add(a, _consts[12])) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
		Fn2252(m, 17053999, b+64)
		a = m.M
		hz = aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16845450
	Fn2297(m, 992, b+412, 17055144, b+48)
	a = m.M
	pi = 0
	pY = *(*int64)(unsafe.Add(a, _consts[15]))
	cM = b + 688
	pj = m.G0
	a0 = pj - 16
	m.G0 = a0
	pk = *(*int32)(unsafe.Add(a, _consts[16]))
	hA = Fn12342(m, pk, 1, a0+8)
	a = m.M
	if hA == pi {
		hB = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+12)) = hB
		km = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		kn = 1000000000
		ko = base.I64_div_u_s(km, kn)
		*(*int64)(unsafe.Add(a, uint32(cM))) = ko
		pZ = km - ko*kn
		*(*uint32)(unsafe.Add(a, uint32(cM)+8)) = uint32(pZ)
		hC = hB
	} else {
		*(*int32)(unsafe.Add(a, _consts[17])) = hA
		hC = -1
	}
	m.G0 = a0 + 16
	if hC != 0 {
		pn = 0
		po = m.G0
		hD = 16
		aY = po - hD
		m.G0 = aY
		pp = Fn12324(m, 20130272, aY)
		a = m.M
		p1 = *(*int64)(unsafe.Add(a, _consts[18]))
		p2 = *(*int64)(unsafe.Add(a, uint32(aY)))
		pq = *(*int32)(unsafe.Add(a, _consts[19]))
		pr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
		m.G0 = aY + hD
		p3 = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(p2-p1), float64(1e+09)), base.F64_convert_i32_s(pq)), base.F64_convert_i32_s(pr))), int64(1000000))
		kp = p3
	} else {
		p0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		pl = *(*int32)(unsafe.Add(a, uint32(b)+696))
		pm = base.I32_div_s(pl, int32(1000000))
		kp = p0*1000 + base.I64_extend_i32_s(pm)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16950726
	p4 = *(*int64)(unsafe.Add(a, _consts[20]))
	kq = kp - (pY + p4)
	kr = 0
	if kr < kq {
		dQ = kq
	} else {
		dQ = kr
	}
	ks = 2147483647
	if dQ < ks {
		kt = dQ
	} else {
		kt = ks
	}
	hE = base.I32_wrap_i64(kt)
	hF = 1000
	hG = base.I32_div_u_s(hE, hF)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE - hG*hF
	hH = 0
	I = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	hI = 992
	cN = b + 412
	Fn2297(m, hI, cN, 17054636, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = hH
	ku = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ku
	*(*int32)(unsafe.Add(a, uint32(b))) = 16809034
	Fn2297(m, hI, cN, 17052752, b)
	a = m.M
	ps = m.G0
	G = ps - 128
	m.G0 = G
	*(*uint8)(unsafe.Add(a, uint32(G)+96)) = uint8(hH)
	cO = 16993976
	kv = I >> 63
	at = I ^ kv - kv
	dR = 1024
	if dR <= at {
		*(*int32)(unsafe.Add(a, uint32(G)+72)) = cO
		*(*int32)(unsafe.Add(a, uint32(G)+68)) = 16898522
		bX = 1048576
		pw = base.B2i32(uint64(at) < uint64(bX))
		if uint64(at) < uint64(bX) {
			hL = 16987488
		} else {
			hL = 16986138
		}
		if uint64(at) < uint64(bX) {
			dS = dR
		} else {
			dS = bX
		}
		bY = dS * dR
		px = base.B2i32(uint64(at) < uint64(bY))
		if uint64(at) < uint64(bY) {
			hM = hL
		} else {
			hM = 16988972
		}
		*(*int32)(unsafe.Add(a, uint32(G)+64)) = hM
		py = Fn2295(m, G+88, 8, 16856597, G+64)
		a = m.M
		if uint64(at) < uint64(bY) {
			kw = dS
		} else {
			kw = bY
		}
		pz = base.I32_div_u_s(base.I32_wrap_i64(kw), int32(10))
		kx = base.I64_div_s(I, base.I64_extend_i32_u(pz))
		ky = 10
		kz = base.I64_div_s(kx, ky)
		*(*uint32)(unsafe.Add(a, uint32(G)+48)) = uint32(kz)
		hN = base.I32_wrap_i64(kx - kz*ky)
		hO = hN >> 31
		*(*int32)(unsafe.Add(a, uint32(G)+52)) = hN ^ hO - hO
		*(*int32)(unsafe.Add(a, uint32(G)+56)) = G + 88
		pA = Fn2295(m, G+96, 32, 16847830, G+48)
		a = m.M
	} else {
		if I == 1 {
			pu = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
			if pu == 66 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(G)+24)) = cO
				*(*int64)(unsafe.Add(a, uint32(G)+16)) = 1
				pv = Fn2295(m, G+96, 32, 16847843, G+16)
				a = m.M
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(G)+32)) = I
			if I == 0 {
				hJ = 17063712
			} else {
				hJ = cO
			}
			*(*int32)(unsafe.Add(a, uint32(G)+40)) = hJ
			hK = 32
			pt = Fn2295(m, G+96, hK, 16847843, G+hK)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 96
	Fn2297(m, 992, cN, 16859377, G)
	a = m.M
	m.G0 = G + 128
	if I == 0 {
	} else {
		hP = b + 412
		hQ = 0
		Fn2297(m, 992, hP, 17052668, hQ)
		a = m.M
		pB = m.G0
		H = pB - 128
		m.G0 = H
		*(*uint8)(unsafe.Add(a, uint32(H)+96)) = uint8(hQ)
		cP = 16993976
		kA = I >> 63
		au = I ^ kA - kA
		dT = 1024
		if dT <= au {
			*(*int32)(unsafe.Add(a, uint32(H)+72)) = cP
			*(*int32)(unsafe.Add(a, uint32(H)+68)) = 16898522
			bZ = 1048576
			pF = base.B2i32(uint64(au) < uint64(bZ))
			if uint64(au) < uint64(bZ) {
				hT = 16987488
			} else {
				hT = 16986138
			}
			if uint64(au) < uint64(bZ) {
				dU = dT
			} else {
				dU = bZ
			}
			b0 = dU * dT
			pG = base.B2i32(uint64(au) < uint64(b0))
			if uint64(au) < uint64(b0) {
				hU = hT
			} else {
				hU = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(H)+64)) = hU
			pH = Fn2295(m, H+88, 8, 16856597, H+64)
			a = m.M
			if uint64(au) < uint64(b0) {
				kB = dU
			} else {
				kB = b0
			}
			pI = base.I32_div_u_s(base.I32_wrap_i64(kB), int32(10))
			kC = base.I64_div_s(I, base.I64_extend_i32_u(pI))
			kD = 10
			kE = base.I64_div_s(kC, kD)
			*(*uint32)(unsafe.Add(a, uint32(H)+48)) = uint32(kE)
			hV = base.I32_wrap_i64(kC - kE*kD)
			hW = hV >> 31
			*(*int32)(unsafe.Add(a, uint32(H)+52)) = hV ^ hW - hW
			*(*int32)(unsafe.Add(a, uint32(H)+56)) = H + 88
			pJ = Fn2295(m, H+96, 32, 16847830, H+48)
			a = m.M
		} else {
			if I == 1 {
				pD = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
				if pD == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(H)+24)) = cP
					*(*int64)(unsafe.Add(a, uint32(H)+16)) = 1
					pE = Fn2295(m, H+96, 32, 16847843, H+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(H)+32)) = I
				if I == 0 {
					hR = 17063712
				} else {
					hR = cP
				}
				*(*int32)(unsafe.Add(a, uint32(H)+40)) = hR
				hS = 32
				pC = Fn2295(m, H+96, hS, 16847843, H+hS)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(H))) = H + 96
		Fn2297(m, 992, hP, 16859377, H)
		a = m.M
		m.G0 = H + 128
	}
	Fn2297(m, 992, b+412, 17063705, 0)
	a = m.M
	m.G0 = b + 704
	return
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b3, c, ad, a5, b4, b, d, a6, h, s, b5, b6, b7, ae, b8, b9 int32
	var a7, ca, cb, a8, cc, cd, af, ag, ce, cf, cg, ah, a9, ch, ci, cj int32
	var ai, ba, bb, bc, bd, aj, f, ak, ck, cl, cm, al, be, cn, co, cp int32
	var am, bf, F, p, cq, cr, cs, an, ao, G, t, ct, cu, cv, ap, bg int32
	var bh, j, bi, bj, cw, cx, cy, aq, H, ar, k, as, bk, cz, I, J int32
	var bl, K, z, cA, at, cB, bm, bn, bo, L, au, N, cC, av, cD, bp int32
	var bq, br, O, aw, P, cE, ax, cF, bs, bt, ay, Q, az, cG, cH, cI int32
	var aA, aB, aC, aD, bu, u, cJ, cK, cL, aE, q, cM, cN, cO, aF, bv int32
	var cP, bw, cQ, cR, i, cS, cT, cU, aG, cV, bx, cW, cX, cY, cZ, c0 int32
	var aH, aI, aJ, l, aK, by, c1, R, S, bz, T, A, c2, aL, c3, bA int32
	var bB, bC, U, aM, V, c4, aN, c5, bD, bE, bF, W, aO, X, c6, aP int32
	var c7, bG, bH, aQ, Y, aR, c8, c9, da, aS, aT, aU, aV, v, w, db int32
	var dc, dd, aW, bI, B, r, de, df, dg, aX, dh, bJ, di, dj, bK, Z int32
	var n, dk, dl, dm, aY, dn, bL, do, dp, bM, aa, ab, bN, dq, dr, o int32
	var bO, x, ds, dt, bP, bQ, bR, aZ, C, bS, D, bT, du, a0, dv, a1 int32
	var y, bU, bV, dw, bW, dx, dy, dz, dA, a2, g, dB, dC, a3, dD, dE int32
	var bX, bY, dF, dG, dH, dI, ac, E, a4, bZ, b0, dJ, dK, dL, dM, dN int32
	var b1, dO, e int32
	var b2 int64
	_, _, _, _, _, _, _, _, _, _ = cI, cR, cX, da, dj, dp, dr, dE, dL, dO
	b3 = m.G0
	c = b3 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	ad = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ad&32 == 0 {
		goto P
	}
	if ad&64 != 0 {
		goto Q
	}
	a5 = 28
R:
	b = l1 + a5
S:
	d = int32(uint32(ad)>>2) & 7
	a6 = 32
	*(*int32)(unsafe.Add(a, uint32(l4))) = a6
	*(*int32)(unsafe.Add(a, uint32(l4+a6))) = 0
	b2 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l4+16))) = b2
	*(*int64)(unsafe.Add(a, uint32(l4+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = l6
	*(*int32)(unsafe.Add(a, uint32(l4+36))) = l5
	*(*int64)(unsafe.Add(a, uint32(l4+24))) = b2
	h = l3 - l2
	if h < 2 {
		goto T
	}
	s = l2 + 1
	switch d + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	ae = b7
l:
	switch ae + -60 {
	case 0, 1, 2, 34:
		goto W
	default:
	}
X:
	switch d + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+l2<<2)))
	ah = cg
m:
	a9 = 1
	switch ah + -60 {
	case 0, 1, 2, 34:
		goto aa
	default:
		aj = a9
		f = l2
		ak = a9
	}
n:
	if l3-f < 1 {
		j = f
		goto d
	}
	switch d + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+f<<2)))
	al = cm
o:
	be = al + -32
	if 13 < uint32(be) {
		p = f
		goto p
	}
	if int32(1)<<(uint(be)%32)&10241 == 0 {
		p = f
		goto p
	}
	switch d + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+f<<2)))
	am = cp
q:
	*(*int32)(unsafe.Add(a, uint32(l4+16))) = am
	bf = 1
	F = f + bf
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	if l3-F < bf {
		j = F
		goto d
	}
	p = F
p:
	switch d + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	an = cs
r:
	if an != 122 {
		t = p
		goto ah
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = ao
	G = p + ao
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	if l3-G < ao {
		j = G
		goto d
	}
	t = G
ah:
	switch d + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	ap = cv
s:
	if ap != 35 {
		j = t
		goto d
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = bg
	bh = t + bg
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bh
	j = bh
d:
	bi = l4 + 20
	bj = 1
	if aj^bj|base.B2i32(l3-j < bj) != 0 {
		goto t
	}
	switch d + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	aq = cy
u:
	if aq != 48 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 48
	if base.B2i32(l6 != 62)|(ak^1) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = 61
am:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j + 1
t:
	H = 0
	ar = c + 44
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if as&32 == H {
		goto an
	}
	if as&64 != 0 {
		goto ao
	}
	bk = 28
ap:
	I = l1 + bk
aq:
	if k < l3 {
		goto ar
	}
	aB = 0
	aC = k
	aD = 0
v:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aC
	*(*int32)(unsafe.Add(a, uint32(bi))) = aB
	bu = aD
as:
	switch bu + 1 {
	case 0:
		e = H
		goto a
	case 1:
		goto at
	default:
	}
au:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l3 == u {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	aE = cL
w:
	if aE != 44 {
		q = u
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l4+24))) = 44
	q = u + 1
ax:
	if l3 == q {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	aF = cO
x:
	if aF != 95 {
		i = q
		goto y
	}
	bv = l4 + 24
	cP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cP == 0 {
		goto aA
	}
	bw = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	cR = Fn4103(m, cQ, 17022240, bw)
	a = m.M
	e = bw
a:
	m.G0 = c + 48
	return e
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b = b4
	goto S
Q:
	a5 = 20
	goto R
z:
	bd = l2 + bc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bd
	aj = bb
	f = bd
	ak = 0
	goto n
T:
	ag = 1
	if h != ag {
		aj = ag
		f = l2
		ak = ag
		goto n
	}
	goto X
V:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+s<<1))))
	ae = b6
	goto l
U:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	ae = b5
	goto l
W:
	switch d + -1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	a8 = 2
	cc = *(*int32)(unsafe.Add(a, uint32(b+s<<(uint(a8)%32))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b+l2<<(uint(a8)%32))))
	af = cd
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	bb = 0
	bc = 2
	goto z
aC:
	a7 = 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b+s<<(uint(a7)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = ca
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<(uint(a7)%32)))))
	af = cb
	goto A
aB:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	af = b9
	goto A
Z:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<1))))
	ah = cf
	goto m
Y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	ah = ce
	goto m
aa:
	switch d + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+l2<<2)))
	ai = cj
B:
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = ai
	ba = 1
	bb = ba
	bc = ba
	goto z
aE:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(b+l2<<1))))
	ai = ci
	goto B
aD:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b+l2))))
	ai = ch
	goto B
ac:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b+f<<1))))
	al = cl
	goto o
ab:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	al = ck
	goto o
ae:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b+f<<1))))
	am = co
	goto q
ad:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	am = cn
	goto q
ag:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b+p<<1))))
	an = cr
	goto r
af:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	an = cq
	goto r
aj:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b+t<<1))))
	ap = cu
	goto s
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	ap = ct
	goto s
al:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<1))))
	aq = cx
	goto u
ak:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	aq = cw
	goto u
at:
	*(*int32)(unsafe.Add(a, uint32(bi))) = -1
	goto au
an:
	cz = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = cz
	goto aq
ao:
	bk = 20
	goto ap
ar:
	J = l3 - k
	switch int32(uint32(as)>>2)&7 + -1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	br = 0
	O = br
	aw = I + k<<2
	P = br
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = Fn3019(m, cE)
	a = m.M
	if ax < 0 {
		ay = O
		Q = P
		goto f
	}
	cF = base.I32_div_u_s(ax^2147483647, int32(10))
	if cF < O {
		az = P
		goto g
	}
	bs = ax + O*10
	bt = P + 1
	if J == bt {
		aA = bs
		goto h
	}
	O = bs
	aw = aw + 4
	P = bt
	goto aH
h:
	aB = aA
	aC = l3
	aD = J
	goto v
g:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[9]))
	cI = Fn4103(m, cH, 16901717, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = k + az
	bu = -1
	goto as
f:
	aB = ay
	aC = k + Q
	aD = Q
	goto v
aG:
	bo = 0
	L = bo
	au = I + k<<1
	N = bo
aI:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	av = Fn3019(m, cC)
	a = m.M
	if av < 0 {
		ay = L
		Q = N
		goto f
	}
	cD = base.I32_div_u_s(av^2147483647, int32(10))
	if cD < L {
		az = N
		goto g
	}
	bp = av + L*10
	bq = N + 1
	if J != bq {
		L = bp
		au = au + 2
		N = bq
		goto aI
	}
	aA = bp
	goto h
aF:
	bl = 0
	K = bl
	z = bl
aJ:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I+k+z))))
	at = Fn3019(m, cA)
	a = m.M
	if at < 0 {
		ay = K
		Q = z
		goto f
	}
	cB = base.I32_div_u_s(at^2147483647, int32(10))
	if cB < K {
		az = z
		goto g
	}
	bm = at + K*10
	bn = z + 1
	if J != bn {
		K = bm
		z = bn
		goto aJ
	}
	aA = bm
	goto h
c:
	bO = l3 - o
	if bO < 2 {
		goto aK
	}
	x = b + d*l2
	if -1 < h {
		goto aL
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dt, 16908232)
	a = m.M
	g = ds
b:
	if g == 0 {
		e = H
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	a3 = 0
	dD = *(*int32)(unsafe.Add(a, _consts[9]))
	dE = Fn4103(m, dD, 17044980, c)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		e = a3
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		e = a3
		goto a
	}
	Fn2144(m, g)
	a = m.M
	e = a3
	goto a
aw:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b+u<<1))))
	aE = cK
	goto w
av:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	aE = cJ
	goto w
az:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<1))))
	aF = cN
	goto x
ay:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	aF = cM
	goto x
y:
	if l3 == i {
		o = l3
		goto c
	}
	switch d + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	aG = cU
C:
	if aG != 44 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	if cV != 95 {
		goto D
	}
	bx = 0
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	cX = Fn4103(m, cW, 17022240, bx)
	a = m.M
	e = bx
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(bv))) = 95
	i = q + 1
	goto y
aN:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	aG = cT
	goto C
aM:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	aG = cS
	goto C
D:
	switch d + -1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	aH = c0
E:
	if aH == 46 {
		goto aQ
	}
	o = i
	goto c
aP:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+i<<1))))
	aH = cZ
	goto E
aO:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	aH = cY
	goto E
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 1
	aI = c + 44
	aJ = l4 + 28
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aK&32 == 0 {
		goto aR
	}
	if aK&64 != 0 {
		goto aS
	}
	by = 28
aT:
	R = l1 + by
aU:
	if l < l3 {
		goto aV
	}
	aT = 0
	aU = l
	aV = 0
F:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aU
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aT
	v = aV
aW:
	if v == -1 {
		e = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l3 == w {
		bM = v
		goto G
	}
	switch d + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	aW = dd
H:
	if aW != 44 {
		B = v
		r = w
		goto aZ
	}
	if v != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(l4+32))) = 44
	bI = 1
	B = v + bI
	r = w + bI
aZ:
	if l3 == r {
		bM = B
		goto G
	}
	switch d + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	aX = dg
I:
	if aX != 95 {
		Z = B
		n = r
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if dh == 0 {
		goto a3
	}
	bJ = 0
	di = *(*int32)(unsafe.Add(a, _consts[9]))
	dj = Fn4103(m, di, 17022240, bJ)
	a = m.M
	e = bJ
	goto a
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	R = c1
	goto aU
aS:
	by = 20
	goto aT
aV:
	S = l3 - l
	switch int32(uint32(aK)>>2)&7 + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	bF = 0
	W = bF
	aO = R + l<<2
	X = bF
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn3019(m, c6)
	a = m.M
	if aP < 0 {
		aQ = W
		Y = X
		goto i
	}
	c7 = base.I32_div_u_s(aP^2147483647, int32(10))
	if c7 < W {
		aR = X
		goto j
	}
	bG = aP + W*10
	bH = X + 1
	if S == bH {
		aS = bG
		goto k
	}
	W = bG
	aO = aO + 4
	X = bH
	goto a6
k:
	aT = aS
	aU = l3
	aV = S
	goto F
j:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	da = Fn4103(m, c9, 16901717, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = l + aR
	v = -1
	goto aW
i:
	aT = aQ
	aU = l + Y
	aV = Y
	goto F
a5:
	bC = 0
	U = bC
	aM = R + l<<1
	V = bC
a7:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = Fn3019(m, c4)
	a = m.M
	if aN < 0 {
		aQ = U
		Y = V
		goto i
	}
	c5 = base.I32_div_u_s(aN^2147483647, int32(10))
	if c5 < U {
		aR = V
		goto j
	}
	bD = aN + U*10
	bE = V + 1
	if S != bE {
		U = bD
		aM = aM + 2
		V = bE
		goto a7
	}
	aS = bD
	goto k
a4:
	bz = 0
	T = bz
	A = bz
a8:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(R+l+A))))
	aL = Fn3019(m, c2)
	a = m.M
	if aL < 0 {
		aQ = T
		Y = A
		goto i
	}
	c3 = base.I32_div_u_s(aL^2147483647, int32(10))
	if c3 < T {
		aR = A
		goto j
	}
	bA = aL + T*10
	bB = A + 1
	if S != bB {
		T = bA
		A = bB
		goto a8
	}
	aS = bA
	goto k
e:
	if aa != 0 {
		o = ab
		goto c
	}
	bN = 0
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	dr = Fn4103(m, dq, 16888031, bN)
	a = m.M
	e = bN
	goto a
G:
	aa = bM
	ab = l3
	goto e
aY:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	aW = dc
	goto H
aX:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
	aW = db
	goto H
a2:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
	aX = df
	goto I
a1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	aX = de
	goto I
J:
	if l3 == n {
		aa = Z
		ab = n
		goto e
	}
	switch d + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+n<<2)))
	aY = dm
K:
	if aY != 44 {
		aa = Z
		ab = n
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if dn != 95 {
		aa = Z
		ab = n
		goto e
	}
	bL = 0
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	dp = Fn4103(m, do, 17022240, bL)
	a = m.M
	e = bL
	goto a
a3:
	if B != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(l4+32))) = 95
	bK = 1
	Z = B + bK
	n = r + bK
	goto J
ba:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b+n<<1))))
	aY = dl
	goto K
a9:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	aY = dk
	goto K
aK:
	if bO == 1 {
		goto bc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	E = dF
bd:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	if a4 == 0 {
		goto L
	}
	switch E {
	case 0, 37, 69, 70, 71, 100, 101, 102, 103:
		e = 1
		goto a
	default:
	case 88, 98, 111, 120:
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(E+-33) < 95 {
		goto bg
	}
	b1 = 17022108
bh:
	dO = Fn4103(m, dN, b1, c+32)
	a = m.M
	e = dM
	goto a
aL:
	switch d + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	case 3:
		goto bk
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dA, 16944782)
	a = m.M
	a2 = dz
M:
	g = a2
	goto b
bk:
	dy = Fn3058(m, x, h)
	a = m.M
	g = dy
	goto b
bj:
	dx = Fn3057(m, x, h)
	a = m.M
	g = dx
	goto b
bi:
	switch h {
	case 0:
		a2 = 20275416
		goto M
	case 1:
		goto bl
	default:
	}
	aZ = x + h
	C = x
bm:
	bS = 127
	if uint32(aZ) <= uint32(C) {
		a1 = bS
		goto N
	}
	if C&3 == 0 {
		goto bn
	}
	a0 = C
bo:
	dv = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if -1 < dv {
		C = a0 + 1
		goto bm
	}
bp:
	a1 = 255
N:
	y = Fn3042(m, h, a1)
	a = m.M
	if y != 0 {
		goto bq
	}
	g = 0
	goto b
bl:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bQ = bP & 255
	if bP < 0 {
		goto br
	}
	bR = bQ*24 + 20302276
bs:
	g = bR
	goto b
br:
	bR = bQ<<5 + 20301252
	goto bs
bn:
	D = C
bt:
	bT = D + 4
	if uint32(aZ) < uint32(bT) {
		goto bu
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if du&-2139062144 == 0 {
		D = bT
		goto bt
	}
	goto bp
bu:
	if D == aZ {
		a1 = bS
		goto N
	}
	a0 = D
	goto bo
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if bU&32 == 0 {
		goto bv
	}
	if bU&64 != 0 {
		goto bw
	}
	bV = 28
bx:
	bW = y + bV
by:
	if h == 0 {
		a2 = y
		goto M
	}
	base.MemoryCopy(m, bW, x, h)
	g = y
	goto b
bv:
	dw = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bW = dw
	goto by
bw:
	bV = 20
	goto bx
bc:
	switch d + -1 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+o<<2)))
	ac = dI
O:
	*(*int32)(unsafe.Add(a, uint32(l4+36))) = ac
	E = ac
	goto bd
bA:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b+o<<1))))
	ac = dH
	goto O
bz:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	ac = dG
	goto O
L:
	bZ = 1
	if E != 110 {
		e = bZ
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if b0 == 0 {
		e = bZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 110
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_extend8_s(b0)
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[9]))
	dL = Fn4103(m, dK, 17022185, c+16)
	a = m.M
	e = dJ
	goto a
be:
	if a4 != 95 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l4+24))) = 96
	goto L
bg:
	b1 = 17022185
	goto bh
}
func Fn3191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, q, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aM, ao, aN, aO int32
	var A, ap, J, aP, r, d, aQ, aR, dd, K, de, U, V, df, dg, aS int32
	var x, aT, aq, aU, aV, aW, W, dh, di, ar, aX, aY, aZ, a0, a1, a2 int32
	var as, a3, dj, a4, dk, at, a5, dl, b, a6, dm, au, dn, a7, B, do int32
	var dp, dq, dr, ds, X, Y, dt, du, a8, C, a9, ba, bb, bc, av, bd int32
	var dv, be, dw, j, p, bf, bg, bh, bi, bj, bk, bl, dx, dy, dz, v int32
	var dA, bm, bn, dB, dC, s, bo, bp, dD, bq, Z, br, bs, bt, u, bu int32
	var bv, bw, bx, dE, dF, dG, w, dH, by, bz, dI, dJ, t, bA, bB, dK int32
	var bC, aa, bD, dL, bE, dM, bF, bG, bH, dN, dO, dP, ab, ac, dQ, dR int32
	var bI, D, bJ, bK, bL, bM, aw, bN, dS, bO, dT, k, bP, c, bQ, bR int32
	var bS, bT, bU, bV, ax, L, bW, N, bX, dU, ay, dV, y, bY, az, bZ int32
	var b0, b1, aA, O, ad, ae, af, E, dW, dX, dY, e, dZ, b2, b3, d0 int32
	var d1, aB, d2, d3, d4, d5, f, b4, b5, d6, b6, P, b7, b8, aC, o int32
	var b9, ca, cb, aD, Q, cc, R, cd, d7, aE, d8, z, ce, aF, cf, cg int32
	var ch, aG, S, ag, ah, ai, F, d9, ea, eb, g, ec, ci, cj, ed, ee int32
	var aH, ef, eg, eh, ei, h, ck, cl, ej, cm, T, cn, ek, co, el, cp int32
	var cq, cr, em, en, eo, aj, ak, ep, eq, cs, G, ct, cu, cv, cw, aI int32
	var cx, er, cy, es, l, cz, aJ, cA, cB, cC, et, cD, cE, eu, cF, ev int32
	var cG, ew, cH, cI, cJ, ex, ey, ez, al, am, eA, eB, cK, H, cL, cM int32
	var cN, cO, aK, cP, eC, cQ, eD, n, cR, aL, cS, cT, cU, eE, cV, cW int32
	var eF, cX, eG, cY, eH, cZ, c0, c1, an, i, I int32
	_, _, _ = c7, dc, dn
	c2 = m.G0
	q = c2 - 48
	m.G0 = q
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	c7 = Fn4103(m, c6, 16974082, q)
	a = m.M
	I = c5
e:
	m.G0 = q + 48
	return I
u:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[22]))
		dc = Fn4103(m, db, 16974082, q+16)
		a = m.M
		I = da
		goto e
	}
	aM = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	aN = 2
	aO = 7
	A = int32(uint32(ao)>>(uint(aN)%32)) & aO
	ap = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	J = int32(uint32(ap)>>(uint(aN)%32)) & aO
	if uint32(A) < uint32(J) {
		goto v
	}
	aP = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if d <= r {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = l0
	aQ = 20275416
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aQ
	aR = 3
	dd = m.G0
	K = dd - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q + 32
	de = 0
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	if V == de {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25]))) = dg + -1
	Fn2197(m, V)
	a = m.M
	x = V
y:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	aT = aR
	aq = x + 16
	aU = 0
z:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV + 4
	aW = 1
	W = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aU&aW != 0 {
		ar = aW
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	ar = int32(uint32(di&64) >> 6)
A:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	aY = aT + -1
	if aY != 0 {
		aT = aY
		aq = aq + 4
		aU = ar
		goto z
	}
	if ar == 0 {
		at = x
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = x + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	a3 = x + -4
	dj = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | dj&3
	a4 = aZ + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = as
	at = x
o:
	m.G0 = K + 16
	I = at
	goto e
w:
	if ao&32 == 0 {
		goto C
	}
	if ao&64 != 0 {
		goto D
	}
	a5 = 28
E:
	b = l0 + a5
F:
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	a6 = 28
I:
	au = l1 + a6
J:
	dn = base.B2i32(J == A)
	if J == A {
		B = au
		goto p
	}
	a7 = Fn3152(m, J, au, d, A)
	a = m.M
	if a7 != 0 {
		B = a7
		goto p
	}
	I = 0
	goto e
K:
	at = 0
	goto o
x:
	aS = Fn4222(m, 20216096, aR)
	a = m.M
	if aS != 0 {
		x = aS
		goto y
	}
	goto K
C:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = dl
	goto F
D:
	a5 = 20
	goto E
G:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = dm
	goto J
H:
	a6 = 20
	goto I
p:
	switch A + -1 {
	default:
	case 1:
		goto L
	case 2:
		goto u
	case 3:
		goto M
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if do&64 == 0 {
		goto q
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if dp&64 == 0 {
		goto q
	}
	if d != 0 {
		goto N
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dr, 16862115)
	a = m.M
	i = dq
b:
	if J == A {
		I = i
		goto e
	}
	Fn2365(m, B)
	a = m.M
	I = i
	goto e
a:
	i = 0
	goto b
f:
	Fn2144(m, an)
	a = m.M
	goto a
M:
	if d != 0 {
		goto O
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ey, 16862115)
	a = m.M
	i = ex
	goto b
L:
	if d != 0 {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, en, 16862115)
	a = m.M
	i = em
	goto b
q:
	if d != 0 {
		goto Q
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dO, 16862115)
	a = m.M
	i = dN
	goto b
N:
	ds = 0
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	if Y == ds {
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25]))) = du + -1
	Fn2197(m, Y)
	a = m.M
	C = Y
S:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	base.MemoryFill(m, C+16, int32(0), int32(12))
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = C + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = av
	bd = C + -4
	dv = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | dv&3
	be = a9 + 3824
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	j = C
T:
	if j == 0 {
		goto a
	}
	p = Fn3158(m, b, r, B, d, 1)
	a = m.M
	if -1 < p {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf + 1
V:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = l0
	bg = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bg + 1
W:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 20275416
	bh = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bh + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20275416
	i = j
	goto b
Y:
	j = 0
	goto T
R:
	a8 = Fn4222(m, 20216096, 3)
	a = m.M
	if a8 != 0 {
		C = a8
		goto S
	}
	goto Y
U:
	if p != 1 {
		goto Z
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bj = bi & 255
	if bi < 0 {
		goto aa
	}
	bk = bj*24 + 20302276
ab:
	Z = bk
k:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = l1
	bs = p + d
	bt = b + bs
	u = r - bs
	if u != 1 {
		goto ad
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto ae
	}
	bw = bv*24 + 20302276
af:
	aa = bw
l:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = aa
	bD = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(dL+88)))
	if bE == bD {
		bF = bD
		goto ag
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dM
ag:
	if bF == 0 {
		i = j
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH == 0 {
		an = j
		goto f
	}
	goto a
Z:
	if p != 0 {
		goto ah
	}
	s = 20275416
g:
	if s != 0 {
		goto ai
	}
	Z = 0
	goto k
aa:
	bk = bj<<5 + 20301252
	goto ab
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if bo&32 == 0 {
		goto aj
	}
	if bo&64 != 0 {
		goto ak
	}
	bp = 28
al:
	bq = s + bp
am:
	if p == 0 {
		Z = s
		goto k
	}
	base.MemoryCopy(m, bq, b, p)
	Z = s
	goto k
ah:
	bl = 1
	if !(-1 < p) {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, dy, 16786371)
		a = m.M
		s = dx
		goto g
	}
	if !(uint32(p) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bl))%32)))) {
		dz = Fn4137(m)
		a = m.M
		s = dz
		goto g
	}
	v = Fn2372(m, 20+bl*(p+1))
	a = m.M
	if v == 0 {
		dA = Fn4137(m)
		a = m.M
		s = dA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20225472
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < bm {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = bm + 1
an:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = p
	bn = v + 16
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB&-256 | 4 | 64 | 32
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+20+p))) = uint8(dC)
	s = v
	goto g
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bq = dD
	goto am
ak:
	bp = 20
	goto al
ad:
	if u != 0 {
		goto ao
	}
	t = 20275416
h:
	if t != 0 {
		goto ap
	}
	aa = 0
	goto l
ae:
	bw = bv<<5 + 20301252
	goto af
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bA&32 == 0 {
		goto aq
	}
	if bA&64 != 0 {
		goto ar
	}
	bB = 28
as:
	bC = t + bB
at:
	if u == 0 {
		aa = t
		goto l
	}
	base.MemoryCopy(m, bC, bt, u)
	aa = t
	goto l
ao:
	bx = 1
	if !(-1 < u) {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, dF, 16786371)
		a = m.M
		t = dE
		goto h
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bx))%32)))) {
		dG = Fn4137(m)
		a = m.M
		t = dG
		goto h
	}
	w = Fn2372(m, 20+bx*(u+1))
	a = m.M
	if w == 0 {
		dH = Fn4137(m)
		a = m.M
		t = dH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20225472
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = by + 1
au:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = u
	bz = w + 16
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dI&-256 | 4 | 64 | 32
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+u))) = uint8(dJ)
	t = w
	goto h
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bC = dK
	goto at
ar:
	bB = 20
	goto as
Q:
	dP = 0
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	if ac == dP {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25]))) = dR + -1
	Fn2197(m, ac)
	a = m.M
	D = ac
aw:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	base.MemoryFill(m, D+16, int32(0), int32(12))
	bJ = *(*int32)(unsafe.Add(a, _consts[23]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+3836)))
	bL = bK + 4
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = D + -8
	*(*int32)(unsafe.Add(a, uint32(bM))) = aw
	bN = D + -4
	dS = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM | dS&3
	bO = bJ + 3824
	dT = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dT + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	k = D
ax:
	if k == 0 {
		goto a
	}
	bP = -1
	c = Fn3155(m, b, r, B, d, bP, 1)
	a = m.M
	if bP < c {
		goto ay
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = l0
	bR = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 20275416
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 20275416
	i = k
	goto b
aC:
	k = 0
	goto ax
av:
	bI = Fn4222(m, 20216096, 3)
	a = m.M
	if bI != 0 {
		D = bI
		goto aw
	}
	goto aC
ay:
	switch c {
	case 0:
		P = 20275416
		goto i
	case 1:
		goto aD
	default:
	}
	ax = b + c
	L = b
aE:
	bW = 127
	if uint32(ax) <= uint32(L) {
		y = bW
		goto r
	}
	if L&3 == 0 {
		goto aF
	}
	ay = L
aG:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -1 < dV {
		L = ay + 1
		goto aE
	}
aH:
	y = 255
r:
	if c != 0 {
		goto aI
	}
	f = 20275416
c:
	if f != 0 {
		goto aJ
	}
	P = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = l1
	b8 = c + d
	aC = b + b8
	o = r - b8
	switch o {
	case 0:
		T = 20275416
		goto j
	case 1:
		goto aL
	default:
	}
	aD = b + r
	Q = aC
aM:
	cc = 127
	if uint32(aD) <= uint32(Q) {
		z = cc
		goto s
	}
	if Q&3 == 0 {
		goto aN
	}
	aE = Q
aO:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -1 < d8 {
		Q = aE + 1
		goto aM
	}
aP:
	z = 255
s:
	if o != 0 {
		goto aQ
	}
	h = 20275416
d:
	if h != 0 {
		goto aR
	}
	T = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = T
	cn = 0
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if co == cn {
		cp = cn
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = el
aS:
	if cp == 0 {
		i = k
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		an = k
		goto f
	}
	goto a
aD:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bU = bT & 255
	if bT < 0 {
		goto aT
	}
	bV = bU*24 + 20302276
aU:
	P = bV
	goto i
aT:
	bV = bU<<5 + 20301252
	goto aU
aF:
	N = L
aV:
	bX = N + 4
	if uint32(ax) < uint32(bX) {
		goto aW
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if dU&-2139062144 == 0 {
		N = bX
		goto aV
	}
	goto aH
aW:
	if N == ax {
		y = bW
		goto r
	}
	ay = N
	goto aG
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if b4&32 == 0 {
		goto aX
	}
	if b4&64 != 0 {
		goto aY
	}
	b5 = 28
aZ:
	b6 = f + b5
a0:
	if c == 0 {
		P = f
		goto i
	}
	base.MemoryCopy(m, b6, b, c)
	P = f
	goto i
aI:
	if 128 <= uint32(y) {
		goto a1
	}
	bY = 1
	O = 20
	ad = bY
	ae = 0
	af = 64
	E = bY
m:
	if -1 < c {
		goto a2
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dX, 16786371)
	a = m.M
	f = dW
	goto c
a3:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, d5, 16786321)
	a = m.M
	f = d4
	goto c
a1:
	az = 28
	if !(256 <= uint32(y)) {
		bZ = 1
		b0 = 0
		O = az
		ad = bZ
		ae = b0
		af = b0
		E = bZ
		goto m
	}
	if !(65536 <= uint32(y)) {
		b1 = 0
		O = az
		ad = b1
		ae = 1
		af = b1
		E = 2
		goto m
	}
	if 1114112 <= uint32(y) {
		goto a3
	}
	aA = 0
	O = az
	ad = aA
	ae = aA
	af = aA
	E = 4
	goto m
a2:
	if !(uint32(c) < uint32(int32(uint32(O^2147483647)>>(uint(base.I32_ctz(E))%32)))) {
		dY = Fn4137(m)
		a = m.M
		f = dY
		goto c
	}
	e = Fn2372(m, O+E*(c+1))
	a = m.M
	if e == 0 {
		dZ = Fn4137(m)
		a = m.M
		f = dZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	b2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = b2 + 1
a4:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	b3 = e + 16
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = d0&-256 | E<<2 | af | 32
	if !(127 < uint32(y)) {
		d1 = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+c))) = uint8(d1)
		f = e
		goto c
	}
	aB = e + 28
	if ad != 0 {
		d2 = 0
		*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(d2)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		f = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if ae != 0 {
		d3 = 0
		*(*uint16)(unsafe.Add(a, uint32(aB+c<<1))) = uint16(d3)
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB+c<<2))) = 0
	f = e
	goto c
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b6 = d6
	goto a0
aY:
	b5 = 20
	goto aZ
aL:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	ca = b9 & 255
	if b9 < 0 {
		goto a5
	}
	cb = ca*24 + 20302276
a6:
	T = cb
	goto j
a5:
	cb = ca<<5 + 20301252
	goto a6
aN:
	R = Q
a7:
	cd = R + 4
	if uint32(aD) < uint32(cd) {
		goto a8
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if d7&-2139062144 == 0 {
		R = cd
		goto a7
	}
	goto aP
a8:
	if R == aD {
		z = cc
		goto s
	}
	aE = R
	goto aO
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ck&32 == 0 {
		goto a9
	}
	if ck&64 != 0 {
		goto ba
	}
	cl = 28
bb:
	cm = h + cl
bc:
	if o == 0 {
		T = h
		goto j
	}
	base.MemoryCopy(m, cm, aC, o)
	T = h
	goto j
aQ:
	if 128 <= uint32(z) {
		goto bd
	}
	ce = 1
	S = 20
	ag = ce
	ah = 0
	ai = 64
	F = ce
n:
	if -1 < o {
		goto be
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ea, 16786371)
	a = m.M
	h = d9
	goto d
bf:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ei, 16786321)
	a = m.M
	h = eh
	goto d
bd:
	aF = 28
	if !(256 <= uint32(z)) {
		cf = 1
		cg = 0
		S = aF
		ag = cf
		ah = cg
		ai = cg
		F = cf
		goto n
	}
	if !(65536 <= uint32(z)) {
		ch = 0
		S = aF
		ag = ch
		ah = 1
		ai = ch
		F = 2
		goto n
	}
	if 1114112 <= uint32(z) {
		goto bf
	}
	aG = 0
	S = aF
	ag = aG
	ah = aG
	ai = aG
	F = 4
	goto n
be:
	if !(uint32(o) < uint32(int32(uint32(S^2147483647)>>(uint(base.I32_ctz(F))%32)))) {
		eb = Fn4137(m)
		a = m.M
		h = eb
		goto d
	}
	g = Fn2372(m, S+F*(o+1))
	a = m.M
	if g == 0 {
		ec = Fn4137(m)
		a = m.M
		h = ec
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20225472
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ci + 1
bg:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	cj = g + 16
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed&-256 | F<<2 | ai | 32
	if !(127 < uint32(z)) {
		ee = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+o))) = uint8(ee)
		h = g
		goto d
	}
	aH = g + 28
	if ag != 0 {
		ef = 0
		*(*uint8)(unsafe.Add(a, uint32(aH+o))) = uint8(ef)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ah != 0 {
		eg = 0
		*(*uint16)(unsafe.Add(a, uint32(aH+o<<1))) = uint16(eg)
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aH+o<<2))) = 0
	h = g
	goto d
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cm = ej
	goto bc
ba:
	cl = 20
	goto bb
P:
	eo = 0
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	if ak == eo {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25]))) = eq + -1
	Fn2197(m, ak)
	a = m.M
	G = ak
bi:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	base.MemoryFill(m, G+16, int32(0), int32(12))
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+3836)))
	cv = cu + 4
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aI = G + -8
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	cx = G + -4
	er = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw | er&3
	cy = ct + 3824
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = es + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI
	l = G
bj:
	if l == 0 {
		goto a
	}
	cz = -1
	aJ = Fn3153(m, b, r, B, d, cz, 1)
	a = m.M
	if cz < aJ {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = l0
	cB = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = 20275416
	cC = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 20275416
	i = l
	goto b
bo:
	l = 0
	goto bj
bh:
	cs = Fn4222(m, 20216096, 3)
	a = m.M
	if cs != 0 {
		G = cs
		goto bi
	}
	goto bo
bk:
	et = Fn3057(m, b, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+16))) = et
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	cE = aJ + d
	eu = Fn3057(m, b+cE<<1, r-cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+24))) = eu
	cF = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(ev+88)))
	if cG == cF {
		cH = cF
		goto bq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = ew
bq:
	if cH == 0 {
		i = l
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		an = l
		goto f
	}
	goto a
O:
	ez = 0
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	if am == ez {
		goto br
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25]))) = eB + -1
	Fn2197(m, am)
	a = m.M
	H = am
bs:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	base.MemoryFill(m, H+16, int32(0), int32(12))
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+3836)))
	cN = cM + 4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = H + -8
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	cP = H + -4
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO | eC&3
	cQ = cL + 3824
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eD + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN))) = aK
	n = H
bt:
	if n == 0 {
		goto a
	}
	cR = -1
	aL = Fn3154(m, b, r, B, d, cR, 1)
	a = m.M
	if cR < aL {
		goto bu
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	cT = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cT + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 20275416
	cU = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = 20275416
	i = n
	goto b
by:
	n = 0
	goto bt
br:
	cK = Fn4222(m, 20216096, 3)
	a = m.M
	if cK != 0 {
		H = cK
		goto bs
	}
	goto by
bu:
	eE = Fn3058(m, b, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eE
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cV + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l1
	cW = aL + d
	eF = Fn3058(m, b+cW<<2, r-cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eF
	cX = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(eG+88)))
	if cY == cX {
		cZ = cX
		goto bA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = eH
bA:
	if cZ == 0 {
		i = n
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto a
	}
	an = n
	goto f
}
func Fn3192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, q, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aM, ao, aN, aO int32
	var A, ap, J, aP, r, d, aQ, aR, dd, K, de, U, V, df, dg, aS int32
	var x, aT, aq, aU, aV, aW, W, dh, di, ar, aX, aY, aZ, a0, a1, a2 int32
	var as, a3, dj, a4, dk, at, a5, dl, b, a6, dm, au, dn, a7, B, do int32
	var dp, dq, dr, ds, X, Y, dt, du, a8, C, a9, ba, bb, bc, av, bd int32
	var dv, be, dw, j, p, bf, bg, bh, bi, bj, bk, bl, dx, dy, dz, v int32
	var dA, bm, bn, dB, dC, s, bo, bp, dD, bq, Z, br, bs, bt, u, bu int32
	var bv, bw, bx, dE, dF, dG, w, dH, by, bz, dI, dJ, t, bA, bB, dK int32
	var bC, aa, bD, dL, bE, dM, bF, bG, bH, dN, dO, dP, ab, ac, dQ, dR int32
	var bI, D, bJ, bK, bL, bM, aw, bN, dS, bO, dT, k, bP, c, bQ, bR int32
	var bS, bT, bU, bV, ax, L, bW, N, bX, dU, ay, dV, y, bY, az, bZ int32
	var b0, b1, aA, O, ad, ae, af, E, dW, dX, dY, e, dZ, b2, b3, d0 int32
	var d1, aB, d2, d3, d4, d5, f, b4, b5, d6, b6, P, b7, b8, aC, o int32
	var b9, ca, cb, aD, Q, cc, R, cd, d7, aE, d8, z, ce, aF, cf, cg int32
	var ch, aG, S, ag, ah, ai, F, d9, ea, eb, g, ec, ci, cj, ed, ee int32
	var aH, ef, eg, eh, ei, h, ck, cl, ej, cm, T, cn, ek, co, el, cp int32
	var cq, cr, em, en, eo, aj, ak, ep, eq, cs, G, ct, cu, cv, cw, aI int32
	var cx, er, cy, es, l, cz, aJ, cA, cB, cC, et, cD, cE, eu, cF, ev int32
	var cG, ew, cH, cI, cJ, ex, ey, ez, al, am, eA, eB, cK, H, cL, cM int32
	var cN, cO, aK, cP, eC, cQ, eD, n, cR, aL, cS, cT, cU, eE, cV, cW int32
	var eF, cX, eG, cY, eH, cZ, c0, c1, an, i, I int32
	_, _, _ = c7, dc, dn
	c2 = m.G0
	q = c2 - 48
	m.G0 = q
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	c7 = Fn4103(m, c6, 16974082, q)
	a = m.M
	I = c5
e:
	m.G0 = q + 48
	return I
u:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+87))))
	if c9&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[22]))
		dc = Fn4103(m, db, 16974082, q+16)
		a = m.M
		I = da
		goto e
	}
	aM = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	aN = 2
	aO = 7
	A = int32(uint32(ao)>>(uint(aN)%32)) & aO
	ap = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	J = int32(uint32(ap)>>(uint(aN)%32)) & aO
	if uint32(A) < uint32(J) {
		goto v
	}
	aP = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if d <= r {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l0
	aQ = 20275416
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aQ
	aR = 3
	dd = m.G0
	K = dd - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q + 32
	de = 0
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	if V == de {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25]))) = dg + -1
	Fn2197(m, V)
	a = m.M
	x = V
y:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	aT = aR
	aq = x + 16
	aU = 0
z:
	aV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV + 4
	aW = 1
	W = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aU&aW != 0 {
		ar = aW
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	ar = int32(uint32(di&64) >> 6)
A:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	aY = aT + -1
	if aY != 0 {
		aT = aY
		aq = aq + 4
		aU = ar
		goto z
	}
	if ar == 0 {
		at = x
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	as = x + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	a3 = x + -4
	dj = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | dj&3
	a4 = aZ + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = as
	at = x
o:
	m.G0 = K + 16
	I = at
	goto e
w:
	if ao&32 == 0 {
		goto C
	}
	if ao&64 != 0 {
		goto D
	}
	a5 = 28
E:
	b = l0 + a5
F:
	if ap&32 == 0 {
		goto G
	}
	if ap&64 != 0 {
		goto H
	}
	a6 = 28
I:
	au = l1 + a6
J:
	dn = base.B2i32(J == A)
	if J == A {
		B = au
		goto p
	}
	a7 = Fn3152(m, J, au, d, A)
	a = m.M
	if a7 != 0 {
		B = a7
		goto p
	}
	I = 0
	goto e
K:
	at = 0
	goto o
x:
	aS = Fn4222(m, 20216096, aR)
	a = m.M
	if aS != 0 {
		x = aS
		goto y
	}
	goto K
C:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = dl
	goto F
D:
	a5 = 20
	goto E
G:
	dm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = dm
	goto J
H:
	a6 = 20
	goto I
p:
	switch A + -1 {
	default:
	case 1:
		goto L
	case 2:
		goto u
	case 3:
		goto M
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if do&64 == 0 {
		goto q
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if dp&64 == 0 {
		goto q
	}
	if d != 0 {
		goto N
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dr, 16862115)
	a = m.M
	i = dq
b:
	if J == A {
		I = i
		goto e
	}
	Fn2365(m, B)
	a = m.M
	I = i
	goto e
a:
	i = 0
	goto b
f:
	Fn2144(m, an)
	a = m.M
	goto a
M:
	if d != 0 {
		goto O
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ey, 16862115)
	a = m.M
	i = ex
	goto b
L:
	if d != 0 {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, en, 16862115)
	a = m.M
	i = em
	goto b
q:
	if d != 0 {
		goto Q
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, dO, 16862115)
	a = m.M
	i = dN
	goto b
N:
	ds = 0
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	if Y == ds {
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25]))) = du + -1
	Fn2197(m, Y)
	a = m.M
	C = Y
S:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	base.MemoryFill(m, C+16, int32(0), int32(12))
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+3836)))
	bb = ba + 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = C + -8
	*(*int32)(unsafe.Add(a, uint32(bc))) = av
	bd = C + -4
	dv = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc | dv&3
	be = a9 + 3824
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	j = C
T:
	if j == 0 {
		goto a
	}
	p = Fn3158(m, b, r, B, d, 2)
	a = m.M
	if -1 < p {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bf + 1
V:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 20275416
	bg = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bg + 1
W:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 20275416
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
X:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = l0
	i = j
	goto b
Y:
	j = 0
	goto T
R:
	a8 = Fn4222(m, 20216096, 3)
	a = m.M
	if a8 != 0 {
		C = a8
		goto S
	}
	goto Y
U:
	if p != 1 {
		goto Z
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bj = bi & 255
	if bi < 0 {
		goto aa
	}
	bk = bj*24 + 20302276
ab:
	Z = bk
k:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = l1
	bs = p + d
	bt = b + bs
	u = r - bs
	if u != 1 {
		goto ad
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto ae
	}
	bw = bv*24 + 20302276
af:
	aa = bw
l:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = aa
	bD = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(dL+88)))
	if bE == bD {
		bF = bD
		goto ag
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dM
ag:
	if bF == 0 {
		i = j
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH == 0 {
		an = j
		goto f
	}
	goto a
Z:
	if p != 0 {
		goto ah
	}
	s = 20275416
g:
	if s != 0 {
		goto ai
	}
	Z = 0
	goto k
aa:
	bk = bj<<5 + 20301252
	goto ab
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if bo&32 == 0 {
		goto aj
	}
	if bo&64 != 0 {
		goto ak
	}
	bp = 28
al:
	bq = s + bp
am:
	if p == 0 {
		Z = s
		goto k
	}
	base.MemoryCopy(m, bq, b, p)
	Z = s
	goto k
ah:
	bl = 1
	if !(-1 < p) {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, dy, 16786371)
		a = m.M
		s = dx
		goto g
	}
	if !(uint32(p) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bl))%32)))) {
		dz = Fn4137(m)
		a = m.M
		s = dz
		goto g
	}
	v = Fn2372(m, 20+bl*(p+1))
	a = m.M
	if v == 0 {
		dA = Fn4137(m)
		a = m.M
		s = dA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20225472
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < bm {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = bm + 1
an:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = p
	bn = v + 16
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB&-256 | 4 | 64 | 32
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+20+p))) = uint8(dC)
	s = v
	goto g
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bq = dD
	goto am
ak:
	bp = 20
	goto al
ad:
	if u != 0 {
		goto ao
	}
	t = 20275416
h:
	if t != 0 {
		goto ap
	}
	aa = 0
	goto l
ae:
	bw = bv<<5 + 20301252
	goto af
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bA&32 == 0 {
		goto aq
	}
	if bA&64 != 0 {
		goto ar
	}
	bB = 28
as:
	bC = t + bB
at:
	if u == 0 {
		aa = t
		goto l
	}
	base.MemoryCopy(m, bC, bt, u)
	aa = t
	goto l
ao:
	bx = 1
	if !(-1 < u) {
		dE = 0
		dF = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, dF, 16786371)
		a = m.M
		t = dE
		goto h
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bx))%32)))) {
		dG = Fn4137(m)
		a = m.M
		t = dG
		goto h
	}
	w = Fn2372(m, 20+bx*(u+1))
	a = m.M
	if w == 0 {
		dH = Fn4137(m)
		a = m.M
		t = dH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20225472
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = by + 1
au:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = u
	bz = w + 16
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dI&-256 | 4 | 64 | 32
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+u))) = uint8(dJ)
	t = w
	goto h
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bC = dK
	goto at
ar:
	bB = 20
	goto as
Q:
	dP = 0
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	if ac == dP {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25]))) = dR + -1
	Fn2197(m, ac)
	a = m.M
	D = ac
aw:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	base.MemoryFill(m, D+16, int32(0), int32(12))
	bJ = *(*int32)(unsafe.Add(a, _consts[23]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+3836)))
	bL = bK + 4
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = D + -8
	*(*int32)(unsafe.Add(a, uint32(bM))) = aw
	bN = D + -4
	dS = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM | dS&3
	bO = bJ + 3824
	dT = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dT + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	k = D
ax:
	if k == 0 {
		goto a
	}
	bP = -1
	c = Fn3155(m, b, r, B, d, bP, 2)
	a = m.M
	if bP < c {
		goto ay
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 20275416
	bR = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 20275416
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = l0
	i = k
	goto b
aC:
	k = 0
	goto ax
av:
	bI = Fn4222(m, 20216096, 3)
	a = m.M
	if bI != 0 {
		D = bI
		goto aw
	}
	goto aC
ay:
	switch c {
	case 0:
		P = 20275416
		goto i
	case 1:
		goto aD
	default:
	}
	ax = b + c
	L = b
aE:
	bW = 127
	if uint32(ax) <= uint32(L) {
		y = bW
		goto r
	}
	if L&3 == 0 {
		goto aF
	}
	ay = L
aG:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -1 < dV {
		L = ay + 1
		goto aE
	}
aH:
	y = 255
r:
	if c != 0 {
		goto aI
	}
	f = 20275416
c:
	if f != 0 {
		goto aJ
	}
	P = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = P
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = l1
	b8 = c + d
	aC = b + b8
	o = r - b8
	switch o {
	case 0:
		T = 20275416
		goto j
	case 1:
		goto aL
	default:
	}
	aD = b + r
	Q = aC
aM:
	cc = 127
	if uint32(aD) <= uint32(Q) {
		z = cc
		goto s
	}
	if Q&3 == 0 {
		goto aN
	}
	aE = Q
aO:
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -1 < d8 {
		Q = aE + 1
		goto aM
	}
aP:
	z = 255
s:
	if o != 0 {
		goto aQ
	}
	h = 20275416
d:
	if h != 0 {
		goto aR
	}
	T = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = T
	cn = 0
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if co == cn {
		cp = cn
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = el
aS:
	if cp == 0 {
		i = k
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		an = k
		goto f
	}
	goto a
aD:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bU = bT & 255
	if bT < 0 {
		goto aT
	}
	bV = bU*24 + 20302276
aU:
	P = bV
	goto i
aT:
	bV = bU<<5 + 20301252
	goto aU
aF:
	N = L
aV:
	bX = N + 4
	if uint32(ax) < uint32(bX) {
		goto aW
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)))
	if dU&-2139062144 == 0 {
		N = bX
		goto aV
	}
	goto aH
aW:
	if N == ax {
		y = bW
		goto r
	}
	ay = N
	goto aG
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if b4&32 == 0 {
		goto aX
	}
	if b4&64 != 0 {
		goto aY
	}
	b5 = 28
aZ:
	b6 = f + b5
a0:
	if c == 0 {
		P = f
		goto i
	}
	base.MemoryCopy(m, b6, b, c)
	P = f
	goto i
aI:
	if 128 <= uint32(y) {
		goto a1
	}
	bY = 1
	O = 20
	ad = bY
	ae = 0
	af = 64
	E = bY
m:
	if -1 < c {
		goto a2
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dX, 16786371)
	a = m.M
	f = dW
	goto c
a3:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, d5, 16786321)
	a = m.M
	f = d4
	goto c
a1:
	az = 28
	if !(256 <= uint32(y)) {
		bZ = 1
		b0 = 0
		O = az
		ad = bZ
		ae = b0
		af = b0
		E = bZ
		goto m
	}
	if !(65536 <= uint32(y)) {
		b1 = 0
		O = az
		ad = b1
		ae = 1
		af = b1
		E = 2
		goto m
	}
	if 1114112 <= uint32(y) {
		goto a3
	}
	aA = 0
	O = az
	ad = aA
	ae = aA
	af = aA
	E = 4
	goto m
a2:
	if !(uint32(c) < uint32(int32(uint32(O^2147483647)>>(uint(base.I32_ctz(E))%32)))) {
		dY = Fn4137(m)
		a = m.M
		f = dY
		goto c
	}
	e = Fn2372(m, O+E*(c+1))
	a = m.M
	if e == 0 {
		dZ = Fn4137(m)
		a = m.M
		f = dZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	b2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = b2 + 1
a4:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	b3 = e + 16
	d0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = d0&-256 | E<<2 | af | 32
	if !(127 < uint32(y)) {
		d1 = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+c))) = uint8(d1)
		f = e
		goto c
	}
	aB = e + 28
	if ad != 0 {
		d2 = 0
		*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(d2)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		f = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if ae != 0 {
		d3 = 0
		*(*uint16)(unsafe.Add(a, uint32(aB+c<<1))) = uint16(d3)
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aB+c<<2))) = 0
	f = e
	goto c
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b6 = d6
	goto a0
aY:
	b5 = 20
	goto aZ
aL:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	ca = b9 & 255
	if b9 < 0 {
		goto a5
	}
	cb = ca*24 + 20302276
a6:
	T = cb
	goto j
a5:
	cb = ca<<5 + 20301252
	goto a6
aN:
	R = Q
a7:
	cd = R + 4
	if uint32(aD) < uint32(cd) {
		goto a8
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if d7&-2139062144 == 0 {
		R = cd
		goto a7
	}
	goto aP
a8:
	if R == aD {
		z = cc
		goto s
	}
	aE = R
	goto aO
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ck&32 == 0 {
		goto a9
	}
	if ck&64 != 0 {
		goto ba
	}
	cl = 28
bb:
	cm = h + cl
bc:
	if o == 0 {
		T = h
		goto j
	}
	base.MemoryCopy(m, cm, aC, o)
	T = h
	goto j
aQ:
	if 128 <= uint32(z) {
		goto bd
	}
	ce = 1
	S = 20
	ag = ce
	ah = 0
	ai = 64
	F = ce
n:
	if -1 < o {
		goto be
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ea, 16786371)
	a = m.M
	h = d9
	goto d
bf:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ei, 16786321)
	a = m.M
	h = eh
	goto d
bd:
	aF = 28
	if !(256 <= uint32(z)) {
		cf = 1
		cg = 0
		S = aF
		ag = cf
		ah = cg
		ai = cg
		F = cf
		goto n
	}
	if !(65536 <= uint32(z)) {
		ch = 0
		S = aF
		ag = ch
		ah = 1
		ai = ch
		F = 2
		goto n
	}
	if 1114112 <= uint32(z) {
		goto bf
	}
	aG = 0
	S = aF
	ag = aG
	ah = aG
	ai = aG
	F = 4
	goto n
be:
	if !(uint32(o) < uint32(int32(uint32(S^2147483647)>>(uint(base.I32_ctz(F))%32)))) {
		eb = Fn4137(m)
		a = m.M
		h = eb
		goto d
	}
	g = Fn2372(m, S+F*(o+1))
	a = m.M
	if g == 0 {
		ec = Fn4137(m)
		a = m.M
		h = ec
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20225472
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ci + 1
bg:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	cj = g + 16
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed&-256 | F<<2 | ai | 32
	if !(127 < uint32(z)) {
		ee = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+o))) = uint8(ee)
		h = g
		goto d
	}
	aH = g + 28
	if ag != 0 {
		ef = 0
		*(*uint8)(unsafe.Add(a, uint32(aH+o))) = uint8(ef)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ah != 0 {
		eg = 0
		*(*uint16)(unsafe.Add(a, uint32(aH+o<<1))) = uint16(eg)
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aH+o<<2))) = 0
	h = g
	goto d
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cm = ej
	goto bc
ba:
	cl = 20
	goto bb
P:
	eo = 0
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	if ak == eo {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25]))) = eq + -1
	Fn2197(m, ak)
	a = m.M
	G = ak
bi:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	base.MemoryFill(m, G+16, int32(0), int32(12))
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+3836)))
	cv = cu + 4
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aI = G + -8
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	cx = G + -4
	er = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw | er&3
	cy = ct + 3824
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = es + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI
	l = G
bj:
	if l == 0 {
		goto a
	}
	cz = -1
	aJ = Fn3153(m, b, r, B, d, cz, 2)
	a = m.M
	if cz < aJ {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cA + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 20275416
	cB = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = 20275416
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(l+24))) = l0
	i = l
	goto b
bo:
	l = 0
	goto bj
bh:
	cs = Fn4222(m, 20216096, 3)
	a = m.M
	if cs != 0 {
		G = cs
		goto bi
	}
	goto bo
bk:
	et = Fn3057(m, b, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+16))) = et
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	cE = aJ + d
	eu = Fn3057(m, b+cE<<1, r-cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+24))) = eu
	cF = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(ev+88)))
	if cG == cF {
		cH = cF
		goto bq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = ew
bq:
	if cH == 0 {
		i = l
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		an = l
		goto f
	}
	goto a
O:
	ez = 0
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	if am == ez {
		goto br
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25]))) = eB + -1
	Fn2197(m, am)
	a = m.M
	H = am
bs:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	base.MemoryFill(m, H+16, int32(0), int32(12))
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+3836)))
	cN = cM + 4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = H + -8
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	cP = H + -4
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO | eC&3
	cQ = cL + 3824
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eD + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN))) = aK
	n = H
bt:
	if n == 0 {
		goto a
	}
	cR = -1
	aL = Fn3154(m, b, r, B, d, cR, 2)
	a = m.M
	if cR < aL {
		goto bu
	}
	cS = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 20275416
	cT = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cT + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = 20275416
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = l0
	i = n
	goto b
by:
	n = 0
	goto bt
br:
	cK = Fn4222(m, 20216096, 3)
	a = m.M
	if cK != 0 {
		H = cK
		goto bs
	}
	goto by
bu:
	eE = Fn3058(m, b, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eE
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cV + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l1
	cW = aL + d
	eF = Fn3058(m, b+cW<<2, r-cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eF
	cX = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(eG+88)))
	if cY == cX {
		cZ = cX
		goto bA
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = eH
bA:
	if cZ == 0 {
		i = n
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto a
	}
	an = n
	goto f
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, D, ap, c, o, aq, d, Q, j, t, u, ar, g, p, as, at int32
	var au, by, av, bz, aw, bA, ax, bB, ay, bC, az, bD, l, aA, aB, E int32
	var aC, bE, aD, bF, aE, bG, aF, bH, aG, bI, aH, bJ, R, bK, bL, S int32
	var aI, h, v, aJ, T, bM, bN, aK, bO, aL, bP, aM, bQ, aN, bR, aO int32
	var bS, aP, bT, U, aQ, aR, F, V, G, b, W, H, w, aS, q, n int32
	var i, x, X, aT, bU, aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ, f int32
	var b0, b1, aZ, I, Y, Z, y, aa, a0, b2, a1, b3, a2, b4, a3, b5 int32
	var a4, b6, a5, b7, ab, ac, r, e, b8, J, b9, ca, s, z, ad, a6 int32
	var cb, a7, cc, a8, cd, a9, ce, ba, cf, bb, cg, ae, bc, bd, A, af int32
	var be, ch, bf, ci, bg, cj, bh, ck, bi, cl, bj, cm, K, cn, co, L int32
	var ag, bk, bl, N, bm, B, ah, ai, O, P, aj, ak, C, al, bn, cp int32
	var bo, cq, bp, cr, bq, cs, br, ct, bs, cu, am, bt, bu, an, cv, cw int32
	var bv, cx, cy, cz, bw, bx int32
	var ao int64
	k = 0
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ao
	D = 8
	*(*int32)(unsafe.Add(a, uint32(l1+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
	*(*int32)(unsafe.Add(a, uint32(l3+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	*(*int64)(unsafe.Add(a, uint32(l4))) = ao
	*(*int32)(unsafe.Add(a, uint32(l4+D))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ap = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if !(c < o) {
		return 1
	}
	aq = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = d + 28
	j = k
	t = c<<1 + aq
	u = c<<(uint(aq)%32) + 4
r:
	ar = c + j
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 1
	g = *(*int32)(unsafe.Add(a, uint32(d+16)))
	p = g & 32
	as = int32(uint32(g) >> 2)
	at = as & 7
	switch at + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if p == 0 {
		goto u
	}
	if g&64 != 0 {
		goto v
	}
	ay = 28
w:
	az = d + ay
x:
	bD = *(*int32)(unsafe.Add(a, uint32(az+u+-4)))
	l = bD
e:
	switch l + -123 {
	case 0, 2:
		goto y
	default:
	}
	aA = j + 1
	if c-o+aA == 0 {
		goto z
	}
	j = aA
	t = t + 2
	u = u + 4
	goto r
A:
	bw = 4
	bx = 2
	*(*int32)(unsafe.Add(a, uint32(l0+bw))) = ar + bx
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+bw))) = c
	return bx
B:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = o
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cz
	return 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	F = 4
	*(*int32)(unsafe.Add(a, uint32(l1+F))) = c
	V = 8
	*(*int32)(unsafe.Add(a, uint32(l1+V))) = aR + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	*(*int32)(unsafe.Add(a, uint32(l4+F))) = G
	*(*int32)(unsafe.Add(a, uint32(l4+V))) = G
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	W = l0 + F
	H = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l3+F))) = H
	w = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if w <= H {
		bv = H
		goto g
	}
	aS = b + 16
	q = b + 28
	n = H
C:
	i = n + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = x & 32
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if X == 0 {
		goto F
	}
	if x&64 != 0 {
		goto G
	}
	aX = 28
H:
	aY = b + aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(aY+n<<2)))
	f = bZ
h:
	if 122 < f {
		goto J
	}
	if f == 91 {
		goto K
	}
	if f != 33 {
		goto L
	}
	e = i
b:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = e + -1
	if f == 33 {
		goto M
	}
	if f != 125 {
		goto N
	}
	return 2
c:
	if l == U {
		goto A
	}
	aQ = h
	aR = j
	goto f
O:
	if T == 0 {
		goto P
	}
	if v&64 != 0 {
		goto Q
	}
	aO = 28
R:
	aP = h + aO
S:
	bT = *(*int32)(unsafe.Add(a, uint32(aP+u)))
	U = bT
	goto c
T:
	if T == 0 {
		goto U
	}
	if v&64 != 0 {
		goto V
	}
	aM = 28
W:
	aN = h + aM
X:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t))))
	U = bR
	goto c
Y:
	if T == 0 {
		goto Z
	}
	if v&64 != 0 {
		goto aa
	}
	aK = 28
ab:
	aL = h + aK
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aL+c+j+1))))
	U = bP
	goto c
i:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bN, 16901908)
	a = m.M
	return bM
z:
	if l != 123 {
		goto B
	}
	goto i
y:
	aB = j + 1
	E = aB + c
	if l != 125 {
		goto ad
	}
	if o <= E {
		goto ae
	}
	switch at + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	if p == 0 {
		goto ah
	}
	if g&64 != 0 {
		goto ai
	}
	aG = 28
aj:
	aH = d + aG
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+u)))
	R = bJ
j:
	if R == 125 {
		h = d
		v = g
		aJ = as
		goto k
	}
ae:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, bL, 16901868)
	a = m.M
	return bK
t:
	if p == 0 {
		goto al
	}
	if g&64 != 0 {
		goto am
	}
	aw = 28
an:
	ax = d + aw
ao:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ax+t+-2))))
	l = bB
	goto e
s:
	if p == 0 {
		goto ap
	}
	if g&64 != 0 {
		goto aq
	}
	au = 28
ar:
	av = d + au
as:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av+c+j))))
	l = bz
	goto e
ap:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	av = by
	goto as
aq:
	au = 20
	goto ar
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = bA
	goto ao
am:
	aw = 20
	goto an
u:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = bC
	goto x
v:
	ay = 20
	goto w
k:
	T = v & 32
	switch aJ&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto T
	default:
		goto O
	}
ad:
	if E < o {
		goto at
	}
	if l == 123 {
		goto i
	}
at:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= E {
		aQ = S
		aR = aB
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h = S
	v = aI
	aJ = int32(uint32(aI) >> 2)
	goto k
ag:
	if p == 0 {
		goto au
	}
	if g&64 != 0 {
		goto av
	}
	aE = 28
aw:
	aF = d + aE
ax:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aF+t))))
	R = bH
	goto j
af:
	if p == 0 {
		goto ay
	}
	if g&64 != 0 {
		goto az
	}
	aC = 28
aA:
	aD = d + aC
aB:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aD+c+j+1))))
	R = bF
	goto j
ay:
	bE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aD = bE
	goto aB
az:
	aC = 20
	goto aA
au:
	bG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aF = bG
	goto ax
av:
	aE = 20
	goto aw
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aH = bI
	goto ak
ai:
	aG = 20
	goto aj
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aL = bO
	goto ac
aa:
	aK = 20
	goto ab
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aN = bQ
	goto X
V:
	aM = 20
	goto W
P:
	bS = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aP = bS
	goto S
Q:
	aO = 20
	goto R
l:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cy, 16902261)
	a = m.M
	return cx
g:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = bv + -1
	goto l
E:
	if X == 0 {
		goto aC
	}
	if x&64 != 0 {
		goto aD
	}
	aV = 28
aE:
	aW = b + aV
aF:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+n<<1))))
	f = bX
	goto h
D:
	if X == 0 {
		goto aG
	}
	if x&64 != 0 {
		goto aH
	}
	aT = 28
aI:
	aU = b + aT
aJ:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+n))))
	f = bV
	goto h
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = bU
	goto aJ
aH:
	aT = 20
	goto aI
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = bW
	goto aF
aD:
	aV = 20
	goto aE
F:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = bY
	goto I
G:
	aX = 20
	goto H
a:
	if r < w {
		n = r
		goto C
	}
	e = r
	goto b
L:
	if f == 58 {
		e = i
		goto b
	}
	r = i
	goto a
aK:
	aZ = 2
	I = i
	Y = n<<(uint(aZ)%32) + 4
	Z = n<<1 + aZ
aL:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	aa = y & 32
	switch int32(uint32(y)>>2)&7 + -1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	if aa == 0 {
		goto aO
	}
	if y&64 != 0 {
		goto aP
	}
	a4 = 28
aQ:
	a5 = b + a4
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5+Y)))
	ab = b7
m:
	if ab != 93 {
		goto aS
	}
	r = I
	goto a
aT:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, b1, 16922484)
	a = m.M
	return b0
K:
	if i < w {
		goto aK
	}
	r = i
	goto a
J:
	switch f + -123 {
	case 0:
		goto aT
	default:
		r = i
		goto a
	case 2:
		e = i
		goto b
	}
aU:
	bv = w
	goto g
aN:
	if aa == 0 {
		goto aV
	}
	if y&64 != 0 {
		goto aW
	}
	a2 = 28
aX:
	a3 = b + a2
aY:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+Z))))
	ab = b5
	goto m
aM:
	if aa == 0 {
		goto aZ
	}
	if y&64 != 0 {
		goto a0
	}
	a0 = 28
a1:
	a1 = b + a0
a2:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+I))))
	ab = b3
	goto m
aZ:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = b2
	goto a2
a0:
	a0 = 20
	goto a1
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = b4
	goto aY
aW:
	a2 = 20
	goto aX
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = b6
	goto aR
aP:
	a4 = 20
	goto aQ
aS:
	ac = I + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ac
	if w != ac {
		I = ac
		Y = Y + 4
		Z = Z + 2
		goto aL
	}
	goto aU
d:
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(l4+bk))) = ag
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	bl = l0 + bk
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	if L <= N {
		goto a3
	}
	bm = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = B + 28
	ai = N << (uint(bm) % 32)
	O = N
	P = bm
	aj = N << 2
a4:
	ak = O + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	C = *(*int32)(unsafe.Add(a, uint32(B+16)))
	al = C & 32
	switch int32(uint32(C)>>2)&7 + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	if al == 0 {
		goto a7
	}
	if C&64 != 0 {
		goto a8
	}
	br = 28
a9:
	bs = B + br
ba:
	cu = *(*int32)(unsafe.Add(a, uint32(bs+aj)))
	am = cu
n:
	switch am + -123 {
	case 0:
		goto bb
	default:
		an = P
	case 2:
		goto bc
	}
o:
	if L != ak {
		ai = ai + 2
		O = ak
		P = an
		aj = aj + 4
		goto a4
	}
a3:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, cw, 16959942)
	a = m.M
	return cv
M:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < J {
		goto bd
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ca, 16869650)
	a = m.M
	return b9
N:
	if f != 58 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b8
	ag = e
	goto d
bd:
	s = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = s
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	if ad == 0 {
		goto bg
	}
	if z&64 != 0 {
		goto bh
	}
	ba = 28
bi:
	bb = b + ba
bj:
	cg = *(*int32)(unsafe.Add(a, uint32(bb+e<<2)))
	ae = cg
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae
	if s < J {
		goto bk
	}
	L = J
	ag = s
	goto d
bf:
	if ad == 0 {
		goto bl
	}
	if z&64 != 0 {
		goto bm
	}
	a8 = 28
bn:
	a9 = b + a8
bo:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(a9+e<<1))))
	ae = ce
	goto p
be:
	if ad == 0 {
		goto bp
	}
	if z&64 != 0 {
		goto bq
	}
	a6 = 28
br:
	a7 = b + a6
bs:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a7+e))))
	ae = cc
	goto p
bp:
	cb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a7 = cb
	goto bs
bq:
	a6 = 20
	goto br
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a9 = cd
	goto bo
bm:
	a8 = 20
	goto bn
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bb = cf
	goto bj
bh:
	ba = 20
	goto bi
bk:
	bc = 2
	bd = e + bc
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bd
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = A & 32
	switch int32(uint32(A)>>(uint(bc)%32))&7 + -1 {
	case 0:
		goto bt
	case 1:
		goto bu
	default:
	}
	if af == 0 {
		goto bv
	}
	if A&64 != 0 {
		goto bw
	}
	bi = 28
bx:
	bj = b + bi
by:
	cm = *(*int32)(unsafe.Add(a, uint32(bj+s<<2)))
	K = cm
q:
	if K == 58 {
		L = J
		ag = bd
		goto d
	}
	if K != 125 {
		goto bz
	}
	return 2
bu:
	if af == 0 {
		goto bA
	}
	if A&64 != 0 {
		goto bB
	}
	bg = 28
bC:
	bh = b + bg
bD:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bh+s<<1))))
	K = ck
	goto q
bt:
	if af == 0 {
		goto bE
	}
	if A&64 != 0 {
		goto bF
	}
	be = 28
bG:
	bf = b + be
bH:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bf+s))))
	K = ci
	goto q
bE:
	ch = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bf = ch
	goto bH
bF:
	be = 20
	goto bG
bA:
	cj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bh = cj
	goto bD
bB:
	bg = 20
	goto bC
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bj = cl
	goto by
bw:
	bi = 20
	goto bx
bz:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, co, 16869703)
	a = m.M
	return cn
a6:
	if al == 0 {
		goto bI
	}
	if C&64 != 0 {
		goto bJ
	}
	bp = 28
bK:
	bq = B + bp
bL:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(bq+ai))))
	am = cs
	goto n
a5:
	if al == 0 {
		goto bM
	}
	if C&64 != 0 {
		goto bN
	}
	bn = 28
bO:
	bo = B + bn
bP:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bo+O))))
	am = cq
	goto n
bM:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	bo = cp
	goto bP
bN:
	bn = 20
	goto bO
bI:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	bq = cr
	goto bL
bJ:
	bp = 20
	goto bK
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	bs = ct
	goto ba
a8:
	br = 20
	goto a9
bb:
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = bu
	an = P + bu
	goto o
bc:
	bt = P + -1
	if bt != 0 {
		an = bt
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = O
	return 2
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, k, cA, bj, Q, cB, aI, cC, aJ, C, cD, l, aK, bk, bl, bm int32
	var b, bn, bo, f, R, aL, bp, cE, u, bq, v, D, ad, aM, cF, cG int32
	var ae, aN, E, af, br, aO, cH, cI, ag, aP, F, ah, aQ, cJ, cK, ai int32
	var aR, c, q, aj, cL, aS, cM, cN, bs, S, ak, cO, bt, bu, bv, bw int32
	var bx, G, by, bz, cP, bA, bB, bC, cQ, bD, cR, al, g, cS, t, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, H int32
	var bE, bF, h, c9, bG, bH, bI, bJ, bK, am, da, db, r, an, bL, w int32
	var bM, dc, bN, dd, bO, x, i, de, bP, y, I, aT, aU, ao, d, J int32
	var ap, T, aV, aW, df, bQ, dg, aq, U, aX, aY, dh, bR, ar, aZ, as int32
	var a0, a1, di, bS, dj, at, a2, au, a3, a4, dk, bT, av, a5, aw, a6 int32
	var a7, dl, bU, dm, ax, a8, ay, a9, ba, dn, bV, K, z, L, bW, N int32
	var A, O, bX, bb, bc, P, e, bd, do, bY, dp, dq, bZ, dr, ds, b0 int32
	var dt, V, W, du, b1, dv, dw, b2, dx, dy, b3, dz, az, aA, o, X int32
	var dA, b4, dB, dC, b5, dD, dE, b6, dF, aB, Y, be, dG, b7, dH, dI int32
	var b8, dJ, dK, b9, dL, Z, aa, dM, ca, dN, dO, cb, dP, dQ, cc, dR int32
	var aC, aD, ab, ac, cd, dS, ce, bf, bg, cf, dT, bh, dU, aE, dV, cg int32
	var bi, dW, ch, ci, cj, dX, dY, ck, dZ, n, d0, cl, cm, cn, co, cp int32
	var aF, d1, d2, s, aG, cq, d3, d4, d5, d6, d7, d8, p, aH, cr, d9 int32
	var cs, ea, ct, cu, cv, eb, cw, cx, ec, ed, ee, ef, j, cy, eg, B int32
	var eh, ei, ej, ek int64
	_, _, _, _, _, _ = cB, cC, cD, cX, c2, c7
	cz = m.G0
	k = cz - 32
	m.G0 = k
	if l2 != 0 {
		goto B
	}
	Q = 1
C:
	if uint32(Q) < 1073741825 {
		goto D
	}
	cB = Fn4137(m)
	a = m.M
	l = 0
j:
	if l != 0 {
		goto E
	}
	B = 0
c:
	m.G0 = k + 32
	return B
B:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bj = 1
	Q = cA<<(uint(bj)%32) | bj
	goto C
E:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	bk = 8
	bl = l + bk
	bm = l1 + 16
	b = l1 + 28
	bn = 20303164
	bo = 20275328
	f = aK
	R = aK
F:
	aL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aL&32 == 0 {
		goto G
	}
	if aL&64 != 0 {
		goto H
	}
	bp = 28
I:
	u = l1 + bp
J:
	bq = l1 + 8
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	if f < v {
		goto K
	}
	w = f
d:
	bM = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, uint32(dc+88)))
	if bN == bM {
		bO = bM
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = dd
L:
	if bO == 0 {
		x = w
		goto o
	}
	B = 0
	goto c
D:
	if Q != 0 {
		goto M
	}
	aI = 0
N:
	if !(uint32(aI) < 4294967284) {
		cC = Fn4137(m)
		a = m.M
		l = 0
		goto j
	}
	aJ = aI + 12
	C = Fn4698(m, l3, aJ)
	a = m.M
	if C != 0 {
		goto O
	}
	cD = Fn4137(m)
	a = m.M
	l = 0
	goto j
M:
	aI = Q<<2 + -4
	goto N
O:
	if aJ == 0 {
		goto P
	}
	base.MemoryFill(m, C, int32(0), aJ)
P:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = C + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	l = C
	goto j
Q:
	if l2 != 0 {
		goto R
	}
	cw = 0
S:
	cx = 1
	if R < cw {
		B = cx
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ef = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	j = Fn4698(m, l3, 36)
	a = m.M
	if j == 0 {
		goto T
	}
	cy = 20
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	*(*int32)(unsafe.Add(a, uint32(j+32))) = ef
	*(*int32)(unsafe.Add(a, uint32(j+28))) = ee
	*(*int32)(unsafe.Add(a, uint32(j+24))) = ed
	*(*int32)(unsafe.Add(a, uint32(j+cy))) = ec
	*(*int32)(unsafe.Add(a, uint32(j+4))) = l
T:
	if j != 0 {
		goto U
	}
	B = 0
	goto c
G:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	u = cE
	goto J
H:
	bp = 20
	goto I
o:
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	if i <= x {
		goto Q
	}
	if l2 != 0 {
		goto V
	}
	bP = 0
W:
	if R < bP {
		goto X
	}
	B = 1
	goto c
K:
	switch int32(uint32(aL)>>2)&7 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	F = f
	ah = 0
aa:
	aQ = F + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(u+F<<2)))
	if cJ == 37 {
		goto ab
	}
	ai = aQ
	aR = ah
ac:
	if ai < v {
		F = ai
		ah = aR
		goto aa
	}
	c = ai
	q = aR
b:
	if c != f {
		goto ad
	}
	w = f
	goto d
Z:
	E = f
	af = 0
ae:
	br = 1
	aO = E + br
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(u+E<<(uint(br)%32)))))
	if cH == 37 {
		goto af
	}
	ag = aO
	aP = af
ag:
	if ag < v {
		E = ag
		af = aP
		goto ae
	}
	c = ag
	q = aP
	goto b
Y:
	D = f
	ad = 0
ah:
	aM = D + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u+D))))
	if cF == 37 {
		goto ai
	}
	ae = aM
	aN = ad
aj:
	if ae < v {
		D = ae
		ad = aN
		goto ah
	}
	c = ae
	q = aN
	goto b
ai:
	if v <= aM {
		c = D
		q = ad
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u+aM))))
	if cG != 37 {
		c = D
		q = ad
		goto b
	}
	ae = D + 2
	aN = 1
	goto aj
af:
	if v <= aO {
		c = E
		q = af
		goto b
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(u+aO<<1))))
	if cI != 37 {
		c = E
		q = af
		goto b
	}
	ag = E + 2
	aP = 1
	goto ag
ab:
	if v <= aQ {
		c = F
		q = ah
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u+aQ<<2)))
	if cK != 37 {
		c = F
		q = ah
		goto b
	}
	ai = F + 2
	aR = 1
	goto ac
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto p
	}
	if c < aj {
		goto p
	}
	cL = Fn3182(m, l1)
	a = m.M
	g = cL
g:
	if g != 0 {
		goto ak
	}
	h = g
h:
	if h == 0 {
		w = c
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bG = Fn1567(m, c9, h)
	a = m.M
	if bG < 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if -1 < bG {
		goto al
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		w = c
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		w = c
		goto d
	}
	Fn2144(m, h)
	a = m.M
	w = c
	goto d
ak:
	if q != 0 {
		goto am
	}
	h = g
	goto h
p:
	if f < 0 {
		goto an
	}
	if c < aj {
		goto ao
	}
	aS = aj
ap:
	if -1 < aS {
		goto aq
	}
an:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, cN, 16929449)
	a = m.M
	g = cM
	goto g
aq:
	bs = 20275416
	if c < f {
		al = bs
		goto i
	}
	if aj <= f {
		al = bs
		goto i
	}
	S = aS - f
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ak&64 == 0 {
		goto ar
	}
	if ak&32 == 0 {
		goto as
	}
	bt = l1 + 20
at:
	bu = bt + f
	if S != 1 {
		goto au
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	bw = bv & 255
	if bv < 0 {
		goto av
	}
	bx = bw*24 + 20302276
aw:
	g = bx
	goto g
ao:
	aS = c
	goto ap
i:
	g = al
	goto g
ar:
	bB = l1 + 28
	bC = int32(uint32(ak)>>2) & 7
	if ak&32 != 0 {
		bD = bB
		goto ax
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = cQ
ax:
	cR = Fn3056(m, bC, bD+bC*f, S)
	a = m.M
	al = cR
	goto i
as:
	cO = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bt = cO
	goto at
au:
	G = Fn3042(m, S, 127)
	a = m.M
	if G != 0 {
		goto ay
	}
	g = 0
	goto g
av:
	bx = bw<<5 + 20301252
	goto aw
ay:
	by = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if by&32 == 0 {
		goto az
	}
	if by&64 != 0 {
		goto aA
	}
	bz = 28
aB:
	bA = G + bz
aC:
	if S == 0 {
		al = G
		goto i
	}
	base.MemoryCopy(m, bA, bu, S)
	g = G
	goto g
az:
	cP = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bA = cP
	goto aC
aA:
	bz = 20
	goto aB
am:
	cS = m.G0
	t = cS - 48
	m.G0 = t
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if cU&16 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[22]))
	cX = Fn4103(m, cW, 16974082, t)
	a = m.M
	H = cV
l:
	m.G0 = t + 48
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		h = H
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		h = H
		goto h
	}
	Fn2144(m, g)
	a = m.M
	h = H
	goto h
aD:
	cY = *(*int32)(unsafe.Add(a, _consts[29]))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if cZ&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = bo
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[22]))
		c2 = Fn4103(m, c1, 16974082, t+16)
		a = m.M
		H = c0
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[30]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+32)) = bn
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[22]))
		c7 = Fn4103(m, c6, 16974082, t+32)
		a = m.M
		H = c5
		goto l
	}
	c8 = Fn3185(m, g, bo, bn, -1)
	a = m.M
	H = c8
	goto l
al:
	am = -1
	if h != 0 {
		goto aE
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, db, 16794695)
	a = m.M
	an = da
q:
	if an == 0 {
		w = c
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bL + 1
	*(*int32)(unsafe.Add(a, uint32(bl+bL<<2))) = an
	x = c
	goto o
aE:
	r = Fn4698(m, l3, 36)
	a = m.M
	if r == 0 {
		an = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 22
	*(*int32)(unsafe.Add(a, uint32(r+32))) = am
	*(*int32)(unsafe.Add(a, uint32(r+28))) = am
	*(*int32)(unsafe.Add(a, uint32(r+24))) = am
	*(*int32)(unsafe.Add(a, uint32(r+20))) = am
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = h
	an = r
	goto q
V:
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = de
	goto W
X:
	y = x + 1
	if i <= y {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+bk+R<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(bm)))
	aU = aT & 32
	if aT&64 != 0 {
		goto aF
	}
	ao = 28
aG:
	d = l1 + ao
	J = int32(uint32(aT)>>2)&7 + -1
	switch J {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	if aU == 0 {
		goto aJ
	}
	av = 0
	a5 = l1 + 4 + (ao + x<<2)
	aw = y
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = a6 + -32
	if 16 < uint32(a7) {
		N = av
		A = aw
		O = a6
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(a7)%32))&1 == 0 {
		N = av
		A = aw
		O = a6
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[31]))))
	bU = aw + 1
	if i != bU {
		av = av | dl
		a5 = a5 + 4
		aw = bU
		goto aK
	}
a:
	cr = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if cs == cr {
		ct = cr
		goto aL
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ct = ea
aL:
	B = base.B2i32(ct == 0)
	goto c
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu + cv
	*(*int32)(unsafe.Add(a, uint32(bl+cu<<2))) = aH
	f = aD
	R = R + cv
	goto F
aF:
	ao = 20
	goto aG
r:
	bd = bc + -48
	if uint32(bd) <= 9 {
		goto aN
	}
	aA = bc
	o = P
	X = -1
s:
	if aA == 46 {
		goto aO
	}
	aD = o
	ab = aA
	ac = -1
m:
	cd = ab + -97
	if 18 < uint32(cd) {
		goto a
	}
	if int32(1)<<(uint(cd)%32)&393217 == 0 {
		goto a
	}
	if bX&1 != 0 {
		goto t
	}
	if X < 1 {
		goto t
	}
	dS = 62
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(dS)
	bf = k + 24
aP:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	bg = 16
	cf = k + bg
	dT = m.G0
	bh = dT - bg
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cf
	dU = Fn12661(m, bf, 4, 16958647, cf)
	a = m.M
	m.G0 = bh + bg
	aE = bf + dU
aQ:
	if ac < 0 {
		ch = aE
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	dV = m.G0
	cg = 16
	bi = dV - cg
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = k
	dW = Fn12661(m, aE, 5, 16956740, k)
	a = m.M
	m.G0 = bi + cg
	ch = aE + dW
aR:
	if ch != k+23 {
		goto aS
	}
	cq = 0
aT:
	d3 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I+24)))
	d5 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	d6 = *(*int32)(unsafe.Add(a, uint32(I+32)))
	if I != 0 {
		goto aU
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, d8, 16912310)
	a = m.M
	aH = d7
u:
	if aH != 0 {
		goto aM
	}
	goto a
e:
	bX = N
	bb = A
	bc = O
	P = A + 1
	e = 0
	goto r
f:
	bW = 1
	bX = K
	bb = z
	bc = L
	P = z + bW
	e = bW
	goto r
aI:
	if aU == 0 {
		goto aV
	}
	ar = 0
	aZ = l1 + 2 + (ao + x<<1)
	as = y
aW:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a1 = (a0 + -32) & 65535
	if 16 < uint32(a1) {
		N = ar
		A = as
		O = a0
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(a1)%32))&1 == 0 {
		N = ar
		A = as
		O = a0
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[31]))))
	bS = as + 1
	if i != bS {
		ar = ar | di
		aZ = aZ + 2
		as = bS
		goto aW
	}
	goto a
aH:
	if aU == 0 {
		goto aX
	}
	ap = 0
	T = y
aY:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	aW = (aV + -32) & 255
	if 16 < uint32(aW) {
		N = ap
		A = T
		O = aV
		goto e
	}
	if int32(base.Ui32(int32(75785))>>(uint(aW)%32))&1 == 0 {
		N = ap
		A = T
		O = aV
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[31]))))
	bQ = T + 1
	if i != bQ {
		ap = ap | df
		T = bQ
		goto aY
	}
	goto a
aX:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	U = y
aZ:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(dg+U))))
	aY = (aX + -32) & 255
	if 16 < uint32(aY) {
		K = aq
		z = U
		L = aX
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(aY)%32))&1 == 0 {
		K = aq
		z = U
		L = aX
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[31]))))
	bR = U + 1
	if i != bR {
		aq = aq | dh
		U = bR
		goto aZ
	}
	goto a
aV:
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	at = 0
	a2 = dj + x<<1 + 2
	au = y
a0:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	a4 = (a3 + -32) & 65535
	if 16 < uint32(a4) {
		K = at
		z = au
		L = a3
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(a4)%32))&1 == 0 {
		K = at
		z = au
		L = a3
		goto f
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[31]))))
	bT = au + 1
	if i != bT {
		at = at | dk
		a2 = a2 + 2
		au = bT
		goto a0
	}
	goto a
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = 0
	a8 = dm + x<<2 + 4
	ay = y
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 + -32
	if 16 < uint32(ba) {
		K = ax
		z = ay
		L = a9
		goto f
	}
	if int32(base.Ui32(int32(75785))>>(uint(ba)%32))&1 == 0 {
		K = ax
		z = ay
		L = a9
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[31]))))
	bV = ay + 1
	if i != bV {
		ax = ax | dn
		a8 = a8 + 4
		ay = bV
		goto a1
	}
	goto a
aN:
	if i <= P {
		goto a
	}
	switch J {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	if e == 0 {
		b0 = d
		goto a4
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = ds
a4:
	dt = *(*int32)(unsafe.Add(a, uint32(b0+P<<2)))
	V = dt
v:
	W = bb + 2
	if 4294967286 <= uint32(V+-58) {
		goto a5
	}
	aA = V
	o = W
	X = bd
	goto s
a3:
	if e == 0 {
		bZ = d
		goto a6
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = dq
a6:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+P<<1))))
	V = dr
	goto v
a2:
	if e == 0 {
		bY = d
		goto a7
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = do
a7:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bY+P))))
	V = dp
	goto v
a5:
	if i <= W {
		goto a
	}
	switch J {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	if e == 0 {
		b3 = d
		goto ba
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = dy
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(b3+W<<2)))
	az = dz
w:
	if 4294967285 < uint32(az+-58) {
		goto a
	}
	aA = az
	o = bb + 3
	X = bd*10 + V + -48
	goto s
a8:
	if e == 0 {
		b2 = d
		goto bb
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = dw
bb:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b2+W))))
	az = dx
	goto w
a9:
	if e == 0 {
		b1 = d
		goto bc
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = du
bc:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b1+W<<1))))
	az = dv
	goto w
aO:
	if i <= o {
		goto a
	}
	switch J {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e == 0 {
		b6 = d
		goto bf
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	b6 = dE
bf:
	dF = *(*int32)(unsafe.Add(a, uint32(b6+o<<2)))
	aB = dF
x:
	Y = o + 1
	be = aB + -48
	if uint32(be) <= 9 {
		goto bg
	}
	aD = Y
	ab = aB
	ac = 0
	goto m
be:
	if e == 0 {
		b5 = d
		goto bh
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = dC
bh:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(b5+o<<1))))
	aB = dD
	goto x
bd:
	if e == 0 {
		b4 = d
		goto bi
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = dA
bi:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4+o))))
	aB = dB
	goto x
bg:
	if i <= Y {
		goto a
	}
	switch J {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	if e == 0 {
		b9 = d
		goto bl
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = dK
bl:
	dL = *(*int32)(unsafe.Add(a, uint32(b9+Y<<2)))
	Z = dL
y:
	aa = o + 2
	if 4294967286 <= uint32(Z+-58) {
		goto bm
	}
	aD = aa
	ab = Z
	ac = be
	goto m
bk:
	if e == 0 {
		b8 = d
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = dI
bn:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b8+Y<<1))))
	Z = dJ
	goto y
bj:
	if e == 0 {
		b7 = d
		goto bo
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = dG
bo:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b7+Y))))
	Z = dH
	goto y
bm:
	if i <= aa {
		goto a
	}
	switch J {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	if e == 0 {
		cc = d
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)))
	cc = dQ
br:
	dR = *(*int32)(unsafe.Add(a, uint32(cc+aa<<2)))
	aC = dR
z:
	if 4294967285 < uint32(aC+-58) {
		goto a
	}
	aD = o + 3
	ab = aC
	ac = be*10 + Z + -48
	goto m
bp:
	if e == 0 {
		cb = d
		goto bs
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	cb = dO
bs:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cb+aa))))
	aC = dP
	goto z
bq:
	if e == 0 {
		ca = d
		goto bt
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = dM
bt:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ca+aa<<1))))
	aC = dN
	goto z
t:
	ce = k + 23
	if X < 0 {
		aE = ce
		goto aQ
	}
	bf = ce
	goto aP
aS:
	ci = k + 23
	cj = Fn12685(m, ci)
	a = m.M
	if -1 < cj {
		goto bu
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dY, 16900328)
	a = m.M
	n = dX
bv:
	if n == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	cl = Fn1567(m, d0, n)
	a = m.M
	if cl < 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	if -1 < cl {
		goto bw
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
bu:
	ck = 0
	dZ = Fn3050(m, ci, cj, 1, ck, ck)
	a = m.M
	n = dZ
	goto bv
bw:
	aF = -1
	if n != 0 {
		goto bx
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, d2, 16794695)
	a = m.M
	aG = d1
A:
	if aG == 0 {
		goto a
	}
	cq = aG
	goto aT
bx:
	s = Fn4698(m, l3, 36)
	a = m.M
	if s == 0 {
		aG = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 22
	*(*int32)(unsafe.Add(a, uint32(s+32))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+28))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+20))) = aF
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = n
	aG = s
	goto A
aU:
	p = Fn4698(m, l3, 36)
	a = m.M
	if p == 0 {
		aH = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	*(*int32)(unsafe.Add(a, uint32(p+32))) = d6
	*(*int32)(unsafe.Add(a, uint32(p+28))) = d5
	*(*int32)(unsafe.Add(a, uint32(p+24))) = d4
	*(*int32)(unsafe.Add(a, uint32(p+20))) = d3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = cq
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+4))) = I
	aH = p
	goto u
R:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = eb
	goto S
U:
	eg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	B = cx
	goto c
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var is, G, a6, ay, it, dq, dr, n, iu, Q, ds, iv, bM, iw, ix, iy int32
	var bN, dt, du, iz, az, bO, dv, dw, a7, dx, dy, aA, iA, dz, dA, o int32
	var iB, R, dB, iC, bP, iD, iE, iF, bQ, dC, dD, iG, aB, bR, dE, dF int32
	var a8, dG, dH, aC, iH, dI, dJ, p, iI, S, dK, iJ, bS, iK, iL, iM int32
	var bT, dL, dM, iN, aD, bU, dN, dO, a9, dP, dQ, aE, iO, dR, dS, q int32
	var iP, T, dT, iQ, bV, iR, iS, iT, bW, dU, dV, iU, aF, bX, dW, dX int32
	var ba, dY, dZ, iV, U, iW, iX, iY, iZ, i0, d0, d1, i1, i2, d2, i3 int32
	var r, i4, V, d3, i5, bY, i6, i7, i8, bZ, d4, d5, i9, aG, b0, d6 int32
	var d7, bb, d8, d9, H, ja, W, ea, jb, b1, jc, jd, je, b2, eb, ec int32
	var jf, aH, b3, ed, ee, bc, ef, eg, eh, b4, jg, f, bd, jh, ji, jj int32
	var i, jk, X, ei, jl, b5, jm, jn, jo, b6, ej, ek, jp, aI, b7, el int32
	var em, be, en, eo, ep, eq, jq, jr, er, js, s, jt, Y, es, ju, b8 int32
	var jv, jw, jx, b9, et, eu, jy, aJ, ca, ev, ew, bf, ex, ey, I, jz int32
	var Z, ez, jA, cb, jB, jC, jD, cc, eA, eB, jE, aK, cd, eC, eD, bg int32
	var eE, eF, eG, eH, jF, jG, eI, jH, t, jI, aa, eJ, jJ, ce, jK, jL int32
	var jM, cf, eK, eL, jN, aL, cg, eM, eN, bh, eO, eP, eQ, eR, jO, jP int32
	var eS, jQ, u, jR, ab, eT, jS, ch, jT, jU, jV, ci, eU, eV, jW, aM int32
	var cj, eW, eX, bi, eY, eZ, ac, jX, e0, ck, cl, e1, v, jY, ad, e2 int32
	var jZ, cm, j0, j1, j2, cn, e3, e4, j3, aN, co, e5, e6, bj, e7, e8 int32
	var J, j4, ae, e9, j5, cp, j6, j7, j8, cq, fa, fb, j9, aO, cr, fc int32
	var fd, bk, fe, ff, k, fg, bl, bm, ka, kb, aP, kc, fh, cs, fi, kd int32
	var fj, fk, l, ke, af, fl, kf, ct, kg, kh, ki, cu, fm, fn, kj, aQ int32
	var cv, fo, fp, bn, fq, fr, fs, kk, K, kl, ag, ft, km, cw, kn, ko int32
	var kp, cx, fu, fv, kq, aR, cy, fw, fx, bo, fy, fz, L, kr, ah, fA int32
	var ks, cz, kt, ku, kv, cA, fB, fC, kw, aS, cB, fD, fE, bp, fF, fG int32
	var cC, w, kx, cD, fH, fI, fJ, fK, fL, fM, c, ky, ai, fN, kz, cE int32
	var kA, kB, kC, cF, fO, fP, kD, aT, cG, fQ, fR, bq, fS, fT, cH, kE int32
	var br, x, bs, kF, fU, fV, fW, cI, fX, cJ, fY, fZ, f0, d, kG, aj int32
	var f1, kH, cK, kI, kJ, kK, cL, f2, f3, kL, aU, cM, f4, f5, bt, f6 int32
	var f7, kM, kN, ak, f8, kO, cN, kP, kQ, kR, cO, f9, ga, kS, aV, cP int32
	var gb, gc, bu, gd, ge, gf, gg, kT, kU, gh, kV, y, kW, al, gi, kX int32
	var cQ, kY, kZ, k0, cR, gj, gk, k1, aW, cS, gl, gm, bv, gn, gp, k2 int32
	var g, gq, gr, k3, k4, gs, k5, k6, k7, gt, k8, gu, gv, h, k9, am int32
	var gw, la, cT, lb, lc, ld, cU, gx, gy, le, aX, cV, gz, gA, bw, gB int32
	var gC, N, lf, an, gD, lg, cW, lh, li, lj, cX, gE, gF, lk, aY, cY int32
	var gG, gH, bx, gI, gJ, ll, lm, ao, ln, gK, gL, z, lo, ap, gM, lp int32
	var cZ, lq, lr, ls, c0, gN, gO, lt, aZ, c1, gP, gQ, by, gR, gS, lu int32
	var lv, aq, gT, lw, c2, lx, ly, lz, c3, gU, gV, lA, a0, c4, gW, gX int32
	var bz, gY, gZ, g0, lB, bA, lC, lD, j, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, c5, b, lE, ar, hb, lF, c6, lG, lH, lI, c7, hc, hd int32
	var lJ, a1, c8, he, hf, bB, hg, hh, e, as, lK, hi, hj, hk, lL, hl int32
	var lM, hm, lN, c9, hn, ho, A, hp, hq, da, hr, hs, ht, hu, hv, at int32
	var B, lO, au, hw, lP, db, lQ, lR, lS, dc, hx, hy, lT, a2, dd, hz int32
	var hA, bC, hB, hC, hD, lU, hE, hF, bD, bE, lV, lW, hG, O, hH, hI int32
	var hJ, hK, de, hL, lX, hM, lY, C, lZ, av, hN, l3, df, l4, l5, l6 int32
	var dg, hO, hP, l7, a3, dh, hQ, hR, bF, hS, hT, l8, bG, bH, l9, ma int32
	var hU, D, hV, hW, hX, hY, hZ, di, h0, mb, h1, mc, E, md, aw, h2 int32
	var me, dj, mf, mg, mh, dk, h3, h4, mi, a4, dl, h5, h6, bI, h7, h8 int32
	var h9, ia, bJ, bK, mj, mk, ib, P, ic, id, ie, ig, dm, ih, ml, ii int32
	var mm, F, mn, ax, ij, mo, dn, mp, mq, mr, do, ik, il, ms, a5, dp int32
	var im, in, bL, io, ip, iq, mt int32
	var ir int64
	_, _, _ = i0, jX, kc
	is = m.G0
	G = is - 16
	m.G0 = G
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = Fn3052(m, 16895575)
	a = m.M
	if ay != 0 {
		goto a7
	}
	n = 0
a8:
	if n == 0 {
		goto a
	}
	iu = m.G0
	Q = iu - 16
	m.G0 = Q
	ds = Fn3052(m, 16965970)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ds
	if ds != 0 {
		goto a9
	}
	a7 = -1
i:
	m.G0 = Q + 16
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto R
	}
	Fn2144(m, n)
	a = m.M
R:
	if a7 < 0 {
		goto a
	}
	aA = Fn3052(m, 16895614)
	a = m.M
	if aA != 0 {
		goto ba
	}
	o = 0
bb:
	if o == 0 {
		goto a
	}
	iB = m.G0
	R = iB - 16
	m.G0 = R
	dB = Fn3052(m, 16965986)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dB
	if dB != 0 {
		goto bc
	}
	a8 = -1
j:
	m.G0 = R + 16
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto S
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dH
	if dH != 0 {
		goto S
	}
	Fn2144(m, o)
	a = m.M
S:
	if a8 < 0 {
		goto a
	}
	aC = Fn3052(m, 16895625)
	a = m.M
	if aC != 0 {
		goto bd
	}
	p = 0
be:
	if p == 0 {
		goto a
	}
	iI = m.G0
	S = iI - 16
	m.G0 = S
	dK = Fn3052(m, 16966001)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dK
	if dK != 0 {
		goto bf
	}
	a9 = -1
k:
	m.G0 = S + 16
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto T
	}
	Fn2144(m, p)
	a = m.M
T:
	if a9 < 0 {
		goto a
	}
	aE = Fn3052(m, 16895682)
	a = m.M
	if aE != 0 {
		goto bg
	}
	q = 0
bh:
	if q == 0 {
		goto a
	}
	iP = m.G0
	T = iP - 16
	m.G0 = T
	dT = Fn3052(m, 16966057)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dT
	if dT != 0 {
		goto bi
	}
	ba = -1
l:
	m.G0 = T + 16
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto U
	}
	Fn2144(m, q)
	a = m.M
U:
	if ba < 0 {
		goto a
	}
	iV = m.G0
	U = iV - 16
	m.G0 = U
	iW = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if iW != 0 {
		goto bj
	}
	iX = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(iX)
	iY = Fn52(m)
	a = m.M
	iZ = Fn4256(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = iY
	*(*int32)(unsafe.Add(a, uint32(U))) = 17001846
	i0 = Fn4663(m, 20537056, 300, 16847961, U)
	a = m.M
bj:
	m.G0 = U + 16
	d0 = 20537056
	d1 = Fn12685(m, d0)
	a = m.M
	if -1 < d1 {
		goto bk
	}
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, i2, 16900328)
	a = m.M
	r = i1
bl:
	if r == 0 {
		goto a
	}
	i4 = m.G0
	V = i4 - 16
	m.G0 = V
	d3 = Fn3052(m, 16887546)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d3
	if d3 != 0 {
		goto bm
	}
	bb = -1
m:
	m.G0 = V + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto V
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto V
	}
	Fn2144(m, r)
	a = m.M
V:
	if bb < 0 {
		goto a
	}
	H = Fn1648(m, 51315440)
	a = m.M
	if H == 0 {
		goto a
	}
	ja = m.G0
	W = ja - 16
	m.G0 = W
	ea = Fn3052(m, 16887380)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ea
	if ea != 0 {
		goto bn
	}
	bc = -1
n:
	m.G0 = W + 16
	ef = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ef {
		goto W
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eg
	if eg != 0 {
		goto W
	}
	Fn2144(m, H)
	a = m.M
W:
	if bc < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16963019
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 17001840
	*(*int32)(unsafe.Add(a, uint32(G))) = 16888316
	eh = 17022736
	b4 = 0
	jg = m.G0
	f = jg - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eh
	bd = Fn4648(m, eh, b4)
	a = m.M
	if bd < b4 {
		i = b4
		goto o
	}
	if bd != 0 {
		goto bo
	}
	i = 20198636
o:
	m.G0 = f + 16
	if i == 0 {
		goto a
	}
	jk = m.G0
	X = jk - 16
	m.G0 = X
	ei = Fn3052(m, 16796274)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ei
	if ei != 0 {
		goto bp
	}
	be = -1
p:
	m.G0 = X + 16
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto X
	}
	Fn2144(m, i)
	a = m.M
X:
	if be < 0 {
		goto a
	}
	ep = 17063712
	eq = Fn12685(m, ep)
	a = m.M
	if -1 < eq {
		goto bq
	}
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, jr, 16900328)
	a = m.M
	s = jq
br:
	if s == 0 {
		goto a
	}
	jt = m.G0
	Y = jt - 16
	m.G0 = Y
	es = Fn3052(m, 16895471)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = es
	if es != 0 {
		goto bs
	}
	bf = -1
q:
	m.G0 = Y + 16
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		goto Y
	}
	Fn2144(m, s)
	a = m.M
Y:
	if bf < 0 {
		goto a
	}
	I = Fn1648(m, 1013)
	a = m.M
	if I == 0 {
		goto a
	}
	jz = m.G0
	Z = jz - 16
	m.G0 = Z
	ez = Fn3052(m, 16887463)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ez
	if ez != 0 {
		goto bt
	}
	bg = -1
r:
	m.G0 = Z + 16
	eE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eE {
		goto Z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eF
	if eF != 0 {
		goto Z
	}
	Fn2144(m, I)
	a = m.M
Z:
	if bg < 0 {
		goto a
	}
	eG = 17277520
	eH = Fn12685(m, eG)
	a = m.M
	if -1 < eH {
		goto bu
	}
	jF = 0
	jG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, jG, 16900328)
	a = m.M
	t = jF
bv:
	if t == 0 {
		goto a
	}
	jI = m.G0
	aa = jI - 16
	m.G0 = aa
	eJ = Fn3052(m, 16796444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = eJ
	if eJ != 0 {
		goto bw
	}
	bh = -1
s:
	m.G0 = aa + 16
	eO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eO {
		goto aa
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eP
	if eP != 0 {
		goto aa
	}
	Fn2144(m, t)
	a = m.M
aa:
	if bh < 0 {
		goto a
	}
	eQ = 16897739
	eR = Fn12685(m, eQ)
	a = m.M
	if -1 < eR {
		goto bx
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, jP, 16900328)
	a = m.M
	u = jO
by:
	if u == 0 {
		goto a
	}
	jR = m.G0
	ab = jR - 16
	m.G0 = ab
	eT = Fn3052(m, 16891258)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = eT
	if eT != 0 {
		goto bz
	}
	bi = -1
t:
	m.G0 = ab + 16
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ
	if eZ != 0 {
		goto ab
	}
	Fn2144(m, u)
	a = m.M
ab:
	if bi < 0 {
		goto a
	}
	ac = Fn2372(m, 20)
	a = m.M
	if ac != 0 {
		goto bA
	}
	jX = Fn4137(m)
	a = m.M
	v = 0
bB:
	if v == 0 {
		goto a
	}
	jY = m.G0
	ad = jY - 16
	m.G0 = ad
	e2 = Fn3052(m, 16906905)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = e2
	if e2 != 0 {
		goto bC
	}
	bj = -1
u:
	m.G0 = ad + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto ac
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto ac
	}
	Fn2144(m, v)
	a = m.M
ac:
	if bj < 0 {
		goto a
	}
	J = Fn1335(m)
	a = m.M
	if J == 0 {
		goto a
	}
	j4 = m.G0
	ae = j4 - 16
	m.G0 = ae
	e9 = Fn3052(m, 16876338)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = e9
	if e9 != 0 {
		goto bD
	}
	bk = -1
v:
	m.G0 = ae + 16
	fe = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fe {
		goto ad
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ff
	if ff != 0 {
		goto ad
	}
	Fn2144(m, J)
	a = m.M
ad:
	if bk < 0 {
		goto a
	}
	k = Fn2539(m, 20516072)
	a = m.M
	if k != 0 {
		goto bE
	}
	l = 0
ae:
	if l == 0 {
		goto a
	}
	ke = m.G0
	af = ke - 16
	m.G0 = af
	fl = Fn3052(m, 16876325)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = fl
	if fl != 0 {
		goto bF
	}
	bn = -1
w:
	m.G0 = af + 16
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto af
	}
	Fn2144(m, l)
	a = m.M
af:
	if bn < 0 {
		goto a
	}
	fs = 0
	kk = Fn2542(m, a6, 20538032, 20428484, fs)
	a = m.M
	if kk < fs {
		goto f
	}
	K = Fn5030(m)
	a = m.M
	if K == 0 {
		goto a
	}
	kl = m.G0
	ag = kl - 16
	m.G0 = ag
	ft = Fn3052(m, 16876408)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ft
	if ft != 0 {
		goto bG
	}
	bo = -1
x:
	m.G0 = ag + 16
	fy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fy {
		goto ag
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fz
	if fz != 0 {
		goto ag
	}
	Fn2144(m, K)
	a = m.M
ag:
	if bo < 0 {
		goto a
	}
	L = Fn1648(m, 1114111)
	a = m.M
	if L == 0 {
		goto a
	}
	kr = m.G0
	ah = kr - 16
	m.G0 = ah
	fA = Fn3052(m, 16934185)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = fA
	if fA != 0 {
		goto bH
	}
	bp = -1
y:
	m.G0 = ah + 16
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fF {
		goto ah
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fG
	if fG != 0 {
		goto ah
	}
	Fn2144(m, L)
	a = m.M
ah:
	if bp < 0 {
		goto a
	}
	cC = 0
	w = Fn4380(m)
	a = m.M
	if w == cC {
		c = cC
		goto c
	}
	kx = Fn1585(m, w)
	a = m.M
	if kx != 0 {
		goto bI
	}
	cD = Fn1595(m, w)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fH {
		c = cD
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fI
	if fI == 0 {
		fM = cD
		goto ai
	}
	c = cD
c:
	if c == 0 {
		goto a
	}
	ky = m.G0
	ai = ky - 16
	m.G0 = ai
	fN = Fn3052(m, 16844443)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fN
	if fN != 0 {
		goto bJ
	}
	bq = -1
z:
	m.G0 = ai + 16
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		goto aj
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		goto aj
	}
	Fn2144(m, c)
	a = m.M
aj:
	if bq < 0 {
		goto a
	}
	cH = 0
	kE = m.G0
	br = kE - 16
	m.G0 = br
	x = Fn2567(m, 296)
	a = m.M
	if x == cH {
		d = cH
		goto d
	}
	bs = 16
bK:
	kF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	fU = Fn3052(m, kF)
	a = m.M
	if fU != 0 {
		goto bL
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		d = cH
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	cI = 0
	if fW == cI {
		f0 = cI
		goto ak
	}
	d = cI
d:
	m.G0 = br + 16
	if d == 0 {
		goto a
	}
	kG = m.G0
	aj = kG - 16
	m.G0 = aj
	f1 = Fn3052(m, 16844485)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = f1
	if f1 != 0 {
		goto bM
	}
	bt = -1
A:
	m.G0 = aj + 16
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto al
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto al
	}
	Fn2144(m, d)
	a = m.M
al:
	if bt < 0 {
		goto a
	}
	kM = 20293572
	kN = m.G0
	ak = kN - 16
	m.G0 = ak
	f8 = Fn3052(m, 16871564)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = f8
	if f8 != 0 {
		goto bN
	}
	bu = -1
B:
	m.G0 = ak + 16
	gd = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < gd {
		goto am
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, _consts[34])) = ge
	if ge != 0 {
		goto am
	}
	Fn2144(m, 20293572)
	a = m.M
am:
	if bu < 0 {
		goto a
	}
	gf = 17063712
	gg = Fn12685(m, gf)
	a = m.M
	if -1 < gg {
		goto bO
	}
	kT = 0
	kU = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, kU, 16900328)
	a = m.M
	y = kT
bP:
	if y == 0 {
		goto a
	}
	kW = m.G0
	al = kW - 16
	m.G0 = al
	gi = Fn3052(m, 16839601)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = gi
	if gi != 0 {
		goto bQ
	}
	bv = -1
C:
	m.G0 = al + 16
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		goto an
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		goto an
	}
	Fn2144(m, y)
	a = m.M
an:
	if bv < 0 {
		goto a
	}
	k2 = Fn2542(m, a6, 20537820, 20428500, 128)
	a = m.M
	if k2 < 0 {
		goto f
	}
	g = Fn2539(m, 20537820)
	a = m.M
	if g != 0 {
		goto bR
	}
	h = 0
D:
	if h == 0 {
		goto a
	}
	k9 = m.G0
	am = k9 - 16
	m.G0 = am
	gw = Fn3052(m, 16876365)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = gw
	if gw != 0 {
		goto bS
	}
	bw = -1
E:
	m.G0 = am + 16
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto ao
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto ao
	}
	Fn2144(m, h)
	a = m.M
ao:
	if bw < 0 {
		goto a
	}
	N = Fn5034(m, h)
	a = m.M
	if N == 0 {
		goto a
	}
	lf = m.G0
	an = lf - 16
	m.G0 = an
	gD = Fn3052(m, 16881155)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = gD
	if gD != 0 {
		goto bT
	}
	bx = -1
F:
	m.G0 = an + 16
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto ap
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gJ
	if gJ != 0 {
		goto ap
	}
	Fn2144(m, N)
	a = m.M
ap:
	if bx < 0 {
		goto a
	}
	ll = Fn2542(m, a6, 20537608, 20428516, 128)
	a = m.M
	if ll < 0 {
		goto f
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ao = Fn2539(m, 20537608)
	a = m.M
	if ao == 0 {
		goto g
	}
	ln = Fn5027(m, lm, ao)
	a = m.M
	if ln <= -1 {
		goto bU
	}
	z = ao
bV:
	if z == 0 {
		goto a
	}
	lo = m.G0
	ap = lo - 16
	m.G0 = ap
	gM = Fn3052(m, 16839705)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = gM
	if gM != 0 {
		goto bW
	}
	by = -1
G:
	m.G0 = ap + 16
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto aq
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto aq
	}
	Fn2144(m, z)
	a = m.M
aq:
	if by < 0 {
		goto a
	}
	lu = 20299076
	lv = m.G0
	aq = lv - 16
	m.G0 = aq
	gT = Fn3052(m, 16922722)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = gT
	if gT != 0 {
		goto bX
	}
	bz = -1
H:
	m.G0 = aq + 16
	gY = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < gY {
		goto ar
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, _consts[35])) = gZ
	if gZ != 0 {
		goto ar
	}
	Fn2144(m, 20299076)
	a = m.M
ar:
	if bz < 0 {
		goto a
	}
	g0 = 0
	lB = m.G0
	bA = lB - 256
	m.G0 = bA
	lC = *(*int32)(unsafe.Add(a, _consts[23]))
	lD = Fn2542(m, lC, 20538456, 20428976, g0)
	a = m.M
	if g0 <= lD {
		goto bY
	}
	b = 0
b:
	m.G0 = bA + 256
	if b == 0 {
		goto a
	}
	lE = m.G0
	ar = lE - 16
	m.G0 = ar
	hb = Fn3052(m, 16876433)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hb
	if hb != 0 {
		goto bZ
	}
	bB = -1
I:
	m.G0 = ar + 16
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hg {
		goto as
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hh
	if hh != 0 {
		goto as
	}
	Fn2144(m, b)
	a = m.M
as:
	if bB < 0 {
		goto a
	}
	e = Fn1776(m)
	a = m.M
	if e != 0 {
		goto b0
	}
	B = 0
b1:
	if B == 0 {
		goto a
	}
	lO = m.G0
	au = lO - 16
	m.G0 = au
	hw = Fn3052(m, 16876395)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = hw
	if hw != 0 {
		goto b2
	}
	bC = -1
J:
	m.G0 = au + 16
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hB {
		goto at
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hC
	if hC != 0 {
		goto at
	}
	Fn2144(m, B)
	a = m.M
at:
	if bC < 0 {
		goto a
	}
	hD = 0
	lU = Fn2542(m, a6, 20538244, 20428532, hD)
	a = m.M
	if lU < hD {
		goto f
	}
	hE = 0
	hF = 0
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	if bE == hF {
		goto b3
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36]))) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37]))) = lW + -1
	Fn2197(m, bE)
	a = m.M
	O = bE
b4:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = 0
	hH = *(*int32)(unsafe.Add(a, _consts[23]))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+3836)))
	hJ = hI + 4
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	de = O + -8
	*(*int32)(unsafe.Add(a, uint32(hK))) = de
	hL = O + -4
	lX = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hK | lX&3
	*(*int32)(unsafe.Add(a, uint32(O+16))) = hE
	*(*int32)(unsafe.Add(a, uint32(O+8))) = hE
	hM = hH + 3824
	lY = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = lY + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = hI
	*(*int32)(unsafe.Add(a, uint32(hJ))) = de
	C = O
b5:
	if C == 0 {
		goto a
	}
	lZ = m.G0
	av = lZ - 16
	m.G0 = av
	hN = Fn3052(m, 16899253)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = hN
	if hN != 0 {
		goto b6
	}
	bF = -1
K:
	m.G0 = av + 16
	hS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hS {
		goto au
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hT
	if hT != 0 {
		goto au
	}
	Fn2144(m, C)
	a = m.M
au:
	if bF < 0 {
		goto a
	}
	l8 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[23]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[38])))
	if bH == l8 {
		goto b7
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[38]))) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[39]))) = ma + -1
	Fn2197(m, bH)
	a = m.M
	D = bH
b8:
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[23]))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+3836)))
	hY = hX + 4
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	di = D + -8
	*(*int32)(unsafe.Add(a, uint32(hZ))) = di
	h0 = D + -4
	mb = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ | mb&3
	*(*int32)(unsafe.Add(a, uint32(D+28))) = hV
	*(*int32)(unsafe.Add(a, uint32(D+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(D+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+8))) = hV
	h1 = hW + 3824
	mc = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = mc + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = hX
	*(*int32)(unsafe.Add(a, uint32(hY))) = di
	E = D
b9:
	if E == 0 {
		goto a
	}
	md = m.G0
	aw = md - 16
	m.G0 = aw
	h2 = Fn3052(m, 16928761)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = h2
	if h2 != 0 {
		goto ca
	}
	bI = -1
L:
	m.G0 = aw + 16
	h7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h7 {
		goto av
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h8
	if h8 != 0 {
		goto av
	}
	Fn2144(m, E)
	a = m.M
av:
	if bI < 0 {
		goto a
	}
	h9 = 0
	ia = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[23]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	if bK == ia {
		goto cb
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36]))) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37]))) = mk + -1
	Fn2197(m, bK)
	a = m.M
	P = bK
cc:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = 0
	ic = *(*int32)(unsafe.Add(a, _consts[23]))
	id = *(*int32)(unsafe.Add(a, uint32(ic+3836)))
	ie = id + 4
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dm = P + -8
	*(*int32)(unsafe.Add(a, uint32(ig))) = dm
	ih = P + -4
	ml = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ig | ml&3
	*(*int32)(unsafe.Add(a, uint32(P+16))) = h9
	*(*int32)(unsafe.Add(a, uint32(P+8))) = h9
	ii = ic + 3824
	mm = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = mm + 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = id
	*(*int32)(unsafe.Add(a, uint32(ie))) = dm
	F = P
cd:
	if F == 0 {
		goto a
	}
	mn = m.G0
	ax = mn - 16
	m.G0 = ax
	ij = Fn3052(m, 16837738)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ij
	if ij != 0 {
		goto ce
	}
	bL = -1
M:
	m.G0 = ax + 16
	io = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < io {
		goto aw
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ip
	if ip != 0 {
		goto aw
	}
	Fn2144(m, F)
	a = m.M
aw:
	if bL < 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if iq == 0 {
		goto cf
	}
	mt = *(*int32)(unsafe.Add(a, uint32(iq+4)))
	if mt != 0 {
		goto a
	}
cf:
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
	*(*int64)(unsafe.Add(a, uint32(l0))) = ir
ax:
	m.G0 = G + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16922854
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16916327
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto ax
N:
	n = it
	goto a8
a7:
	it = Fn504(m, l2, ay)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto N
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto N
	}
	Fn2144(m, ay)
	a = m.M
	goto N
a9:
	iv = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, iv, Q+12)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bM+87))))
	if iw&32 != 0 {
		goto cg
	}
	if bM == 20193232 {
		goto ch
	}
	ix = Fn2627(m, bM, 20193232)
	a = m.M
	if ix == 0 {
		goto ci
	}
ch:
	iy = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, iy, 16792923)
	a = m.M
	az = -1
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dv {
		a7 = az
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dw
	if dw != 0 {
		a7 = az
		goto i
	}
	Fn2144(m, bO)
	a = m.M
	a7 = az
	goto i
cg:
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dt {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dt + 1
cj:
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = du + 1
ck:
	iz = Fn1792(m, l2, bN, n)
	a = m.M
	az = iz
	goto ay
ci:
	Fn4147(m, 16960634, 2799)
	a = m.M
	az = -1
	goto ay
O:
	o = iA
	goto bb
ba:
	iA = Fn504(m, l2, aA)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		goto O
	}
	Fn2144(m, aA)
	a = m.M
	goto O
bc:
	iC = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, iC, R+12)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if iD&32 != 0 {
		goto cl
	}
	if bP == 20193232 {
		goto cm
	}
	iE = Fn2627(m, bP, 20193232)
	a = m.M
	if iE == 0 {
		goto cn
	}
cm:
	iF = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, iF, 16792923)
	a = m.M
	aB = -1
az:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dE {
		a8 = aB
		goto j
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = dF
	if dF != 0 {
		a8 = aB
		goto j
	}
	Fn2144(m, bR)
	a = m.M
	a8 = aB
	goto j
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dC {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC + 1
co:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dD + 1
cp:
	iG = Fn1792(m, l2, bQ, o)
	a = m.M
	aB = iG
	goto az
cn:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aB = -1
	goto az
P:
	p = iH
	goto be
bd:
	iH = Fn504(m, l2, aC)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dI {
		goto P
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dJ
	if dJ != 0 {
		goto P
	}
	Fn2144(m, aC)
	a = m.M
	goto P
bf:
	iJ = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, iJ, S+12)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if iK&32 != 0 {
		goto cq
	}
	if bS == 20193232 {
		goto cr
	}
	iL = Fn2627(m, bS, 20193232)
	a = m.M
	if iL == 0 {
		goto cs
	}
cr:
	iM = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, iM, 16792923)
	a = m.M
	aD = -1
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dN {
		a9 = aD
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dO
	if dO != 0 {
		a9 = aD
		goto k
	}
	Fn2144(m, bU)
	a = m.M
	a9 = aD
	goto k
cq:
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dL {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dL + 1
ct:
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dM {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dM + 1
cu:
	iN = Fn1792(m, l2, bT, p)
	a = m.M
	aD = iN
	goto aA
cs:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aD = -1
	goto aA
Q:
	q = iO
	goto bh
bg:
	iO = Fn504(m, l2, aE)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dS
	if dS != 0 {
		goto Q
	}
	Fn2144(m, aE)
	a = m.M
	goto Q
bi:
	iQ = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, iQ, T+12)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if iR&32 != 0 {
		goto cv
	}
	if bV == 20193232 {
		goto cw
	}
	iS = Fn2627(m, bV, 20193232)
	a = m.M
	if iS == 0 {
		goto cx
	}
cw:
	iT = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, iT, 16792923)
	a = m.M
	aF = -1
aB:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dW {
		ba = aF
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dX
	if dX != 0 {
		ba = aF
		goto l
	}
	Fn2144(m, bX)
	a = m.M
	ba = aF
	goto l
cv:
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dU {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dU + 1
cy:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dV + 1
cz:
	iU = Fn1792(m, l2, bW, q)
	a = m.M
	aF = iU
	goto aB
cx:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aF = -1
	goto aB
bk:
	d2 = 0
	i3 = Fn3050(m, d0, d1, 1, d2, d2)
	a = m.M
	r = i3
	goto bl
bm:
	i5 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, i5, V+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if i6&32 != 0 {
		goto cA
	}
	if bY == 20193232 {
		goto cB
	}
	i7 = Fn2627(m, bY, 20193232)
	a = m.M
	if i7 == 0 {
		goto cC
	}
cB:
	i8 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, i8, 16792923)
	a = m.M
	aG = -1
aC:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d6 {
		bb = aG
		goto m
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = d7
	if d7 != 0 {
		bb = aG
		goto m
	}
	Fn2144(m, b0)
	a = m.M
	bb = aG
	goto m
cA:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d4 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d4 + 1
cD:
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d5 + 1
cE:
	i9 = Fn1792(m, l2, bZ, r)
	a = m.M
	aG = i9
	goto aC
cC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aG = -1
	goto aC
bn:
	jb = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jb, W+12)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if jc&32 != 0 {
		goto cF
	}
	if b1 == 20193232 {
		goto cG
	}
	jd = Fn2627(m, b1, 20193232)
	a = m.M
	if jd == 0 {
		goto cH
	}
cG:
	je = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, je, 16792923)
	a = m.M
	aH = -1
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ed {
		bc = aH
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ee
	if ee != 0 {
		bc = aH
		goto n
	}
	Fn2144(m, b3)
	a = m.M
	bc = aH
	goto n
cF:
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eb {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eb + 1
cI:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ec + 1
cJ:
	jf = Fn1792(m, l2, b2, H)
	a = m.M
	aH = jf
	goto aD
cH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aH = -1
	goto aD
bo:
	jh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jh
	if bd == 1 {
		ji = Fn4649(m, f+8, f+4)
		a = m.M
		i = ji
		goto o
	}
	jj = Fn4650(m, f+8, f+4, 0, bd)
	a = m.M
	i = jj
	goto o
bp:
	jl = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jl, X+12)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if jm&32 != 0 {
		goto cK
	}
	if b5 == 20193232 {
		goto cL
	}
	jn = Fn2627(m, b5, 20193232)
	a = m.M
	if jn == 0 {
		goto cM
	}
cL:
	jo = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, jo, 16792923)
	a = m.M
	aI = -1
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < el {
		be = aI
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = em
	if em != 0 {
		be = aI
		goto p
	}
	Fn2144(m, b7)
	a = m.M
	be = aI
	goto p
cK:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ej {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ej + 1
cN:
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ek + 1
cO:
	jp = Fn1792(m, l2, b6, i)
	a = m.M
	aI = jp
	goto aE
cM:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aI = -1
	goto aE
bq:
	er = 0
	js = Fn3050(m, ep, eq, 1, er, er)
	a = m.M
	s = js
	goto br
bs:
	ju = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, ju, Y+12)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b8+87))))
	if jv&32 != 0 {
		goto cP
	}
	if b8 == 20193232 {
		goto cQ
	}
	jw = Fn2627(m, b8, 20193232)
	a = m.M
	if jw == 0 {
		goto cR
	}
cQ:
	jx = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, jx, 16792923)
	a = m.M
	aJ = -1
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ev {
		bf = aJ
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ew
	if ew != 0 {
		bf = aJ
		goto q
	}
	Fn2144(m, ca)
	a = m.M
	bf = aJ
	goto q
cP:
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < et {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = et + 1
cS:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eu + 1
cT:
	jy = Fn1792(m, l2, b9, s)
	a = m.M
	aJ = jy
	goto aF
cR:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aJ = -1
	goto aF
bt:
	jA = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jA, Z+12)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if jB&32 != 0 {
		goto cU
	}
	if cb == 20193232 {
		goto cV
	}
	jC = Fn2627(m, cb, 20193232)
	a = m.M
	if jC == 0 {
		goto cW
	}
cV:
	jD = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, jD, 16792923)
	a = m.M
	aK = -1
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eC {
		bg = aK
		goto r
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eD
	if eD != 0 {
		bg = aK
		goto r
	}
	Fn2144(m, cd)
	a = m.M
	bg = aK
	goto r
cU:
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
cX:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eB + 1
cY:
	jE = Fn1792(m, l2, cc, I)
	a = m.M
	aK = jE
	goto aG
cW:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aK = -1
	goto aG
bu:
	eI = 0
	jH = Fn3050(m, eG, eH, 1, eI, eI)
	a = m.M
	t = jH
	goto bv
bw:
	jJ = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jJ, aa+12)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ce+87))))
	if jK&32 != 0 {
		goto cZ
	}
	if ce == 20193232 {
		goto c0
	}
	jL = Fn2627(m, ce, 20193232)
	a = m.M
	if jL == 0 {
		goto c1
	}
c0:
	jM = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, jM, 16792923)
	a = m.M
	aL = -1
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eM {
		bh = aL
		goto s
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eN
	if eN != 0 {
		bh = aL
		goto s
	}
	Fn2144(m, cg)
	a = m.M
	bh = aL
	goto s
cZ:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eK {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eK + 1
c2:
	eL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eL + 1
c3:
	jN = Fn1792(m, l2, cf, t)
	a = m.M
	aL = jN
	goto aH
c1:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aL = -1
	goto aH
bx:
	eS = 0
	jQ = Fn3050(m, eQ, eR, 1, eS, eS)
	a = m.M
	u = jQ
	goto by
bz:
	jS = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jS, ab+12)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if jT&32 != 0 {
		goto c4
	}
	if ch == 20193232 {
		goto c5
	}
	jU = Fn2627(m, ch, 20193232)
	a = m.M
	if jU == 0 {
		goto c6
	}
c5:
	jV = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, jV, 16792923)
	a = m.M
	aM = -1
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eW {
		bi = aM
		goto t
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eX
	if eX != 0 {
		bi = aM
		goto t
	}
	Fn2144(m, cj)
	a = m.M
	bi = aM
	goto t
c4:
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eU {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eU + 1
c7:
	eV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eV {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eV + 1
c8:
	jW = Fn1792(m, l2, ci, u)
	a = m.M
	aM = jW
	goto aI
c6:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aM = -1
	goto aI
bA:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 20189268
	e0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < e0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = e0 + 1
c9:
	Fn2197(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = 16
	ck = ac + 12
	cl = 2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl & 1073741823
	e1 = int32(uint32(cl) >> 30)
	if e1 != 0 {
		ck = ck + 4
		cl = e1
		goto da
	}
	v = ac
	goto bB
bC:
	jZ = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, jZ, ad+12)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+87))))
	if j0&32 != 0 {
		goto db
	}
	if cm == 20193232 {
		goto dc
	}
	j1 = Fn2627(m, cm, 20193232)
	a = m.M
	if j1 == 0 {
		goto dd
	}
dc:
	j2 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, j2, 16792923)
	a = m.M
	aN = -1
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e5 {
		bj = aN
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = e6
	if e6 != 0 {
		bj = aN
		goto u
	}
	Fn2144(m, co)
	a = m.M
	bj = aN
	goto u
db:
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e3 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e3 + 1
de:
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e4 + 1
df:
	j3 = Fn1792(m, l2, cn, v)
	a = m.M
	aN = j3
	goto aJ
dd:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aN = -1
	goto aJ
bD:
	j5 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, j5, ae+12)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(cp+87))))
	if j6&32 != 0 {
		goto dg
	}
	if cp == 20193232 {
		goto dh
	}
	j7 = Fn2627(m, cp, 20193232)
	a = m.M
	if j7 == 0 {
		goto di
	}
dh:
	j8 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, j8, 16792923)
	a = m.M
	aO = -1
aK:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fc {
		bk = aO
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fd
	if fd != 0 {
		bk = aO
		goto v
	}
	Fn2144(m, cr)
	a = m.M
	bk = aO
	goto v
dg:
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fa {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
dj:
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fb {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fb + 1
dk:
	j9 = Fn1792(m, l2, cq, J)
	a = m.M
	aO = j9
	goto aK
di:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aO = -1
	goto aK
bE:
	fg = 0
	Fn2540(m, k, fg, 20252912)
	a = m.M
	Fn2540(m, k, 1, 20252496)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[41])))
	if bm == fg {
		goto dl
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[41]))) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42]))) = kb + -1
	Fn2197(m, bm)
	a = m.M
	cs = bm
dm:
	*(*int64)(unsafe.Add(a, uint32(cs+8))) = 18468359372808
	fi = cs
dn:
	Fn2540(m, k, 2, fi)
	a = m.M
	Fn2540(m, k, 3, 20262672)
	a = m.M
	kd = Fn4117(m)
	a = m.M
	if kd != 0 {
		goto do
	}
	l = k
	goto ae
dl:
	aP = Fn2372(m, 16)
	a = m.M
	if aP == 0 {
		kc = Fn4137(m)
		a = m.M
		fi = 0
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 20189268
	fh = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < fh {
		goto dp
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = fh + 1
dp:
	Fn2197(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = 1
	cs = aP
	goto dm
do:
	fj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fk
	if fk != 0 {
		goto aL
	}
	Fn2144(m, k)
	a = m.M
aL:
	l = 0
	goto ae
bF:
	kf = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, kf, af+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(ct+87))))
	if kg&32 != 0 {
		goto dq
	}
	if ct == 20193232 {
		goto dr
	}
	kh = Fn2627(m, ct, 20193232)
	a = m.M
	if kh == 0 {
		goto ds
	}
dr:
	ki = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ki, 16792923)
	a = m.M
	aQ = -1
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fo {
		bn = aQ
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fp
	if fp != 0 {
		bn = aQ
		goto w
	}
	Fn2144(m, cv)
	a = m.M
	bn = aQ
	goto w
dq:
	cu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fm {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fm + 1
dt:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fn {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fn + 1
du:
	kj = Fn1792(m, l2, cu, l)
	a = m.M
	aQ = kj
	goto aM
ds:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aQ = -1
	goto aM
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16917782
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16916327
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto ax
bG:
	km = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, km, ag+12)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(cw+87))))
	if kn&32 != 0 {
		goto dv
	}
	if cw == 20193232 {
		goto dw
	}
	ko = Fn2627(m, cw, 20193232)
	a = m.M
	if ko == 0 {
		goto dx
	}
dw:
	kp = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, kp, 16792923)
	a = m.M
	aR = -1
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fw {
		bo = aR
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fx
	if fx != 0 {
		bo = aR
		goto x
	}
	Fn2144(m, cy)
	a = m.M
	bo = aR
	goto x
dv:
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fu + 1
dy:
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fv {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fv + 1
dz:
	kq = Fn1792(m, l2, cx, K)
	a = m.M
	aR = kq
	goto aN
dx:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aR = -1
	goto aN
bH:
	ks = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, ks, ah+12)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if kt&32 != 0 {
		goto dA
	}
	if cz == 20193232 {
		goto dB
	}
	ku = Fn2627(m, cz, 20193232)
	a = m.M
	if ku == 0 {
		goto dC
	}
dB:
	kv = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, kv, 16792923)
	a = m.M
	aS = -1
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fD {
		bp = aS
		goto y
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fE
	if fE != 0 {
		bp = aS
		goto y
	}
	Fn2144(m, cB)
	a = m.M
	bp = aS
	goto y
dA:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fB {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fB + 1
dD:
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fC + 1
dE:
	kw = Fn1792(m, l2, cA, L)
	a = m.M
	aS = kw
	goto aO
dC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aS = -1
	goto aO
ai:
	Fn2144(m, w)
	a = m.M
	c = fM
	goto c
bI:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		c = cC
		goto c
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	fL = 0
	if fK != 0 {
		c = fL
		goto c
	}
	fM = fL
	goto ai
bJ:
	kz = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, kz, ai+12)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cE+87))))
	if kA&32 != 0 {
		goto dF
	}
	if cE == 20193232 {
		goto dG
	}
	kB = Fn2627(m, cE, 20193232)
	a = m.M
	if kB == 0 {
		goto dH
	}
dG:
	kC = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, kC, 16792923)
	a = m.M
	aT = -1
aP:
	cG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fQ {
		bq = aT
		goto z
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fR
	if fR != 0 {
		bq = aT
		goto z
	}
	Fn2144(m, cG)
	a = m.M
	bq = aT
	goto z
dF:
	cF = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fO {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fO + 1
dI:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fP + 1
dJ:
	kD = Fn1792(m, l2, cF, c)
	a = m.M
	aT = kD
	goto aP
dH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aT = -1
	goto aP
ak:
	Fn2144(m, x)
	a = m.M
	d = f0
	goto d
dK:
	*(*int32)(unsafe.Add(a, uint32(br))) = x
	cJ = Fn867(m, 20214160, 17037674, br)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fY {
		d = cJ
		goto d
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fZ
	if fZ != 0 {
		d = cJ
		goto d
	}
	f0 = cJ
	goto ak
bL:
	*(*int32)(unsafe.Add(a, uint32(x+bs))) = fU
	fX = bs + 4
	if fX != 1200 {
		bs = fX
		goto bK
	}
	goto dK
bM:
	kH = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, kH, aj+12)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if kI&32 != 0 {
		goto dL
	}
	if cK == 20193232 {
		goto dM
	}
	kJ = Fn2627(m, cK, 20193232)
	a = m.M
	if kJ == 0 {
		goto dN
	}
dM:
	kK = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, kK, 16792923)
	a = m.M
	aU = -1
aQ:
	cM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < f4 {
		bt = aU
		goto A
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = f5
	if f5 != 0 {
		bt = aU
		goto A
	}
	Fn2144(m, cM)
	a = m.M
	bt = aU
	goto A
dL:
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f2 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = f2 + 1
dO:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f3 + 1
dP:
	kL = Fn1792(m, l2, cL, d)
	a = m.M
	aU = kL
	goto aQ
dN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aU = -1
	goto aQ
bN:
	kO = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, kO, ak+12)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if kP&32 != 0 {
		goto dQ
	}
	if cN == 20193232 {
		goto dR
	}
	kQ = Fn2627(m, cN, 20193232)
	a = m.M
	if kQ == 0 {
		goto dS
	}
dR:
	kR = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, kR, 16792923)
	a = m.M
	aV = -1
aR:
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gb {
		bu = aV
		goto B
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gc
	if gc != 0 {
		bu = aV
		goto B
	}
	Fn2144(m, cP)
	a = m.M
	bu = aV
	goto B
dQ:
	cO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < f9 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = f9 + 1
dT:
	ga = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ga {
		goto dU
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ga + 1
dU:
	kS = Fn1792(m, l2, cO, kM)
	a = m.M
	aV = kS
	goto aR
dS:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aV = -1
	goto aR
bO:
	gh = 0
	kV = Fn3050(m, gf, gg, 1, gh, gh)
	a = m.M
	y = kV
	goto bP
bQ:
	kX = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, kX, al+12)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+87))))
	if kY&32 != 0 {
		goto dV
	}
	if cQ == 20193232 {
		goto dW
	}
	kZ = Fn2627(m, cQ, 20193232)
	a = m.M
	if kZ == 0 {
		goto dX
	}
dW:
	k0 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, k0, 16792923)
	a = m.M
	aW = -1
aS:
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gl {
		bv = aW
		goto C
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gm
	if gm != 0 {
		bv = aW
		goto C
	}
	Fn2144(m, cS)
	a = m.M
	bv = aW
	goto C
dV:
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gj {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gj + 1
dY:
	gk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gk {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gk + 1
dZ:
	k1 = Fn1792(m, l2, cR, y)
	a = m.M
	aW = k1
	goto aS
dX:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aW = -1
	goto aS
bR:
	gq = 0
	gr = 3
	k3 = Fn1648(m, gr)
	a = m.M
	Fn2540(m, g, gq, k3)
	a = m.M
	k4 = Fn1648(m, 15)
	a = m.M
	Fn2540(m, g, 1, k4)
	a = m.M
	gs = 2
	k5 = Fn1648(m, gs)
	a = m.M
	Fn2540(m, g, gs, k5)
	a = m.M
	k6 = Fn3052(m, 16894703)
	a = m.M
	Fn2540(m, g, gr, k6)
	a = m.M
	k7 = Fn1648(m, gq)
	a = m.M
	Fn2540(m, g, 4, k7)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if gt == 0 {
		h = g
		goto D
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(gt+4)))
	if k8 == 0 {
		h = g
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto aT
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto aT
	}
	Fn2144(m, g)
	a = m.M
aT:
	h = 0
	goto D
bS:
	la = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, la, am+12)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if lb&32 != 0 {
		goto d0
	}
	if cT == 20193232 {
		goto d1
	}
	lc = Fn2627(m, cT, 20193232)
	a = m.M
	if lc == 0 {
		goto d2
	}
d1:
	ld = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ld, 16792923)
	a = m.M
	aX = -1
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gz {
		bw = aX
		goto E
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gA
	if gA != 0 {
		bw = aX
		goto E
	}
	Fn2144(m, cV)
	a = m.M
	bw = aX
	goto E
d0:
	cU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gx {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gx + 1
d3:
	gy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gy {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gy + 1
d4:
	le = Fn1792(m, l2, cU, h)
	a = m.M
	aX = le
	goto aU
d2:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aX = -1
	goto aU
bT:
	lg = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, lg, an+12)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cW+87))))
	if lh&32 != 0 {
		goto d5
	}
	if cW == 20193232 {
		goto d6
	}
	li = Fn2627(m, cW, 20193232)
	a = m.M
	if li == 0 {
		goto d7
	}
d6:
	lj = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, lj, 16792923)
	a = m.M
	aY = -1
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gG {
		bx = aY
		goto F
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gH
	if gH != 0 {
		bx = aY
		goto F
	}
	Fn2144(m, cY)
	a = m.M
	bx = aY
	goto F
d5:
	cX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gE {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gE + 1
d8:
	gF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gF {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gF + 1
d9:
	lk = Fn1792(m, l2, cX, N)
	a = m.M
	aY = lk
	goto aV
d7:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aY = -1
	goto aV
g:
	z = 0
	goto bV
bU:
	gK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gK {
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gL
	if gL != 0 {
		goto g
	}
	Fn2144(m, ao)
	a = m.M
	goto g
bW:
	lp = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, lp, ap+12)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if lq&32 != 0 {
		goto ea
	}
	if cZ == 20193232 {
		goto eb
	}
	lr = Fn2627(m, cZ, 20193232)
	a = m.M
	if lr == 0 {
		goto ec
	}
eb:
	ls = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ls, 16792923)
	a = m.M
	aZ = -1
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gP {
		by = aZ
		goto G
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gQ
	if gQ != 0 {
		by = aZ
		goto G
	}
	Fn2144(m, c1)
	a = m.M
	by = aZ
	goto G
ea:
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gN {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gN + 1
ed:
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gO + 1
ee:
	lt = Fn1792(m, l2, c0, z)
	a = m.M
	aZ = lt
	goto aW
ec:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aZ = -1
	goto aW
bX:
	lw = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, lw, aq+12)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if lx&32 != 0 {
		goto ef
	}
	if c2 == 20193232 {
		goto eg
	}
	ly = Fn2627(m, c2, 20193232)
	a = m.M
	if ly == 0 {
		goto eh
	}
eg:
	lz = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, lz, 16792923)
	a = m.M
	a0 = -1
aX:
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gW {
		bz = a0
		goto H
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = gX
	if gX != 0 {
		bz = a0
		goto H
	}
	Fn2144(m, c4)
	a = m.M
	bz = a0
	goto H
ef:
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gU {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gU + 1
ei:
	gV = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < gV {
		goto ej
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = gV + 1
ej:
	lA = Fn1792(m, l2, c3, lu)
	a = m.M
	a0 = lA
	goto aX
eh:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a0 = -1
	goto aX
bY:
	j = Fn2539(m, 20538456)
	a = m.M
	if j == 0 {
		b = 0
		goto b
	}
	g1 = Fn3052(m, 16955468)
	a = m.M
	if g1 != 0 {
		goto ek
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if g2 <= 1073741823 {
		goto el
	}
	b = 0
	goto b
em:
	Fn2540(m, j, 1, g4)
	a = m.M
	g7 = Fn12535(m, 3, bA, 255)
	a = m.M
	if 252 < uint32(g7+-2) {
		goto en
	}
	g8 = Fn3108(m, bA, g7+-1)
	a = m.M
	if g8 != 0 {
		c5 = g8
		goto aY
	}
	Fn4127(m)
	a = m.M
en:
	g9 = 20198636
	ha = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < ha {
		c5 = g9
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = ha + 1
	c5 = g9
aY:
	Fn2540(m, j, 2, c5)
	a = m.M
	b = j
	goto b
aZ:
	Fn2144(m, j)
	a = m.M
	b = 0
	goto b
ek:
	Fn2540(m, j, 0, g1)
	a = m.M
	g4 = Fn3052(m, 16785172)
	a = m.M
	if g4 != 0 {
		goto em
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if g5 <= 1073741823 {
		goto eo
	}
	b = 0
	goto b
el:
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g3
	if g3 == 0 {
		goto aZ
	}
	b = 0
	goto b
eo:
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 == 0 {
		goto aZ
	}
	b = 0
	goto b
bZ:
	lF = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, lF, ar+12)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c6+87))))
	if lG&32 != 0 {
		goto ep
	}
	if c6 == 20193232 {
		goto eq
	}
	lH = Fn2627(m, c6, 20193232)
	a = m.M
	if lH == 0 {
		goto er
	}
eq:
	lI = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, lI, 16792923)
	a = m.M
	a1 = -1
a0:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	he = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < he {
		bB = a1
		goto I
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hf
	if hf != 0 {
		bB = a1
		goto I
	}
	Fn2144(m, c8)
	a = m.M
	bB = a1
	goto I
ep:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hc {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hc + 1
es:
	hd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hd {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = hd + 1
et:
	lJ = Fn1792(m, l2, c7, b)
	a = m.M
	a1 = lJ
	goto a0
er:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a1 = -1
	goto a0
b0:
	as = Fn1648(m, 32)
	a = m.M
	if as != 0 {
		goto eu
	}
	A = 0
h:
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hp {
		goto a1
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hq
	if hq != 0 {
		goto a1
	}
	Fn2144(m, e)
	a = m.M
a1:
	da = 0
	if A == da {
		at = da
		goto e
	}
	hr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hr {
		at = da
		goto e
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hs
	ht = 0
	if hs != 0 {
		at = ht
		goto e
	}
	hu = A
	hv = ht
ev:
	Fn2144(m, hu)
	a = m.M
	at = hv
e:
	B = at
	goto b1
eu:
	lK = Fn1807(m, e, 20296692, as)
	a = m.M
	if lK < 0 {
		A = as
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hi {
		goto a2
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hj
	if hj != 0 {
		goto a2
	}
	Fn2144(m, as)
	a = m.M
a2:
	hk = 20150632
	lL = Fn1807(m, e, 20290344, hk)
	a = m.M
	if lL < 0 {
		A = hk
		goto h
	}
	hl = 20150632
	lM = Fn1807(m, e, 20287700, hl)
	a = m.M
	if lM < 0 {
		A = hl
		goto h
	}
	hm = 20293572
	lN = Fn1807(m, e, 20285232, hm)
	a = m.M
	if lN < 0 {
		A = hm
		goto h
	}
	c9 = Fn2138(m, e)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		at = c9
		goto e
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		at = c9
		goto e
	}
	hu = e
	hv = c9
	goto ev
b2:
	lP = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, lP, au+12)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(db+87))))
	if lQ&32 != 0 {
		goto ew
	}
	if db == 20193232 {
		goto ex
	}
	lR = Fn2627(m, db, 20193232)
	a = m.M
	if lR == 0 {
		goto ey
	}
ex:
	lS = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, lS, 16792923)
	a = m.M
	a2 = -1
a3:
	dd = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hz {
		bC = a2
		goto J
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hA
	if hA != 0 {
		bC = a2
		goto J
	}
	Fn2144(m, dd)
	a = m.M
	bC = a2
	goto J
ew:
	dc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hx {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hx + 1
ez:
	hy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hy {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hy + 1
eA:
	lT = Fn1792(m, l2, dc, B)
	a = m.M
	a2 = lT
	goto a3
ey:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a2 = -1
	goto a3
eB:
	C = hF
	goto b5
b3:
	hG = Fn4220(m, 20187664)
	a = m.M
	if hG == 0 {
		goto eB
	}
	O = hG
	goto b4
b6:
	l3 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, l3, av+12)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(df+87))))
	if l4&32 != 0 {
		goto eC
	}
	if df == 20193232 {
		goto eD
	}
	l5 = Fn2627(m, df, 20193232)
	a = m.M
	if l5 == 0 {
		goto eE
	}
eD:
	l6 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, l6, 16792923)
	a = m.M
	a3 = -1
a4:
	dh = *(*int32)(unsafe.Add(a, uint32(av)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hQ {
		bF = a3
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hR
	if hR != 0 {
		bF = a3
		goto K
	}
	Fn2144(m, dh)
	a = m.M
	bF = a3
	goto K
eC:
	dg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hO {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hO + 1
eF:
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hP {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hP + 1
eG:
	l7 = Fn1792(m, l2, dg, C)
	a = m.M
	a3 = l7
	goto a4
eE:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a3 = -1
	goto a4
b7:
	hU = Fn4220(m, 20190240)
	a = m.M
	if hU != 0 {
		D = hU
		goto b8
	}
	Fn1777(m, 20193444)
	a = m.M
	E = 0
	goto b9
ca:
	me = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, me, aw+12)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dj+87))))
	if mf&32 != 0 {
		goto eH
	}
	if dj == 20193232 {
		goto eI
	}
	mg = Fn2627(m, dj, 20193232)
	a = m.M
	if mg == 0 {
		goto eJ
	}
eI:
	mh = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, mh, 16792923)
	a = m.M
	a4 = -1
a5:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < h5 {
		bI = a4
		goto L
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = h6
	if h6 != 0 {
		bI = a4
		goto L
	}
	Fn2144(m, dl)
	a = m.M
	bI = a4
	goto L
eH:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < h3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = h3 + 1
eK:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h4 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h4 + 1
eL:
	mi = Fn1792(m, l2, dk, E)
	a = m.M
	a4 = mi
	goto a5
eJ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a4 = -1
	goto a5
eM:
	F = ia
	goto cd
cb:
	ib = Fn4220(m, 20187664)
	a = m.M
	if ib == 0 {
		goto eM
	}
	P = ib
	goto cc
ce:
	mo = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn3054(m, mo, ax+12)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(dn+87))))
	if mp&32 != 0 {
		goto eN
	}
	if dn == 20193232 {
		goto eO
	}
	mq = Fn2627(m, dn, 20193232)
	a = m.M
	if mq == 0 {
		goto eP
	}
eO:
	mr = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, mr, 16792923)
	a = m.M
	a5 = -1
a6:
	dp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	im = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < im {
		bL = a5
		goto M
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = in
	if in != 0 {
		bL = a5
		goto M
	}
	Fn2144(m, dp)
	a = m.M
	bL = a5
	goto M
eN:
	do = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ik {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ik + 1
eQ:
	il = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < il {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = il + 1
eR:
	ms = Fn1792(m, l2, do, F)
	a = m.M
	a5 = ms
	goto a6
eP:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a5 = -1
	goto a6
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ex, b, r, C, bp, bq, ey, ez, eA, br, eB, eC, eD, bs, eE, bt int32
	var eF, O, bu, bv, aR, bw, eG, bx, eH, by, eI, bz, eJ, bA, eK, bB int32
	var eL, aS, bC, P, eM, bD, bE, d, bF, eN, eO, Q, ae, bG, eP, eQ int32
	var eR, t, eS, eT, eU, eV, eW, eX, eY, af, bH, bI, u, bJ, eZ, bK int32
	var ag, bL, bM, e0, D, e1, e2, e3, e4, bN, e5, e6, e7, e8, e9, fa int32
	var v, bO, fb, bP, ah, bQ, bR, aT, fc, bS, i, fd, ai, fe, aj, ff int32
	var bT, ak, fg, aU, E, bU, bV, bW, bX, aV, bY, bZ, b0, aW, b1, b2 int32
	var fh, R, b3, b4, b5, fi, b6, al, fj, fk, fl, fm, fn, fo, fp, fq int32
	var b7, fr, aX, b8, fs, b9, am, ca, cb, an, aY, ft, fu, fv, fw, fx int32
	var aZ, w, ao, a0, fy, fz, fA, fB, fC, fD, fE, x, cc, fF, cd, ap int32
	var ce, cf, fG, fH, fI, F, fJ, fK, fL, fM, cg, fN, fO, fP, fQ, fR int32
	var fS, j, G, ch, ci, cj, n, fT, ck, cl, fU, aq, fV, ar, fW, as int32
	var fX, a1, H, cm, cn, co, cp, a2, cq, cr, cs, a3, ct, cu, fY, S int32
	var cv, cw, fZ, f0, a4, f1, cx, cy, f2, T, f3, f4, f5, f6, f7, f8 int32
	var f9, a5, cz, ga, cA, at, cB, cC, cD, au, cE, cF, p, av, cG, cH int32
	var I, cI, cJ, cK, a6, cL, f, a7, cM, cN, cO, cP, aw, gb, J, U int32
	var e, V, gc, gd, cQ, cR, ge, a8, cS, gf, gg, a9, gh, gi, gj, cT int32
	var gk, cU, gl, gm, ax, y, cV, gn, cW, ay, cX, cY, cZ, gp, az, ba int32
	var c0, c1, c2, c3, c4, c5, gq, gr, W, aA, c6, gs, gt, gu, z, gv int32
	var gw, gx, gy, gz, gA, gB, aB, c7, c8, k, c9, da, db, gC, dc, aC int32
	var dd, de, aD, df, dg, bb, dh, di, dj, gD, dk, aE, dl, dm, dn, do int32
	var X, dp, dq, dr, bc, ds, dt, gE, du, aF, dv, dw, c, dx, aG, dy int32
	var dz, dA, gF, dB, aH, dC, dD, dE, dF, bd, gG, gH, dG, be, dH, dI int32
	var bf, dJ, gI, aI, l, Y, gJ, dK, dL, aJ, bg, gK, dM, dN, aK, bh int32
	var gL, dO, dP, A, h, aL, gM, bi, gN, gO, dQ, Z, aM, gP, dR, dS int32
	var dT, dU, dV, K, dW, dX, gQ, dY, dZ, d0, gR, d1, gS, aN, q, d2 int32
	var d3, d4, gT, d5, aO, d6, d7, d8, aP, o, gU, gV, aa, gW, d9, gX int32
	var ea, ab, bj, eb, ec, L, ed, gY, bk, s, ac, ee, ef, eg, aQ, eh int32
	var ei, ej, ek, bl, el, em, B, bm, en, gZ, eo, ad, bn, ep, eq, N int32
	var er, es, et, eu, bo, ev, g int32
	var g0, g1, g2, ew, g3 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eX, fn, fT, f1, f8, gc, gd, ge, gh, gj, gA, gU
	ex = m.G0
	b = ex - 4176
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	C = r & 32
	bp = int32(uint32(r)>>2) & 7
	switch bp + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	if C == 0 {
		goto an
	}
	if r&64 != 0 {
		goto ao
	}
	bs = 28
ap:
	bt = l1 + bs
aq:
	eF = *(*int32)(unsafe.Add(a, uint32(bt)))
	O = eF
q:
	if O != 60 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bu < 1 {
		goto K
	}
	bv = -1
	aR = bu + bv
	switch bp + bv {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	if C == 0 {
		goto at
	}
	if r&64 != 0 {
		goto au
	}
	bA = 28
av:
	bB = l1 + bA
aw:
	eL = *(*int32)(unsafe.Add(a, uint32(bB+aR<<2)))
	aS = eL
L:
	if aS == 62 {
		goto b
	}
K:
	bC = -1
	P = Fn3052(m, 16876253)
	a = m.M
	if P != 0 {
		goto ax
	}
	d = 0
ay:
	if d == 0 {
		g = bC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16961597
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	bF = b + 32
	eN = 0
	eO = m.G0
	Q = eO - 16
	m.G0 = Q
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == eN {
		goto az
	}
	t = Fn2167(m, d, 20295900)
	a = m.M
	if t != 0 {
		goto aA
	}
	u = 0
g:
	m.G0 = Q + 16
	if u != 0 {
		f = u
		goto M
	}
	bJ = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = eZ + 88
	ag = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
	if ag == bJ {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto v
	}
	Fn2144(m, ag)
	a = m.M
v:
	e0 = 0
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	if e1 == e0 {
		goto aB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	e4 = Fn3092(m, l1, e2, e3)
	a = m.M
	v = e4
N:
	if v != 0 {
		goto aC
	}
	bO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = fb + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	if ah == bO {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bR
	if bR != 0 {
		goto r
	}
	Fn2144(m, ah)
	a = m.M
r:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		g = bC
		goto a
	}
	a6 = -1
	cL = cK + a6
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		g = a6
		goto a
	}
	Fn2144(m, d)
	a = m.M
	g = a6
a:
	m.G0 = b + 4176
	return g
w:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		g = bd
		goto a
	}
	bo = -1
	ev = eu + bo
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev != 0 {
		g = bo
		goto a
	}
	Fn2144(m, o)
	a = m.M
	g = bo
	goto a
b:
	g = 0
	goto a
am:
	if C == 0 {
		goto aD
	}
	if r&64 != 0 {
		goto aE
	}
	br = 28
aF:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(l1+br))))
	O = eB
	goto q
al:
	if C == 0 {
		goto aG
	}
	if r&64 != 0 {
		goto aH
	}
	bq = 28
aI:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bq))))
	O = ey
	goto q
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	O = eA
	goto q
aH:
	bq = 20
	goto aI
aD:
	eC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	O = eD
	goto q
aE:
	br = 20
	goto aF
an:
	eE = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bt = eE
	goto aq
ao:
	bs = 20
	goto ap
as:
	if C == 0 {
		goto aJ
	}
	if r&64 != 0 {
		goto aK
	}
	by = 28
aL:
	bz = l1 + by
aM:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bz+aR<<1))))
	aS = eJ
	goto L
ar:
	if C == 0 {
		goto aN
	}
	if r&64 != 0 {
		goto aO
	}
	bw = 28
aP:
	bx = l1 + bw
aQ:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aR))))
	aS = eH
	goto L
aN:
	eG = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bx = eG
	goto aQ
aO:
	bw = 20
	goto aP
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bz = eI
	goto aM
aK:
	by = 20
	goto aL
at:
	eK = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bB = eK
	goto aw
au:
	bA = 20
	goto av
ax:
	eM = Fn4396(m, P)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto O
	}
	Fn2144(m, P)
	a = m.M
O:
	d = eM
	goto ay
M:
	a7 = Fn1322(m, f)
	a = m.M
	if -1 < a7 {
		goto aR
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto P
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto P
	}
	Fn2144(m, d)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
az:
	bG = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if bG == 0 {
		goto aS
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	if eP != 0 {
		u = 0
		goto g
	}
aS:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ae, eR, 16920368)
	a = m.M
	u = eQ
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bF
	eS = Fn2184(m, t)
	a = m.M
	if eS != 0 {
		goto aT
	}
	eT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[22]))
	eX = Fn4108(m, ae, eW, 16927714, Q)
	a = m.M
	af = eV
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		u = af
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		u = af
		goto g
	}
	Fn2144(m, t)
	a = m.M
	u = af
	goto g
aT:
	eY = Fn868(m, ae, t, 16847754, bF)
	a = m.M
	af = eY
	goto aU
aC:
	aT = v + 16
	fc = Fn12685(m, aT)
	a = m.M
	bS = Fn12676(m, aT, 47, fc+1)
	a = m.M
	if bS != 0 {
		goto aV
	}
	i = aT
aW:
	if i&3 == 0 {
		E = i
		goto h
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fd != 0 {
		goto aX
	}
	b3 = i - i
aY:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = 20296452
	fi = m.G0
	b6 = 16
	al = fi - b6
	m.G0 = al
	fj = *(*int32)(unsafe.Add(a, _consts[47]))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+87))))
	if fk&b6 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[22]))
	fn = Fn4103(m, fm, 17050044, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fl
	aX = -1
Q:
	m.G0 = al + 16
	if -1 < aX {
		goto a0
	}
	b8 = 0
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = fs + 88
	am = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	if am == b8 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cb
	if cb != 0 {
		goto x
	}
	Fn2144(m, am)
	a = m.M
x:
	p = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if av == 0 {
		I = p
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		I = p
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		I = p
		goto s
	}
	Fn2144(m, av)
	a = m.M
	I = p
s:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto R
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto R
	}
	Fn2144(m, v)
	a = m.M
R:
	if I != 0 {
		f = I
		goto M
	}
	goto r
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	if bN != 0 {
		e5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
		e6 = Fn3093(m, l1, bN, e5)
		a = m.M
		v = e6
		goto N
	}
	e7 = Fn4789(m, D)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+76)))
	e9 = Fn3094(m, e8)
	a = m.M
	fa = Fn3090(m, l1, e9, 0)
	a = m.M
	v = fa
	goto N
aV:
	i = bS + 1
	goto aW
j:
	b3 = R - i
	goto aY
h:
	bU = E + -5
	bV = E + -4
a1:
	bW = 4
	bX = bU + bW
	aV = bV + bW
	bY = *(*int32)(unsafe.Add(a, uint32(aV)))
	bZ = -2139062144
	if (16843008-bY|bY)&bZ == bZ {
		bU = bX
		bV = aV
		goto a1
	}
	b0 = bX
	aW = aV
a2:
	b1 = 1
	b2 = b0 + b1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if fh != 0 {
		b0 = b2
		aW = aW + b1
		goto a2
	}
	R = b2
	goto j
aX:
	ai = i + 1
	if ai&3 == 0 {
		E = ai
		goto h
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fe == 0 {
		R = ai
		goto j
	}
	aj = i + 2
	if aj&3 == 0 {
		E = aj
		goto h
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ff == 0 {
		R = aj
		goto j
	}
	bT = 3
	ak = i + bT
	if ak&bT == 0 {
		E = ak
		goto h
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fg == 0 {
		R = ak
		goto j
	}
	aU = i + 4
	if aU&3 != 0 {
		R = aU
		goto j
	}
	E = aU
	goto h
a0:
	an = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if an == 0 {
		I = 0
		goto s
	}
	aY = 0
	ft = *(*int32)(unsafe.Add(a, uint32(an+4)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+87))))
	if fu&2 == aY {
		p = aY
		goto i
	}
	fv = *(*int32)(unsafe.Add(a, uint32(an+4)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+87))))
	if fw&2 != 0 {
		goto a3
	}
	Fn4147(m, 16960581, 333)
	a = m.M
	aZ = -1
a4:
	w = Fn2167(m, d, 20295900)
	a = m.M
	if w == 0 {
		p = aY
		goto i
	}
	if aZ < 1 {
		goto k
	}
	ao = 0
a5:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	fy = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+87))))
	if fz&2 != 0 {
		goto a6
	}
	Fn4147(m, 16960581, 415)
	a = m.M
	x = 0
S:
	if x != 0 {
		goto a7
	}
	cc = 0
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = fF + 88
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	if ap == cc {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf
	if cf != 0 {
		goto k
	}
	Fn2144(m, ap)
	a = m.M
k:
	au = 0
a8:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		p = au
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		p = au
		goto i
	}
	Fn2144(m, w)
	a = m.M
	p = au
	goto i
aZ:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fq+3840)))
	if b7 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
		aX = fo
		goto Q
	}
	fr = Fn1799(m, b7, b5, b+4160)
	a = m.M
	aX = fr
	goto Q
a3:
	fx = *(*int32)(unsafe.Add(a, uint32(an+8)))
	aZ = fx
	goto a4
a7:
	fG = *(*int32)(unsafe.Add(a, uint32(x+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if fH&16 == 0 {
		goto l
	}
	fI = 0
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	if fJ == fI {
		goto a9
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	fM = Fn3092(m, x, fK, fL)
	a = m.M
	j = fM
T:
	if j == 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ch = G + 1
	if ch+b3 < 4096 {
		goto ba
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto l
	}
	Fn2144(m, j)
	a = m.M
l:
	cD = ao + 1
	if aZ != cD {
		ao = cD
		goto a5
	}
	goto k
a6:
	fA = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if !(uint32(ao) < uint32(fA)) {
		fB = 0
		fC = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4111(m, fC, 20275600)
		a = m.M
		x = fB
		goto S
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+ao<<2)))
	x = fE
	goto S
U:
	cz = 0
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = ga + 88
	at = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz
	if at == cz {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cC
	if cC != 0 {
		goto y
	}
	Fn2144(m, at)
	a = m.M
y:
	goto l
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	if cg != 0 {
		fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
		fO = Fn3093(m, x, cg, fN)
		a = m.M
		j = fO
		goto T
	}
	fP = Fn4789(m, F)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+76)))
	fR = Fn3094(m, fQ)
	a = m.M
	fS = Fn3090(m, x, fR, 0)
	a = m.M
	j = fS
	goto T
ba:
	n = b + 48
	fT = Fn12680(m, n, j+16)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto V
	}
	Fn2144(m, j)
	a = m.M
V:
	if n&3 == 0 {
		H = n
		goto m
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if fU != 0 {
		goto bb
	}
	cv = n - n
bc:
	if cv != G {
		goto l
	}
	if G < 1 {
		a4 = G
		goto W
	}
	cw = n + G
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+-1))))
	if fZ == 47 {
		a4 = G
		goto W
	}
	f0 = 47
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(f0)
	a4 = ch
W:
	f1 = Fn12680(m, n+a4, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16961597
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	cx = 16
	cy = b + cx
	f2 = m.G0
	T = f2 - cx
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cy
	f3 = Fn2184(m, w)
	a = m.M
	if f3 != 0 {
		goto bd
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+12)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f5
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[22]))
	f8 = Fn4108(m, b4, f7, 16927714, T)
	a = m.M
	a5 = f6
be:
	m.G0 = T + 16
	if a5 != 0 {
		au = a5
		goto a8
	}
	goto U
n:
	cv = S - n
	goto bc
m:
	cm = H + -5
	cn = H + -4
bf:
	co = 4
	cp = cm + co
	a2 = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = a2
		goto bf
	}
	cs = cp
	a3 = a2
bg:
	ct = 1
	cu = cs + ct
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fY != 0 {
		cs = cu
		a3 = a3 + ct
		goto bg
	}
	S = cu
	goto n
bb:
	aq = b + 49
	if aq&3 == 0 {
		H = aq
		goto m
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fV == 0 {
		S = aq
		goto n
	}
	ar = b + 50
	if ar&3 == 0 {
		H = ar
		goto m
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fW == 0 {
		S = ar
		goto n
	}
	as = b + 51
	if as&3 == 0 {
		H = as
		goto m
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fX == 0 {
		S = as
		goto n
	}
	a1 = b + 52
	if a1&3 != 0 {
		S = a1
		goto n
	}
	H = a1
	goto m
bd:
	f9 = Fn868(m, b4, w, 16809665, cy)
	a = m.M
	a5 = f9
	goto be
aR:
	aw = 0
	gb = m.G0
	J = gb - 48
	m.G0 = J
	g0 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(J))) = g1
	U = Fn12629(m, a7, 16873088, J)
	a = m.M
	if U == aw {
		y = aw
		goto X
	}
	e = Fn460(m)
	a = m.M
	if e == 0 {
		goto bh
	}
	V = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto bi
	}
	Fn461(m, e)
	a = m.M
	gc = Fn4137(m)
	a = m.M
bh:
	gd = Fn12617(m, U)
	a = m.M
	y = aw
X:
	m.G0 = J + 48
	if y != 0 {
		goto t
	}
	cV = 0
	gn = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = gn + 88
	ay = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	if ay == cV {
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto t
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto t
	}
	Fn2144(m, ay)
	a = m.M
t:
	cZ = 0
	gp = m.G0
	az = gp - 16
	m.G0 = az
	ba = Fn12357(m, a7, 0, cZ, az+8)
	a = m.M
	if ba == cZ {
		goto bj
	}
	if ba == 76 {
		goto bk
	}
	c0 = ba
bl:
	*(*int32)(unsafe.Add(a, _consts[17])) = c0
	ew = -1
bm:
	m.G0 = az + 16
	if ew != -1 {
		goto bn
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto Y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto Y
	}
	Fn2144(m, d)
	a = m.M
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto Z
	}
	Fn2144(m, f)
	a = m.M
Z:
	Fn2365(m, y)
	a = m.M
	goto b
bi:
	*(*int32)(unsafe.Add(a, uint32(e+2748))) = 37
	*(*int64)(unsafe.Add(a, uint32(e+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+36))) = U
	*(*int32)(unsafe.Add(a, uint32(e+24))) = V + 1024
	*(*int32)(unsafe.Add(a, uint32(e+4))) = V
	*(*int32)(unsafe.Add(a, uint32(e+8))) = V
	if l1 == 0 {
		goto bo
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(e+2284))) = l1
bq:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e+2752))) = a8
	cS = e + 464
	gf = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1 < gf {
		goto aa
	}
br:
	gg = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if gg != 10 {
		goto aa
	}
	a9 = J + 16
	Fn463(m, a9)
	a = m.M
	gh = Fn451(m, e, a9)
	a = m.M
	Fn462(m, a9)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(cS)))
	if gi < 2 {
		goto br
	}
aa:
	gj = Fn12617(m, U)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(e+2700)))
	if cT == 0 {
		ax = a8
		goto z
	}
	gk = Fn12685(m, cT)
	a = m.M
	cU = Fn2362(m, gk+1)
	a = m.M
	if cU == 0 {
		ax = a8
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(e+2700)))
	gm = Fn12681(m, cU, gl)
	a = m.M
	ax = gm
z:
	Fn461(m, e)
	a = m.M
	y = ax
	goto X
bo:
	cR = Fn3052(m, 16998288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+2284))) = cR
	if cR != 0 {
		goto bq
	}
	ge = Fn12617(m, U)
	a = m.M
	ax = aw
	goto z
bn:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if y != 0 {
		goto bs
	}
	c5 = 16999566
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	gq = 0
	gr = m.G0
	W = gr - 16
	m.G0 = W
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == gq {
		goto bu
	}
	z = Fn2167(m, d, 20276420)
	a = m.M
	if z != 0 {
		goto bv
	}
	k = 0
o:
	m.G0 = W + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ab
	}
	Fn2144(m, d)
	a = m.M
ab:
	Fn2365(m, y)
	a = m.M
	if k != 0 {
		goto bw
	}
	db = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = gC + 88
	aC = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db
	if aC == db {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = de
	if de != 0 {
		goto A
	}
	Fn2144(m, aC)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	aD = Fn873(m, 20286208, b+4160, -2147483647, 0)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	if dg != 0 {
		goto ac
	}
	Fn2144(m, f)
	a = m.M
ac:
	if aD == 0 {
		goto bx
	}
	bb = 0
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dh {
		g = bb
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = di
	if di != 0 {
		g = bb
		goto a
	}
	Fn2144(m, aD)
	a = m.M
	g = bb
	goto a
bj:
	g2 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	ew = g2
	goto bm
bk:
	c0 = 70
	goto bl
bs:
	c5 = y
	goto bt
bu:
	c6 = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if c6 == 0 {
		goto by
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if gs != 0 {
		k = 0
		goto o
	}
by:
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aA, gu, 16920368)
	a = m.M
	k = gt
	goto o
bv:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b
	gv = Fn2184(m, z)
	a = m.M
	if gv != 0 {
		goto bz
	}
	gw = *(*int32)(unsafe.Add(a, uint32(z+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = gx
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[22]))
	gA = Fn4108(m, aA, gz, 16927714, W)
	a = m.M
	aB = gy
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		k = aB
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		k = aB
		goto o
	}
	Fn2144(m, z)
	a = m.M
	k = aB
	goto o
bz:
	gB = Fn868(m, aA, z, 16847754, b)
	a = m.M
	aB = gB
	goto bA
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto ad
	}
	Fn2144(m, f)
	a = m.M
ad:
	if l2 < 1 {
		c = 0
		goto B
	}
	X = 0
	dp = l2
bB:
	if X == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dr
	if dr != 0 {
		goto C
	}
	Fn2144(m, X)
	a = m.M
C:
	bc = Fn1319(m, k, -1)
	a = m.M
	if bc == 0 {
		goto bC
	}
	ds = dp + -1
	if ds == 0 {
		c = bc
		goto B
	}
	X = bc
	dp = ds
	goto bB
bx:
	dj = 0
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = gD + 88
	aE = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	if aE == dj {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dm
	if dm != 0 {
		goto D
	}
	Fn2144(m, aE)
	a = m.M
D:
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	dx = 0
	aG = Fn873(m, 20286208, b+4160, -2147483647, dx)
	a = m.M
	if aG == dx {
		goto bD
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto E
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto E
	}
	Fn2144(m, aG)
	a = m.M
E:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto ae
	}
	Fn2144(m, k)
	a = m.M
ae:
	bd = -1
	if c == 0 {
		g = bd
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+87))))
	if gH&16 != 0 {
		goto bE
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		g = bd
		goto a
	}
	be = -1
	dH = dG + be
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		g = be
		goto a
	}
	Fn2144(m, c)
	a = m.M
	g = be
	goto a
bC:
	dt = 0
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	du = gE + 88
	aF = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dt
	if aF == dt {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto F
	}
	Fn2144(m, aF)
	a = m.M
F:
	c = 0
	goto B
bD:
	dA = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = gF + 88
	aH = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA
	if aH == dA {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		goto G
	}
	Fn2144(m, aH)
	a = m.M
G:
	goto E
bE:
	if l5 == 0 {
		goto bF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
bF:
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bf&32 == 0 {
		goto bH
	}
	if bf&64 != 0 {
		goto bI
	}
	dJ = 28
bJ:
	aI = c + dJ
bK:
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		goto af
	}
	switch int32(uint32(bf)>>2)&7 + -1 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	aK = 0
	bh = aI
bN:
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	dO = gL + -9
	if 23 < uint32(dO) {
		A = aK
		goto d
	}
	if int32(1)<<(uint(dO)%32)&8388617 == 0 {
		A = aK
		goto d
	}
	dP = aK + 1
	if l != dP {
		aK = dP
		bh = bh + 4
		goto bN
	}
	h = l
H:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h != 0 {
		goto ag
	}
	if l < aL {
		goto ag
	}
	gM = Fn3182(m, c)
	a = m.M
	q = gM
p:
	if q == 0 {
		goto bO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		aP = h
		o = q
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		aP = h
		o = q
		goto I
	}
	Fn2144(m, c)
	a = m.M
	aP = h
	o = q
I:
	if l4 == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aP - l3
bP:
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gV
	g3 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g3
	if l3 < 1 {
		goto bQ
	}
	aa = l3
bR:
	if 9 < uint32(aa) {
		goto bS
	}
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(b+4160+aa))) = uint8(gW)
bS:
	d9 = Fn4117(m)
	a = m.M
	if l0 != 0 {
		goto bT
	}
	if d9 != 0 {
		L = -1
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, gX, 16902938)
	a = m.M
	ed = -1
bU:
	if ed <= -1 {
		goto w
	}
	if base.B2i32(aa < 11) == 0 {
		aa = aa + -10
		goto bR
	}
bQ:
	if l0 != 0 {
		goto bV
	}
	gY = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, gY, 16925952)
	a = m.M
	bm = -1
ah:
	if bm < 0 {
		goto w
	}
	en = Fn4117(m)
	a = m.M
	if l0 != 0 {
		goto bW
	}
	if en != 0 {
		N = -1
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, gZ, 16902938)
	a = m.M
	er = -1
bX:
	if er < 0 {
		goto w
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
bH:
	gI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aI = gI
	goto bK
bI:
	dJ = 20
	goto bJ
ai:
	aP = d8
	o = c
	goto I
af:
	d8 = 0
	goto ai
d:
	if A == 0 {
		goto af
	}
	h = A
	goto H
bM:
	aJ = 0
	bg = aI
bY:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	dM = gK + -9
	if 23 < uint32(dM) {
		A = aJ
		goto d
	}
	if int32(1)<<(uint(dM)%32)&8388617 == 0 {
		A = aJ
		goto d
	}
	dN = aJ + 1
	if l != dN {
		aJ = dN
		bg = bg + 2
		goto bY
	}
	h = l
	goto H
bL:
	Y = 0
bZ:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+Y))))
	dK = gJ + -9
	if 23 < uint32(dK) {
		A = Y
		goto d
	}
	if int32(1)<<(uint(dK)%32)&8388617 == 0 {
		A = Y
		goto d
	}
	dL = Y + 1
	if l != dL {
		Y = dL
		goto bZ
	}
	h = l
	goto H
bO:
	d4 = 0
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = gT + 88
	aO = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4
	if aO == d4 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		goto J
	}
	Fn2144(m, aO)
	a = m.M
J:
	d8 = h
	goto ai
ag:
	if h < 0 {
		goto b0
	}
	if l < aL {
		goto b1
	}
	bi = aL
b2:
	if -1 < bi {
		goto b3
	}
b0:
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4116(m, gO, 16929449)
	a = m.M
	q = gN
	goto p
b3:
	dQ = 20275416
	if l < h {
		aN = dQ
		goto u
	}
	if aL <= h {
		aN = dQ
		goto u
	}
	Z = bi - h
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aM&64 == 0 {
		goto b4
	}
	if aM&32 == 0 {
		goto b5
	}
	dR = c + 20
b6:
	dS = dR + h
	if Z != 1 {
		goto b7
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	dU = dT & 255
	if dT < 0 {
		goto b8
	}
	dV = dU*24 + 20302276
b9:
	q = dV
	goto p
b1:
	bi = l
	goto b2
u:
	q = aN
	goto p
b4:
	dZ = c + 28
	d0 = int32(uint32(aM)>>2) & 7
	if aM&32 != 0 {
		d1 = dZ
		goto ca
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = gR
ca:
	gS = Fn3056(m, d0, d1+d0*h, Z)
	a = m.M
	aN = gS
	goto u
b5:
	gP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dR = gP
	goto b6
b7:
	K = Fn3042(m, Z, 127)
	a = m.M
	if K != 0 {
		goto cb
	}
	q = 0
	goto p
b8:
	dV = dU<<5 + 20301252
	goto b9
cb:
	dW = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if dW&32 == 0 {
		goto cc
	}
	if dW&64 != 0 {
		goto cd
	}
	dX = 28
ce:
	dY = K + dX
cf:
	if Z == 0 {
		aN = K
		goto u
	}
	base.MemoryCopy(m, dY, dS, Z)
	q = K
	goto p
cc:
	gQ = *(*int32)(unsafe.Add(a, uint32(K+28)))
	dY = gQ
	goto cf
cd:
	dX = 20
	goto ce
e:
	ed = L
	goto bU
bT:
	ea = -1
	if d9 != 0 {
		L = ea
		goto e
	}
	ab = Fn3052(m, b+4160)
	a = m.M
	if ab == 0 {
		L = ea
		goto e
	}
	bj = Fn1320(m, ab, l0, 1)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		L = bj
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		L = bj
		goto e
	}
	Fn2144(m, ab)
	a = m.M
	L = bj
	goto e
bV:
	bk = -1
	s = Fn2167(m, l0, 20302124)
	a = m.M
	if s == 0 {
		B = bk
		goto c
	}
	ac = Fn2152(m, o)
	a = m.M
	if ac != 0 {
		goto cg
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		B = bk
		goto c
	}
	ef = -1
	eg = ee + ef
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		B = ef
		goto c
	}
	Fn2144(m, s)
	a = m.M
	bm = -1
	goto ah
c:
	bm = B
	goto ah
cg:
	aQ = Fn862(m, s, ac)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto aj
	}
	Fn2144(m, ac)
	a = m.M
aj:
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto ak
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto ak
	}
	Fn2144(m, s)
	a = m.M
ak:
	if aQ == 0 {
		B = bk
		goto c
	}
	bl = 0
	el = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < el {
		B = bl
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = em
	if em != 0 {
		B = bl
		goto c
	}
	Fn2144(m, aQ)
	a = m.M
	B = bl
	goto c
f:
	er = N
	goto bX
bW:
	eo = -1
	if en != 0 {
		N = eo
		goto f
	}
	ad = Fn3052(m, 17063705)
	a = m.M
	if ad == 0 {
		N = eo
		goto f
	}
	bn = Fn1320(m, ad, l0, 1)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		N = bn
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		N = bn
		goto f
	}
	Fn2144(m, ad)
	a = m.M
	N = bn
	goto f
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ez, D, bB, eA, eB, ar, eC, k, u, bC, bD, bE, bF, bG, a7, bH int32
	var bI, bJ, eD, bK, bL, eE, bM, a8, bN, O, c, e, H, I, l, b int32
	var bO, eF, bP, eG, bQ, a9, eH, eI, bR, eJ, bS, eK, bT, eL, bU, az int32
	var bV, bW, f, v, eM, eN, bX, eO, eP, bY, bZ, P, aA, eQ, b0, b1 int32
	var b2, b3, b4, eR, ba, bb, b5, eS, aB, b6, b7, aC, b8, b9, aD, eT int32
	var ca, eU, eV, cb, cc, Q, aE, eW, cd, ce, cf, cg, ch, eX, bc, bd int32
	var ci, eY, aF, cj, ck, aG, cl, cm, aH, eZ, aI, cn, co, cp, cq, cr int32
	var w, d, cs, e0, ct, e1, cu, be, e2, e3, cv, e4, cw, e5, cx, e6 int32
	var cy, aJ, cz, cA, h, cB, cC, e7, e8, aK, cD, e9, fa, cE, cF, R int32
	var aL, fb, cG, cH, cI, cJ, cK, fc, bf, bg, cL, fd, aM, cM, cN, aN int32
	var cO, cP, aO, fe, cQ, ff, fg, cR, cS, S, aP, fh, cT, cU, cV, cW int32
	var cX, fi, bh, bi, cY, fj, aQ, cZ, c0, aR, c1, c2, aS, fk, aT, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, as, bj, bk, aU, bl, dc, fl, dd int32
	var fm, de, bm, fn, fo, df, fp, dg, fq, dh, fr, di, aV, dj, dk, dl int32
	var dm, dn, do, fs, ft, dp, i, q, t, j, g, aj, aW, dq, dr, bn int32
	var ds, dt, T, ak, bo, n, U, V, W, o, aX, du, aY, at, fu, dv int32
	var fv, aZ, fw, fx, fy, dw, fz, fA, dx, fB, dy, fC, dz, dA, fD, a0 int32
	var fE, fF, fG, dB, fH, fI, dC, fJ, dD, fK, dE, dF, dG, bp, a1, dH int32
	var dI, dJ, fL, dK, a2, dL, dM, bq, J, x, X, Y, K, L, Z, dN int32
	var fM, a3, br, fN, fO, a4, fP, dO, au, aa, av, dP, dQ, dR, dS, E int32
	var F, ab, ac, ad, G, ae, al, a5, dT, dU, dV, dW, dX, dY, a6, dZ int32
	var d0, af, d1, d2, d3, d4, d5, d6, d7, y, A, B, z, N, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, aw, ei, ej, r int32
	var bs, C, p, s, bt, ek, bu, el, bv, em, bw, en, fQ, fR, eo, fS float64
	var fT, am, ep, fU, fV, an, ao, ap, bx, eq, aq, er, es, ax, ay, et float64
	var eu, by, bz, ev, bA, ew, ag, ah, ai float64
	var ex, ey int64
	_, _ = ft, fu
	ez = m.G0
	D = ez - 16
	m.G0 = D
	if l2 == 2 {
		goto E
	}
	bB = 2
	eA = Fn4245(m, 16943080, l2, bB, bB)
	a = m.M
	if eA != 0 {
		goto E
	}
	r = 0
a:
	m.G0 = D + 16
	return r
E:
	eB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ar = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn571(m, eC)
	a = m.M
	if k == ar {
		r = ar
		goto a
	}
	u = Fn571(m, eB)
	a = m.M
	if u != 0 {
		goto an
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		r = ar
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		r = ar
		goto a
	}
	Fn2144(m, k)
	a = m.M
	r = ar
	goto a
an:
	bE = Fn1648(m, 0)
	a = m.M
	if bE != 0 {
		goto ao
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto F
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto F
	}
	Fn2144(m, k)
	a = m.M
F:
	a7 = 0
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		r = a7
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI == 0 {
		d5 = a7
		goto G
	}
	r = a7
	goto a
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto H
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto H
	}
	Fn2144(m, k)
	a = m.M
H:
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto I
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto I
	}
	Fn2144(m, u)
	a = m.M
I:
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	if N != 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto m
	}
	Fn2144(m, A)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	if eh != 0 {
		goto n
	}
	Fn2144(m, z)
	a = m.M
n:
	aw = 0
	if y == aw {
		r = aw
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ei {
		r = aw
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	if ej != 0 {
		r = aw
		goto a
	}
	Fn2144(m, y)
	a = m.M
	r = aw
	goto a
K:
	y = d6
	A = d7
	B = c
	z = 0
	N = 1
	goto c
G:
	Fn2144(m, u)
	a = m.M
	r = d5
	goto a
ao:
	bJ = 4
	eD = *(*int32)(unsafe.Add(a, uint32(u+bJ)))
	bK = 112
	bL = *(*int32)(unsafe.Add(a, uint32(eD+bK)))
	eE = *(*int32)(unsafe.Add(a, uint32(k+bJ)))
	bM = *(*int32)(unsafe.Add(a, uint32(eE+bK)))
	bs = float64(0)
	a8 = 0
	bN = 1
	O = bN
	c = bE
	C = bs
	p = bs
	s = bs
	e = a8
	H = a8
	I = bN
	l = a8
d:
	b = m.T0[bM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if b != 0 {
		goto e
	}
	bO = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*int32)(unsafe.Add(a, uint32(eF+88)))
	if bP == bO {
		bQ = bO
		goto ap
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = eG
ap:
	if bQ == 0 {
		goto e
	}
	a9 = 0
	eH = *(*int32)(unsafe.Add(a, _consts[55]))
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(eI+88)))
	if bR == a9 {
		bS = a9
		goto aq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = eJ
aq:
	eK = Fn4118(m, bS, eH)
	a = m.M
	if eK == 0 {
		d6 = a9
		d7 = b
		goto K
	}
	bT = 0
	eL = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = eL + 88
	az = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	if az == bT {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bW
	if bW != 0 {
		goto e
	}
	Fn2144(m, az)
	a = m.M
e:
	f = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if f != 0 {
		goto ar
	}
	db = O
	as = b
	bj = e
	bk = l
	aU = f
	bl = base.B2i32(b == 0)
as:
	dc = 0
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*int32)(unsafe.Add(a, uint32(fl+88)))
	if dd == dc {
		de = dc
		goto at
	}
	fm = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	de = fm
at:
	if de == 0 {
		goto L
	}
	bm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[55]))
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if df == bm {
		dg = bm
		goto au
	}
	fp = *(*int32)(unsafe.Add(a, uint32(df+4)))
	dg = fp
au:
	fq = Fn4118(m, dg, fn)
	a = m.M
	if fq != 0 {
		goto av
	}
	y = bm
	A = as
	B = c
	z = 0
	N = bl
	goto c
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 != 0 {
		goto M
	}
	Fn2144(m, k)
	a = m.M
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		r = af
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		r = af
		goto a
	}
	d5 = af
	goto G
f:
	goto aw
g:
	al = Fn532(m, F, G)
	a = m.M
	if al != 0 {
		goto ax
	}
	y = 0
	A = F
	B = E
	z = G
	N = ae
	goto c
h:
	if H&1 != 0 {
		goto ay
	}
	dN = 0
	if Z == dN {
		E = x
		F = J
		ag = C
		ah = p
		ai = s
		ab = X
		ac = dN
		ad = Y
		G = K
		ae = L
		goto g
	}
	af = x
	goto f
az:
	J = i
	x = T
	X = ak
	Y = bo
	K = j
	L = g
	Z = 1
	goto h
aA:
	bq = 1
	if I&bq != 0 {
		J = as
		x = c
		X = bj
		Y = bk
		K = aU
		L = bq
		Z = bq
		goto h
	}
	af = c
	goto f
N:
	du = 4
	aY = *(*int32)(unsafe.Add(a, uint32(o+du)))
	at = *(*int32)(unsafe.Add(a, uint32(n+du)))
	fu = base.B2i32(at != 20182860)
	if at != 20182860 {
		goto O
	}
	if aY != 20182860 {
		goto O
	}
	dv = 8
	fQ = *(*float64)(unsafe.Add(a, uint32(o+dv)))
	fR = *(*float64)(unsafe.Add(a, uint32(n+dv)))
	ao = fQ
	ap = fR
j:
	bx = base.F64_mul(ao, ap)
	eq = Fn12579(m, ap, ao, base.F64_neg(bx))
	a = m.M
	aq = base.F64_add(s, bx)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aq)<<1) {
		goto P
	}
	er = base.F64_sub(aq, s)
	es = base.F64_add(base.F64_sub(bx, er), base.F64_sub(s, base.F64_sub(aq, er)))
	ax = base.F64_add(p, eq)
	ay = base.F64_add(es, ax)
	et = base.F64_sub(ay, ax)
	eu = base.F64_sub(ax, p)
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto Q
	}
	Fn2144(m, n)
	a = m.M
Q:
	by = base.F64_add(base.F64_add(C, base.F64_add(base.F64_sub(eq, eu), base.F64_sub(p, base.F64_sub(ax, eu)))), base.F64_add(base.F64_sub(es, et), base.F64_sub(ax, base.F64_sub(ay, et))))
	bp = 0
	a1 = 1
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		O = bp
		c = U
		C = by
		p = ay
		s = aq
		e = V
		H = a1
		I = a1
		l = W
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		O = bp
		c = U
		C = by
		p = ay
		s = aq
		e = V
		H = a1
		I = 1
		l = W
		goto d
	}
	Fn2144(m, o)
	a = m.M
	O = bp
	c = U
	C = by
	p = ay
	s = aq
	e = V
	H = a1
	I = 1
	l = W
	goto d
b:
	if t&1 != 0 {
		goto aB
	}
	T = c
	ak = q
o:
	bo = 0
	if I&1 != 0 {
		goto aC
	}
	if g == 0 {
		E = T
		F = i
		ag = C
		ah = p
		ai = s
		ab = ak
		ac = H
		ad = bo
		G = j
		ae = g
		goto g
	}
	af = T
	goto f
aD:
	dp = 1
	if db&dp == 0 {
		goto aA
	}
	i = as
	q = bj
	t = bk
	j = aU
	g = dp
	goto b
R:
	do = 0
	fs = *(*int32)(unsafe.Add(a, _consts[9]))
	ft = Fn4103(m, fs, 16898919, do)
	a = m.M
	y = do
	A = dl
	B = c
	z = dm
	N = dn
	goto c
ar:
	if b == 0 {
		c9 = b
		da = f
		goto S
	}
	if O&1 == 0 {
		goto aE
	}
	v = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eM != 20189268 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if eN != 20189268 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	bX = D + 12
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	if b != 0 {
		goto aF
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aD = -1
T:
	eT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eT != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	ca = D + 12
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	if f != 0 {
		goto aG
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aH = -1
U:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eZ != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	bt = base.F64_mul(base.F64_convert_i32_s(aD), base.F64_convert_i32_s(aH))
	aI = aH * aD
	ek = base.F64_convert_i32_s(aI)
	if base.F64_eq(bt, ek) != 0 {
		goto aH
	}
	bu = base.F64_sub(ek, bt)
	if base.F64_ge(bu, float64(0)) != 0 {
		goto aI
	}
	el = base.F64_neg(bu)
aJ:
	if base.F64_le(base.F64_mul(el, float64(32)), base.F64_abs(bt)) == 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
aH:
	if 0 < e {
		goto aK
	}
	cn = base.B2i32(aI < -2147483648-e)
aL:
	if cn != 0 {
		i = b
		q = e
		t = l
		j = f
		g = v
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	if cp != 0 {
		goto V
	}
	Fn2144(m, b)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto W
	}
	Fn2144(m, f)
	a = m.M
W:
	w = aI + e
aM:
	d = m.T0[bM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if d != 0 {
		goto i
	}
	cs = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, uint32(e0+88)))
	if ct == cs {
		cu = cs
		goto aN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	cu = e1
aN:
	if cu == 0 {
		goto i
	}
	be = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[55]))
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, uint32(e3+88)))
	if cv == be {
		cw = be
		goto aO
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = e4
aO:
	e5 = Fn4118(m, cw, e2)
	a = m.M
	if e5 == 0 {
		d6 = be
		d7 = d
		goto K
	}
	cx = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = e6 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx
	if aJ == cx {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA
	if cA != 0 {
		goto i
	}
	Fn2144(m, aJ)
	a = m.M
i:
	h = m.T0[bL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if h != 0 {
		goto aP
	}
	cB = 1
	db = cB
	as = d
	bj = w
	bk = cB
	aU = h
	bl = base.B2i32(d == 0)
	goto as
S:
	dl = c9
	dm = da
	dn = 1
	goto R
aE:
	c8 = 0
	if I&1 != 0 {
		n = b
		U = c
		V = e
		W = l
		o = f
		aX = c8
		goto N
	}
	E = c
	F = b
	ag = C
	ah = p
	ai = s
	ab = e
	ac = H
	ad = l
	G = f
	ae = c8
	goto g
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+84)))
	bY = eP & 16777216
	if bY != 0 {
		P = b
		goto X
	}
	bZ = Fn507(m, b)
	a = m.M
	if bZ != 0 {
		P = bZ
		goto X
	}
	aD = -1
	goto T
X:
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if 15 < uint32(aA) {
		goto aQ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aC = eQ * (1 - aA&3)
p:
	if bY != 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto q
	}
	Fn2144(m, P)
	a = m.M
q:
	aD = aC
	goto T
aQ:
	b0 = 3
	b1 = int32(uint32(aA) >> (uint(b0) % 32))
	b2 = aA & b0
	b3 = 1 - b2
	b4 = b1<<2 + P
	eR = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	ba = eR
	bb = b4 + 4
	b5 = b1 + -1
aR:
	if 4 <= uint32(ba) {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	aB = eS | ba<<30
	b6 = b5 + -1
	if 0 < b6 {
		ba = aB
		bb = bb + -4
		b5 = b6
		goto aR
	}
	if aB < 0 {
		goto aS
	}
	aC = aB * b3
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(bX))) = b3
	aC = -1
	goto p
aS:
	if uint32(b2) < 2 {
		goto r
	}
	b7 = -2147483648
	if aB == b7 {
		aC = b7
		goto p
	}
	goto r
aG:
	eU = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+84)))
	cb = eV & 16777216
	if cb != 0 {
		Q = f
		goto Y
	}
	cc = Fn507(m, f)
	a = m.M
	if cc != 0 {
		Q = cc
		goto Y
	}
	aH = -1
	goto U
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if 15 < uint32(aE) {
		goto aT
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aG = eW * (1 - aE&3)
s:
	if cb != 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto t
	}
	Fn2144(m, Q)
	a = m.M
t:
	aH = aG
	goto U
aT:
	cd = 3
	ce = int32(uint32(aE) >> (uint(cd) % 32))
	cf = aE & cd
	cg = 1 - cf
	ch = ce<<2 + Q
	eX = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	bc = eX
	bd = ch + 4
	ci = ce + -1
aU:
	if 4 <= uint32(bc) {
		goto u
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bd)))
	aF = eY | bc<<30
	cj = ci + -1
	if 0 < cj {
		bc = aF
		bd = bd + -4
		ci = cj
		goto aU
	}
	if aF < 0 {
		goto aV
	}
	aG = aF * cg
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(ca))) = cg
	aG = -1
	goto s
aV:
	if uint32(cf) < 2 {
		goto u
	}
	ck = -2147483648
	if aF == ck {
		aG = ck
		goto s
	}
	goto u
aI:
	el = bu
	goto aJ
aK:
	cn = base.B2i32(e^2147483647 < aI)
	goto aL
aP:
	if d == 0 {
		c9 = d
		da = h
		goto S
	}
	cC = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if e7 != 20189268 {
		i = d
		q = w
		t = cC
		j = h
		g = v
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if e8 != 20189268 {
		i = d
		q = w
		t = cC
		j = h
		g = v
		goto b
	}
	aK = 1
	cD = D + 12
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	if d != 0 {
		goto aW
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aO = -1
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fe != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	cQ = D + 12
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	if h != 0 {
		goto aX
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aS = -1
aa:
	fk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fk != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	bv = base.F64_mul(base.F64_convert_i32_s(aO), base.F64_convert_i32_s(aS))
	aT = aS * aO
	em = base.F64_convert_i32_s(aT)
	if base.F64_eq(bv, em) != 0 {
		goto aY
	}
	bw = base.F64_sub(em, bv)
	if base.F64_ge(bw, float64(0)) != 0 {
		goto aZ
	}
	en = base.F64_neg(bw)
a0:
	if base.F64_le(base.F64_mul(en, float64(32)), base.F64_abs(bv)) == 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
aY:
	if 0 < w {
		goto a1
	}
	c3 = base.B2i32(aT < -2147483648-w)
a2:
	if c3 != 0 {
		i = d
		q = w
		t = aK
		j = h
		g = v
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto ab
	}
	Fn2144(m, d)
	a = m.M
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto ac
	}
	Fn2144(m, h)
	a = m.M
ac:
	w = aT + w
	goto aM
aW:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+84)))
	cE = fa & 16777216
	if cE != 0 {
		R = d
		goto ad
	}
	cF = Fn507(m, d)
	a = m.M
	if cF != 0 {
		R = cF
		goto ad
	}
	aO = -1
	goto Z
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if 15 < uint32(aL) {
		goto a3
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aN = fb * (1 - aL&3)
v:
	if cE != 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto w
	}
	Fn2144(m, R)
	a = m.M
w:
	aO = aN
	goto Z
a3:
	cG = 3
	cH = int32(uint32(aL) >> (uint(cG) % 32))
	cI = aL & cG
	cJ = 1 - cI
	cK = cH<<2 + R
	fc = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	bf = fc
	bg = cK + 4
	cL = cH + -1
a4:
	if 4 <= uint32(bf) {
		goto x
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bg)))
	aM = fd | bf<<30
	cM = cL + -1
	if 0 < cM {
		bf = aM
		bg = bg + -4
		cL = cM
		goto a4
	}
	if aM < 0 {
		goto a5
	}
	aN = aM * cJ
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cJ
	aN = -1
	goto v
a5:
	if uint32(cI) < 2 {
		goto x
	}
	cN = -2147483648
	if aM == cN {
		aN = cN
		goto v
	}
	goto x
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+84)))
	cR = fg & 16777216
	if cR != 0 {
		S = h
		goto ae
	}
	cS = Fn507(m, h)
	a = m.M
	if cS != 0 {
		S = cS
		goto ae
	}
	aS = -1
	goto aa
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if 15 < uint32(aP) {
		goto a6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S+12)))
	aR = fh * (1 - aP&3)
y:
	if cR != 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c2
	if c2 != 0 {
		goto z
	}
	Fn2144(m, S)
	a = m.M
z:
	aS = aR
	goto aa
a6:
	cT = 3
	cU = int32(uint32(aP) >> (uint(cT) % 32))
	cV = aP & cT
	cW = 1 - cV
	cX = cU<<2 + S
	fi = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	bh = fi
	bi = cX + 4
	cY = cU + -1
a7:
	if 4 <= uint32(bh) {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aQ = fj | bh<<30
	cZ = cY + -1
	if 0 < cZ {
		bh = aQ
		bi = bi + -4
		cY = cZ
		goto a7
	}
	if aQ < 0 {
		goto a8
	}
	aR = aQ * cW
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cW
	aR = -1
	goto y
a8:
	if uint32(cV) < 2 {
		goto A
	}
	c0 = -2147483648
	if aQ == c0 {
		aR = c0
		goto y
	}
	goto A
aZ:
	en = bw
	goto a0
a1:
	c3 = base.B2i32(w^2147483647 < aT)
	goto a2
L:
	if bl != 0 {
		goto aD
	}
	dl = as
	dm = aU
	dn = 0
	goto R
av:
	dh = 0
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	di = fr + 88
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	if aV == dh {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto B
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dk
	if dk != 0 {
		goto B
	}
	Fn2144(m, aV)
	a = m.M
B:
	goto L
aB:
	aj = Fn1648(m, q)
	a = m.M
	if aj == 0 {
		y = 0
		A = i
		B = c
		z = j
		N = g
		goto c
	}
	aW = Fn531(m, c, aj)
	a = m.M
	if aW == 0 {
		y = aj
		A = i
		B = c
		z = j
		N = g
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto af
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto af
	}
	Fn2144(m, c)
	a = m.M
af:
	bn = 0
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		T = aW
		ak = bn
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		T = aW
		ak = bn
		goto o
	}
	Fn2144(m, aj)
	a = m.M
	T = aW
	ak = bn
	goto o
aC:
	if g != 0 {
		goto az
	}
	n = i
	U = T
	V = ak
	W = bo
	o = j
	aX = g
	goto N
P:
	J = n
	x = U
	X = V
	Y = W
	K = o
	L = aX
	Z = 0
	goto h
ag:
	dJ = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = fL + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ
	if a2 == dJ {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM
	if dM != 0 {
		goto C
	}
	Fn2144(m, a2)
	a = m.M
C:
	goto P
O:
	if at != 20182860 {
		goto ah
	}
	if aY == 20189268 {
		goto a9
	}
	if aY != 20150792 {
		goto ah
	}
a9:
	eo = *(*float64)(unsafe.Add(a, uint32(n+8)))
	fv = m.G0
	aZ = fv - 16
	m.G0 = aZ
	if o != 0 {
		goto ba
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	am = float64(-1)
k:
	m.G0 = aZ + 16
	if base.F64_ne(am, float64(-1)) != 0 {
		ao = am
		ap = eo
		goto j
	}
	dx = 0
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*int32)(unsafe.Add(a, uint32(fB+88)))
	if dy == dx {
		dz = dx
		goto bb
	}
	fC = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	dz = fC
bb:
	if dz != 0 {
		goto ag
	}
	ao = float64(-1)
	ap = eo
	goto j
ah:
	dA = 0
	if aY != 20182860 {
		J = n
		x = U
		X = V
		Y = W
		K = o
		L = aX
		Z = dA
		goto h
	}
	if at == 20189268 {
		goto bc
	}
	if at != 20150792 {
		J = n
		x = U
		X = V
		Y = W
		K = o
		L = aX
		Z = dA
		goto h
	}
bc:
	ep = *(*float64)(unsafe.Add(a, uint32(o+8)))
	fD = m.G0
	a0 = fD - 16
	m.G0 = a0
	if n != 0 {
		goto bd
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	an = float64(-1)
l:
	m.G0 = a0 + 16
	if base.F64_ne(an, float64(-1)) != 0 {
		ao = ep
		ap = an
		goto j
	}
	dC = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*int32)(unsafe.Add(a, uint32(fJ+88)))
	if dD == dC {
		dE = dC
		goto be
	}
	fK = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	dE = fK
be:
	if dE != 0 {
		goto ag
	}
	ao = ep
	ap = float64(-1)
	goto j
ba:
	fw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+87))))
	if fx&1 == 0 {
		fy = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, fy, 16951298)
		a = m.M
		am = float64(-1)
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if !(15 < uint32(dw)) {
		fz = *(*int32)(unsafe.Add(a, uint32(o+12)))
		am = base.F64_convert_i32_s(fz * (1 - dw&3))
		goto k
	}
	fS = Fn1695(m, o, aZ+8)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if !(ex < 1025) {
		fA = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fA, 16802109)
		a = m.M
		am = float64(-1)
		goto k
	}
	fT = Fn12583(m, fS, base.I32_wrap_i64(ex))
	a = m.M
	am = fT
	goto k
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+87))))
	if fF&1 == 0 {
		fG = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, fG, 16951298)
		a = m.M
		an = float64(-1)
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if !(15 < uint32(dB)) {
		fH = *(*int32)(unsafe.Add(a, uint32(n+12)))
		an = base.F64_convert_i32_s(fH * (1 - dB&3))
		goto l
	}
	fU = Fn1695(m, n, a0+8)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if !(ey < 1025) {
		fI = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fI, 16802109)
		a = m.M
		an = float64(-1)
		goto l
	}
	fV = Fn12583(m, fU, base.I32_wrap_i64(ey))
	a = m.M
	an = fV
	goto l
ay:
	bz = base.F64_add(p, s)
	ev = base.F64_sub(bz, p)
	fM = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[23]))
	br = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[56])))
	if br == fM {
		goto bf
	}
	fN = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[56]))) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[57]))) = fO + -1
	au = br
ai:
	Fn2197(m, au)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(au+8))) = base.F64_add(bz, base.F64_add(C, base.F64_add(base.F64_sub(s, ev), base.F64_sub(p, base.F64_sub(bz, ev)))))
	aa = au
bg:
	if aa == 0 {
		y = 0
		A = J
		B = x
		z = K
		N = L
		goto c
	}
	av = Fn531(m, x, aa)
	a = m.M
	if av == 0 {
		y = aa
		A = J
		B = x
		z = K
		N = L
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto aj
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto aj
	}
	Fn2144(m, x)
	a = m.M
aj:
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dR {
		goto ak
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dS
	if dS != 0 {
		goto ak
	}
	Fn2144(m, aa)
	a = m.M
	if Z != 0 {
		af = av
		goto f
	}
	bA = float64(0)
	E = av
	F = J
	ag = bA
	ah = bA
	ai = bA
	ab = X
	ac = 0
	ad = Y
	G = K
	ae = L
	goto g
bf:
	a4 = Fn2372(m, 16)
	a = m.M
	if a4 == 0 {
		fP = Fn4137(m)
		a = m.M
		aa = fP
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = 20182860
	dO = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dO {
		au = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dO + 1
	au = a4
	goto ai
ak:
	ew = float64(0)
	if Z != 0 {
		af = av
		goto f
	}
	E = av
	F = J
	ag = float64(0)
	ah = ew
	ai = ew
	ab = X
	ac = 0
	ad = Y
	G = K
	ae = L
	goto g
ax:
	a5 = Fn531(m, E, al)
	a = m.M
	if a5 == 0 {
		y = al
		A = F
		B = E
		z = G
		N = ae
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto al
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto al
	}
	Fn2144(m, E)
	a = m.M
al:
	if ae != 0 {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto D
	}
	Fn2144(m, F)
	a = m.M
D:
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto am
	}
	Fn2144(m, G)
	a = m.M
am:
	a6 = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		O = a6
		c = a5
		C = ag
		p = ah
		s = ai
		e = ab
		H = ac
		I = a6
		l = ad
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	if d0 != 0 {
		O = 0
		c = a5
		C = ag
		p = ah
		s = ai
		e = ab
		H = ac
		I = a6
		l = ad
		goto d
	}
	Fn2144(m, al)
	a = m.M
	O = 0
	c = a5
	C = ag
	p = ah
	s = ai
	e = ab
	H = ac
	I = a6
	l = ad
	goto d
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, ev, c, K, U, bE, bF, aY, V, aZ, bG, bH, O, bI, bJ, bK int32
	var bL, bM, v, q, ew, ae, a0, ex, ey, bN, ez, z, eA, b, y, P int32
	var af, bO, W, d, g, e, f, a1, A, w, ag, bP, bQ, bR, a2, bS int32
	var bT, bU, ah, bV, a3, bW, bX, eB, bY, bZ, b0, b1, x, ai, D, Q int32
	var b2, b3, eC, b4, eD, b5, eE, b6, eF, b7, eG, b8, eH, E, h, eI int32
	var aj, b9, eJ, eK, ca, eL, eM, cb, a4, cc, eN, cd, eO, eP, X, ce int32
	var eQ, cf, eR, cg, eS, ch, eT, ci, eU, cj, eV, a5, eW, ak, ck, eX int32
	var eY, cl, eZ, e0, cm, a6, cn, e1, co, e2, e3, al, cp, am, cq, cr int32
	var an, e4, e5, a7, cs, a8, a9, ct, cu, cv, ba, cw, e6, cx, bb, bc int32
	var e7, bd, cy, be, bf, cz, cA, cB, bg, cC, e8, cD, bh, bi, e9, cE int32
	var fa, cF, cG, cH, bj, cI, bk, bl, cJ, cK, cL, bm, cM, fb, cN, bn int32
	var bo, cO, cP, cQ, bp, cR, bq, br, cS, cT, cU, bs, cV, fc, cW, bt int32
	var bu, ao, ap, aq, fd, fe, ff, cX, cY, fg, cZ, bv, fh, c0, c1, fi int32
	var fj, c2, fk, ar, c3, as, c4, c5, at, fl, fm, c6, c7, c8, c9, fn int32
	var fo, fp, bw, da, db, dc, Y, fq, au, bx, fr, fs, dd, de, df, ft int32
	var dg, fu, dh, di, fv, dj, by, fw, Z, aa, dk, dl, fx, av, dm, fy int32
	var fz, dn, do, dp, fA, dq, fB, dr, bz, ds, dt, fC, aw, fD, du, fE int32
	var fF, dv, ax, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, ay int32
	var dw, bA, fS, dx, dy, fT, dz, dA, az, dB, dC, aA, fU, fV, dD, fW int32
	var dE, aB, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, aC, dF int32
	var aD, f9, ga, R, dG, gb, dH, bB, gc, bC, dI, dJ, ab, o, dK, aE int32
	var dL, dM, aF, gd, ge, dN, p, dO, gf, gg, gh, gi, dP, dQ, dR, dS int32
	var dT, dU, dV, gj, gk, ac, aG, dW, gl, gm, gn, L, gp, gq, gr, gs int32
	var gt, gu, gv, aH, dX, dY, B, dZ, d0, d1, aI, d2, d3, aJ, gw, gx int32
	var gy, gz, gA, N, d4, d5, aK, d6, d7, aL, gB, gC, d8, d9, aM, ea int32
	var eb, aN, gD, gE, ec, aO, ed, ee, aP, gF, gG, F, bD, G, H, I int32
	var J, S, C, gH, ef, aQ, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, aR, eg, gU, gV, ad, gW, eh, ei, aS, r, s, t, u, aT int32
	var ej, ek, aU, gX, gY, n, i, j, k, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aV int32
	var aW, T int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fh, fJ, fM, fQ, f0, f3, f7, gi, gu, gL, gO, gS
	aX = 0
	ev = m.G0
	c = ev - 176
	m.G0 = c
	K = Fn3052(m, 16921109)
	a = m.M
	if K == aX {
		v = aX
		goto e
	}
	U = Fn3052(m, 16920824)
	a = m.M
	if U != 0 {
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		v = aX
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	aY = 0
	if bF == aY {
		bM = aY
		goto L
	}
	v = aY
e:
	if v != 0 {
		goto ay
	}
	aV = 0
j:
	m.G0 = c + 176
	return aV
ay:
	q = 0
	ew = 0
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	if a0 == ew {
		goto az
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59]))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[60]))) = ey + -1
	z = a0
aA:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(z))) = aW
	*(*int32)(unsafe.Add(a, uint32(z+28))) = 127
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(z+32))) = uint8(eA)
	b = z
aB:
	if b == 0 {
		r = q
		s = q
		t = q
		u = q
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = l1 + 28
	af = l0 + 4
	bO = l0 + 12
	W = 0
	d = W
	g = W
	e = W
	f = W
	a1 = W
aC:
	A = a1
	w = a1
f:
	if A == y {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag < y {
		a2 = ag
		goto M
	}
	if y <= -1 {
		goto aD
	}
	a2 = y
M:
	bS = ag + A
	bT = 0
	if bT < bS {
		goto aE
	}
	bU = bT
aF:
	if A < 0 {
		goto aG
	}
	ah = A
aH:
	bV = a2 - ah
	if 1 <= bV {
		goto aI
	}
	x = -1
aJ:
	if x < 0 {
		goto k
	}
	ai = x + 1
	if ai == y {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = D & 32
	b2 = int32(uint32(D)>>2)&7 + -1
	switch b2 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	if Q == 0 {
		goto aM
	}
	if D&64 != 0 {
		goto aN
	}
	b7 = 28
aO:
	b8 = l1 + b7
aP:
	eH = *(*int32)(unsafe.Add(a, uint32(b8+ai<<2)))
	E = eH
N:
	h = x + 2
	switch base.I32_rotl(E+-58, int32(30)) {
	case 0:
		goto aQ
	default:
	case 8:
		goto O
	case 11:
		goto P
	case 16:
		goto aR
	}
aS:
	c6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if -1 < c6 {
		da = c6
		goto aT
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1801
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	c7 = *(*int32)(unsafe.Add(a, _consts[62]))
	if c7 != 0 {
		c9 = c7
		goto aU
	}
	c8 = 20540192
	*(*int32)(unsafe.Add(a, _consts[62])) = c8
	c9 = c8
aU:
	fn = Fn12530(m, c+171, 5, 16968912, c+96, c9)
	a = m.M
	if fn != 0 {
		goto aV
	}
	bw = 0
aW:
	*(*int32)(unsafe.Add(a, _consts[61])) = bw
	da = bw
aT:
	if da == 0 {
		A = h
		goto f
	}
	db = E + -67
	if 22 < uint32(db) {
		A = h
		goto f
	}
	if int32(1)<<(uint(db)%32)&4194329 == 0 {
		A = h
		goto f
	}
	dc = 0
	Y = Fn506(m, l2, dc)
	a = m.M
	if Y == dc {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	fq = m.G0
	au = fq - 16
	m.G0 = au
	bx = Fn1653(m, Y, au+12)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fr == 0 {
		goto aX
	}
	fs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fs, 16900847)
	a = m.M
aX:
	m.G0 = au + 16
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	if de != 0 {
		goto Q
	}
	Fn2144(m, Y)
	a = m.M
Q:
	if bx != -1 {
		goto aY
	}
	df = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*int32)(unsafe.Add(a, uint32(ft+88)))
	if dg == df {
		dh = df
		goto aZ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	dh = fu
aZ:
	if dh == 0 {
		goto R
	}
	r = d
	s = g
	t = e
	u = f
a:
	if b == 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ej {
		goto l
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ek
	if ek != 0 {
		goto l
	}
	Fn2144(m, aT)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, _consts[23]))
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60])))
	if gX != 0 {
		goto a0
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[59]))) = b
a1:
	n = q
	i = r
	j = s
	k = t
	l = u
b:
	if i == 0 {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eo
	if eo != 0 {
		goto n
	}
	Fn2144(m, l)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto o
	}
	Fn2144(m, k)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = es
	if es != 0 {
		goto p
	}
	Fn2144(m, j)
	a = m.M
p:
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		aV = n
		goto j
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		aV = n
		goto j
	}
	Fn2144(m, v)
	a = m.M
	aV = n
	goto j
L:
	Fn2144(m, K)
	a = m.M
	v = bM
	goto e
ax:
	V = Fn4396(m, K)
	a = m.M
	if V != 0 {
		goto a2
	}
	O = 0
q:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto T
	}
	Fn2144(m, U)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		v = O
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		v = O
		goto e
	}
	bM = O
	goto L
a2:
	aZ = Fn2167(m, V, U)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		O = aZ
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		O = aZ
		goto q
	}
	Fn2144(m, V)
	a = m.M
	O = aZ
	goto q
az:
	bN = Fn2362(m, 36)
	a = m.M
	if bN != 0 {
		z = bN
		goto aA
	}
	ez = Fn4137(m)
	a = m.M
	b = ez
	goto aB
a3:
	r = G
	s = H
	t = I
	u = J
	goto a
d:
	gH = m.G0
	ef = 16
	aQ = gH - ef
	m.G0 = aQ
	gI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+87))))
	if gJ&ef != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l1
	gK = *(*int32)(unsafe.Add(a, _consts[22]))
	gL = Fn4103(m, gK, 16973985, aQ)
	a = m.M
	aR = -1
r:
	m.G0 = aQ + 16
	if aR < 0 {
		r = G
		s = H
		t = I
		u = J
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eg != 20225472 {
		goto a5
	}
	gU = Fn3003(m, b, C)
	a = m.M
	aS = gU
s:
	if 0 <= aS {
		d = G
		g = H
		e = I
		f = J
		a1 = S
		goto aC
	}
	goto a3
U:
	G = d
	H = g
	I = bD
	J = f
	S = x + 3
	C = bD
	goto d
c:
	G = d
	H = F
	I = e
	J = f
	S = h
	C = F
	goto d
t:
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if o != 0 {
		goto a6
	}
	dK = 0
	if b == dK {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto u
	}
	Fn2144(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	gd = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	if gd != 0 {
		goto a7
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59]))) = b
a8:
	n = q
	i = d
	j = dK
	k = e
	l = f
	goto b
v:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gb = m.G0
	dH = 16
	bB = gb - dH
	m.G0 = bB
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	bC = Fn875(m, gc, dG, v, c)
	a = m.M
	m.G0 = bB + dH
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dI {
		n = bC
		i = d
		j = g
		k = e
		l = f
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dJ
	if dJ != 0 {
		n = bC
		i = d
		j = g
		k = e
		l = f
		goto b
	}
	Fn2144(m, R)
	a = m.M
	n = bC
	i = d
	j = g
	k = e
	l = f
	goto b
a9:
	ab = 0
	goto t
ba:
	r = d
	s = g
	t = e
	u = 0
	goto a
k:
	if w != 0 {
		goto bb
	}
	if b == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto w
	}
	Fn2144(m, az)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	fU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	if fU != 0 {
		goto bc
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59]))) = b
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dD {
		R = l1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dD + 1
	R = l1
	goto v
aD:
	bP = ag + y
	bQ = 0
	if bQ < bP {
		goto be
	}
	bR = bQ
bf:
	a2 = bR
	goto M
be:
	bR = bP
	goto bf
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bW = int32(uint32(a3)>>2) & 7
	if a3&32 == 0 {
		goto bg
	}
	if a3&64 != 0 {
		goto bh
	}
	bX = 28
bi:
	bY = l1 + bX
bj:
	bZ = -1
	b0 = Fn3112(m, bY+bW*ah, bW, bV, 37, 1)
	a = m.M
	if b0 == bZ {
		goto bk
	}
	b1 = b0 + ah
bl:
	x = b1
	goto aJ
aE:
	bU = bS
	goto aF
aG:
	ah = bU
	goto aH
bg:
	eB = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bY = eB
	goto bj
bh:
	bX = 20
	goto bi
bk:
	b1 = bZ
	goto bl
aL:
	if Q == 0 {
		goto bm
	}
	if D&64 != 0 {
		goto bn
	}
	b5 = 28
bo:
	b6 = l1 + b5
bp:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b6+ai<<1))))
	E = eF
	goto N
aK:
	if Q == 0 {
		goto bq
	}
	if D&64 != 0 {
		goto br
	}
	b3 = 28
bs:
	b4 = l1 + b3
bt:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b4+ai))))
	E = eD
	goto N
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(P)))
	b4 = eC
	goto bt
br:
	b3 = 20
	goto bs
bm:
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = eE
	goto bp
bn:
	b5 = 20
	goto bo
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	b8 = eG
	goto aP
aN:
	b7 = 20
	goto aO
P:
	if d == 0 {
		goto bu
	}
	G = d
	H = g
	I = e
	J = f
	S = h
	C = d
	goto d
O:
	if g != 0 {
		F = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 == 20477916 {
		goto bv
	}
	cs = 20477916
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+172)))
	if a8 != 0 {
		goto bw
	}
	a9 = a7
bx:
	if a9 != cs {
		goto by
	}
	bc = 1
X:
	if bc == 0 {
		goto Y
	}
bv:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e7 == 0 {
		goto Y
	}
	cE = 24
bz:
	fa = *(*int32)(unsafe.Add(a, uint32(l0+cE)))
	ab = fa
	goto t
aQ:
	if y <= h {
		goto Z
	}
	switch b2 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	if Q == 0 {
		goto bC
	}
	if D&64 != 0 {
		goto bD
	}
	ci = 28
bE:
	cj = l1 + ci
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(cj+h<<2)))
	a5 = eV
aa:
	if a5 != 122 {
		goto Z
	}
	if e != 0 {
		bD = e
		goto U
	}
	eW = m.G0
	ak = eW - 112
	m.G0 = ak
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ck == 20477916 {
		goto bG
	}
	eX = Fn2627(m, ck, 20477916)
	a = m.M
	if eX == 0 {
		goto ab
	}
bG:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eY == 0 {
		goto ab
	}
	cm = 24
bH:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+cm)))
	if a6 == 20198636 {
		goto x
	}
	if a6 != 0 {
		goto bI
	}
x:
	cn = 0
	e1 = Fn3049(m, cn, cn)
	a = m.M
	al = e1
ac:
	m.G0 = ak + 112
	if al != 0 {
		bD = al
		goto U
	}
	cp = 0
	if b == cp {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto y
	}
	Fn2144(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	e4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	if e4 != 0 {
		goto bJ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59]))) = b
bK:
	n = q
	i = d
	j = g
	k = cp
	l = f
	goto b
aR:
	if f != 0 {
		G = d
		H = g
		I = e
		J = f
		S = h
		C = f
		goto d
	}
	eI = m.G0
	aj = eI - 112
	m.G0 = aj
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b9 == 20477916 {
		goto bL
	}
	eJ = Fn2627(m, b9, 20477916)
	a = m.M
	if eJ == 0 {
		goto ae
	}
bL:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eK == 0 {
		goto ae
	}
	cb = 24
bM:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+cb)))
	if a4 == 20198636 {
		goto z
	}
	if a4 != 0 {
		goto bN
	}
z:
	cc = 0
	eN = Fn3049(m, cc, cc)
	a = m.M
	X = eN
af:
	m.G0 = aj + 112
	if X == 0 {
		goto ba
	}
	G = d
	H = g
	I = e
	J = X
	S = h
	C = X
	goto d
bN:
	cd = 0
	eO = Fn7031(m, aj, 17063712, a4, l3)
	a = m.M
	if eO < cd {
		X = cd
		goto af
	}
	eP = Fn3052(m, aj)
	a = m.M
	X = eP
	goto af
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ca == 20476700 {
		goto bO
	}
	eL = Fn2627(m, ca, 20476700)
	a = m.M
	if eL == 0 {
		goto z
	}
bO:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eM == 0 {
		goto z
	}
	cb = 20
	goto bM
Z:
	switch E + -90 {
	case 0:
		goto O
	default:
		goto aS
	case 12:
		goto P
	}
bB:
	if Q == 0 {
		goto bP
	}
	if D&64 != 0 {
		goto bQ
	}
	cg = 28
bR:
	ch = l1 + cg
bS:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(ch+h<<1))))
	a5 = eT
	goto aa
bA:
	if Q == 0 {
		goto bT
	}
	if D&64 != 0 {
		goto bU
	}
	ce = 28
bV:
	cf = l1 + ce
bW:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cf+h))))
	a5 = eR
	goto aa
bT:
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	cf = eQ
	goto bW
bU:
	ce = 20
	goto bV
bP:
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	ch = eS
	goto bS
bQ:
	cg = 20
	goto bR
bC:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = eU
	goto bF
bD:
	ci = 20
	goto bE
bI:
	co = 0
	e2 = Fn7031(m, ak, 16999354, a6, l3)
	a = m.M
	if e2 < co {
		al = co
		goto ac
	}
	e3 = Fn3052(m, ak)
	a = m.M
	al = e3
	goto ac
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cl == 20476700 {
		goto bX
	}
	eZ = Fn2627(m, cl, 20476700)
	a = m.M
	if eZ == 0 {
		goto x
	}
bX:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if e0 == 0 {
		goto x
	}
	cm = 20
	goto bH
ad:
	goto bK
bJ:
	Fn2365(m, b)
	a = m.M
	goto ad
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if bd == 20476700 {
		goto ag
	}
	cy = 20476700
	be = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	if be != 0 {
		goto bY
	}
	bf = bd
bZ:
	if bf != cy {
		goto b0
	}
	bi = 1
ah:
	if bi != 0 {
		goto ag
	}
	ab = 0
	goto t
A:
	bc = bb
	goto X
bw:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if cv < 1 {
		bb = cu
		goto A
	}
	ba = a8 + 16
	cw = cv
b1:
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if e6 == cs {
		goto b2
	}
	cx = cw + -1
	if cx == 0 {
		bb = cu
		goto A
	}
	ba = ba + 4
	cw = cx
	goto b1
b3:
	bb = 0
	goto A
by:
	ct = *(*int32)(unsafe.Add(a, uint32(a9+128)))
	if ct != 0 {
		a9 = ct
		goto bx
	}
	goto b3
b2:
	bc = 1
	goto X
ag:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e9 == 0 {
		goto a9
	}
	cE = 20
	goto bz
B:
	bi = bh
	goto ah
bY:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if cB < 1 {
		bh = cA
		goto B
	}
	bg = be + 16
	cC = cB
b4:
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if e8 == cy {
		goto b5
	}
	cD = cC + -1
	if cD == 0 {
		bh = cA
		goto B
	}
	bg = bg + 4
	cC = cD
	goto b4
b6:
	bh = 0
	goto B
b0:
	cz = *(*int32)(unsafe.Add(a, uint32(bf+128)))
	if cz != 0 {
		bf = cz
		goto bZ
	}
	goto b6
b5:
	bi = 1
	goto ah
bu:
	cF = 18
	cG = 17
	cH = 16
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if bj == 20476700 {
		ao = cF
		ap = cG
		aq = cH
		goto h
	}
	cI = 20476700
	bk = *(*int32)(unsafe.Add(a, uint32(bj+172)))
	if bk != 0 {
		goto b7
	}
	bl = bj
b8:
	if bl != cI {
		goto b9
	}
	bo = 1
ai:
	if bo != 0 {
		ao = cF
		ap = cG
		aq = cH
		goto h
	}
	cO = 22
	cP = 21
	cQ = 20
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if bp == 20477916 {
		ao = cO
		ap = cP
		aq = cQ
		goto h
	}
	cR = 20477916
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	if bq != 0 {
		goto ca
	}
	br = bp
cb:
	if br != cR {
		goto cc
	}
	bu = 1
aj:
	if bu != 0 {
		ao = cO
		ap = cP
		aq = cQ
		goto h
	}
	cX = 0
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cX
	cY = c + 80
	fg = m.G0
	cZ = 16
	bv = fg - cZ
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cY
	fh = Fn12663(m, c+96, 16956322, cY)
	a = m.M
	m.G0 = bv + cZ
	c0 = c + 96
	c1 = Fn12685(m, c0)
	a = m.M
	if -1 < c1 {
		goto ce
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fj, 16900328)
	a = m.M
	ar = fi
cf:
	if ar == 0 {
		goto cg
	}
	G = ar
	H = g
	I = e
	J = f
	S = h
	C = ar
	goto d
h:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aq))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ao))))
	cX = fd<<8 | fe<<16 | ff
	goto cd
C:
	bo = bn
	goto ai
b7:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if cL < 1 {
		bn = cK
		goto C
	}
	bm = bk + 16
	cM = cL
ch:
	fb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fb == cI {
		goto ci
	}
	cN = cM + -1
	if cN == 0 {
		bn = cK
		goto C
	}
	bm = bm + 4
	cM = cN
	goto ch
cj:
	bn = 0
	goto C
b9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bl+128)))
	if cJ != 0 {
		bl = cJ
		goto b8
	}
	goto cj
ci:
	bo = 1
	goto ai
D:
	bu = bt
	goto aj
ca:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if cU < 1 {
		bt = cT
		goto D
	}
	bs = bq + 16
	cV = cU
ck:
	fc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fc == cR {
		goto cl
	}
	cW = cV + -1
	if cW == 0 {
		bt = cT
		goto D
	}
	bs = bs + 4
	cV = cW
	goto ck
cm:
	bt = 0
	goto D
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(br+128)))
	if cS != 0 {
		br = cS
		goto cb
	}
	goto cm
cl:
	bu = 1
	goto aj
cg:
	c3 = 0
	if b == c3 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c5
	if c5 != 0 {
		goto E
	}
	Fn2144(m, as)
	a = m.M
E:
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	fl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[60])))
	if fl != 0 {
		goto cn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59]))) = b
co:
	n = q
	i = c3
	j = g
	k = e
	l = f
	goto b
ce:
	c2 = 0
	fk = Fn3050(m, c0, c1, 1, c2, c2)
	a = m.M
	ar = fk
	goto cf
ak:
	goto co
cn:
	Fn2365(m, b)
	a = m.M
	goto ak
aV:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+171))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c+175))))
	bw = base.B2i32(fo^960049200|fp != 0)
	goto aW
R:
	if E != 71 {
		bz = bx
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16988936
	di = c + 32
	fv = m.G0
	dj = 16
	by = fv - dj
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = di
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Fn868(m, fw, v, 16984599, di)
	a = m.M
	m.G0 = by + dj
	if Z == 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	aa = Fn561(m, Z)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dl
	if dl != 0 {
		goto am
	}
	Fn2144(m, Z)
	a = m.M
am:
	if aa == 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	fx = m.G0
	av = fx - 16
	m.G0 = av
	dm = Fn1653(m, aa, av+12)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fy == 0 {
		goto cp
	}
	fz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fz, 16900847)
	a = m.M
cp:
	m.G0 = av + 16
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto an
	}
	Fn2144(m, aa)
	a = m.M
an:
	if dm != -1 {
		bz = dm
		goto al
	}
	dp = 0
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*int32)(unsafe.Add(a, uint32(fA+88)))
	if dq == dp {
		dr = dp
		goto cq
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	dr = fB
cq:
	if dr != 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	bz = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if E == 70 {
		goto cr
	}
	ds = 16945743
cs:
	dt = 16
	fC = m.G0
	aw = fC - dt
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c + dt
	fD = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	du = Fn12661(m, c+96, 18, ds, fD)
	a = m.M
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+113))) = uint8(fE)
	m.G0 = aw + 16
	fF = m.G0
	dv = 16
	ax = fF - dv
	m.G0 = ax
	fG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if fH&dv != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = l1
	fI = *(*int32)(unsafe.Add(a, _consts[22]))
	fJ = Fn4103(m, fI, 16973985, ax)
	a = m.M
	ay = -1
F:
	m.G0 = ax + 16
	if ay <= -1 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	dw = c + 96
	if E == 67 {
		goto cu
	}
	bA = du
cv:
	if -1 < bA {
		dx = bA
		goto cw
	}
	fS = Fn12685(m, dw)
	a = m.M
	dx = fS
cw:
	dy = b + 20
	fT = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = 0
	dA = Fn3124(m, b, dw, dx, 1, dz, dz)
	a = m.M
	if -1 < dA {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fT
cx:
	if 0 <= dA {
		A = h
		w = h
		goto f
	}
	r = d
	s = g
	t = e
	u = f
	goto a
aY:
	if 999 < bx {
		A = h
		goto f
	}
	goto R
cr:
	ds = 16956753
	goto cs
ct:
	if w < 0 {
		goto cy
	}
	if w <= x {
		goto cz
	}
cy:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	fM = Fn4103(m, fL, 16791655, fK)
	a = m.M
	ay = -1
	goto F
cz:
	fN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(x <= fN) {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[9]))
		fQ = Fn4103(m, fP, 16792670, fO)
		a = m.M
		ay = -1
		goto F
	}
	fR = Fn3007(m, b, l1, w, x)
	a = m.M
	ay = fR
	goto F
cu:
	bA = du + -2
	goto cv
bb:
	fW = m.G0
	dE = 16
	aB = fW - dE
	m.G0 = aB
	fX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+87))))
	if fY&dE != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	fZ = *(*int32)(unsafe.Add(a, _consts[22]))
	f0 = Fn4103(m, fZ, 16973985, aB)
	a = m.M
	aC = -1
G:
	m.G0 = aB + 16
	if aC < 0 {
		r = d
		s = g
		t = e
		u = f
		goto a
	}
	dF = Fn3011(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[60])))
	if f9 != 0 {
		goto cB
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59]))) = b
cC:
	if dF != 0 {
		R = dF
		goto v
	}
	n = 0
	i = d
	j = g
	k = e
	l = f
	goto b
W:
	goto bd
bc:
	Fn2365(m, b)
	a = m.M
	goto W
cA:
	if w < 0 {
		goto cD
	}
	if w <= y {
		goto cE
	}
cD:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[9]))
	f3 = Fn4103(m, f2, 16791655, f1)
	a = m.M
	aC = -1
	goto G
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(y <= f4) {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[9]))
		f7 = Fn4103(m, f6, 16792670, f5)
		a = m.M
		aC = -1
		goto G
	}
	f8 = Fn3007(m, b, l1, w, y)
	a = m.M
	aC = f8
	goto G
cB:
	Fn2365(m, b)
	a = m.M
	goto cC
a6:
	if ab == 20198636 {
		F = o
		goto c
	}
	if ab == 0 {
		F = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab
	dN = 0
	p = Fn873(m, 20301384, c+96, -2147483646, dN)
	a = m.M
	if p == dN {
		goto ao
	}
	if p == 20198636 {
		goto ao
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if gf&16 != 0 {
		goto ap
	}
	gg = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gg
	gh = *(*int32)(unsafe.Add(a, _consts[22]))
	gi = Fn4103(m, gh, 17046189, c+64)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		N = o
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		N = o
		goto i
	}
	Fn2144(m, p)
	a = m.M
	N = o
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if d4 <= 1073741823 {
		goto cF
	}
	d5 = 0
	if b == d5 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d6 {
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d7
	if d7 != 0 {
		goto H
	}
	Fn2144(m, aK)
	a = m.M
H:
	aL = *(*int32)(unsafe.Add(a, _consts[23]))
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[60])))
	if gB != 0 {
		goto cG
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gC
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59]))) = b
cH:
	n = q
	i = d
	j = d5
	k = e
	l = f
	goto b
V:
	goto a8
a7:
	Fn2365(m, b)
	a = m.M
	goto V
ap:
	if p != 20198636 {
		goto cI
	}
	dR = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < dR {
		F = o
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, _consts[43])) = dS
	if dS != 0 {
		F = o
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
	F = o
	goto c
ao:
	if p == 0 {
		N = o
		goto i
	}
	goto ap
cI:
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto ar
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto ar
	}
	Fn2144(m, o)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 17051452
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 17051453
	dV = c + 48
	gj = 0
	gk = m.G0
	ac = gk - 16
	m.G0 = ac
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if p == gj {
		goto cJ
	}
	L = Fn2166(m, p, 16936858)
	a = m.M
	if L != 0 {
		goto cK
	}
	B = 0
g:
	m.G0 = ac + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto as
	}
	Fn2144(m, p)
	a = m.M
as:
	if B != 0 {
		goto cL
	}
	d1 = 0
	if b == d1 {
		goto at
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto I
	}
	Fn2144(m, aI)
	a = m.M
I:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60])))
	if gw != 0 {
		goto cM
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59]))) = b
cN:
	n = q
	i = d
	j = d1
	k = e
	l = f
	goto b
cJ:
	dW = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if dW == 0 {
		goto cO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	if gl != 0 {
		B = 0
		goto g
	}
cO:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aG, gn, 16920368)
	a = m.M
	B = gm
	goto g
cK:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dV
	gp = Fn2184(m, L)
	a = m.M
	if gp != 0 {
		goto cP
	}
	gq = *(*int32)(unsafe.Add(a, uint32(L+4)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = gr
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[22]))
	gu = Fn4108(m, aG, gt, 16927714, ac)
	a = m.M
	aH = gs
cQ:
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		B = aH
		goto g
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		B = aH
		goto g
	}
	Fn2144(m, L)
	a = m.M
	B = aH
	goto g
cP:
	gv = Fn868(m, aG, L, 16809665, dV)
	a = m.M
	aH = gv
	goto cQ
cL:
	gy = *(*int32)(unsafe.Add(a, uint32(B+4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy+87))))
	if gz&16 != 0 {
		F = B
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, gA, 16902579)
	a = m.M
	N = B
	goto i
at:
	goto cN
cM:
	Fn2365(m, b)
	a = m.M
	goto at
cF:
	d8 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 == 0 {
		goto cR
	}
	d9 = 0
	if b == d9 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto J
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto J
	}
	Fn2144(m, aM)
	a = m.M
J:
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60])))
	if gD != 0 {
		goto cS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59]))) = b
cT:
	n = q
	i = d
	j = d9
	k = e
	l = f
	goto b
aq:
	goto cH
cG:
	Fn2365(m, b)
	a = m.M
	goto aq
cR:
	Fn2144(m, N)
	a = m.M
	ec = 0
	if b == ec {
		goto av
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto K
	}
	Fn2144(m, aO)
	a = m.M
K:
	aP = *(*int32)(unsafe.Add(a, _consts[23]))
	gF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[60])))
	if gF != 0 {
		goto cU
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[60]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59]))) = b
cV:
	n = q
	i = d
	j = ec
	k = e
	l = f
	goto b
au:
	goto cT
cS:
	Fn2365(m, b)
	a = m.M
	goto au
av:
	goto cV
cU:
	Fn2365(m, b)
	a = m.M
	goto av
a4:
	if w < 0 {
		goto cW
	}
	if w <= x {
		goto cX
	}
cW:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[9]))
	gO = Fn4103(m, gN, 16791655, gM)
	a = m.M
	aR = -1
	goto r
cX:
	gP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(x <= gP) {
		gQ = 0
		gR = *(*int32)(unsafe.Add(a, _consts[9]))
		gS = Fn4103(m, gR, 16792670, gQ)
		a = m.M
		aR = -1
		goto r
	}
	gT = Fn3007(m, b, l1, w, x)
	a = m.M
	aR = gT
	goto r
a5:
	if eg == 20189268 {
		gV = Fn1684(m, b, C, 10, 0)
		a = m.M
		aS = gV
		goto s
	}
	ad = Fn2152(m, C)
	a = m.M
	if ad == 0 {
		aS = -1
		goto s
	}
	gW = Fn3003(m, b, ad)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei
	if ei != 0 {
		goto aw
	}
	Fn2144(m, ad)
	a = m.M
aw:
	aS = gW
	goto s
S:
	goto a1
a0:
	Fn2365(m, b)
	a = m.M
	goto S
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ek, B, el, em, en, a0, bU, bV, bW, bX, bY, eo, ep, q, aw, bZ int32
	var eq, er, es, b0, et, Y, eu, b1, a1, ax, ev, b2, ew, b3, a2, ay int32
	var ex, b4, az, ey, b5, z, g, b6, ez, eA, a3, eB, eC, b7, b8, Z int32
	var a4, A, b9, ca, cb, cc, cd, N, ce, a5, cf, cg, ch, a6, aa, aA int32
	var aB, aC, O, eD, eE, eF, n, eG, ci, cj, eH, eI, a7, eJ, eK, eL int32
	var eM, o, a8, a9, ck, eN, ab, eO, eP, cl, cm, eQ, cn, co, cp, cq int32
	var cr, eR, cs, e, aD, ba, ct, H, ac, bb, cu, eS, cv, eT, cw, eU int32
	var cx, eV, cy, eW, cz, eX, bc, ad, aE, eY, bd, eZ, e0, cA, ae, aF int32
	var e1, cB, cC, cD, cE, cF, P, cG, cH, e2, cI, cJ, cK, e3, cL, e4 int32
	var aG, I, cM, cN, cO, e5, cP, d, i, aH, cQ, cR, e6, c, J, cS int32
	var cT, Q, R, j, cU, e7, af, cV, cW, ag, e8, ah, cX, cY, ai, e9 int32
	var aj, cZ, c0, c1, ak, fa, c2, C, r, s, fb, aI, be, fc, c3, c4 int32
	var c5, bf, bg, aJ, S, T, aK, c6, fd, c7, c8, c9, fe, al, da, db int32
	var am, ff, an, dc, dd, ao, fg, ap, de, df, dg, aq, fh, dh, D, t int32
	var u, fi, aL, bh, fj, di, dj, dk, bi, bj, aM, U, V, aN, dl, fk int32
	var dm, dn, do, dp, bk, bl, bm, dq, bn, bo, aO, dr, aP, bp, bq, ds int32
	var dt, du, aQ, dv, fl, fm, aR, aS, dw, W, ar, br, dx, dy, bs, fn int32
	var fo, bt, dz, dA, bu, fp, fq, aT, dB, fr, dC, fs, E, bv, bw, ft int32
	var fu, fv, bx, as, K, dD, fw, y, f, dE, aU, l, h, p, by, dF int32
	var bz, aV, dG, dH, dI, bA, dJ, bB, dK, dL, bC, bD, bE, dM, dN, dO int32
	var dP, bF, dQ, bG, bH, dR, dS, bI, bJ, bK, dT, dU, dV, dW, bL, L int32
	var b, k, aW, fx, dX, fy, dY, bM, bN, aX, fz, dZ, d0, d1, bO, aY int32
	var fA, d2, d3, d4, bP, aZ, fB, d5, d6, d7, d8, d9, fC, fD, ea, eb int32
	var ec, bQ, at, ed, au, ee, fE, bR, fF, bS, X, ef, eg, fG, eh, fH int32
	var fI, fJ, fK, bT, F, fL, v, w, x, fM, fN, fO, av, ei, ej, G int32
	_, _, _, _, _ = eC, fz, fA, fB, fO
	ek = m.G0
	B = ek - 32
	m.G0 = B
	el = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if el != 0 {
		goto M
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, en, 16952359)
	a = m.M
	G = em
f:
	m.G0 = B + 32
	return G
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0 != 20198636 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bU {
		g = l1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bU + 1
	g = l1
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if ez&16 != 0 {
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	a3 = 0
	eB = *(*int32)(unsafe.Add(a, _consts[22]))
	eC = Fn4103(m, eB, 17043143, B)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		G = a3
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		G = a3
		goto f
	}
	Fn2144(m, g)
	a = m.M
	G = a3
	goto f
N:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l1
	if l2 != 0 {
		goto P
	}
	bW = 20150632
Q:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bW
	bX = 16
	bY = B + bX
	eo = 0
	ep = m.G0
	q = ep - bX
	m.G0 = q
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 == eo {
		goto R
	}
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a0 | b0
	et = Fn2179(m, aw, q+12, 20287728, q+8)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if -1 < et {
		goto S
	}
	if Y&1 != 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	b1 = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto v
	}
	Fn2144(m, Y)
	a = m.M
v:
	a1 = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ax&1 != 0 {
		z = a1
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		z = a1
		goto g
	}
	Fn2144(m, ax)
	a = m.M
	z = a1
g:
	m.G0 = q + 16
	if z == 0 {
		G = bV
		goto f
	}
	g = z
	goto u
P:
	bW = 20150616
	goto Q
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if bZ == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if eq != 0 {
		z = 0
		goto g
	}
T:
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aw, es, 16920368)
	a = m.M
	z = er
	goto g
S:
	ew = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bY
	b3 = -2
	a2 = Fn875(m, aw, ew&b3, Y&b3, bY)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ay&1 != 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b4
	if b4 != 0 {
		goto w
	}
	Fn2144(m, ay)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if az&1 != 0 {
		z = a2
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	b5 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		z = a2
		goto g
	}
	Fn2144(m, az)
	a = m.M
	z = a2
	goto g
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if a4&1 != 0 {
		goto U
	}
	e = g
	aD = a4
	ba = Z
V:
	if l2 == 0 {
		goto W
	}
	d = e
	i = aD
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cQ = aH & 32
	if cQ == 0 {
		goto X
	}
	if aH&64 != 0 {
		goto Y
	}
	cR = 28
Z:
	c = d + cR
aa:
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J == 0 {
		G = d
		goto f
	}
	cS = 2
	cT = 7
	Q = int32(uint32(aH)>>(uint(cS)%32)) & cT
	R = int32(uint32(i)>>(uint(cS)%32)) & cT
	switch R {
	case 0, 2:
		goto ab
	default:
	}
ac:
	if i&2 != 0 {
		goto ad
	}
	if R != 7 {
		goto ae
	}
	v = d
	w = i
	x = 7
a:
	fM = x<<2 | w
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(fM)
	G = v
	goto f
m:
	G = 0
	goto f
o:
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto m
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto m
	}
	Fn2144(m, av)
	a = m.M
	goto m
U:
	if l2 != 0 {
		goto af
	}
	if !(1 <= Z) {
		d = g
		i = a4
		goto l
	}
af:
	A = Z + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if b9&64 != 0 {
		N = 127
		goto ag
	}
	ca = 2
	cb = int32(uint32(b9)>>(uint(ca)%32)) & 7
	if cb == ca {
		goto ah
	}
	cc = 1114111
ai:
	if cb == 1 {
		goto aj
	}
	cd = cc
ak:
	N = cd
ag:
	if A != 0 {
		goto al
	}
	o = 20275416
c:
	if o != 0 {
		goto am
	}
	av = g
	goto o
ah:
	cc = 65535
	goto ai
aj:
	cd = 255
	goto ak
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	a9 = int32(uint32(a8)>>2) & 7
	if a8&32 == 0 {
		goto an
	}
	if a8&64 != 0 {
		goto ao
	}
	ck = 28
ap:
	ab = o + ck
aq:
	switch a9 + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 13
x:
	cl = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if cl&32 == 0 {
		goto at
	}
	if cl&64 != 0 {
		goto au
	}
	cm = 28
av:
	cn = g + cm
aw:
	co = a9 * Z
	if co == 0 {
		goto ax
	}
	base.MemoryCopy(m, ab+a9, cn, co)
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
y:
	cr = l0 + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = eR & -2
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cs)
	e = o
	aD = cs
	ba = A
	goto V
al:
	if 128 <= uint32(N) {
		goto ay
	}
	ce = 1
	aa = 20
	aA = ce
	aB = 0
	aC = 64
	O = ce
p:
	if -1 < A {
		goto az
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eE, 16786371)
	a = m.M
	o = eD
	goto c
aA:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eM, 16786321)
	a = m.M
	o = eL
	goto c
ay:
	a5 = 28
	if !(256 <= uint32(N)) {
		cf = 1
		cg = 0
		aa = a5
		aA = cf
		aB = cg
		aC = cg
		O = cf
		goto p
	}
	if !(65536 <= uint32(N)) {
		ch = 0
		aa = a5
		aA = ch
		aB = 1
		aC = ch
		O = 2
		goto p
	}
	if 1114112 <= uint32(N) {
		goto aA
	}
	a6 = 0
	aa = a5
	aA = a6
	aB = a6
	aC = a6
	O = 4
	goto p
az:
	if !(uint32(A) < uint32(int32(uint32(aa^2147483647)>>(uint(base.I32_ctz(O))%32)))) {
		eF = Fn4137(m)
		a = m.M
		o = eF
		goto c
	}
	n = Fn2372(m, aa+O*(Z+2))
	a = m.M
	if n == 0 {
		eG = Fn4137(m)
		a = m.M
		o = eG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20225472
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ci {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ci + 1
aB:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = A
	cj = n + 16
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eH&-256 | O<<2 | aC | 32
	if !(127 < uint32(N)) {
		eI = 0
		*(*uint8)(unsafe.Add(a, uint32(n+20+A))) = uint8(eI)
		o = n
		goto c
	}
	a7 = n + 28
	if aA != 0 {
		eJ = 0
		*(*uint8)(unsafe.Add(a, uint32(a7+A))) = uint8(eJ)
		*(*int64)(unsafe.Add(a, uint32(n+20))) = 0
		o = n
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(n+20))) = 0
	if aB != 0 {
		eK = 0
		*(*uint16)(unsafe.Add(a, uint32(a7+A<<1))) = uint16(eK)
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a7+A<<2))) = 0
	o = n
	goto c
an:
	eN = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ab = eN
	goto aq
ao:
	ck = 20
	goto ap
as:
	eP = 13
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(eP)
	goto x
ar:
	eO = 13
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(eO)
	goto x
at:
	eQ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	cn = eQ
	goto aw
au:
	cm = 20
	goto av
W:
	if !(1 <= ba) {
		d = e
		i = aD
		goto l
	}
	ct = -1
	H = ba + ct
	ac = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bb = ac & 32
	switch int32(uint32(ac)>>2)&7 + ct {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	if bb == 0 {
		goto aE
	}
	if ac&64 != 0 {
		goto aF
	}
	cy = 28
aG:
	cz = e + cy
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(cz+H<<2)))
	bc = eX
z:
	if bc == 13 {
		goto aI
	}
	d = e
	i = aD
	goto l
aD:
	if bb == 0 {
		goto aJ
	}
	if ac&64 != 0 {
		goto aK
	}
	cw = 28
aL:
	cx = e + cw
aM:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(cx+H<<1))))
	bc = eV
	goto z
aC:
	if bb == 0 {
		goto aN
	}
	if ac&64 != 0 {
		goto aO
	}
	cu = 28
aP:
	cv = e + cu
aQ:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cv+H))))
	bc = eT
	goto z
aN:
	eS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cv = eS
	goto aQ
aO:
	cu = 20
	goto aP
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cx = eU
	goto aM
aK:
	cw = 20
	goto aL
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cz = eW
	goto aH
aF:
	cy = 20
	goto aG
aI:
	ad = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if H < aE {
		goto aR
	}
	eY = Fn3182(m, e)
	a = m.M
	I = eY
i:
	if I == 0 {
		av = e
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto A
	}
	Fn2144(m, e)
	a = m.M
A:
	cO = l0 + 16
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cP = e5 | 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(cP)
	d = I
	i = cP
	goto l
aR:
	if H < aE {
		goto aS
	}
	bd = aE
aT:
	if !(-1 < bd) {
		eZ = 0
		e0 = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4116(m, e0, 16929449)
		a = m.M
		I = eZ
		goto i
	}
	cA = 20275416
	if H < ad {
		aG = cA
		goto n
	}
	if aE <= ad {
		aG = cA
		goto n
	}
	ae = bd - ad
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aF&64 == 0 {
		goto aU
	}
	if aF&32 == 0 {
		goto aV
	}
	cB = e + 20
aW:
	cC = cB + ad
	if ae != 1 {
		goto aX
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	cE = cD & 255
	if cD < 0 {
		goto aY
	}
	cF = cE*24 + 20302276
aZ:
	I = cF
	goto i
aS:
	bd = H
	goto aT
n:
	I = aG
	goto i
aU:
	cJ = e + 28
	cK = int32(uint32(aF)>>2) & 7
	if aF&32 != 0 {
		cL = cJ
		goto a0
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = e3
a0:
	e4 = Fn3056(m, cK, cL+cK*ad, ae)
	a = m.M
	aG = e4
	goto n
aV:
	e1 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cB = e1
	goto aW
aX:
	P = Fn3042(m, ae, 127)
	a = m.M
	if P != 0 {
		goto a1
	}
	I = 0
	goto i
aY:
	cF = cE<<5 + 20301252
	goto aZ
a1:
	cG = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if cG&32 == 0 {
		goto a2
	}
	if cG&64 != 0 {
		goto a3
	}
	cH = 28
a4:
	cI = P + cH
a5:
	if ae == 0 {
		aG = P
		goto n
	}
	base.MemoryCopy(m, cI, cC, ae)
	I = P
	goto i
a2:
	e2 = *(*int32)(unsafe.Add(a, uint32(P+28)))
	cI = e2
	goto a5
a3:
	cH = 20
	goto a4
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c = e6
	goto aa
Y:
	cR = 20
	goto Z
a6:
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = Fn1132(m, fN)
	a = m.M
	av = d
	goto o
ab:
	j = J * Q
	cU = 0
	if c&3 == cU {
		goto B
	}
	if j == 0 {
		goto B
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e7 != 13 {
		goto a7
	}
	S = c
	T = j
j:
	aK = S
	c6 = T
a8:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fd != 13 {
		goto a9
	}
	c8 = aK
ba:
	if c8 != 0 {
		goto ac
	}
	if R != 0 {
		v = d
		w = i
		x = R
		goto a
	}
	c9 = 0
	if c&3 == c9 {
		goto C
	}
	if j == 0 {
		goto C
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fe != 10 {
		goto bb
	}
	U = c
	V = j
k:
	aN = U
	dl = V
bc:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fk != 10 {
		goto bd
	}
	dn = aN
be:
	if dn != 0 {
		goto bf
	}
	v = d
	w = i
	x = 0
	goto a
q:
	c8 = 0
	goto ba
d:
	if C == 0 {
		goto q
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if fb == 13 {
		bg = r
		aJ = s
		goto D
	}
	if uint32(s) < 4 {
		bg = r
		aJ = s
		goto D
	}
	aI = r
	be = s
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	c3 = fc ^ 218959117
	c4 = -2139062144
	if (16843008-c3|c3)&c4 != c4 {
		S = aI
		T = be
		goto j
	}
	c5 = aI + 4
	bf = be + -4
	if 3 < uint32(bf) {
		aI = c5
		be = bf
		goto bg
	}
	bg = c5
	aJ = bf
D:
	if aJ == 0 {
		goto q
	}
	S = bg
	T = aJ
	goto j
B:
	C = base.B2i32(j != cU)
	r = c
	s = j
	goto d
a7:
	af = j + -1
	cV = 0
	cW = base.B2i32(af != cV)
	ag = c + 1
	if ag&3 == cV {
		C = cW
		r = ag
		s = af
		goto d
	}
	if af == 0 {
		C = cW
		r = ag
		s = af
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e8 == 13 {
		S = ag
		T = af
		goto j
	}
	ah = j + -2
	cX = 0
	cY = base.B2i32(ah != cX)
	ai = c + 2
	if ai&3 == cX {
		C = cY
		r = ai
		s = ah
		goto d
	}
	if ah == 0 {
		C = cY
		r = ai
		s = ah
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if e9 == 13 {
		S = ai
		T = ah
		goto j
	}
	aj = j + -3
	cZ = 0
	c0 = base.B2i32(aj != cZ)
	c1 = 3
	ak = c + c1
	if ak&c1 == cZ {
		C = c0
		r = ak
		s = aj
		goto d
	}
	if aj == 0 {
		C = c0
		r = ak
		s = aj
		goto d
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fa == 13 {
		S = ak
		T = aj
		goto j
	}
	c2 = j + -4
	C = base.B2i32(c2 != 0)
	r = c + 4
	s = c2
	goto d
a9:
	c7 = c6 + -1
	if c7 != 0 {
		aK = aK + 1
		c6 = c7
		goto a8
	}
	goto q
bf:
	do = Q + -1
	switch do {
	case 0:
		v = d
		w = i
		x = 2
		goto a
	case 1:
		goto bh
	default:
	}
	dr = 0
	aP = dr
	bp = dr
bi:
	bq = aP << 2
	ds = aP
	dt = aP<<1 + -2
bj:
	du = dt + 2
	aQ = ds + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	if 10 < uint32(dv) {
		bq = bq + 4
		ds = aQ
		dt = du
		goto bj
	}
	switch do {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		aR = dv
	}
E:
	if aR != 10 {
		goto bm
	}
	aS = bp | 2
bn:
	if aR == 10 {
		v = d
		w = i
		x = aS
		goto a
	}
	if aQ < J {
		aP = aQ
		bp = aS
		goto bi
	}
	v = d
	w = i
	x = aS
	goto a
r:
	dn = 0
	goto be
e:
	if D == 0 {
		goto r
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if fi == 10 {
		bj = t
		aM = u
		goto F
	}
	if uint32(u) < 4 {
		bj = t
		aM = u
		goto F
	}
	aL = t
	bh = u
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(aL)))
	di = fj ^ 168430090
	dj = -2139062144
	if (16843008-di|di)&dj != dj {
		U = aL
		V = bh
		goto k
	}
	dk = aL + 4
	bi = bh + -4
	if 3 < uint32(bi) {
		aL = dk
		bh = bi
		goto bo
	}
	bj = dk
	aM = bi
F:
	if aM == 0 {
		goto r
	}
	U = bj
	V = aM
	goto k
C:
	D = base.B2i32(j != c9)
	t = c
	u = j
	goto e
bb:
	al = j + -1
	da = 0
	db = base.B2i32(al != da)
	am = c + 1
	if am&3 == da {
		D = db
		t = am
		u = al
		goto e
	}
	if al == 0 {
		D = db
		t = am
		u = al
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ff == 10 {
		U = am
		V = al
		goto k
	}
	an = j + -2
	dc = 0
	dd = base.B2i32(an != dc)
	ao = c + 2
	if ao&3 == dc {
		D = dd
		t = ao
		u = an
		goto e
	}
	if an == 0 {
		D = dd
		t = ao
		u = an
		goto e
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fg == 10 {
		U = ao
		V = an
		goto k
	}
	ap = j + -3
	de = 0
	df = base.B2i32(ap != de)
	dg = 3
	aq = c + dg
	if aq&dg == de {
		D = df
		t = aq
		u = ap
		goto e
	}
	if ap == 0 {
		D = df
		t = aq
		u = ap
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fh == 10 {
		U = aq
		V = ap
		goto k
	}
	dh = j + -4
	D = base.B2i32(dh != 0)
	t = c + 4
	u = dh
	goto e
bd:
	dm = dl + -1
	if dm != 0 {
		aN = aN + 1
		dl = dm
		goto bc
	}
	goto r
bh:
	dp = 0
	bk = dp
	bl = dp
bp:
	bm = c + bk<<1
	dq = bk
bq:
	bn = dq + 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if 10 < uint32(bo) {
		bm = bm + 2
		dq = bn
		goto bq
	}
	if bo != 10 {
		goto br
	}
	aO = bl | 2
bs:
	if bo == 10 {
		v = d
		w = i
		x = aO
		goto a
	}
	if bn < J {
		bk = bn
		bl = aO
		goto bp
	}
	v = d
	w = i
	x = aO
	goto a
br:
	aO = bl
	goto bs
bl:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+du))))
	aR = fm
	goto E
bk:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c+aQ+-1))))
	aR = fl
	goto E
bm:
	aS = bp
	goto bn
ad:
	if cQ == 0 {
		goto bt
	}
	if aH&64 != 0 {
		goto bu
	}
	dD = 28
bv:
	y = d + dD
bw:
	f = Fn2362(m, J*Q)
	a = m.M
	if f == 0 {
		goto a6
	}
	dE = 0
	aU = Q + -1
	l = dE
	h = dE
	p = R
b:
	switch aU {
	case 0:
		goto bx
	case 1:
		goto by
	default:
	}
	dQ = h << 2
	bG = *(*int32)(unsafe.Add(a, uint32(y+dQ)))
	if 14 <= uint32(bG) {
		goto bz
	}
	bH = bG
G:
	L = bH
	b = l
	k = h + 1
	aW = h
s:
	switch L + -10 {
	case 0:
		goto bA
	default:
	case 3:
		goto bB
	}
	if J < k {
		goto bC
	}
	switch aU {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f+b<<2))) = L
	l = b + 1
	h = k
	goto b
ae:
	dw = Q + -1
	W = 0
	ar = R
bF:
	switch dw {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	bt = W
	dz = c + -4 + W<<2
bI:
	dA = bt + 1
	bu = dz + 4
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 13 < uint32(fp) {
		bt = dA
		dz = bu
		goto bI
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bu)))
	E = dA
	bv = fq
	bw = bt + 0
H:
	switch bv + -10 {
	case 0:
		goto bJ
	default:
		as = E
		K = ar
	case 3:
		goto bK
	}
t:
	if J <= as {
		v = d
		w = i
		x = K
		goto a
	}
	if K != 7 {
		W = as
		ar = K
		goto bF
	}
	v = d
	w = i
	x = K
	goto a
bG:
	aT = W
bL:
	dB = aT + 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c+aT))))
	if 13 < uint32(fr) {
		aT = dB
		goto bL
	}
	dC = aT + 0
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dC+c))))
	E = dB
	bv = fs
	bw = dC
	goto H
bH:
	br = W
	dx = c + -2 + W<<1
bM:
	dy = br + 1
	bs = dx + 2
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if 13 < uint32(fn) {
		br = dy
		dx = bs
		goto bM
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	E = dy
	bv = fo
	bw = br + 0
	goto H
bK:
	switch dw {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+E<<2)))
	bx = fv
I:
	if bx != 10 {
		goto bP
	}
	as = bw + 2
	K = ar | 4
	goto t
bJ:
	as = E
	K = ar | 2
	goto t
bO:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+E<<1))))
	bx = fu
	goto I
bN:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	bx = ft
	goto I
bP:
	as = E
	K = ar | 1
	goto t
bt:
	fw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	y = fw
	goto bw
bu:
	dD = 20
	goto bv
bC:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto J
	}
	Fn2144(m, d)
	a = m.M
J:
	if -1 < b {
		goto bQ
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, fD, 16908232)
	a = m.M
	F = fC
h:
	Fn2365(m, f)
	a = m.M
	if F == 0 {
		goto m
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	v = F
	w = fL
	x = p
	goto a
bz:
	dR = bG
	dS = l
	bI = h
	bJ = f + l<<2
	bK = y + 4 + dQ
bR:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dR
	dT = 4
	dU = 1
	dV = bI + dU
	dW = dS + dU
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 13 < uint32(bL) {
		dR = bL
		dS = dW
		bI = dV
		bJ = bJ + dT
		bK = bK + dT
		goto bR
	}
	L = bL
	b = dW
	k = bI + 2
	aW = dV
	goto s
by:
	dJ = h << 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(y+dJ))))
	if uint32(bB) < 14 {
		bH = bB
		goto G
	}
	dK = bB
	dL = l
	bC = h
	bD = f + l<<1
	bE = y + 2 + dJ
bS:
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(dK)
	dM = 2
	dN = 1
	dO = bC + dN
	dP = dL + dN
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if 13 < uint32(bF) {
		dK = bF
		dL = dP
		bC = dO
		bD = bD + dM
		bE = bE + dM
		goto bS
	}
	L = bF
	b = dP
	k = bC + 2
	aW = dO
	goto s
bx:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	if uint32(by) < 14 {
		bH = by
		goto G
	}
	dF = by
	bz = l
	aV = h
bT:
	*(*uint8)(unsafe.Add(a, uint32(f+bz))) = uint8(dF)
	dG = 1
	dH = aV + dG
	dI = bz + dG
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y+1+aV))))
	if 13 < uint32(bA) {
		dF = bA
		bz = dI
		aV = dH
		goto bT
	}
	L = bA
	b = dI
	k = aV + 2
	aW = dH
	goto s
bB:
	bM = aW + 2
	switch aU {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	d4 = 2
	bP = *(*int32)(unsafe.Add(a, uint32(y+k<<(uint(d4)%32))))
	aZ = 10
	*(*int32)(unsafe.Add(a, uint32(f+b<<(uint(d4)%32)))) = aZ
	fB = base.B2i32(bP == aZ)
	if bP == aZ {
		goto bW
	}
	d5 = k
bX:
	if bP == aZ {
		goto bY
	}
	d6 = 1
bZ:
	l = b + 1
	h = d5
	p = d6 | p
	goto b
bA:
	switch aU {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
	dY = 2
	*(*int32)(unsafe.Add(a, uint32(f+b<<(uint(dY)%32)))) = 10
	l = b + 1
	h = k
	p = p | dY
	goto b
b1:
	dX = 1
	fy = 10
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(dX)%32)))) = uint16(fy)
	l = b + dX
	h = k
	p = p | 2
	goto b
b0:
	fx = 10
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(fx)
	l = b + 1
	h = k
	p = p | 2
	goto b
bV:
	d1 = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(y+k<<(uint(d1)%32)))))
	aY = 10
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(d1)%32)))) = uint16(aY)
	fA = base.B2i32(bO == aY)
	if bO == aY {
		goto b2
	}
	d2 = k
b3:
	if bO == aY {
		goto b4
	}
	d3 = 1
b5:
	l = b + 1
	h = d2
	p = d3 | p
	goto b
bU:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y+k))))
	aX = 10
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(aX)
	fz = base.B2i32(bN == aX)
	if bN == aX {
		goto b6
	}
	dZ = k
b7:
	if bN == aX {
		goto b8
	}
	d0 = 1
b9:
	l = b + 1
	h = dZ
	p = d0 | p
	goto b
b6:
	dZ = bM
	goto b7
b8:
	d0 = 4
	goto b9
b2:
	d2 = bM
	goto b3
b4:
	d3 = 4
	goto b5
bW:
	d5 = bM
	goto bX
bY:
	d6 = 4
	goto bZ
bE:
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(d7)%32)))) = uint16(L)
	l = b + d7
	h = k
	goto b
bD:
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(L)
	l = b + 1
	h = k
	goto b
bQ:
	switch Q + -1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	case 3:
		goto cc
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fK, 16944782)
	a = m.M
	bT = fJ
K:
	F = bT
	goto h
cc:
	fI = Fn3058(m, f, b)
	a = m.M
	F = fI
	goto h
cb:
	fH = Fn3057(m, f, b)
	a = m.M
	F = fH
	goto h
ca:
	switch b {
	case 0:
		bT = 20275416
		goto K
	case 1:
		goto cd
	default:
	}
	bQ = f + b
	at = f
ce:
	ed = 127
	if uint32(bQ) <= uint32(at) {
		bS = ed
		goto L
	}
	if at&3 == 0 {
		goto cf
	}
	bR = at
cg:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	if -1 < fF {
		at = bR + 1
		goto ce
	}
ch:
	bS = 255
L:
	X = Fn3042(m, b, bS)
	a = m.M
	if X != 0 {
		goto ci
	}
	F = 0
	goto h
cd:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	eb = ea & 255
	if ea < 0 {
		goto cj
	}
	ec = eb*24 + 20302276
ck:
	F = ec
	goto h
cj:
	ec = eb<<5 + 20301252
	goto ck
cf:
	au = at
cl:
	ee = au + 4
	if uint32(bQ) < uint32(ee) {
		goto cm
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if fE&-2139062144 == 0 {
		au = ee
		goto cl
	}
	goto ch
cm:
	if au == bQ {
		bS = ed
		goto L
	}
	bR = au
	goto cg
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if ef&32 == 0 {
		goto cn
	}
	if ef&64 != 0 {
		goto co
	}
	eg = 28
cp:
	eh = X + eg
cq:
	if b == 0 {
		bT = X
		goto K
	}
	base.MemoryCopy(m, eh, f, b)
	F = X
	goto h
cn:
	fG = *(*int32)(unsafe.Add(a, uint32(X+28)))
	eh = fG
	goto cq
co:
	eg = 20
	goto cp
}
func Fn8106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cx, c, b, aA, aB, X, y, aC, v, cy, cz, aD, cA, cB, z, aE int32
	var Y, aF, aG, p, aH, aI, aJ, A, aK, cC, B, aL, cD, aM, cE, cF int32
	var cG, Z, aa, C, aN, D, q, h, ab, aO, aP, i, aQ, E, aR, F int32
	var aS, aT, aU, aV, cH, cI, j, aW, aX, ac, aY, cJ, cK, aZ, a0, G int32
	var f, d, cL, g, H, a1, ad, I, a2, a3, J, k, a4, K, a5, a6 int32
	var a7, a8, cM, cN, l, a9, ba, ae, bb, cO, cP, bc, bd, L, r, cQ int32
	var be, bf, af, cR, bg, bh, bi, cS, bj, cT, cU, bk, bl, bm, bn, bo int32
	var cV, bp, bq, N, n, br, O, bs, bt, bu, bv, cW, cX, o, bw, bx int32
	var ag, by, cY, cZ, bz, bA, P, bB, bC, c0, bD, ah, c1, Q, bE, c2 int32
	var s, bF, bG, R, c3, c4, c5, ai, aj, ak, bH, bI, S, bJ, bK, al int32
	var c6, am, c7, T, bL, bM, c8, c9, da, an, bN, db, dc, dd, ao, bO int32
	var bP, bQ, ap, U, aq, bR, bS, de, df, bT, dg, dh, di, ar, t, bU int32
	var as, bV, bW, at, au, bX, av, bY, dj, dk, bZ, b0, b1, dl, dm, e int32
	var b2, b3, dn, b4, do, b5, dp, b6, dq, b7, dr, b8, ds, b9, dt, ca int32
	var du, cb, dv, cc, dw, cd, dx, ce, dy, cf, dz, dA, V, cg, w, ch int32
	var ci, aw, dB, cj, ck, cl, u, x, ax, cm, cn, co, cp, cq, cr, cs int32
	var ay, ct, az, cu, cv, cw int32
	var W int64
	_ = cC
	cx = m.G0
	c = cx - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = 2461016260608
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if X < 1 {
		aF = -1
		aG = 0
		goto l
	}
	y = b
	aC = -1
	v = 0
m:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cy == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	aD = cz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = aD
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aD<<2))) = v
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+v))) = uint8(cA)
	z = v
o:
	aE = v + 1
	if X != aE {
		y = y + 4
		aC = z
		v = aE
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if 1 < Y {
		C = z
		aN = Y
		goto p
	}
	aF = z
	aG = Y
l:
	p = aF
	aH = aG
q:
	aI = 1
	aJ = aH + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = aJ
	A = 2
	aK = p + aI
	cC = base.B2i32(p < A)
	if p < A {
		goto r
	}
	B = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aJ<<(uint(A)%32)))) = B
	aL = B << 2
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(b+aL))) = uint16(cD)
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+5208+B))) = uint8(aM)
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = cE + -1
	if aB == aM {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aL)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = cF - cG
t:
	if p < A {
		goto u
	}
	Z = p
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if aa < 2 {
		p = Z
		aH = aa
		goto q
	}
	C = Z
	aN = aa
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	D = l0 + 5208
	q = l0 + 2908
	h = int32(uint32(aN) >> 1)
w:
	ab = *(*int32)(unsafe.Add(a, uint32(q+h<<2)))
	aO = h << 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if aP < aO {
		G = h
		goto a
	}
	i = aO
	aQ = aP
	E = h
x:
	if i < aQ {
		goto y
	}
	j = i
b:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+ab<<2))))
	aX = 2
	ac = *(*int32)(unsafe.Add(a, uint32(q+j<<(uint(aX)%32))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b+ac<<(uint(aX)%32)))))
	if uint32(aY) <= uint32(aW) {
		goto z
	}
	G = E
a:
	*(*int32)(unsafe.Add(a, uint32(q+G<<2))) = ab
	if 1 < h {
		h = h + -1
		goto w
	}
	f = l0 + 5208
	d = l0 + 2908
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	g = X
	H = cL
A:
	a1 = H + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = a1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	I = *(*int32)(unsafe.Add(a, uint32(d+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = I
	if H < 3 {
		L = 1
		goto c
	}
	a2 = 2
	a3 = a1
	J = 1
	k = a2
B:
	if k < a3 {
		goto C
	}
	l = k
d:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+I<<(uint(a2)%32)))))
	ba = 2
	ae = *(*int32)(unsafe.Add(a, uint32(d+l<<(uint(ba)%32))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+ae<<(uint(ba)%32)))))
	if uint32(bb) <= uint32(a9) {
		goto D
	}
	L = J
c:
	r = 2
	*(*int32)(unsafe.Add(a, uint32(d+L<<(uint(r)%32)))) = I
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	be = -1
	bf = cQ + be
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = bf
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bf<<(uint(r)%32)))) = ad
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	bg = cR + be
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = bg
	*(*int32)(unsafe.Add(a, uint32(d+bg<<(uint(r)%32)))) = af
	bh = b + g<<(uint(r)%32)
	bi = b + af<<(uint(r)%32)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = b + ad<<(uint(r)%32)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	cU = cS + cT
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cU)
	bk = f + g
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+af))))
	if uint32(bm) < uint32(bl) {
		goto E
	}
	bn = bm
F:
	bo = 1
	cV = bn + bo
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cV)
	*(*uint16)(unsafe.Add(a, uint32(bi)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(bj)+2)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = g
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if bp < 2 {
		P = bo
		goto e
	}
	bq = bp
	N = 1
	n = 2
G:
	if n < bq {
		goto H
	}
	o = n
f:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	bx = 2
	ag = *(*int32)(unsafe.Add(a, uint32(d+o<<(uint(bx)%32))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+ag<<(uint(bx)%32)))))
	if uint32(by) <= uint32(bw) {
		goto I
	}
	P = N
e:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(d+P<<2))) = g
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if bB < bC {
		g = g + bB
		H = bC
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	bD = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = bD
	ah = 2
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bD<<(uint(ah)%32)))) = c1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = W
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+c3<<(uint(ah)%32))))
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(R+c4<<(uint(ah)%32))+2)) = uint16(c5)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	if 571 < ai {
		goto g
	}
	aj = l0 + 2876
	ak = ai<<2 + l0 + 2912
	bH = 0
	bI = ai + -572
J:
	S = *(*int32)(unsafe.Add(a, uint32(ak)))
	bJ = 2
	bK = S << (uint(bJ) % 32)
	al = R + bK
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(R+c6<<(uint(bJ)%32))+2)))
	c7 = base.B2i32(s <= am)
	if s <= am {
		goto K
	}
	T = am + 1
L:
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(T)
	if bG < S {
		goto h
	}
	bL = 1
	bM = aj + T<<(uint(bL)%32)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	c9 = c8 + bL
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(c9)
	if S < bF {
		an = 0
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(c2+(S-bF)<<2)))
	an = da
M:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = (an+T)*bN + db
	if bE == 0 {
		goto h
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bE+bK)+2)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = (an+dc)*bN + dd
h:
	ao = bH + c7
	bO = bI + 1
	if bO != 0 {
		ak = ak + 4
		bH = ao
		bI = bO
		goto J
	}
	if ao == 0 {
		goto g
	}
	bP = s << 1
	bQ = aj + bP
	ap = ao
N:
	U = bP + l0 + 2878
O:
	aq = U + -2
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(U+-4))))
	if bR == 0 {
		U = aq
		goto O
	}
	bS = -1
	de = bR + bS
	*(*uint16)(unsafe.Add(a, uint32(U+-4))) = uint16(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bT = 2
	dg = df + bT
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dg)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	di = dh + bS
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(di)
	if bT < ap {
		ap = ap + -2
		goto N
	}
	if s == 0 {
		goto g
	}
	ar = 573
	t = s
P:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aj+t<<1))))
	if bU == 0 {
		b0 = ar
		goto Q
	}
	as = ar
	bV = bU
R:
	bW = as
	at = l0 + 2904 + as<<2
S:
	au = bW + -1
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if bG < bX {
		bW = au
		at = at + -4
		goto S
	}
	av = R + bX<<2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	if t == bY {
		goto T
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = (t-bY)*dj + dk
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(t)
T:
	bZ = bV + -1
	if bZ != 0 {
		as = au
		bV = bZ
		goto R
	}
	b0 = au
Q:
	b1 = t + -1
	if b1 != 0 {
		ar = b0
		t = b1
		goto P
	}
g:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	e = 1
	b2 = dm << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b2)
	b3 = (b2 + dl) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b3)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	b4 = (b3 + dn) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b4)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	b5 = (b4 + do) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(b5)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	b6 = (b5 + dp) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(b6)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	b7 = (b6 + dq) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b7)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	b8 = (b7 + dr) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b8)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	b9 = (b8 + ds) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b9)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ca = (b9 + dt) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ca)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	cb = (ca + du) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cb)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	cc = (cb + dv) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(cc)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	cd = (cc + dw) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cd)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	ce = (dx + cd) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ce)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	cf = (dy + ce) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cf)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	dA = (cf + dz) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dA)
	if C < 0 {
		goto U
	}
	V = 0
V:
	cg = b + V<<2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	if w == 0 {
		goto W
	}
	ch = 1
	ci = c + w<<(uint(ch)%32)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	dB = aw + ch
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(dB)
	cj = w & 3
	if uint32(w) < 4 {
		cq = 0
		cr = aw
		goto X
	}
	ck = w & 65532
	cl = 0
	u = aw
Y:
	x = 1
	ax = 2
	cm = ((cl|u&x)<<(uint(ax)%32)|u&ax|int32(uint32(u)>>(uint(ax)%32))&x)<<(uint(x)%32) | int32(uint32(u)>>3)&x
	cn = cm << (uint(x) % 32)
	co = int32(uint32(u) >> 4)
	cp = ck + -4
	if cp != 0 {
		ck = cp
		cl = cn
		u = co
		goto Y
	}
	if cj == 0 {
		cw = cm
		goto Z
	}
	cq = cn
	cr = co
X:
	cs = cq
	ay = cr
	ct = cj
aa:
	az = 1
	cu = cs | ay&az
	cv = ct + -1
	if cv != 0 {
		cs = cu << (uint(az) % 32)
		ay = int32(uint32(ay) >> (uint(az) % 32))
		ct = cv
		goto aa
	}
	cw = cu
Z:
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(cw)
W:
	if V != C {
		V = V + 1
		goto V
	}
U:
	return
n:
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(cB)
	z = aC
	goto o
r:
	B = aK
	goto s
u:
	Z = aK
	goto v
ab:
	G = j
	goto a
y:
	aR = i | 1
	F = 2
	aS = *(*int32)(unsafe.Add(a, uint32(q+aR<<(uint(F)%32))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<(uint(F)%32)))))
	aU = *(*int32)(unsafe.Add(a, uint32(q+i<<(uint(F)%32))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b+aU<<(uint(F)%32)))))
	if uint32(aT) < uint32(aV) {
		goto i
	}
	if aT == aV {
		goto ac
	}
	j = i
	goto b
i:
	j = aR
	goto b
ac:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(D+aS))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D+aU))))
	if uint32(cI) < uint32(cH) {
		j = i
		goto b
	}
	goto i
z:
	if aW != aY {
		goto ad
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+ab))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(D+ac))))
	if !(uint32(cK) < uint32(cJ)) {
		G = E
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(q+E<<2))) = ac
	aZ = j << 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if aZ <= a0 {
		i = aZ
		aQ = a0
		E = j
		goto x
	}
	goto ab
ae:
	L = l
	goto c
C:
	a4 = k | 1
	K = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(d+a4<<(uint(K)%32))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a5<<(uint(K)%32)))))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+k<<(uint(K)%32))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a7<<(uint(K)%32)))))
	if uint32(a6) < uint32(a8) {
		goto j
	}
	if a6 == a8 {
		goto af
	}
	l = k
	goto d
j:
	l = a4
	goto d
af:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f+a5))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f+a7))))
	if uint32(cN) < uint32(cM) {
		l = k
		goto d
	}
	goto j
D:
	if a9 != bb {
		goto ag
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f+ae))))
	if !(uint32(cP) < uint32(cO)) {
		L = J
		goto c
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d+J<<2))) = ae
	bc = l << 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if bc <= bd {
		a3 = bd
		J = l
		k = bc
		goto B
	}
	goto ae
E:
	bn = bl
	goto F
ah:
	P = o
	goto e
H:
	br = n | 1
	O = 2
	bs = *(*int32)(unsafe.Add(a, uint32(d+br<<(uint(O)%32))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b+bs<<(uint(O)%32)))))
	bu = *(*int32)(unsafe.Add(a, uint32(d+n<<(uint(O)%32))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+bu<<(uint(O)%32)))))
	if uint32(bt) < uint32(bv) {
		goto k
	}
	if bt == bv {
		goto ai
	}
	o = n
	goto f
k:
	o = br
	goto f
ai:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f+bs))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f+bu))))
	if uint32(cX) < uint32(cW) {
		o = n
		goto f
	}
	goto k
I:
	if bw != by {
		goto aj
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+ag))))
	if !(uint32(cZ) < uint32(cY)) {
		P = N
		goto e
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(d+N<<2))) = ag
	bz = o << 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if bz <= bA {
		bq = bA
		N = o
		n = bz
		goto G
	}
	goto ah
K:
	T = s
	goto L
}
func Fn8540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, b, bi, bj, V, o, bk, bl, W, bm, X, E, Y, Z, bn, bo int32
	var aa, p, bp, bq, ab, br, ac, F, ad, ae, bs, bt, af, q, ag, bu int32
	var bv, ah, bw, ai, G, aj, ak, bx, by, al, r, bz, bA, am, bB, an int32
	var H, ao, ap, bC, bD, aq, s, bE, bF, ar, bG, as, I, at, au, bH int32
	var bI, av, t, bJ, bK, aw, bL, ax, J, ay, az, u, bM, d, bN, bO int32
	var bP, aA, bQ, K, aB, aC, v, bR, e, bS, bT, bU, aD, bV, L, aE int32
	var aF, w, bW, f, bX, bY, bZ, aG, b0, N, aH, aI, x, b1, g, b2 int32
	var b3, b4, aJ, b5, O, aK, aL, y, b6, h, b7, b8, b9, aM, ca, P int32
	var aN, aO, z, cb, i, cc, cd, ce, aP, cf, Q, aQ, aR, A, cg, j int32
	var ch, ci, cj, aS, ck, R, aT, aU, B, cl, k, cm, cn, co, aV, cp int32
	var S, aW, aX, C, cq, l, cr, cs, ct, aY, cu, T, aZ, a0, D, cv int32
	var n, cw, cx, cy, a1, cz, U, a2, a3 int32
	var cA, cB, cC, cD, a4, cE, cF, cG, cH, cI, cJ, cK, cL, cM, a5, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, a6, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, a7, c5, c6, c7, c8, c9, da, db, dc, dd, a8, de, df, dg int64
	var dh, di, dj, dk, dl, dm, a9, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, ba, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bb, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bc int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, bd, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, be, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var bf, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bg, e9, fa, fb, fc int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, c int64
	bh = m.G0
	b = bh - 128
	m.G0 = b
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bi == 3 {
		W = 20512664
		goto s
	}
	bj = m.G0
	V = 16
	o = bj - V
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	Fn8573(m, b+88, 20512624, 4599, 19579800, 10, o+4)
	a = m.M
	m.G0 = o + V
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk != 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = bl
s:
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 0
	E = Fn3050(m, 19579800, 10, 1, X, X)
	a = m.M
	if E == 0 {
		goto u
	}
	Fn8543(m, b+8, l1, E, bm)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	if Z != 0 {
		goto c
	}
	Fn2144(m, E)
	a = m.M
c:
	a4 = 1
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cE != a4 {
		goto v
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	c = a4
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 128
	return
u:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
v:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if bn == 3 {
		ab = 20514768
		goto w
	}
	bo = m.G0
	aa = 16
	p = bo - aa
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	Fn8573(m, b+88, 20514728, 4600, 19579831, 12, p+4)
	a = m.M
	m.G0 = p + aa
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bp != 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = bq
w:
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 0
	F = Fn3050(m, 19579831, 12, 1, ac, ac)
	a = m.M
	if F == 0 {
		goto y
	}
	Fn8543(m, b+8, l1, F, br)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	if ae != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	a5 = 1
	cN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cN != a5 {
		goto z
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	c = a5
	goto a
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
z:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bs == 3 {
		ah = 20513232
		goto A
	}
	bt = m.G0
	af = 16
	q = bt - af
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 19602532
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 19601600
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	ag = 4
	Fn8573(m, b+88, 20513192, 4601, 20102547, ag, q+ag)
	a = m.M
	m.G0 = q + af
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu != 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ah = bv
A:
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	G = Fn3050(m, 20102547, 4, 1, ai, ai)
	a = m.M
	if G == 0 {
		goto C
	}
	Fn8543(m, b+8, l1, G, bw)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	if ak != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	a6 = 1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cW != a6 {
		goto D
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c = a6
	goto a
C:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
D:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bx == 3 {
		am = 20514352
		goto E
	}
	by = m.G0
	al = 16
	r = by - al
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	Fn8573(m, b+88, 20514312, 4602, 19579843, 3, r+4)
	a = m.M
	m.G0 = r + al
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bz != 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = bA
E:
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 0
	H = Fn3050(m, 19579843, 3, 1, an, an)
	a = m.M
	if H == 0 {
		goto G
	}
	Fn8543(m, b+8, l1, H, bB)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	if ap != 0 {
		goto f
	}
	Fn2144(m, H)
	a = m.M
f:
	a7 = 1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c5 != a7 {
		goto H
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	c = a7
	goto a
G:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
H:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if bC == 3 {
		ar = 20514864
		goto I
	}
	bD = m.G0
	aq = 16
	s = bD - aq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	Fn8573(m, b+88, 20514824, 4603, 19580037, 19, s+4)
	a = m.M
	m.G0 = s + aq
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = bF
I:
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 0
	I = Fn3050(m, 19580037, 19, 1, as, as)
	a = m.M
	if I == 0 {
		goto K
	}
	Fn8543(m, b+8, l1, I, bG)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, I)
	a = m.M
g:
	a8 = 1
	de = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if de != a8 {
		goto L
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	c = a8
	goto a
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	da = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
L:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bH == 3 {
		aw = 20513536
		goto M
	}
	bI = m.G0
	av = 16
	t = bI - av
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	Fn8573(m, b+88, 20513496, 4604, 19580001, 18, t+4)
	a = m.M
	m.G0 = t + av
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bJ != 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aw = bK
M:
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 0
	J = Fn3050(m, 19580001, 18, 1, ax, ax)
	a = m.M
	if J == 0 {
		goto O
	}
	Fn8543(m, b+8, l1, J, bL)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto h
	}
	Fn2144(m, J)
	a = m.M
h:
	a9 = 1
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if dn != a9 {
		goto P
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	c = a9
	goto a
O:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto h
P:
	u = b + 88
	bM = m.G0
	d = bM - 48
	m.G0 = d
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bN == 3 {
		aA = 20513072
		goto Q
	}
	Fn8579(m, d+8)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO != 0 {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = bP
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = Fn3049(m, 19579989, 12)
	a = m.M
	if K == 0 {
		goto S
	}
	Fn8543(m, u, l1, K, bQ)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	if aC != 0 {
		goto i
	}
	Fn2144(m, K)
	a = m.M
i:
	m.G0 = d + 48
	dw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dw != 1 {
		goto T
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
b:
	c = 1
	goto a
S:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ds = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	goto i
T:
	v = b + 88
	bR = m.G0
	e = bR - 48
	m.G0 = e
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bS == 3 {
		aD = 20514464
		goto U
	}
	Fn8580(m, e+8)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bT != 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = bU
U:
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	L = Fn3049(m, 19579921, 26)
	a = m.M
	if L == 0 {
		goto W
	}
	Fn8543(m, v, l1, L, bV)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aF
	if aF != 0 {
		goto j
	}
	Fn2144(m, L)
	a = m.M
j:
	m.G0 = e + 48
	ba = 1
	dF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dF != ba {
		goto X
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	c = ba
	goto a
W:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(v))) = 1
	goto j
X:
	w = b + 88
	bW = m.G0
	f = bW - 48
	m.G0 = f
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bX == 3 {
		aG = 20514912
		goto Y
	}
	Fn8581(m, f+8)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bY != 0 {
		goto Z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = bZ
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	N = Fn3049(m, 19579947, 36)
	a = m.M
	if N == 0 {
		goto aa
	}
	Fn8543(m, w, l1, N, b0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto k
	}
	Fn2144(m, N)
	a = m.M
k:
	m.G0 = f + 48
	dO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dO != 1 {
		goto ab
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	goto b
aa:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dK = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dN
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	goto k
ab:
	x = b + 88
	b1 = m.G0
	g = b1 - 48
	m.G0 = g
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if b2 == 3 {
		aJ = 20514560
		goto ac
	}
	Fn8582(m, g+8)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b3 != 0 {
		goto ad
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = b4
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = Fn3049(m, 19579810, 21)
	a = m.M
	if O == 0 {
		goto ae
	}
	Fn8543(m, x, l1, O, b5)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aL
	if aL != 0 {
		goto l
	}
	Fn2144(m, O)
	a = m.M
l:
	m.G0 = g + 48
	bb = 1
	dX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dX != bb {
		goto af
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	c = bb
	goto a
ae:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dT = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	goto l
af:
	y = b + 88
	b6 = m.G0
	h = b6 - 48
	m.G0 = h
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if b7 == 3 {
		aM = 20514416
		goto ag
	}
	Fn8583(m, h+8)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b8 != 0 {
		goto ah
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = b9
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = Fn3049(m, 19580019, 18)
	a = m.M
	if P == 0 {
		goto ai
	}
	Fn8543(m, y, l1, P, ca)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, P)
	a = m.M
m:
	m.G0 = h + 48
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if d6 != 1 {
		goto aj
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	goto b
ai:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d2 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(y))) = 1
	goto m
aj:
	z = b + 88
	cb = m.G0
	i = cb - 48
	m.G0 = i
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if cc == 3 {
		aP = 20513280
		goto ak
	}
	Fn8584(m, i+8)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd != 0 {
		goto al
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = ce
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = Fn3049(m, 19579708, 11)
	a = m.M
	if Q == 0 {
		goto am
	}
	Fn8543(m, z, l1, Q, cf)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR
	if aR != 0 {
		goto n
	}
	Fn2144(m, Q)
	a = m.M
n:
	m.G0 = i + 48
	bc = 1
	ef = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ef != bc {
		goto an
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	c = bc
	goto a
am:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eb = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	goto n
an:
	A = b + 88
	cg = m.G0
	j = cg - 48
	m.G0 = j
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ch == 3 {
		aS = 20512832
		goto ao
	}
	Fn8585(m, j+8)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ci != 0 {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = cj
ao:
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = Fn3049(m, 19579719, 16)
	a = m.M
	if R == 0 {
		goto aq
	}
	Fn8543(m, A, l1, R, ck)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	if aU != 0 {
		goto o
	}
	Fn2144(m, R)
	a = m.M
o:
	m.G0 = j + 48
	eo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eo != 1 {
		goto ar
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	goto b
aq:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ek = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(A))) = 1
	goto o
ar:
	B = b + 88
	cl = m.G0
	k = cl - 48
	m.G0 = k
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cm == 3 {
		aV = 20514512
		goto as
	}
	Fn8586(m, k+8)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cn != 0 {
		goto at
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = co
as:
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = Fn3049(m, 19579665, 15)
	a = m.M
	if S == 0 {
		goto au
	}
	Fn8543(m, B, l1, S, cp)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	if aX != 0 {
		goto p
	}
	Fn2144(m, S)
	a = m.M
p:
	m.G0 = k + 48
	bd = 1
	ex = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ex != bd {
		goto av
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	c = bd
	goto a
au:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	et = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	goto p
av:
	C = b + 88
	cq = m.G0
	l = cq - 48
	m.G0 = l
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if cr == 3 {
		aY = 20514608
		goto aw
	}
	Fn8587(m, l+8)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cs != 0 {
		goto ax
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = ct
aw:
	cu = *(*int32)(unsafe.Add(a, uint32(aY)))
	T = Fn3049(m, 19579983, 6)
	a = m.M
	if T == 0 {
		goto ay
	}
	Fn8543(m, C, l1, T, cu)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a0
	if a0 != 0 {
		goto q
	}
	Fn2144(m, T)
	a = m.M
q:
	m.G0 = l + 48
	eG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eG != 1 {
		goto az
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	goto b
ay:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	eC = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eF
	*(*int64)(unsafe.Add(a, uint32(C))) = 1
	goto q
az:
	D = b + 88
	cv = m.G0
	n = cv - 48
	m.G0 = n
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if cw == 3 {
		a1 = 20513488
		goto aA
	}
	Fn8588(m, n+8)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cx != 0 {
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = cy
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = Fn3049(m, 19580067, 15)
	a = m.M
	if U == 0 {
		goto aC
	}
	Fn8543(m, D, l1, U, cz)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto r
	}
	Fn2144(m, U)
	a = m.M
r:
	m.G0 = n + 48
	be = 1
	eP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eP != be {
		goto aD
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	c = be
	goto a
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eL = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(D))) = 1
	goto r
aD:
	Fn8560(m, b+88, 20504160, l1)
	a = m.M
	eU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eU == 1 {
		eV = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
		goto b
	}
	Fn8560(m, b+88, 20504648, l1)
	a = m.M
	bf = 1
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eZ == bf {
		e0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
		c = bf
		goto a
	}
	Fn8560(m, b+88, 20504408, l1)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if e4 == 1 {
		e5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e5
		e6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e6
		e7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
		goto b
	}
	Fn8560(m, b+88, 20504392, l1)
	a = m.M
	bg = 1
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if e9 == bg {
		fa = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
		c = bg
		goto a
	}
	Fn8561(m, b+88, l1)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if fe == 1 {
		ff = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
		goto b
	}
	Fn8562(m, b+48, l1)
	a = m.M
	fj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if fj != 1 {
		c = 0
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	goto b
}
func Fn8768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cF, cG, b, cH, cI, bg, cJ, cK, t, bh, bi, cL, cM, cN, cO, bj int32
	var cP, cQ, r, cR, cS, bk, V, cT, cU, cV, cW, y, bl, bm, cX, cY int32
	var cZ, c0, W, bn, c1, bo, f, c2, bp, z, X, bq, Y, k, c3, A int32
	var o, c4, c5, br, bs, Z, bt, bu, bv, bw, aa, c6, c7, c8, ab, au int32
	var c9, da, db, dc, dd, de, e, df, dg, bx, by, dh, di, dj, dk, av int32
	var aw, bz, bA, L, dl, B, dm, dn, do, dp, dq, bB, bC, bD, bE, bF int32
	var bG, bH, ax, bI, dr, ds, bJ, ac, dt, du, dv, dw, C, bK, bL, dx int32
	var dy, dz, dA, ad, bM, dB, bN, g, dC, D, ae, bO, dD, dE, dF, dG int32
	var dH, n, dI, ay, bP, bQ, p, bR, az, af, ag, dJ, dK, bS, ah, dL int32
	var dM, dN, dO, E, bT, bU, dP, dQ, dR, dS, aA, ai, bV, dT, h, dU int32
	var F, aj, bW, dV, dW, dX, dY, dZ, ak, aB, aC, aD, aE, aF, aG, bX int32
	var aH, aI, aJ, aK, bY, al, bZ, b0, aL, aM, aN, aO, aP, N, u, O int32
	var P, Q, R, b1, b2, am, aQ, aR, aS, aT, d0, b3, b4, S, b5, b6 int32
	var an, b7, b8, d1, v, b9, d2, ca, cb, aU, aV, d3, d4, d5, d6, d7 int32
	var cc, c, cd, d, d8, i, d9, ao, ce, ea, cf, eb, l, ec, cg, ed int32
	var ch, ee, ef, s, eg, eh, ei, ej, ci, ek, cj, el, ck, em, cl, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, cm, ex, cn, ey, co, ez, eA int32
	var eB, eC, eD int32
	var aW, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, cp int64
	var eS, eT, cq, aX, aY, aZ, eU, eV, eW, eX, eY, cr, eZ, e0, a0, G int64
	var ap, cs, e1, ct, cu, cv, a1, a2, e2, e3, e4, e5, cw, e6, e7, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, T, w, x, bc, bd, be, U, j int64
	var q, cx, aq, ar, H, cy, cz, I, as, J, at, cA, bf, cB, K, cC int64
	var cD, cE, e8 int64
	_ = dp
	cF = 0
	aW = 0
	cG = m.G0
	b = cG - 176
	m.G0 = b
	eE = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eE
	cH = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if cH == 2 {
		bj = 20508052
		goto x
	}
	cI = 20508048
	bg = b + 128
	cJ = 0
	cK = m.G0
	t = cK - 32
	m.G0 = t
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cJ
	bi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bh
	cL = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cL
	eF = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eF
	cM = *(*int32)(unsafe.Add(a, _consts[85]))
	if cM != 2 {
		goto y
	}
	Fn4273(m, bi)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bh
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cO == cN {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = t + 32
	bj = 20508052
x:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	r = Fn2167(m, cP, cQ)
	a = m.M
	if r != 0 {
		goto z
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = cS + 88
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cR
	if V == 0 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cU = *(*int32)(unsafe.Add(a, _consts[89]))
	if cU == 2 {
		goto B
	}
	cV = 0
	cW = m.G0
	y = cW - 16
	m.G0 = y
	bl = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cV
	bm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 175
	cX = *(*int32)(unsafe.Add(a, _consts[89]))
	if cX != 2 {
		goto C
	}
	Fn4273(m, bm)
	a = m.M
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bl
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cZ == cY {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = y + 16
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if cT == c0 {
		goto D
	}
	W = b + 8
	bn = 0
	c1 = m.G0
	bo = 48
	f = c1 - bo
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bn)
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(c2)
	Fn11411(m, f+36, f+47)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = eJ
	m.G0 = f + bo
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Y = b + 8
	eK = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
b:
	m.G0 = b + 176
	return
y:
	Fn8670(m, cI, t+8)
	a = m.M
	goto k
a:
	q = base.I64_extend_i32_u(S)<<32 | U&4294967295
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto m
	}
	Fn2144(m, r)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	an = b + 128
	b7 = 36
	b8 = 1
	d1 = m.G0
	v = d1 - 16
	m.G0 = v
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	d2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ca = 8
	cb = b9 << 1
	if uint32(b7) < uint32(cb) {
		goto F
	}
	aU = b7
G:
	if uint32(aU) < uint32(ca) {
		goto H
	}
	aV = aU
I:
	Fn8635(m, v+4, b9, d2, aV, b8, b8)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if d3 != 1 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, d4, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d0 = int32(uint32(am) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+39))) = uint8(d0)
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(bd)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc<<8 | base.I64_extend_i32_u(aT)&255
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto b
	}
	Fn2144(m, r)
	a = m.M
	goto b
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
	if R != 0 {
		am = N
		aQ = u
		bc = T
		bd = w
		be = x
		aR = O
		aS = P
		aT = Q
		goto d
	}
	S = u
	U = w
	j = x
	goto a
e:
	N = aL
	u = aM
	T = a9
	w = ba
	x = bb
	O = 0
	P = aN
	Q = aO
	R = aP
	goto c
f:
	bY = b + 124
	al = *(*int32)(unsafe.Add(a, uint32(bY)))
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto g
	}
	Fn2144(m, al)
	a = m.M
g:
	aL = aH
	aM = aI
	a9 = G
	ba = a7
	bb = a8
	aN = aJ
	aO = 0
	aP = aK
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	aH = aF
	aI = aG
	a7 = 1
	a8 = 0
	aJ = bX
	aK = 1
	goto f
h:
	aE = Fn12723(m, 8)
	a = m.M
	if aE == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 19764008
	aF = 31
	aG = aE
	bX = 19764040
	goto o
i:
	if uint64(G) <= 25769803775 {
		aH = n
		aI = aC
		a7 = a5
		a8 = a6
		aJ = aD
		aK = bP
		goto f
	}
	goto h
j:
	aC = 0
	a5 = a3
	a6 = a4
	aD = aB
	goto i
L:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = b + 128
	c3 = m.G0
	A = c3 - 48
	m.G0 = A
	o = Fn560(m, r)
	a = m.M
	if o == 0 {
		goto Q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+87)))
	if c5&1 != 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < br {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = br + 1
S:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
T:
	Z = Fn12722(m, 8)
	a = m.M
	if Z == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 20189268
	*(*int32)(unsafe.Add(a, uint32(Z))) = o
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Z
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bv)
	au = bw
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	m.G0 = A + 48
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c9 != 1 {
		goto V
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b+167))))
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(b+152))))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	de = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = da | db<<16
	aQ = de
	bc = int64(uint64(cp) >> 8)
	bd = eS
	be = eT
	aR = dc
	aS = dd
	aT = base.I32_wrap_i64(cp)
	goto d
A:
	bp = 8
	z = b + bp
	X = Fn12722(m, bp)
	a = m.M
	if X != 0 {
		goto W
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11406(m, y+4)
	a = m.M
	goto l
W:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(X))) = 19765396
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bq)
	goto E
U:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = A + 8
	eO = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eR
	au = 1
	goto q
X:
	Fn8566(m, A+8)
	a = m.M
	goto r
Y:
	Fn8565(m, A+8, aa)
	a = m.M
	goto r
R:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	au = 0
	goto q
Q:
	aa = Fn4125(m)
	a = m.M
	if aa == 0 {
		goto X
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c7 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c7 == 2 {
		goto Z
	}
	Fn8564(m, A+47)
	a = m.M
Z:
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c6 != c8 {
		goto Y
	}
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	df = *(*int32)(unsafe.Add(a, _consts[88]))
	if df == 2 {
		goto s
	}
	dg = 0
	bx = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dg
	by = Fn4272(m)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, _consts[88]))
	if dh != 2 {
		goto aa
	}
	Fn4273(m, by)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bx
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dj == di {
		goto t
	}
	Fn8563(m)
	a = m.M
s:
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if dk != 0 {
		goto ab
	}
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	av = Fn1665(m, e, b+128, 16, 15)
	a = m.M
	if av <= -1 {
		goto ac
	}
	if 16 < uint32(av) {
		goto ad
	}
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		S = aw
		U = aX
		j = aY
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		S = aw
		U = aX
		j = aY
		goto a
	}
	Fn2144(m, e)
	a = m.M
	S = aw
	U = aX
	j = aY
	goto a
t:
	goto s
aa:
	Fn11485(m, bx, by)
	a = m.M
	goto t
ad:
	ak = Fn12723(m, 8)
	a = m.M
	if ak == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19764008
	aL = av
	aM = ak
	a9 = aW
	ba = 1
	bb = 0
	aN = 19764040
	aO = 0
	aP = 1
	goto e
ac:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = dK + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dJ
	if ah == 0 {
		goto ae
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dM = *(*int32)(unsafe.Add(a, _consts[89]))
	if dM == 2 {
		goto af
	}
	dN = 0
	dO = m.G0
	E = dO - 16
	m.G0 = E
	bT = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dN
	bU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 175
	dP = *(*int32)(unsafe.Add(a, _consts[89]))
	if dP != 2 {
		goto ag
	}
	Fn4273(m, bU)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bT
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dR == dQ {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = E + 16
af:
	dS = *(*int32)(unsafe.Add(a, _consts[90]))
	if dL == dS {
		goto L
	}
	aA = 48
	ai = b + aA
	bV = 0
	dT = m.G0
	h = dT - aA
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bV)
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(dU)
	Fn11411(m, h+36, h+47)
	a = m.M
	e2 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = e5
	m.G0 = h + aA
ah:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b+79))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+64))))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = dV | dW<<16
	u = dZ
	T = int64(uint64(cw) >> 8)
	w = e6
	x = e7
	O = dX
	P = dY
	Q = base.I32_wrap_i64(cw)
	R = 1
	goto c
ab:
	L = b + 80
	dl = m.G0
	B = dl - 16
	m.G0 = B
	dm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+87))))
	if dn&1 != 0 {
		goto ai
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(L))) = aZ
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	dp = Fn4103(m, do, 16976927, B)
	a = m.M
	bI = -1
aj:
	m.G0 = B + 16
	if -1 < bI {
		goto ak
	}
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = ds + 88
	ac = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr
	if ac == 0 {
		goto al
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	du = *(*int32)(unsafe.Add(a, _consts[89]))
	if du == 2 {
		goto am
	}
	dv = 0
	dw = m.G0
	C = dw - 16
	m.G0 = C
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dv
	bL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b + 175
	dx = *(*int32)(unsafe.Add(a, _consts[89]))
	if dx != 2 {
		goto an
	}
	Fn4273(m, bL)
	a = m.M
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bK
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dz == dy {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = C + 16
am:
	dA = *(*int32)(unsafe.Add(a, _consts[90]))
	if dt == dA {
		goto P
	}
	ad = b + 136
	bM = 0
	dB = m.G0
	bN = 48
	g = dB - bN
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bM)
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dC)
	Fn11411(m, g+36, g+47)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = eY
	m.G0 = g + bN
ao:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b+167))))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(b+152))))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	N = dD | dE<<16
	u = dH
	T = int64(uint64(cr) >> 8)
	w = eZ
	x = e0
	O = dF
	P = dG
	Q = base.I32_wrap_i64(cr)
	R = 1
	goto c
ak:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto ap
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	if G&255 == 0 {
		goto aq
	}
	ay = Fn12723(m, 8)
	a = m.M
	if ay == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19763952
	aF = 38
	aG = ay
	bX = 19763992
	goto o
ai:
	eU = Fn1673(m, e, B+12)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if dq != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = eU
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+88))) = uint8(bB)
	ax = bB
w:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = ax
	bI = 0
	goto aj
ar:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e + 12
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bD = 3
	*(*uint8)(unsafe.Add(a, uint32(b+88))) = uint8(base.B2i32(bC&bD == 2))
	bE = int32(uint32(bC) >> (uint(bD) % 32))
	bF = 1
	if uint32(bF) < uint32(bE) {
		goto as
	}
	bG = bF
at:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		ax = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bH + 1
	ax = e
	goto w
as:
	bG = bE
	goto at
al:
	D = b + 136
	ae = Fn12722(m, 8)
	a = m.M
	if ae != 0 {
		goto au
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11406(m, C+4)
	a = m.M
	goto v
au:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ae))) = 19765396
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bO)
	goto ao
ap:
	if -1 < a0 {
		goto av
	}
	af = Fn12723(m, 8)
	a = m.M
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(af))) = 19763952
	aL = n
	aM = af
	a9 = aW
	ba = 1
	bb = 0
	aN = 19763992
	aO = 0
	aP = 1
	goto e
aq:
	ap = 0
	bP = 0
	cs = int64(uint64(G) >> 32)
	if base.B2i32(cs == ap) != bP {
		a3 = ap
		a4 = 0
		aB = cF
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	p = (base.I32_wrap_i64(cs) + -1) & 1073741823
	if p == 0 {
		a3 = ap
		a4 = base.I64_extend_i32_u(bQ)
		aB = p
		goto j
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	ct = e1<<30 | base.I64_extend_i32_u(bQ)
	if p == 1 {
		aC = 0
		a5 = ap
		a6 = ct
		aD = p
		goto i
	}
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	cv = int64(uint64(cu) >> 4)
	a1 = cu<<60 | ct
	if p == 2 {
		a3 = cv
		a4 = a1
		aB = p
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = base.I64_extend_i32_u(bR)<<26 | cv
	if p == 3 {
		aC = int32(uint32(bR) >> 6)
		a5 = a2
		a6 = a1
		aD = p
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if 255 < uint32(az) {
		goto h
	}
	if 25769803776 <= uint64(G) {
		goto h
	}
	aH = az
	aI = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(az)<<56|a2) >> 32))
	a7 = a2
	a8 = a1
	aJ = p
	aK = 0
	goto f
av:
	ag = 0
	N = n
	u = ag
	T = aW
	w = 0
	x = a0
	O = ag
	P = 19763992
	Q = ag
	R = ag
	goto c
ae:
	F = b + 48
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn11406(m, E+4)
	a = m.M
	goto u
aw:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bW)
	goto ah
K:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if R == 0 {
		S = u
		U = w
		j = x
		goto a
	}
	am = N
	aQ = u
	bc = T
	bd = w
	be = x
	aR = O
	aS = P
	aT = Q
	goto d
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c = d7 + cc
	cx = 255
	cd = base.I32_wrap_i64(j & cx)
	d = 15
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(d8)
	i = 4
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(d9)
	ao = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	aq = 56
	ar = 65280
	H = 40
	cy = j<<(uint(aq)%64) | j&ar<<(uint(H)%64)
	cz = 48
	ce = base.I32_wrap_i64(int64(uint64(cy) >> (uint(cz) % 64)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ce&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(ea)
	I = 8
	as = 4278190080
	J = 24
	at = 16711680
	cA = int64(uint64(j)>>(uint(I)%64))&as | int64(uint64(j)>>(uint(J)%64))&at | (int64(uint64(j)>>(uint(H)%64))&ar | int64(uint64(j)>>(uint(aq)%64)))
	cf = base.I32_wrap_i64(cA)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cf&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(eb)
	l = 240
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ce&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ec)
	bf = cy | (j&at<<(uint(J)%64) | j&as<<(uint(I)%64))
	cg = base.I32_wrap_i64(int64(uint64(bf) >> (uint(H) % 64)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cg&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ed)
	cB = 32
	ch = base.I32_wrap_i64(int64(uint64(bf) >> (uint(cB) % 64)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ch&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cf&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ef)
	s = base.I32_wrap_i64(int64(uint64(q)>>(uint(I)%64))&as | int64(uint64(q)>>(uint(J)%64))&at | (int64(uint64(q)>>(uint(H)%64))&ar | int64(uint64(q)>>(uint(aq)%64))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>28))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(eg)
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(s&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(eh)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cg&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(ei)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ch&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ej)
	K = bf | cA
	ci = base.I32_wrap_i64(int64(uint64(K) >> (uint(J) % 64)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ci&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ek)
	cC = 16
	cj = base.I32_wrap_i64(int64(uint64(K) >> (uint(cC) % 64)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cj&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(el)
	ck = base.I32_wrap_i64(int64(uint64(K) >> (uint(I) % 64)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ck&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(em)
	cD = q<<(uint(aq)%64) | q&ar<<(uint(H)%64)
	cE = cD | (q&at<<(uint(J)%64) | q&as<<(uint(I)%64))
	cl = base.I32_wrap_i64(int64(uint64(cE) >> (uint(cB) % 64)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cl&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(en)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>24)&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(eo)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>16)&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(ep)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>20)&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(eq)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>8)&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(er)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>12)&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(es)
	et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ci&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cj&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ck&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ew)
	cm = base.I32_wrap_i64(q&cx | K<<(uint(I)%64))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cm&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ex)
	cn = base.I32_wrap_i64(int64(uint64(cD)>>(uint(cz)%64)) | K<<(uint(cC)%64))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cn&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ey)
	co = base.I32_wrap_i64(int64(uint64(cE)>>(uint(H)%64)) | K<<(uint(J)%64))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(co&d)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cl&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cm&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cn&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(co&l)>>(uint(i)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cc + 36
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
F:
	aU = cb
	goto G
H:
	aV = ca
	goto I
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d6
	m.G0 = v + 16
	goto ax
}
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bM, b, aA, f, K, L, bN, B, bO, k, aB, aC, aa, ab, aD, aE int32
	var aF, ac, aG, bP, aH, ad, ae, C, bQ, bR, bS, e, af, aI, ag, bT int32
	var bU, aJ, bV, D, bW, aK, aL, E, bX, l, ah, bY, bZ, b0, b1, aM int32
	var aN, n, b2, aO, b3, aP, ai, aQ, aR, b4, o, b5, b6, aS, N, b7 int32
	var b8, b9, ca, p, aT, aU, cb, cc, cd, ce, O, aV, cf, aW, d, cg int32
	var q, P, aX, Q, ch, ci, cj, aY, ck, cl, i, aZ, a0, cm, cn, co int32
	var cp, a1, aj, F, cq, r, ak, cr, cs, ct, cu, a2, a3, s, cv, a4 int32
	var cw, a5, al, a6, a7, cx, t, cy, am, R, cz, cA, cB, S, a8, cC int32
	var T, a9, ba, bb, c, bc, g, bd, U, cD, G, cE, u, be, an, ao int32
	var bf, bg, bh, ap, bi, cF, bj, aq, ar, H, cG, cH, cI, h, as, bk int32
	var at, cJ, cK, bl, cL, I, bm, bn, J, cM, v, au, cN, cO, cP, cQ int32
	var bo, bp, w, cR, bq, cS, br, av, bs, bt, cT, x, cU, aw, V, cV int32
	var cW, cX, y, W, bu, j, cY, cZ, z, c0, c1, bv, c2, c3, A, c4 int32
	var X, c5, c6, c7, c8, bw, Y, ax, c9, da, db, bx, dc, by, Z, bz int32
	var bA, bB, bC, bD int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, bE, dv, dw, dx, dy, dz, ay, bF, bG, bH, dA, dB, dC, dD int64
	var dE, dF, dG, dH, bI, dI, dJ, dK, dL, dM, az, bJ, bK, bL, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV int64
	_, _, _, _, _ = b3, ch, cw, cS, cY
	bM = m.G0
	b = bM - 240
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	if aA|f != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 240
	return
H:
	K = 0
	if f == K {
		c = K
		goto b
	}
	if f == 20198636 {
		c = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if bN&32 != 0 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < B {
		k = L
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = B + 1
	if B == 1073741823 {
		k = L
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = B
	if B != 0 {
		k = L
		goto k
	}
	Fn2144(m, 20190240)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = bO
k:
	aB = l2 + 164
	if k == 20213584 {
		goto t
	}
	aC = 20213584
	aa = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if aa != 0 {
		goto J
	}
	ab = k
K:
	if ab != aC {
		goto L
	}
	ae = 1
u:
	if ae != 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	if 1073741824 <= C {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = C + 1
	if C == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	if C != 0 {
		goto l
	}
	Fn2144(m, 20213584)
	a = m.M
l:
	Fn9146(m, b+80, aB, l1)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if bQ == 0 {
		goto M
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	if aA == 0 {
		goto N
	}
	bc = l2 + 160
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g != 20198636 {
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	if c != 0 {
		goto P
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	goto a
Q:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch cC {
	case 0:
		c = 0
		goto b
	default:
	case 2:
		goto S
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = m.G0
	l = bX - 16
	m.G0 = l
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ah == 20213584 {
		goto h
	}
	if ah == 20214160 {
		goto h
	}
	bY = Fn2627(m, ah, 20213584)
	a = m.M
	if bY != 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b0 = Fn2627(m, bZ, 20214160)
	a = m.M
	if b0 != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	o = -1
d:
	m.G0 = l + 16
	switch o {
	case 0:
		goto T
	case 1:
		goto v
	default:
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = b6 + 88
	N = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b5
	if N == 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b8 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b8 == 2 {
		goto V
	}
	b9 = 0
	ca = m.G0
	p = ca - 16
	m.G0 = p
	aT = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = b9
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 239
	cb = *(*int32)(unsafe.Add(a, _consts[89]))
	if cb != 2 {
		goto W
	}
	Fn4273(m, aU)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aT
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cd == cc {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = p + 16
V:
	ce = *(*int32)(unsafe.Add(a, _consts[90]))
	if b7 == ce {
		goto R
	}
	O = b + 128
	aV = 0
	cf = m.G0
	aW = 48
	d = cf - aW
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aV)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cg)
	Fn11411(m, d+36, d+47)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = do
	m.G0 = d + aW
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 128
	dp = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	goto a
I:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9147(m, b+192, f, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bS != 1 {
		goto Y
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	ae = ad
	goto u
J:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if aF < 1 {
		ad = aE
		goto m
	}
	ac = aa + 16
	aG = aF
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bP == aC {
		goto aa
	}
	aH = aG + -1
	if aH == 0 {
		ad = aE
		goto m
	}
	ac = ac + 4
	aG = aH
	goto Z
ab:
	ad = 0
	goto m
L:
	aD = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if aD != 0 {
		ab = aD
		goto K
	}
	goto ab
aa:
	ae = 1
	goto u
Y:
	e = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e == 0 {
		c = K
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < af {
		ag = af
		goto ac
	}
	aI = af + 1
	*(*int32)(unsafe.Add(a, _consts[95])) = aI
	ag = aI
ac:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[86]))
	if bT < bU {
		goto ad
	}
	Fn8601(m, 20214836)
	a = m.M
n:
	if e == 20214836 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bV == 20150792 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, _consts[96]))
	if D <= 1073741823 {
		goto af
	}
	c = e
	goto b
ad:
	if 1073741823 < ag {
		goto n
	}
	aJ = ag + -1
	*(*int32)(unsafe.Add(a, _consts[95])) = aJ
	if aJ != 0 {
		goto n
	}
	Fn2144(m, 20214836)
	a = m.M
	goto n
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
ae:
	if e == 20150616 {
		goto x
	}
	c = e
	goto b
af:
	*(*int32)(unsafe.Add(a, _consts[96])) = D + 1
	if D == 1073741823 {
		c = e
		goto b
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = D
	if D != bW {
		c = e
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	c = e
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
T:
	ch = 0
	dt = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = dt
	ci = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if ci == 2 {
		a1 = 20508148
		goto ag
	}
	cj = 20508144
	aY = b + 192
	ck = 0
	cl = m.G0
	i = cl - 32
	m.G0 = i
	aZ = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ck
	a0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aZ
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cm
	du = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = du
	cn = *(*int32)(unsafe.Add(a, _consts[98]))
	if cn != 2 {
		goto ah
	}
	Fn4273(m, a0)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aZ
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cp == co {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = i + 32
	a1 = 20508148
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = *(*int32)(unsafe.Add(a, uint32(a1)))
	cq = m.G0
	r = cq - 16
	m.G0 = r
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if ak == 20213584 {
		goto i
	}
	if ak == 20214160 {
		goto i
	}
	cr = Fn2627(m, ak, 20213584)
	a = m.M
	if cr != 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ct = Fn2627(m, cs, 20214160)
	a = m.M
	if ct != 0 {
		goto i
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	t = -1
e:
	m.G0 = r + 16
	switch t {
	case 0:
		goto ai
	case 1:
		goto v
	default:
	}
	cy = m.G0
	am = cy - 16
	m.G0 = am
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		bE = 0
		goto aj
	}
	cz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cA = *(*int32)(unsafe.Add(a, _consts[89]))
	if cA == 2 {
		goto ak
	}
	Fn8564(m, am+15)
	a = m.M
ak:
	cB = *(*int32)(unsafe.Add(a, _consts[90]))
	if cz == cB {
		goto al
	}
	Fn8565(m, b+200, R)
	a = m.M
	bE = 1
aj:
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bE
	m.G0 = am + 16
	dv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if dv != 1 {
		goto am
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
an:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = ay
	bF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b1 != 20225472 {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if aM != -1 {
		aR = aM
		goto z
	}
ao:
	aN = Fn2165(m, E)
	a = m.M
	if aN != -1 {
		aR = aN
		goto z
	}
	n = Fn4125(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	if b2 == aO {
		goto ap
	}
	Fn4105(m, n)
	a = m.M
	o = -1
	goto d
z:
	b4 = Fn2442(m, f, E, aR, l+12)
	a = m.M
	o = b4
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	b3 = Fn4103(m, aO, 17037031, l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		o = -1
		goto d
	}
	ai = -1
	aQ = aP + ai
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		o = ai
		goto d
	}
	Fn2144(m, n)
	a = m.M
	o = ai
	goto d
U:
	q = b + 128
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto aq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn11406(m, p+4)
	a = m.M
	goto w
aq:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aX)
	goto X
ah:
	Fn8670(m, cj, i+8)
	a = m.M
	goto y
ai:
	c = 0
	goto b
i:
	cu = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if cu != 20225472 {
		goto ar
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if a2 != -1 {
		a7 = a2
		goto A
	}
ar:
	a3 = Fn2165(m, F)
	a = m.M
	if a3 != -1 {
		a7 = a3
		goto A
	}
	s = Fn4125(m)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(s+4)))
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	if cv == a4 {
		goto as
	}
	Fn4105(m, s)
	a = m.M
	t = -1
	goto e
A:
	cx = Fn2442(m, aj, F, a7, r+12)
	a = m.M
	t = cx
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	cw = Fn4103(m, a4, 17037031, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		t = -1
		goto e
	}
	al = -1
	a6 = a5 + al
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		t = al
		goto e
	}
	Fn2144(m, s)
	a = m.M
	t = al
	goto e
al:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto at
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto an
at:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
	goto au
S:
	T = Fn12723(m, 8)
	a = m.M
	if T == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(T))) = 19581308
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto a
c:
	if c == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aw:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto a
O:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if cD&32 != 0 {
		goto ax
	}
	G = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < G {
		u = U
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = G + 1
	if G == 1073741823 {
		u = U
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = G
	if G != 0 {
		u = U
		goto o
	}
	Fn2144(m, 20190240)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = cE
o:
	if u == 20213584 {
		goto B
	}
	be = 20213584
	an = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if an != 0 {
		goto ay
	}
	ao = u
az:
	if ao != be {
		goto aA
	}
	ar = 1
C:
	if ar != 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	if 1073741824 <= H {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = H + 1
	if H == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	if H != 0 {
		goto p
	}
	Fn2144(m, 20213584)
	a = m.M
p:
	Fn9146(m, b+192, bc, l1)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if cG != 0 {
		dA = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
		dD = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	switch db {
	case 0:
		goto aB
	default:
	case 2:
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = m.G0
	v = cM - 16
	m.G0 = v
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au == 20213584 {
		goto j
	}
	if au == 20214160 {
		goto j
	}
	cN = Fn2627(m, au, 20213584)
	a = m.M
	if cN != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cP = Fn2627(m, cO, 20214160)
	a = m.M
	if cP != 0 {
		goto j
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	x = -1
g:
	m.G0 = v + 16
	switch x {
	case 0:
		goto aD
	case 1:
		goto D
	default:
	}
	cU = m.G0
	aw = cU - 16
	m.G0 = aw
	V = Fn4125(m)
	a = m.M
	if V == 0 {
		bI = 0
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cW = *(*int32)(unsafe.Add(a, _consts[89]))
	if cW == 2 {
		goto aF
	}
	Fn8564(m, aw+15)
	a = m.M
aF:
	cX = *(*int32)(unsafe.Add(a, _consts[90]))
	if cV == cX {
		goto aG
	}
	Fn8565(m, b+200, V)
	a = m.M
	bI = 1
aE:
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bI
	m.G0 = aw + 16
	dI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if dI != 1 {
		goto aH
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dM
aI:
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = az
	bL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9147(m, b+192, g, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cI != 1 {
		goto aJ
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
q:
	ar = aq
	goto C
ay:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bh < 1 {
		aq = bg
		goto q
	}
	ap = an + 16
	bi = bh
aK:
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cF == be {
		goto aL
	}
	bj = bi + -1
	if bj == 0 {
		aq = bg
		goto q
	}
	ap = ap + 4
	bi = bj
	goto aK
aM:
	aq = 0
	goto q
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(ao+128)))
	if bf != 0 {
		ao = bf
		goto az
	}
	goto aM
aL:
	ar = 1
	goto C
aJ:
	h = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if h == 0 {
		goto av
	}
	as = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < as {
		at = as
		goto aN
	}
	bk = as + 1
	*(*int32)(unsafe.Add(a, _consts[95])) = bk
	at = bk
aN:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[86]))
	if cJ < cK {
		goto aO
	}
	Fn8601(m, 20214836)
	a = m.M
r:
	if h == 20214836 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cL == 20150792 {
		goto aP
	}
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < I {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = I + 1
	if I == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, 20150792)
	a = m.M
	goto f
aO:
	if 1073741823 < at {
		goto r
	}
	bl = at + -1
	*(*int32)(unsafe.Add(a, _consts[95])) = bl
	if bl != 0 {
		goto r
	}
	Fn2144(m, 20214836)
	a = m.M
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
aP:
	if h != 20150616 {
		goto f
	}
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aD:
	j = b + 192
	cY = 20508152
	cZ = m.G0
	z = cZ - 16
	m.G0 = z
	dN = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = dN
	c0 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 15
	if c0 != 2 {
		goto aQ
	}
	bv = 20508164
aR:
	m.G0 = z + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c3 = m.G0
	A = c3 - 48
	m.G0 = A
	c4 = Fn2466(m, g, c2)
	a = m.M
	switch c4 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	X = Fn4125(m)
	a = m.M
	if X == 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c6 == 2 {
		goto aV
	}
	Fn8564(m, A+47)
	a = m.M
aV:
	c7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c5 != c7 {
		goto aW
	}
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cQ != 20225472 {
		goto aX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if bo != -1 {
		bt = bo
		goto F
	}
aX:
	bp = Fn2165(m, J)
	a = m.M
	if bp != -1 {
		bt = bp
		goto F
	}
	w = Fn4125(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	if cR == bq {
		goto aY
	}
	Fn4105(m, w)
	a = m.M
	x = -1
	goto g
F:
	cT = Fn2442(m, g, J, bt, v+12)
	a = m.M
	x = cT
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	cS = Fn4103(m, bq, 17037031, v)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		x = -1
		goto g
	}
	av = -1
	bs = br + av
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		x = av
		goto g
	}
	Fn2144(m, w)
	a = m.M
	x = av
	goto g
aG:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	y = b + 160
	W = Fn12722(m, 8)
	a = m.M
	if W != 0 {
		goto aZ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	goto aI
aZ:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(W))) = 19765396
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bu)
	goto a0
aQ:
	c1 = Fn8648(m, 20508160, z)
	a = m.M
	bv = c1
	goto aR
a1:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if c9 != 0 {
		goto aw
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if da != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
s:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ax)
	m.G0 = A + 48
	goto a1
G:
	Y = A + 8
	dO = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dR
	ax = 1
	goto s
aU:
	Fn8566(m, A+8)
	a = m.M
	goto G
aW:
	Fn8565(m, A+8, X)
	a = m.M
	goto G
aS:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bw)
	ax = bw
	goto s
aT:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(c8)
	ax = 0
	goto s
aB:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	goto c
aC:
	bx = 8
	dc = m.G0
	by = dc - 16
	m.G0 = by
	Z = Fn12722(m, bx)
	a = m.M
	if Z != 0 {
		goto a2
	}
	Fn8571(m, 4, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(Z))) = 19581349
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	goto c
a2:
	m.G0 = by + 16
	goto a3
}
func Fn9514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, ct, b, cu, cv, aE, aF, Y, aG, an, aH, cw, cx, ao, cy, cz int32
	var cA, aI, aJ, cB, cC, t, aK, aL, cD, cE, cF, cG, aM, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aN, aO, cU, cV, u, aP int32
	var aQ, cW, cX, cY, cZ, aR, c0, c1, c2, c3, c4, c5, c6, c7, c8, f int32
	var c9, aS, Z, da, db, G, ap, aT, dc, dd, de, aU, aV, aa, df, dg int32
	var h, dh, di, dj, aW, dk, dl, v, aX, aY, dm, dn, do, dp, aZ, dq int32
	var dr, ds, dt, a0, a1, a2, a3, a4, a5, a6, K, a7, L, N, O, P int32
	var Q, R, a8, a9, w, x, y, z, A, B, ab, du, dv, ba, dw, dx int32
	var dy, dz, aq, bb, dA, dB, bc, bd, ar, dC, dD, dE, be, dF, bf, dG int32
	var dH, C, bg, bh, dI, dJ, dK, dL, bi, e, dM, dN, bj, dO, c, bk int32
	var ac, dP, ad, dQ, dR, dS, dT, ae, dU, dV, bl, bm, bn, dW, dX, bo int32
	var dY, dZ, d0, bp, d1, d2, D, bq, br, d3, d4, d5, d6, bs, S, as int32
	var d7, E, at, d8, d9, ea, bt, bu, H, eb, bv, bw, ec, bx, ed, by int32
	var bz, ee, bA, bB, bC, ef, T, bD, bE, bF, af, ag, ah, p, U, bG int32
	var eg, au, ai, eh, ei, ej, I, aj, bH, ek, el, bI, bJ, bK, bL, bM int32
	var bN, em, ak, en, bO, bP, bQ, V, eo, ep, eq, bR, bS, er, es, bT int32
	var bU, bV, bW, bX, bY, et, al, eu, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, W, b8, av, aw, ax, ay, az, aA, ev, am, ew, b9, ca, cb, cc int32
	var cd, ce, g, i, j, k, l, n, q, r, cf, cg, d, ex, J, aB int32
	var ch, ey, ez, eA, ci, cj, ck, aC, cl, eB, eC, cm int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, cn, eO, eP, eQ, eR int64
	var co, X, F, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var cp, e5, e6, e7, e8, e9, cq, fa, cr, cs, aD, o, fb int64
	_, _, _, _, _, _ = cy, cR, dh, dD, dY, ee
	s = 0
	ct = m.G0
	b = ct - 192
	m.G0 = b
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&32 != 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < aE {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = aE + 1
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
D:
	Y = Fn12723(m, 8)
	a = m.M
	if Y == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(Y))) = l2
	aG = 1
	an = 0
	g = an
	i = Y
	j = aG
	o = 0
	k = an
	l = 19765972
	n = an
	q = aG
	r = s
a:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	if cg != 0 {
		goto k
	}
	Fn2144(m, l2)
	a = m.M
k:
	if q == 0 {
		goto F
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fb = *(*int64)(unsafe.Add(a, uint32(d)))
	if fb == 0 {
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ex == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aB == 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if ch == 0 {
		goto H
	}
	m.T0[ch].(func(*base.Module, int32))(m, aB)
	a = m.M
H:
	ey = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ey != 0 {
		Fn12726(m, aB)
		a = m.M
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	aC = d + 37
	cl = 255
I:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(eB)
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(eC)
	cm = cl
J:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(cm)
	m.G0 = b + 192
	return
K:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	ao = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = 0
	eD = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eD
	cz = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 191
	if cz == 2 {
		aM = 20505940
		goto M
	}
	cA = 20505936
	aI = 32
	aJ = b + aI
	cB = 0
	cC = m.G0
	t = cC - aI
	m.G0 = t
	aK = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cB
	aL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aK
	cD = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cD
	eE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eE
	cE = *(*int32)(unsafe.Add(a, _consts[102]))
	if cE != 2 {
		goto N
	}
	Fn4273(m, aL)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aK
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cG == cF {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = t + 32
	aM = 20505940
M:
	Fn9498(m, b+136, l2, aM)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cH != 1 {
		goto O
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	g = cK
	i = cM
	j = cN
	o = eF
	k = cO
	l = cL
	n = cP
	q = 1
	r = s
	goto a
N:
	Fn8670(m, cA, t+8)
	a = m.M
	goto l
O:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cQ
	cR = 0
	eH = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eH
	cS = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 191
	if cS == 2 {
		aR = 20506004
		goto P
	}
	cT = 20506000
	aN = 32
	aO = b + aN
	cU = 0
	cV = m.G0
	u = cV - aN
	m.G0 = u
	aP = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cU
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aP
	cW = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cW
	eI = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eI
	cX = *(*int32)(unsafe.Add(a, _consts[104]))
	if cX != 2 {
		goto Q
	}
	Fn4273(m, aQ)
	a = m.M
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aP
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cZ == cY {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = u + 32
	aR = 20506004
P:
	Fn9425(m, b+136, l2, aR)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c0 != 1 {
		goto R
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	w = c3
	x = c5
	y = c6
	F = eJ
	z = c7
	A = c4
	B = c8
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[86]))
	if du < dv {
		goto S
	}
	Fn8601(m, ab)
	a = m.M
	g = w
	i = x
	j = y
	o = F
	k = z
	l = A
	n = B
	q = 1
	r = s
	goto a
Q:
	Fn8670(m, cT, u+8)
	a = m.M
	goto m
S:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cd <= 1073741823 {
		goto T
	}
	g = w
	i = x
	j = y
	o = F
	k = z
	l = A
	n = B
	q = 1
	r = s
	goto a
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == 0 {
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bc = ba
	bd = dw
	ar = dx
W:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	eS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc
	dD = 0
	eT = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = eT
	dE = *(*int32)(unsafe.Add(a, _consts[108]))
	be = 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 191
	if dE == be {
		bi = 20505972
		goto X
	}
	dF = 20505968
	bf = b + 88
	dG = 0
	dH = m.G0
	C = dH - 32
	m.G0 = C
	bg = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dG
	bh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bg
	dI = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dI
	eU = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eU
	dJ = *(*int32)(unsafe.Add(a, _consts[108]))
	if dJ != 2 {
		goto Y
	}
	Fn4273(m, bh)
	a = m.M
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bg
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dL == dK {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = C + 32
	bi = 20505972
X:
	if ao == 0 {
		bo = be
		goto Z
	}
	e = b + 136
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	dN = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	dO = m.G0
	c = dO - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	bk = Fn1799(m, dM, dN, c+44)
	a = m.M
	if bk < bj {
		goto aa
	}
	if bk == 0 {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, ac)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dP == 0 {
		goto ac
	}
	eV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eY
	bl = 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn
	if bn != 0 {
		goto d
	}
	Fn2144(m, ac)
	a = m.M
d:
	m.G0 = c + 96
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if dW != 0 {
		goto ae
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	bo = dX
Z:
	dY = 0
	e3 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = e3
	dZ = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 191
	if dZ == 2 {
		bs = 20505988
		goto af
	}
	d0 = 20505984
	bp = b + 136
	d1 = 0
	d2 = m.G0
	D = d2 - 32
	m.G0 = D
	bq = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = d1
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bq
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = d3
	e4 = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = e4
	d4 = *(*int32)(unsafe.Add(a, _consts[110]))
	if d4 != 2 {
		goto ag
	}
	Fn4273(m, br)
	a = m.M
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bq
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if d6 == d5 {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = D + 32
	bs = 20505988
af:
	S = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	as = b + 88
	d7 = m.G0
	E = d7 - 16
	m.G0 = E
	at = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if at == 20193232 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if d8&536870912 != 0 {
		goto g
	}
	d9 = Fn2627(m, at, 20193232)
	a = m.M
	if d9 != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ah = -1
p:
	m.G0 = E + 16
	if ah < 0 {
		goto ah
	}
	if ah == 0 {
		goto ai
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= U {
		V = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	if U == 1073741823 {
		V = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		V = p
		goto e
	}
	Fn2144(m, p)
	a = m.M
	V = p
e:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+76))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	g = bo
	i = eo
	j = ar
	o = fa
	k = ep
	l = V
	n = h
	q = 0
	r = eq
	goto a
R:
	f = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn9226(m, b+32, b+24, ao, cw)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c9 != 1 {
		goto aj
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eN
	cn = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4658))<<(uint(cn)%64) | base.I64_extend_i32_u(b+136)
	aS = 12
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4631))<<(uint(cn)%64) | base.I64_extend_i32_u(b+aS)
	Fn8591(m, b+176, 16780651, b+88)
	a = m.M
	Z = Fn12723(m, aS)
	a = m.M
	if Z == 0 {
		goto L
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = da
	eO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(Z))) = eO
	db = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if db == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if aT == 0 {
		goto al
	}
	m.T0[aT].(func(*base.Module, int32))(m, ap)
	a = m.M
al:
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dc != 0 {
		Fn12726(m, ap)
		a = m.M
	}
c:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aa)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dg)
	eP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	L = aa
	N = Z
	O = 1
	X = eP
	P = aa
	Q = 19578024
	R = aa
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		w = L
		x = N
		y = O
		F = X
		z = P
		A = Q
		B = R
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		w = L
		x = N
		y = O
		F = X
		z = P
		A = Q
		B = R
		goto f
	}
	Fn2144(m, f)
	a = m.M
	w = L
	x = N
	y = O
	F = X
	z = P
	A = Q
	B = R
	goto f
aj:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	dh = 0
	eQ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = eQ
	di = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 191
	if di == 2 {
		aZ = 20505956
		goto am
	}
	dj = 20505952
	aW = b + 88
	dk = 0
	dl = m.G0
	v = dl - 32
	m.G0 = v
	aX = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dk
	aY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aX
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dm
	eR = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eR
	dn = *(*int32)(unsafe.Add(a, _consts[106]))
	if dn != 2 {
		goto an
	}
	Fn4273(m, aY)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aX
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dp == do {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = v + 32
	aZ = 20505956
am:
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn9505(m, b+136, l2, dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dr != 1 {
		goto U
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dt)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	co = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + -1
	if a6 != 1 {
		L = a0
		N = a2
		O = a3
		X = co
		P = a4
		Q = a1
		R = a5
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Fn8868(m, K+8)
	a = m.M
	if K == -1 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a7 + -1
	if a7 != 1 {
		goto t
	}
	Fn12725(m, K)
	a = m.M
t:
	L = a0
	N = a2
	O = a3
	X = co
	P = a4
	Q = a1
	R = a5
	goto r
ak:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[86]))
	if !(dd < de) {
		Fn8601(m, G)
		a = m.M
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto c
	}
	Fn2144(m, G)
	a = m.M
	goto c
an:
	Fn8670(m, dj, v+8)
	a = m.M
	goto s
V:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[86]))
	if dz <= dy {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb + 1
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = aq
	bd = dB
	ar = dA
	goto W
Y:
	Fn8670(m, dF, C+8)
	a = m.M
	goto n
h:
	ev = 0
	am = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ew = *(*int32)(unsafe.Add(a, _consts[86]))
	if ev < ew {
		goto ap
	}
	Fn8601(m, am)
	a = m.M
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto u
	}
	Fn2144(m, f)
	a = m.M
u:
	g = av
	i = aw
	j = ax
	o = aD
	k = ay
	l = az
	n = aA
	q = 1
	r = s
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(b+84)))
	Fn8868(m, W+8)
	a = m.M
	if W == -1 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b8 + -1
	if b8 != 1 {
		goto w
	}
	Fn12725(m, W)
	a = m.M
w:
	av = b2
	aw = b3
	ax = b4
	aD = cs
	ay = b5
	az = b6
	aA = b7
	goto h
ae:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(er)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(es)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	et = 0
	al = *(*int32)(unsafe.Add(a, uint32(b+176)))
	eu = *(*int32)(unsafe.Add(a, _consts[86]))
	if et < eu {
		goto ar
	}
	Fn8601(m, al)
	a = m.M
as:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + -1
	if b1 != 1 {
		av = bT
		aw = bV
		ax = bW
		aD = cr
		ay = bX
		az = bU
		aA = bY
		goto h
	}
	b2 = bT
	b3 = bV
	b4 = bW
	cs = cr
	b5 = bX
	b6 = bU
	b7 = bY
	goto v
at:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dV)
	bl = 0
	goto ad
ab:
	dU = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dU)
	goto d
aa:
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto au
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dR = *(*int32)(unsafe.Add(a, _consts[89]))
	if dR == 2 {
		goto av
	}
	Fn8564(m, c+95)
	a = m.M
av:
	dS = *(*int32)(unsafe.Add(a, _consts[90]))
	if dQ == dS {
		goto at
	}
	Fn8565(m, c+56, ad)
	a = m.M
aw:
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dT)
	ae = c + 56
	eZ = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = e2
	goto d
au:
	Fn8566(m, c+56)
	a = m.M
	goto aw
ag:
	Fn8670(m, d0, D+8)
	a = m.M
	goto o
ai:
	V = 0
	goto e
ah:
	bG = b + 133
	eg = m.G0
	au = eg - 16
	m.G0 = au
	ai = Fn4125(m)
	a = m.M
	if ai == 0 {
		cp = 0
		goto ax
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ei = *(*int32)(unsafe.Add(a, _consts[89]))
	if ei == 2 {
		goto ay
	}
	Fn8564(m, au+15)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, _consts[90]))
	if eh == ej {
		goto az
	}
	Fn8565(m, b+144, ai)
	a = m.M
	cp = 1
ax:
	*(*int64)(unsafe.Add(a, uint32(b+136))) = cp
	m.G0 = au + 16
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if e5 != 1 {
		goto aA
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
aB:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ek)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(el)
	cq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b+176)))
	en = *(*int32)(unsafe.Add(a, _consts[86]))
	if em < en {
		goto aC
	}
	Fn8601(m, ak)
	a = m.M
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + -1
	if bQ == 1 {
		b2 = bK
		b3 = bN
		b4 = bM
		cs = cq
		b5 = bL
		b6 = bJ
		b7 = bI
		goto v
	}
	av = bK
	aw = bN
	ax = bM
	aD = cq
	ay = bL
	az = bJ
	aA = bI
	goto h
g:
	ea = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if ea != 20225472 {
		goto aE
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if bt != -1 {
		bC = bt
		goto x
	}
aE:
	bu = Fn2165(m, S)
	a = m.M
	if bu != -1 {
		bC = bu
		goto x
	}
	H = Fn4125(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bv = *(*int32)(unsafe.Add(a, _consts[22]))
	if eb == bv {
		goto aF
	}
	Fn4105(m, H)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ah = -1
	goto p
x:
	ef = Fn1781(m, l2, S, bC, E+12)
	a = m.M
	if ef != -3 {
		goto aG
	}
	af = 0
	ag = -1
j:
	*(*int32)(unsafe.Add(a, uint32(as))) = af
	ah = ag
	goto p
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bw != 20193232 {
		goto aH
	}
	by = 17036955
	bz = bv
aI:
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = H
	ee = Fn4103(m, bz, by, E)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto i
	}
	Fn2144(m, H)
	a = m.M
	goto i
aH:
	ec = Fn2627(m, bw, 20193232)
	a = m.M
	if ec != 0 {
		goto aJ
	}
	bx = 17036996
aK:
	ed = *(*int32)(unsafe.Add(a, _consts[22]))
	by = bx
	bz = ed
	goto aI
aJ:
	bx = 17036955
	goto aK
aG:
	T = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if T == 0 {
		bD = 0
		af = bD
		ag = bD
		goto j
	}
	bE = 1
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		af = T
		ag = bE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bF + 1
	af = T
	ag = bE
	goto j
az:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	I = b + 104
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aL
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto aB
aL:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bH)
	goto aM
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP
	if bP != 0 {
		goto y
	}
	Fn2144(m, ak)
	a = m.M
y:
	goto aD
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto z
	}
	Fn2144(m, al)
	a = m.M
z:
	goto as
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto A
	}
	Fn2144(m, am)
	a = m.M
A:
	goto aq
T:
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		g = w
		i = x
		j = y
		o = F
		k = z
		l = A
		n = B
		q = 1
		r = s
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	g = w
	i = x
	j = y
	o = F
	k = z
	l = A
	n = B
	q = 1
	r = s
	goto a
F:
	ck = 255
	if g&ck != ck {
		goto aN
	}
	cm = 254
	goto J
G:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[86]))
	if !(ez < eA) {
		Fn8601(m, J)
		a = m.M
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto b
	}
	Fn2144(m, J)
	a = m.M
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	aC = l0 + 33
	cl = g
	goto I
}
func Fn10015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, h, aX, aY, aZ, P, a0, a1, p, Q, R, a2, a3, a4 int32
	var a5, S, k, v, T, U, a6, e, V, w, a7, x, a8, a9, ba, bb int32
	var y, bc, bd, W, X, Y, be, N, l, bf, Z, bg, f, aa, z, bh int32
	var A, bi, bj, bk, bl, B, bm, bn, ab, ac, ad, bo, bp, C, bq, br int32
	var bs, ae, bt, bu, q, af, ag, bv, bw, bx, by, ah, i, bz, ai, bA int32
	var c, aj, D, bB, bC, bD, E, bE, bF, bG, F, bH, ak, al, am, an int32
	var bI, bJ, bK, ao, bL, bM, bN, bO, bP, ap, bQ, bR, r, aq, ar, bS int32
	var bT, bU, bV, as, j, bW, at, bX, d, au, G, bY, bZ, b0, H, b1 int32
	var b2, b3, I, b4, av, aw, ax, ay, b5, b6, b7, az, b8, b9, ca, cb int32
	var cc, aA, cd, ce, s, aB, aC, cf, cg, ch, ci, aD, aE, n, cj, aF int32
	var ck, g, aG, J, cl, K, cm, cn, co, cp, L, cq, cr, aH, aI, aJ int32
	var cs, aK, t, aL, aM, o, aN, O, aO, aP, u, aQ int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var aR, aS, aT, aU int64
	_, _, _, _ = aX, bq, bN, ca
	aV = m.G0
	b = aV - 224
	m.G0 = b
	Fn10105(m, b+176, l1, l2, l3)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aW != 1 {
		goto o
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	aX = 0
	cx = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cx
	aY = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if aY == 2 {
		S = 20506260
		goto p
	}
	aZ = 20506256
	P = b + 176
	a0 = 0
	a1 = m.G0
	p = a1 - 32
	m.G0 = p
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = a0
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a2
	cy = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cy
	a3 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a3 != 2 {
		goto q
	}
	Fn4273(m, R)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = Q
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if a5 == a4 {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = p + 32
	S = 20506260
p:
	k = b + 176
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = 0
	a6 = m.G0
	e = a6 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = U
	V = Fn1799(m, v, T, e+44)
	a = m.M
	if V < U {
		goto r
	}
	if V == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, w)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a7 == 0 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cC
	W = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	m.G0 = e + 96
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if be != 1 {
		goto v
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + -1
	if aP != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, u+8)
	a = m.M
	if u == -1 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aQ + -1
	if aQ != 1 {
		goto i
	}
	Fn12725(m, u)
	a = m.M
i:
	goto a
q:
	Fn8670(m, aZ, p+8)
	a = m.M
	goto h
x:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bd)
	W = 0
	goto u
s:
	bc = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bc)
	goto b
r:
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a9 == 2 {
		goto z
	}
	Fn8564(m, e+95)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, _consts[90]))
	if a8 == ba {
		goto x
	}
	Fn8565(m, e+56, x)
	a = m.M
A:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bb)
	y = e + 56
	cD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cG
	goto b
y:
	Fn8566(m, e+56)
	a = m.M
	goto A
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if l2 == 0 {
		C = N
		goto j
	}
	if N&255 != 2 {
		C = N
		goto j
	}
	l = b + 136
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = 0
	bg = m.G0
	f = bg - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Z
	aa = Fn1799(m, bf, T, f+44)
	a = m.M
	if aa < Z {
		goto B
	}
	if aa == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, z)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bh == 0 {
		goto D
	}
	cL = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cO
	ab = 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	m.G0 = f + 96
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bo != 0 {
		goto w
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	C = bp
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bq = 0
	cT = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cT
	br = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if br == 2 {
		ah = 20509620
		goto F
	}
	bs = 20509616
	ae = b + 136
	bt = 0
	bu = m.G0
	q = bu - 32
	m.G0 = q
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bt
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = af
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bv
	cU = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cU
	bw = *(*int32)(unsafe.Add(a, _consts[114]))
	if bw != 2 {
		goto G
	}
	Fn4273(m, ag)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = af
	by = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if by == bx {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = q + 32
	ah = 20509620
F:
	i = b + 176
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = Fn1799(m, v, bz, c+8)
	a = m.M
	if aj < ai {
		goto H
	}
	if aj == 0 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, D)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == 0 {
		goto J
	}
	cV = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cX
	bC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = bD
	al = 1
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	if an != 0 {
		goto d
	}
	Fn2144(m, D)
	a = m.M
d:
	m.G0 = c + 96
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bI != 1 {
		goto L
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c4
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + -1
	if ao == 1 {
		goto g
	}
	goto a
M:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bn)
	ab = 0
	goto E
C:
	bm = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bm)
	goto c
B:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[89]))
	if bj == 2 {
		goto O
	}
	Fn8564(m, f+95)
	a = m.M
O:
	bk = *(*int32)(unsafe.Add(a, _consts[90]))
	if bi == bk {
		goto M
	}
	Fn8565(m, f+56, A)
	a = m.M
P:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bl)
	B = f + 56
	cP = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cS
	goto c
N:
	Fn8566(m, f+56)
	a = m.M
	goto P
G:
	Fn8670(m, bs, q+8)
	a = m.M
	goto k
Q:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	ak = bH
	al = 0
	goto K
I:
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto d
H:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	if bF == 2 {
		goto S
	}
	Fn8564(m, c+95)
	a = m.M
S:
	bG = *(*int32)(unsafe.Add(a, _consts[90]))
	if bE == bG {
		goto Q
	}
	Fn8565(m, c+56, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	F = c + 56
	cY = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c1
	goto d
R:
	Fn8566(m, c+56)
	a = m.M
	goto T
U:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	o = Fn12723(m, 112)
	a = m.M
	if o == 0 {
		goto V
	}
	if C&255 == 2 {
		goto W
	}
	aN = C
X:
	*(*uint8)(unsafe.Add(a, uint32(o)+48)) = uint8(aN)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+44)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 22
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if aM&255 == 2 {
		goto Y
	}
	aO = aM
Z:
	*(*uint8)(unsafe.Add(a, uint32(o)+49)) = uint8(aO)
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+56)))
	Fn9752(m, t+8)
	a = m.M
	if t == -1 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aL + -1
	if aL != 1 {
		goto l
	}
	Fn12725(m, t)
	a = m.M
l:
	goto a
L:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bN = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c5
	bO = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if bO == 2 {
		as = 20509652
		goto aa
	}
	bP = 20509648
	ap = b + 136
	bQ = 0
	bR = m.G0
	r = bR - 32
	m.G0 = r
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bQ
	ar = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aq
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bS
	c6 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c6
	bT = *(*int32)(unsafe.Add(a, _consts[116]))
	if bT != 2 {
		goto ab
	}
	Fn4273(m, ar)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aq
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if bV == bU {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = r + 32
	as = 20509652
aa:
	j = b + 176
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 0
	bX = m.G0
	d = bX - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	au = Fn1799(m, v, bW, d+8)
	a = m.M
	if au < at {
		goto ac
	}
	if au == 0 {
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, G)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 0 {
		goto ae
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = c9
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = b0
	aw = 1
af:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	m.G0 = d + 96
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b5 != 1 {
		goto ag
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dg
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	if h == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az + -1
	if az == 1 {
		goto g
	}
	goto a
ab:
	Fn8670(m, bP, r+8)
	a = m.M
	goto m
ah:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	av = b4
	aw = 0
	goto af
ad:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
ac:
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b2 == 2 {
		goto aj
	}
	Fn8564(m, d+95)
	a = m.M
aj:
	b3 = *(*int32)(unsafe.Add(a, _consts[90]))
	if b1 == b3 {
		goto ah
	}
	Fn8565(m, d+56, H)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	I = d + 56
	da = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dd
	goto e
ai:
	Fn8566(m, d+56)
	a = m.M
	goto ak
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ca = 0
	dh = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dh
	cb = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if cb == 2 {
		aD = 20509636
		goto al
	}
	cc = 20509632
	aA = b + 176
	cd = 0
	ce = m.G0
	s = ce - 32
	m.G0 = s
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cd
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	cf = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cf
	di = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = di
	cg = *(*int32)(unsafe.Add(a, _consts[118]))
	if cg != 2 {
		goto am
	}
	Fn4273(m, aC)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aB
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if ci == ch {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = s + 32
	aD = 20509636
al:
	aE = 96
	n = b + aE
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = 0
	ck = m.G0
	g = ck - aE
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aF
	aG = Fn1799(m, v, cj, g+44)
	a = m.M
	if aG < aF {
		goto an
	}
	if aG == 0 {
		goto ao
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, J)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cl == 0 {
		goto ap
	}
	dj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dm
	aH = 1
aq:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	if aJ != 0 {
		goto f
	}
	Fn2144(m, J)
	a = m.M
f:
	m.G0 = g + 96
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cs != 1 {
		goto U
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + -1
	if aK != 1 {
		goto a
	}
	goto g
am:
	Fn8670(m, cc, s+8)
	a = m.M
	goto n
ar:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cr)
	aH = 0
	goto aq
ao:
	cq = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cq)
	goto f
an:
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto as
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cn = *(*int32)(unsafe.Add(a, _consts[89]))
	if cn == 2 {
		goto at
	}
	Fn8564(m, g+95)
	a = m.M
at:
	co = *(*int32)(unsafe.Add(a, _consts[90]))
	if cm == co {
		goto ar
	}
	Fn8565(m, g+56, K)
	a = m.M
au:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cp)
	L = g + 56
	dn = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dq
	goto f
as:
	Fn8566(m, g+56)
	a = m.M
	goto au
V:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aN = 0
	goto X
Y:
	aO = O
	goto Z
}
func Fn10211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dG, d, W, bw, f, R, cg, ch, bU, ci, S, dH, bh, dI, dJ, cj int32
	var ck, cl, X, cm, bx, cn, T, dK, dL, dM, bV, co, cp, cq, cr, Y int32
	var k, dN, dO, bi, bW, cs, bX, ct, cu, cv, cw, bY, bZ, cx, cy, cz int32
	var g, B, cA, cB, by, cC, cD, cE, cF, b0, cG, b1, b2, cH, cI, dP int32
	var bz, cJ, b3, b4, cK, cL, b5, cM, e, cN, b6, b7, cO, b8, cP, cQ int32
	var cR, cS, cT, l, b9, dQ, cU, b, cV, h, C, cW, cX, bA, cY, cZ int32
	var c0, ca, bj, c1, cb, cc, c2, c3, dR, bk, c4, dS, c5, c, c6, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, c7, c8, c9, bl, eR int32
	var D, eS int32
	var eT, eU, da, eV, eW, eX, eY, db, cd, eZ, dc, dd, bB, ce, de, df int64
	var e0, e1, e2, e3, bC, bD, bm, bn, Z, aa, ab, ac, ad, ae, af, bo int64
	var bp, E, e4, e5, e6, n, ag, ah, ai, aj, ak, al, am, e7, e8, o int64
	var F, e9, dg, fa, p, an, ao, ap, aq, ar, as, at, dh, fb, q, G int64
	var di, dj, fc, r, au, av, aw, ax, ay, az, aA, fd, s, H, dk, U int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, I, t, aB, aC, aD, aE, aF, aG int64
	var aH, i, J, fe, dl, ff, dm, dn, fg, do, dp, dq, dr, ds, dt, du int64
	var fh, fi, fj, fk, dv, cf, dw, dx, fl, fm, fn, fo, bL, bM, br, bs int64
	var aI, aJ, aK, aL, aM, aN, aO, bt, bu, K, fp, fq, fr, u, aP, aQ int64
	var aR, aS, aT, aU, aV, fs, ft, v, L, fu, dy, fv, w, aW, aX, aY int64
	var aZ, a0, a1, a2, dz, fw, x, N, dA, dB, fx, y, a3, a4, a5, a6 int64
	var a7, a8, a9, fy, z, O, dC, V, bv, bN, bO, bP, bQ, bR, bS, bT int64
	var P, A, ba, bb, bc, bd, be, bf, bg, j, Q, fz, dD, fA, dE, dF int64
	var fB, fC, fD, fE, fF int64
	_ = dI
	dG = m.G0
	d = dG - 32
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = W + l1
	if uint32(bw) < uint32(W) {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	cg = int32(uint32(R) >> 3)
	ch = cg * 7
	if uint32(f) < 8 {
		goto j
	}
	bU = ch
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ci = bU + 1
	if uint32(ci) < uint32(bw) {
		goto m
	}
	S = ci
n:
	dH = m.G0
	bh = dH - 16
	m.G0 = bh
	if S != 0 {
		goto o
	}
	dI = 0
	eT = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d))) = eU
p:
	m.G0 = bh + 16
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		bl = Y
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = dO
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dN - W
	b5 = -1
	if f == 0 {
		bl = b5
		goto a
	}
	cM = (f*136 + 143) & -8
	if f+cM == -9 {
		bl = b5
		goto a
	}
	Fn12726(m, cL-cM)
	a = m.M
	bl = b5
a:
	m.G0 = d + 32
	return bl
i:
	eR = m.G0
	D = eR - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(eS)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	c9 = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c9 - W
	bl = -1
	goto a
j:
	bU = f
	goto k
m:
	S = bw
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dJ = base.I32_div_u_s(S<<3, int32(7))
	X = int32(1) << (uint(32-base.I32_clz(dJ+-1)) % 32)
w:
	da = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(X)
	if base.I32_wrap_i64(int64(uint64(da)>>32)) != 0 {
		goto b
	}
	cm = base.I32_wrap_i64(da)
	if 4294967288 < uint32(cm) {
		goto b
	}
	bx = X + 8
	cn = (cm + 7) & -8
	T = bx + cn
	if uint32(T) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	co = 8
y:
	cp = co + cn
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, cp, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	cq = X + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if uint32(X) < 9 {
		goto A
	}
	cr = int32(uint32(X)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cr
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cj = 4
	ck = 8
	if uint32(S) < uint32(cj) {
		goto C
	}
	cl = S&ck + ck
D:
	X = cl
	goto w
C:
	cl = cj
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dK = Fn12730(m, bh+12, 8, T)
	a = m.M
	if dK != 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dL
G:
	if bV != 0 {
		co = bV
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dM = Fn12722(m, T)
	a = m.M
	bV = dM
	goto G
A:
	cr = cq
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = *(*int64)(unsafe.Add(a, uint32(bi)))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = 0
	cs = W
	bX = bi
	cd = (eV ^ -1) & -9187201950435737472
H:
	if cd != 0 {
		bZ = bW
		cx = bX
		bB = cd
		goto I
	}
	ct = bW
	cu = bX
J:
	cv = 8
	cw = ct + cv
	bY = cu + cv
	eZ = *(*int64)(unsafe.Add(a, uint32(bY)))
	dc = -9187201950435737472
	dd = eZ & dc
	if dd == dc {
		ct = cw
		cu = bY
		goto J
	}
	bZ = cw
	cx = bY
	bB = dd ^ -9187201950435737472
I:
	cy = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cz = bi + (0-cy)*136
	g = *(*int32)(unsafe.Add(a, uint32(cz+-128)))
	B = *(*int32)(unsafe.Add(a, uint32(cz+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	*(*int64)(unsafe.Add(a, uint32(d))) = eX
	ce = (db + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto K
	}
	if 1 < uint32(g) {
		goto L
	}
	de = 0
	if g != 1 {
		bC = de
		bD = de
		goto c
	}
	df = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bC = df
	bD = df
c:
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	bn = bm ^ bC
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bp = bo ^ bD
	E = (bn<<(uint(Z)%64) | bn&aa<<(uint(ab)%64) | (bn&ac<<(uint(ad)%64) | bn&ae<<(uint(af)%64)) | (int64(uint64(bm)>>(uint(af)%64))&ae | int64(uint64(bm)>>(uint(ad)%64))&ac | (int64(uint64(bm)>>(uint(ab)%64))&aa | int64(uint64(bm)>>(uint(Z)%64))))) * (bp ^ -1)
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	U = base.I64_rotl(E<<(uint(Z)%64)|E&aa<<(uint(ab)%64)|(E&ac<<(uint(ad)%64)|E&ae<<(uint(af)%64))|(int64(uint64(E)>>(uint(af)%64))&ae|int64(uint64(E)>>(uint(ad)%64))&ac|(int64(uint64(E)>>(uint(ab)%64))&aa|int64(uint64(E)>>(uint(Z)%64))))^(e4+ce)^(bp<<(uint(Z)%64)|bp&aa<<(uint(ab)%64)|(bp&ac<<(uint(ad)%64)|bp&ae<<(uint(af)%64))|(int64(uint64(bo)>>(uint(af)%64))&ae|int64(uint64(bo)>>(uint(ad)%64))&ac|(int64(uint64(bo)>>(uint(ab)%64))&aa|int64(uint64(bo)>>(uint(Z)%64)))))*bn, int64(23))
e:
	bq = U ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	I = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(U)>>(uint(bK)%64))&bJ | int64(uint64(U)>>(uint(bI)%64))&bH | (int64(uint64(U)>>(uint(bG)%64))&bF | int64(uint64(U)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I<<(uint(bE)%64) | I&bF<<(uint(bG)%64) | (I&bH<<(uint(bI)%64) | I&bJ<<(uint(bK)%64)) | (int64(uint64(I)>>(uint(bK)%64))&bJ | int64(uint64(I)>>(uint(bI)%64))&bH | (int64(uint64(I)>>(uint(bG)%64))&bF | int64(uint64(I)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aB = 56
	aC = 65280
	aD = 40
	aE = 16711680
	aF = 24
	aG = 4278190080
	aH = 8
	i = *(*int64)(unsafe.Add(a, uint32(d)+16))
	J = (i<<(uint(aB)%64) | i&aC<<(uint(aD)%64) | (i&aE<<(uint(aF)%64) | i&aG<<(uint(aH)%64)) | (int64(uint64(i)>>(uint(aH)%64))&aG | int64(uint64(i)>>(uint(aF)%64))&aE | (int64(uint64(i)>>(uint(aD)%64))&aC | int64(uint64(i)>>(uint(aB)%64))))) * (t ^ -1)
	cF = base.I32_wrap_i64(base.I64_rotl((t<<(uint(aB)%64)|t&aC<<(uint(aD)%64)|(t&aE<<(uint(aF)%64)|t&aG<<(uint(aH)%64))|(int64(uint64(t)>>(uint(aH)%64))&aG|int64(uint64(t)>>(uint(aF)%64))&aE|(int64(uint64(t)>>(uint(aD)%64))&aC|int64(uint64(t)>>(uint(aB)%64)))))*i^(J<<(uint(aB)%64)|J&aC<<(uint(aD)%64)|(J&aE<<(uint(aF)%64)|J&aG<<(uint(aH)%64))|(int64(uint64(J)>>(uint(aH)%64))&aG|int64(uint64(J)>>(uint(aF)%64))&aE|(int64(uint64(J)>>(uint(aD)%64))&aC|int64(uint64(J)>>(uint(aB)%64))))), i))
	b0 = Y & cF
	fe = *(*int64)(unsafe.Add(a, uint32(k+b0)))
	dl = fe & -9187201950435737472
	if dl != 0 {
		dn = dl
		cH = b0
		goto M
	}
	cG = b0
	b1 = 8
N:
	b2 = (cG + b1) & Y
	ff = *(*int64)(unsafe.Add(a, uint32(k+b2)))
	dm = ff & -9187201950435737472
	if dm == 0 {
		cG = b2
		b1 = b1 + 8
		goto N
	}
	dn = dm
	cH = b2
M:
	cI = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dn)))>>3) + cH) & Y
	dP = int32(*(*int8)(unsafe.Add(a, uint32(k+cI))))
	if dP < 0 {
		bz = cI
		goto O
	}
	fg = *(*int64)(unsafe.Add(a, uint32(k)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fg&-9187201950435737472))) >> 3)
O:
	cJ = int32(uint32(cF) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bz))) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(k+(bz+-8)&Y+8))) = uint8(cJ)
	b3 = -1
	b4 = 136
	base.MemoryCopy(m, k+(bz^b3)*b4, bi+(cy^b3)*b4, b4)
	cK = cs + b3
	if cK != 0 {
		bW = bZ
		cs = cK
		bX = cx
		cd = (bB + -1) & bB
		goto H
	}
	cL = bi
	goto r
K:
	if 16 < uint32(g) {
		goto P
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(d)))
	e6 = *(*int64)(unsafe.Add(a, uint32(B)))
	n = e5 ^ e6
	ag = 56
	ah = 65280
	ai = 40
	aj = 16711680
	ak = 24
	al = 4278190080
	am = 8
	e7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = e7 ^ e8
	F = (n<<(uint(ag)%64) | n&ah<<(uint(ai)%64) | (n&aj<<(uint(ak)%64) | n&al<<(uint(am)%64)) | (int64(uint64(n)>>(uint(am)%64))&al | int64(uint64(n)>>(uint(ak)%64))&aj | (int64(uint64(n)>>(uint(ai)%64))&ah | int64(uint64(n)>>(uint(ag)%64))))) * (o ^ -1)
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	U = base.I64_rotl(F<<(uint(ag)%64)|F&ah<<(uint(ai)%64)|(F&aj<<(uint(ak)%64)|F&al<<(uint(am)%64))|(int64(uint64(F)>>(uint(am)%64))&al|int64(uint64(F)>>(uint(ak)%64))&aj|(int64(uint64(F)>>(uint(ai)%64))&ah|int64(uint64(F)>>(uint(ag)%64))))^(e9+ce)^(o<<(uint(ag)%64)|o&ah<<(uint(ai)%64)|(o&aj<<(uint(ak)%64)|o&al<<(uint(am)%64))|(int64(uint64(o)>>(uint(am)%64))&al|int64(uint64(o)>>(uint(ak)%64))&aj|(int64(uint64(o)>>(uint(ai)%64))&ah|int64(uint64(o)>>(uint(ag)%64)))))*n, int64(23))
	goto e
L:
	cA = B + g
	if !(3 < uint32(g)) {
		e0 = int64(*(*uint8)(unsafe.Add(a, uint32(cA+-1))))
		e1 = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bC = e1
		bD = e0
		goto c
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+-4))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bC = e3
	bD = e2
	goto c
P:
	dg = *(*int64)(unsafe.Add(a, uint32(d)))
	cB = B + g + -16
	fa = *(*int64)(unsafe.Add(a, uint32(cB)))
	p = dg ^ fa
	an = 56
	ao = 65280
	ap = 40
	aq = 16711680
	ar = 24
	as = 4278190080
	at = 8
	dh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	q = dh ^ fb
	G = (p<<(uint(an)%64) | p&ao<<(uint(ap)%64) | (p&aq<<(uint(ar)%64) | p&as<<(uint(at)%64)) | (int64(uint64(p)>>(uint(at)%64))&as | int64(uint64(p)>>(uint(ar)%64))&aq | (int64(uint64(p)>>(uint(ap)%64))&ao | int64(uint64(p)>>(uint(an)%64))))) * (q ^ -1)
	di = *(*int64)(unsafe.Add(a, uint32(d)+24))
	by = B
	cC = g
	dj = base.I64_rotl(G<<(uint(an)%64)|G&ao<<(uint(ap)%64)|(G&aq<<(uint(ar)%64)|G&as<<(uint(at)%64))|(int64(uint64(G)>>(uint(at)%64))&as|int64(uint64(G)>>(uint(ar)%64))&aq|(int64(uint64(G)>>(uint(ap)%64))&ao|int64(uint64(G)>>(uint(an)%64))))^(di+ce)^(q<<(uint(an)%64)|q&ao<<(uint(ap)%64)|(q&aq<<(uint(ar)%64)|q&as<<(uint(at)%64))|(int64(uint64(q)>>(uint(at)%64))&as|int64(uint64(q)>>(uint(ar)%64))&aq|(int64(uint64(q)>>(uint(ap)%64))&ao|int64(uint64(q)>>(uint(an)%64)))))*p, int64(23))
Q:
	fc = *(*int64)(unsafe.Add(a, uint32(by)))
	r = dg ^ fc
	au = 56
	av = 65280
	aw = 40
	ax = 16711680
	ay = 24
	az = 4278190080
	aA = 8
	fd = *(*int64)(unsafe.Add(a, uint32(by)+8))
	s = dh ^ fd
	H = (r<<(uint(au)%64) | r&av<<(uint(aw)%64) | (r&ax<<(uint(ay)%64) | r&az<<(uint(aA)%64)) | (int64(uint64(r)>>(uint(aA)%64))&az | int64(uint64(r)>>(uint(ay)%64))&ax | (int64(uint64(r)>>(uint(aw)%64))&av | int64(uint64(r)>>(uint(au)%64))))) * (s ^ -1)
	dk = base.I64_rotl(H<<(uint(au)%64)|H&av<<(uint(aw)%64)|(H&ax<<(uint(ay)%64)|H&az<<(uint(aA)%64))|(int64(uint64(H)>>(uint(aA)%64))&az|int64(uint64(H)>>(uint(ay)%64))&ax|(int64(uint64(H)>>(uint(aw)%64))&av|int64(uint64(H)>>(uint(au)%64))))^(dj+di)^(s<<(uint(au)%64)|s&av<<(uint(aw)%64)|(s&ax<<(uint(ay)%64)|s&az<<(uint(aA)%64))|(int64(uint64(s)>>(uint(aA)%64))&az|int64(uint64(s)>>(uint(ay)%64))&ax|(int64(uint64(s)>>(uint(aw)%64))&av|int64(uint64(s)>>(uint(au)%64)))))*r, int64(23))
	cD = 16
	cE = cC + -16
	if uint32(cD) < uint32(cE) {
		by = by + cD
		cC = cE
		dj = dk
		goto Q
	}
	U = dk
	goto e
s:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = 0
	b6 = cg + base.B2i32(R&7 != cN)
	if b6 == 1 {
		cS = cN
		goto R
	}
	b7 = 0
	cO = b6 & 1073741822
S:
	b8 = e + b7
	do = *(*int64)(unsafe.Add(a, uint32(b8)))
	dp = -1
	dq = 7
	dr = 72340172838076673
	ds = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b8))) = int64(uint64(do^dp)>>(uint(dq)%64))&dr + (do | ds)
	cP = b8 + 8
	dt = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = int64(uint64(dt^dp)>>(uint(dq)%64))&dr + (dt | ds)
	cQ = b7 + 16
	cR = cO + -2
	if cR != 0 {
		b7 = cQ
		cO = cR
		goto S
	}
	if b6&1 == 0 {
		goto T
	}
	cS = cQ
R:
	cT = e + cS
	du = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(cT))) = int64(uint64(du^-1)>>7)&72340172838076673 + (du | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	fh = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = fh
f:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = 0
V:
	b9 = e + l
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dQ != 128 {
		goto g
	}
	cU = 136
	b = e + (l^-1)*cU
	cV = e + (0-l)*cU
W:
	h = *(*int32)(unsafe.Add(a, uint32(cV+-128)))
	C = *(*int32)(unsafe.Add(a, uint32(cV+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fk
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(d))) = fj
	cf = (dv + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto X
	}
	if 1 < uint32(h) {
		goto Y
	}
	dw = 0
	if h != 1 {
		bL = dw
		bM = dw
		goto d
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bL = dx
	bM = dx
d:
	br = *(*int64)(unsafe.Add(a, uint32(d)))
	bs = br ^ bL
	aI = 56
	aJ = 65280
	aK = 40
	aL = 16711680
	aM = 24
	aN = 4278190080
	aO = 8
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = bt ^ bM
	K = (bs<<(uint(aI)%64) | bs&aJ<<(uint(aK)%64) | (bs&aL<<(uint(aM)%64) | bs&aN<<(uint(aO)%64)) | (int64(uint64(br)>>(uint(aO)%64))&aN | int64(uint64(br)>>(uint(aM)%64))&aL | (int64(uint64(br)>>(uint(aK)%64))&aJ | int64(uint64(br)>>(uint(aI)%64))))) * (bu ^ -1)
	fp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	V = base.I64_rotl(K<<(uint(aI)%64)|K&aJ<<(uint(aK)%64)|(K&aL<<(uint(aM)%64)|K&aN<<(uint(aO)%64))|(int64(uint64(K)>>(uint(aO)%64))&aN|int64(uint64(K)>>(uint(aM)%64))&aL|(int64(uint64(K)>>(uint(aK)%64))&aJ|int64(uint64(K)>>(uint(aI)%64))))^(fp+cf)^(bu<<(uint(aI)%64)|bu&aJ<<(uint(aK)%64)|(bu&aL<<(uint(aM)%64)|bu&aN<<(uint(aO)%64))|(int64(uint64(bt)>>(uint(aO)%64))&aN|int64(uint64(bt)>>(uint(aM)%64))&aL|(int64(uint64(bt)>>(uint(aK)%64))&aJ|int64(uint64(bt)>>(uint(aI)%64)))))*bs, int64(23))
h:
	bv = V ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	P = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(V)>>(uint(bT)%64))&bS | int64(uint64(V)>>(uint(bR)%64))&bQ | (int64(uint64(V)>>(uint(bP)%64))&bO | int64(uint64(V)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P<<(uint(bN)%64) | P&bO<<(uint(bP)%64) | (P&bQ<<(uint(bR)%64) | P&bS<<(uint(bT)%64)) | (int64(uint64(P)>>(uint(bT)%64))&bS | int64(uint64(P)>>(uint(bR)%64))&bQ | (int64(uint64(P)>>(uint(bP)%64))&bO | int64(uint64(P)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	j = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = (j<<(uint(ba)%64) | j&bb<<(uint(bc)%64) | (j&bd<<(uint(be)%64) | j&bf<<(uint(bg)%64)) | (int64(uint64(j)>>(uint(bg)%64))&bf | int64(uint64(j)>>(uint(be)%64))&bd | (int64(uint64(j)>>(uint(bc)%64))&bb | int64(uint64(j)>>(uint(ba)%64))))) * (A ^ -1)
	ca = base.I32_wrap_i64(base.I64_rotl((A<<(uint(ba)%64)|A&bb<<(uint(bc)%64)|(A&bd<<(uint(be)%64)|A&bf<<(uint(bg)%64))|(int64(uint64(A)>>(uint(bg)%64))&bf|int64(uint64(A)>>(uint(be)%64))&bd|(int64(uint64(A)>>(uint(bc)%64))&bb|int64(uint64(A)>>(uint(ba)%64)))))*j^(Q<<(uint(ba)%64)|Q&bb<<(uint(bc)%64)|(Q&bd<<(uint(be)%64)|Q&bf<<(uint(bg)%64))|(int64(uint64(Q)>>(uint(bg)%64))&bf|int64(uint64(Q)>>(uint(be)%64))&bd|(int64(uint64(Q)>>(uint(bc)%64))&bb|int64(uint64(Q)>>(uint(ba)%64))))), j))
	bj = f & ca
	fz = *(*int64)(unsafe.Add(a, uint32(e+bj)))
	dD = fz & -9187201950435737472
	if dD != 0 {
		c2 = bj
		dF = dD
		goto Z
	}
	c1 = bj
	cb = 8
aa:
	cc = (c1 + cb) & f
	fA = *(*int64)(unsafe.Add(a, uint32(e+cc)))
	dE = fA & -9187201950435737472
	if dE == 0 {
		c1 = cc
		cb = cb + 8
		goto aa
	}
	c2 = cc
	dF = dE
Z:
	c3 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dF)))>>3) + c2) & f
	dR = int32(*(*int8)(unsafe.Add(a, uint32(e+c3))))
	if dR < 0 {
		bk = c3
		goto ab
	}
	fB = *(*int64)(unsafe.Add(a, uint32(e)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fB&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(l-bj))&f) < 8 {
		goto ac
	}
	c4 = e + bk
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = int32(uint32(ca) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(e+(bk+-8)&f+8))) = uint8(c5)
	c = e + (bk^-1)*136
	if dS != 255 {
		goto ad
	}
	c6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c6)
	base.MemoryCopy(m, c, b, int32(136))
g:
	if l != f {
		l = l + 1
		goto V
	}
	if uint32(f) < 8 {
		goto ae
	}
	c8 = ch
af:
	c9 = c8
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, e+8, e, R)
	goto f
ac:
	c7 = int32(uint32(ca) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c7)
	goto g
X:
	if 16 < uint32(h) {
		goto ag
	}
	fq = *(*int64)(unsafe.Add(a, uint32(d)))
	fr = *(*int64)(unsafe.Add(a, uint32(C)))
	u = fq ^ fr
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	fs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = fs ^ ft
	L = (u<<(uint(aP)%64) | u&aQ<<(uint(aR)%64) | (u&aS<<(uint(aT)%64) | u&aU<<(uint(aV)%64)) | (int64(uint64(u)>>(uint(aV)%64))&aU | int64(uint64(u)>>(uint(aT)%64))&aS | (int64(uint64(u)>>(uint(aR)%64))&aQ | int64(uint64(u)>>(uint(aP)%64))))) * (v ^ -1)
	fu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	V = base.I64_rotl(L<<(uint(aP)%64)|L&aQ<<(uint(aR)%64)|(L&aS<<(uint(aT)%64)|L&aU<<(uint(aV)%64))|(int64(uint64(L)>>(uint(aV)%64))&aU|int64(uint64(L)>>(uint(aT)%64))&aS|(int64(uint64(L)>>(uint(aR)%64))&aQ|int64(uint64(L)>>(uint(aP)%64))))^(fu+cf)^(v<<(uint(aP)%64)|v&aQ<<(uint(aR)%64)|(v&aS<<(uint(aT)%64)|v&aU<<(uint(aV)%64))|(int64(uint64(v)>>(uint(aV)%64))&aU|int64(uint64(v)>>(uint(aT)%64))&aS|(int64(uint64(v)>>(uint(aR)%64))&aQ|int64(uint64(v)>>(uint(aP)%64)))))*u, int64(23))
	goto h
Y:
	cW = C + h
	if !(3 < uint32(h)) {
		fl = int64(*(*uint8)(unsafe.Add(a, uint32(cW+-1))))
		fm = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bL = fm
		bM = fl
		goto d
	}
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(cW+-4))))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bL = fo
	bM = fn
	goto d
ag:
	dy = *(*int64)(unsafe.Add(a, uint32(d)))
	cX = C + h + -16
	fv = *(*int64)(unsafe.Add(a, uint32(cX)))
	w = dy ^ fv
	aW = 56
	aX = 65280
	aY = 40
	aZ = 16711680
	a0 = 24
	a1 = 4278190080
	a2 = 8
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	x = dz ^ fw
	N = (w<<(uint(aW)%64) | w&aX<<(uint(aY)%64) | (w&aZ<<(uint(a0)%64) | w&a1<<(uint(a2)%64)) | (int64(uint64(w)>>(uint(a2)%64))&a1 | int64(uint64(w)>>(uint(a0)%64))&aZ | (int64(uint64(w)>>(uint(aY)%64))&aX | int64(uint64(w)>>(uint(aW)%64))))) * (x ^ -1)
	dA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bA = C
	cY = h
	dB = base.I64_rotl(N<<(uint(aW)%64)|N&aX<<(uint(aY)%64)|(N&aZ<<(uint(a0)%64)|N&a1<<(uint(a2)%64))|(int64(uint64(N)>>(uint(a2)%64))&a1|int64(uint64(N)>>(uint(a0)%64))&aZ|(int64(uint64(N)>>(uint(aY)%64))&aX|int64(uint64(N)>>(uint(aW)%64))))^(dA+cf)^(x<<(uint(aW)%64)|x&aX<<(uint(aY)%64)|(x&aZ<<(uint(a0)%64)|x&a1<<(uint(a2)%64))|(int64(uint64(x)>>(uint(a2)%64))&a1|int64(uint64(x)>>(uint(a0)%64))&aZ|(int64(uint64(x)>>(uint(aY)%64))&aX|int64(uint64(x)>>(uint(aW)%64)))))*w, int64(23))
ah:
	fx = *(*int64)(unsafe.Add(a, uint32(bA)))
	y = dy ^ fx
	a3 = 56
	a4 = 65280
	a5 = 40
	a6 = 16711680
	a7 = 24
	a8 = 4278190080
	a9 = 8
	fy = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	z = dz ^ fy
	O = (y<<(uint(a3)%64) | y&a4<<(uint(a5)%64) | (y&a6<<(uint(a7)%64) | y&a8<<(uint(a9)%64)) | (int64(uint64(y)>>(uint(a9)%64))&a8 | int64(uint64(y)>>(uint(a7)%64))&a6 | (int64(uint64(y)>>(uint(a5)%64))&a4 | int64(uint64(y)>>(uint(a3)%64))))) * (z ^ -1)
	dC = base.I64_rotl(O<<(uint(a3)%64)|O&a4<<(uint(a5)%64)|(O&a6<<(uint(a7)%64)|O&a8<<(uint(a9)%64))|(int64(uint64(O)>>(uint(a9)%64))&a8|int64(uint64(O)>>(uint(a7)%64))&a6|(int64(uint64(O)>>(uint(a5)%64))&a4|int64(uint64(O)>>(uint(a3)%64))))^(dB+dA)^(z<<(uint(a3)%64)|z&a4<<(uint(a5)%64)|(z&a6<<(uint(a7)%64)|z&a8<<(uint(a9)%64))|(int64(uint64(z)>>(uint(a9)%64))&a8|int64(uint64(z)>>(uint(a7)%64))&a6|(int64(uint64(z)>>(uint(a5)%64))&a4|int64(uint64(z)>>(uint(a3)%64)))))*y, int64(23))
	cZ = 16
	c0 = cY + -16
	if uint32(cZ) < uint32(c0) {
		bA = bA + cZ
		cY = c0
		dB = dC
		goto ah
	}
	V = dC
	goto h
ad:
	fC = *(*int64)(unsafe.Add(a, uint32(c)))
	fD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fD
	*(*int64)(unsafe.Add(a, uint32(b))) = fC
	fE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fE
	dT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dT
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	eb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	eh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ej
	el = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = el
	en = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	ep = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	er = *(*int32)(unsafe.Add(a, uint32(b)+84))
	es = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = er
	et = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	ex = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ex
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ez
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eB
	eD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	eF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eH
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eJ
	eL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	eN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eP
	goto W
ae:
	c8 = f
	goto af
}
func Fn10238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dG, d, bg, bw, f, R, cg, ch, bU, ci, S, dH, bh, dI, dJ, cj int32
	var ck, cl, W, cm, bx, cn, T, dK, dL, dM, bV, co, cp, cq, cr, X int32
	var k, dN, dO, bi, cs, bW, bX, ct, cu, cv, cw, bY, bZ, cx, cy, cz int32
	var g, B, cA, cB, by, cC, cD, cE, cF, b0, cG, b1, b2, cH, cI, dP int32
	var bz, cJ, b3, b4, cK, cL, b5, cM, e, cN, b6, b7, cO, b8, cP, cQ int32
	var cR, cS, cT, l, b9, dQ, cU, b, cV, h, C, cW, cX, bA, cY, cZ int32
	var c0, ca, bj, c1, cb, cc, c2, c3, dR, bk, c4, dS, c5, c, c6, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, c7, c8, c9, bl, eR int32
	var D, eS int32
	var eT, eU, da, eV, eW, eX, eY, db, cd, eZ, dc, dd, bB, ce, de, df int64
	var e0, e1, e2, e3, bC, bD, bm, bn, Y, Z, aa, ab, ac, ad, ae, bo int64
	var bp, E, e4, e5, e6, n, af, ag, ah, ai, aj, ak, al, e7, e8, o int64
	var F, e9, dg, fa, p, am, an, ao, ap, aq, ar, as, dh, fb, q, G int64
	var di, dj, fc, r, at, au, av, aw, ax, ay, az, fd, s, H, dk, U int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, I, t, aA, aB, aC, aD, aE, aF int64
	var aG, i, J, fe, dl, ff, dm, dn, fg, do, dp, dq, dr, ds, dt, du int64
	var fh, fi, fj, fk, dv, cf, dw, dx, fl, fm, fn, fo, bL, bM, br, bs int64
	var aH, aI, aJ, aK, aL, aM, aN, bt, bu, K, fp, fq, fr, u, aO, aP int64
	var aQ, aR, aS, aT, aU, fs, ft, v, L, fu, dy, fv, w, aV, aW, aX int64
	var aY, aZ, a0, a1, dz, fw, x, N, dA, dB, fx, y, a2, a3, a4, a5 int64
	var a6, a7, a8, fy, z, O, dC, V, bv, bN, bO, bP, bQ, bR, bS, bT int64
	var P, A, a9, ba, bb, bc, bd, be, bf, j, Q, fz, dD, fA, dE, dF int64
	var fB, fC, fD, fE, fF int64
	_ = dI
	dG = m.G0
	d = dG - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = bg + 1
	if bw == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	cg = int32(uint32(R) >> 3)
	ch = cg * 7
	if uint32(f) < 8 {
		goto j
	}
	bU = ch
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ci = bU + 1
	if uint32(ci) < uint32(bw) {
		goto m
	}
	S = ci
n:
	dH = m.G0
	bh = dH - 16
	m.G0 = bh
	if S != 0 {
		goto o
	}
	dI = 0
	eT = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d))) = eU
p:
	m.G0 = bh + 16
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		bl = X
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = dO
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dN - bg
	b5 = -1
	if f == 0 {
		bl = b5
		goto a
	}
	cM = (f*136 + 143) & -8
	if f+cM == -9 {
		bl = b5
		goto a
	}
	Fn12726(m, cL-cM)
	a = m.M
	bl = b5
a:
	m.G0 = d + 32
	return bl
i:
	eR = m.G0
	D = eR - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(eS)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	c9 = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c9 - bg
	bl = -1
	goto a
j:
	bU = f
	goto k
m:
	S = bw
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dJ = base.I32_div_u_s(S<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dJ+-1)) % 32)
w:
	da = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(W)
	if base.I32_wrap_i64(int64(uint64(da)>>32)) != 0 {
		goto b
	}
	cm = base.I32_wrap_i64(da)
	if 4294967288 < uint32(cm) {
		goto b
	}
	bx = W + 8
	cn = (cm + 7) & -8
	T = bx + cn
	if uint32(T) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	co = 8
y:
	cp = co + cn
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, cp, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	cq = W + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if uint32(W) < 9 {
		goto A
	}
	cr = int32(uint32(W)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cr
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cj = 4
	ck = 8
	if uint32(S) < uint32(cj) {
		goto C
	}
	cl = S&ck + ck
D:
	W = cl
	goto w
C:
	cl = cj
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dK = Fn12730(m, bh+12, 8, T)
	a = m.M
	if dK != 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dL
G:
	if bV != 0 {
		co = bV
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dM = Fn12722(m, T)
	a = m.M
	bV = dM
	goto G
A:
	cr = cq
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = *(*int64)(unsafe.Add(a, uint32(bi)))
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = bg
	bW = 0
	bX = bi
	cd = (eV ^ -1) & -9187201950435737472
H:
	if cd != 0 {
		bZ = bW
		cx = bX
		bB = cd
		goto I
	}
	ct = bW
	cu = bX
J:
	cv = 8
	cw = ct + cv
	bY = cu + cv
	eZ = *(*int64)(unsafe.Add(a, uint32(bY)))
	dc = -9187201950435737472
	dd = eZ & dc
	if dd == dc {
		ct = cw
		cu = bY
		goto J
	}
	bZ = cw
	cx = bY
	bB = dd ^ -9187201950435737472
I:
	cy = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cz = bi + (0-cy)*136
	g = *(*int32)(unsafe.Add(a, uint32(cz+-128)))
	B = *(*int32)(unsafe.Add(a, uint32(cz+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	*(*int64)(unsafe.Add(a, uint32(d))) = eX
	ce = (db + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto K
	}
	if 1 < uint32(g) {
		goto L
	}
	de = 0
	if g != 1 {
		bC = de
		bD = de
		goto c
	}
	df = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bC = df
	bD = df
c:
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	bn = bm ^ bC
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bp = bo ^ bD
	E = (bn<<(uint(Y)%64) | bn&Z<<(uint(aa)%64) | (bn&ab<<(uint(ac)%64) | bn&ad<<(uint(ae)%64)) | (int64(uint64(bm)>>(uint(ae)%64))&ad | int64(uint64(bm)>>(uint(ac)%64))&ab | (int64(uint64(bm)>>(uint(aa)%64))&Z | int64(uint64(bm)>>(uint(Y)%64))))) * (bp ^ -1)
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	U = base.I64_rotl(E<<(uint(Y)%64)|E&Z<<(uint(aa)%64)|(E&ab<<(uint(ac)%64)|E&ad<<(uint(ae)%64))|(int64(uint64(E)>>(uint(ae)%64))&ad|int64(uint64(E)>>(uint(ac)%64))&ab|(int64(uint64(E)>>(uint(aa)%64))&Z|int64(uint64(E)>>(uint(Y)%64))))^(e4+ce)^(bp<<(uint(Y)%64)|bp&Z<<(uint(aa)%64)|(bp&ab<<(uint(ac)%64)|bp&ad<<(uint(ae)%64))|(int64(uint64(bo)>>(uint(ae)%64))&ad|int64(uint64(bo)>>(uint(ac)%64))&ab|(int64(uint64(bo)>>(uint(aa)%64))&Z|int64(uint64(bo)>>(uint(Y)%64)))))*bn, int64(23))
e:
	bq = U ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	I = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(U)>>(uint(bK)%64))&bJ | int64(uint64(U)>>(uint(bI)%64))&bH | (int64(uint64(U)>>(uint(bG)%64))&bF | int64(uint64(U)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I<<(uint(bE)%64) | I&bF<<(uint(bG)%64) | (I&bH<<(uint(bI)%64) | I&bJ<<(uint(bK)%64)) | (int64(uint64(I)>>(uint(bK)%64))&bJ | int64(uint64(I)>>(uint(bI)%64))&bH | (int64(uint64(I)>>(uint(bG)%64))&bF | int64(uint64(I)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	i = *(*int64)(unsafe.Add(a, uint32(d)+16))
	J = (i<<(uint(aA)%64) | i&aB<<(uint(aC)%64) | (i&aD<<(uint(aE)%64) | i&aF<<(uint(aG)%64)) | (int64(uint64(i)>>(uint(aG)%64))&aF | int64(uint64(i)>>(uint(aE)%64))&aD | (int64(uint64(i)>>(uint(aC)%64))&aB | int64(uint64(i)>>(uint(aA)%64))))) * (t ^ -1)
	cF = base.I32_wrap_i64(base.I64_rotl((t<<(uint(aA)%64)|t&aB<<(uint(aC)%64)|(t&aD<<(uint(aE)%64)|t&aF<<(uint(aG)%64))|(int64(uint64(t)>>(uint(aG)%64))&aF|int64(uint64(t)>>(uint(aE)%64))&aD|(int64(uint64(t)>>(uint(aC)%64))&aB|int64(uint64(t)>>(uint(aA)%64)))))*i^(J<<(uint(aA)%64)|J&aB<<(uint(aC)%64)|(J&aD<<(uint(aE)%64)|J&aF<<(uint(aG)%64))|(int64(uint64(J)>>(uint(aG)%64))&aF|int64(uint64(J)>>(uint(aE)%64))&aD|(int64(uint64(J)>>(uint(aC)%64))&aB|int64(uint64(J)>>(uint(aA)%64))))), i))
	b0 = X & cF
	fe = *(*int64)(unsafe.Add(a, uint32(k+b0)))
	dl = fe & -9187201950435737472
	if dl != 0 {
		dn = dl
		cH = b0
		goto M
	}
	cG = b0
	b1 = 8
N:
	b2 = (cG + b1) & X
	ff = *(*int64)(unsafe.Add(a, uint32(k+b2)))
	dm = ff & -9187201950435737472
	if dm == 0 {
		cG = b2
		b1 = b1 + 8
		goto N
	}
	dn = dm
	cH = b2
M:
	cI = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dn)))>>3) + cH) & X
	dP = int32(*(*int8)(unsafe.Add(a, uint32(k+cI))))
	if dP < 0 {
		bz = cI
		goto O
	}
	fg = *(*int64)(unsafe.Add(a, uint32(k)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fg&-9187201950435737472))) >> 3)
O:
	cJ = int32(uint32(cF) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bz))) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(k+(bz+-8)&X+8))) = uint8(cJ)
	b3 = -1
	b4 = 136
	base.MemoryCopy(m, k+(bz^b3)*b4, bi+(cy^b3)*b4, b4)
	cK = cs + b3
	if cK != 0 {
		cs = cK
		bW = bZ
		bX = cx
		cd = (bB + -1) & bB
		goto H
	}
	cL = bi
	goto r
K:
	if 16 < uint32(g) {
		goto P
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(d)))
	e6 = *(*int64)(unsafe.Add(a, uint32(B)))
	n = e5 ^ e6
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	e7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = e7 ^ e8
	F = (n<<(uint(af)%64) | n&ag<<(uint(ah)%64) | (n&ai<<(uint(aj)%64) | n&ak<<(uint(al)%64)) | (int64(uint64(n)>>(uint(al)%64))&ak | int64(uint64(n)>>(uint(aj)%64))&ai | (int64(uint64(n)>>(uint(ah)%64))&ag | int64(uint64(n)>>(uint(af)%64))))) * (o ^ -1)
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	U = base.I64_rotl(F<<(uint(af)%64)|F&ag<<(uint(ah)%64)|(F&ai<<(uint(aj)%64)|F&ak<<(uint(al)%64))|(int64(uint64(F)>>(uint(al)%64))&ak|int64(uint64(F)>>(uint(aj)%64))&ai|(int64(uint64(F)>>(uint(ah)%64))&ag|int64(uint64(F)>>(uint(af)%64))))^(e9+ce)^(o<<(uint(af)%64)|o&ag<<(uint(ah)%64)|(o&ai<<(uint(aj)%64)|o&ak<<(uint(al)%64))|(int64(uint64(o)>>(uint(al)%64))&ak|int64(uint64(o)>>(uint(aj)%64))&ai|(int64(uint64(o)>>(uint(ah)%64))&ag|int64(uint64(o)>>(uint(af)%64)))))*n, int64(23))
	goto e
L:
	cA = B + g
	if !(3 < uint32(g)) {
		e0 = int64(*(*uint8)(unsafe.Add(a, uint32(cA+-1))))
		e1 = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bC = e1
		bD = e0
		goto c
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+-4))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bC = e3
	bD = e2
	goto c
P:
	dg = *(*int64)(unsafe.Add(a, uint32(d)))
	cB = B + g + -16
	fa = *(*int64)(unsafe.Add(a, uint32(cB)))
	p = dg ^ fa
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	q = dh ^ fb
	G = (p<<(uint(am)%64) | p&an<<(uint(ao)%64) | (p&ap<<(uint(aq)%64) | p&ar<<(uint(as)%64)) | (int64(uint64(p)>>(uint(as)%64))&ar | int64(uint64(p)>>(uint(aq)%64))&ap | (int64(uint64(p)>>(uint(ao)%64))&an | int64(uint64(p)>>(uint(am)%64))))) * (q ^ -1)
	di = *(*int64)(unsafe.Add(a, uint32(d)+24))
	by = B
	cC = g
	dj = base.I64_rotl(G<<(uint(am)%64)|G&an<<(uint(ao)%64)|(G&ap<<(uint(aq)%64)|G&ar<<(uint(as)%64))|(int64(uint64(G)>>(uint(as)%64))&ar|int64(uint64(G)>>(uint(aq)%64))&ap|(int64(uint64(G)>>(uint(ao)%64))&an|int64(uint64(G)>>(uint(am)%64))))^(di+ce)^(q<<(uint(am)%64)|q&an<<(uint(ao)%64)|(q&ap<<(uint(aq)%64)|q&ar<<(uint(as)%64))|(int64(uint64(q)>>(uint(as)%64))&ar|int64(uint64(q)>>(uint(aq)%64))&ap|(int64(uint64(q)>>(uint(ao)%64))&an|int64(uint64(q)>>(uint(am)%64)))))*p, int64(23))
Q:
	fc = *(*int64)(unsafe.Add(a, uint32(by)))
	r = dg ^ fc
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	fd = *(*int64)(unsafe.Add(a, uint32(by)+8))
	s = dh ^ fd
	H = (r<<(uint(at)%64) | r&au<<(uint(av)%64) | (r&aw<<(uint(ax)%64) | r&ay<<(uint(az)%64)) | (int64(uint64(r)>>(uint(az)%64))&ay | int64(uint64(r)>>(uint(ax)%64))&aw | (int64(uint64(r)>>(uint(av)%64))&au | int64(uint64(r)>>(uint(at)%64))))) * (s ^ -1)
	dk = base.I64_rotl(H<<(uint(at)%64)|H&au<<(uint(av)%64)|(H&aw<<(uint(ax)%64)|H&ay<<(uint(az)%64))|(int64(uint64(H)>>(uint(az)%64))&ay|int64(uint64(H)>>(uint(ax)%64))&aw|(int64(uint64(H)>>(uint(av)%64))&au|int64(uint64(H)>>(uint(at)%64))))^(dj+di)^(s<<(uint(at)%64)|s&au<<(uint(av)%64)|(s&aw<<(uint(ax)%64)|s&ay<<(uint(az)%64))|(int64(uint64(s)>>(uint(az)%64))&ay|int64(uint64(s)>>(uint(ax)%64))&aw|(int64(uint64(s)>>(uint(av)%64))&au|int64(uint64(s)>>(uint(at)%64)))))*r, int64(23))
	cD = 16
	cE = cC + -16
	if uint32(cD) < uint32(cE) {
		by = by + cD
		cC = cE
		dj = dk
		goto Q
	}
	U = dk
	goto e
s:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = 0
	b6 = cg + base.B2i32(R&7 != cN)
	if b6 == 1 {
		cS = cN
		goto R
	}
	b7 = 0
	cO = b6 & 1073741822
S:
	b8 = e + b7
	do = *(*int64)(unsafe.Add(a, uint32(b8)))
	dp = -1
	dq = 7
	dr = 72340172838076673
	ds = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b8))) = int64(uint64(do^dp)>>(uint(dq)%64))&dr + (do | ds)
	cP = b8 + 8
	dt = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = int64(uint64(dt^dp)>>(uint(dq)%64))&dr + (dt | ds)
	cQ = b7 + 16
	cR = cO + -2
	if cR != 0 {
		b7 = cQ
		cO = cR
		goto S
	}
	if b6&1 == 0 {
		goto T
	}
	cS = cQ
R:
	cT = e + cS
	du = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(cT))) = int64(uint64(du^-1)>>7)&72340172838076673 + (du | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	fh = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = fh
f:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
V:
	b9 = e + l
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dQ != 128 {
		goto g
	}
	cU = 136
	b = e + (l^-1)*cU
	cV = e + (0-l)*cU
W:
	h = *(*int32)(unsafe.Add(a, uint32(cV+-128)))
	C = *(*int32)(unsafe.Add(a, uint32(cV+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fk
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(d))) = fj
	cf = (dv + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto X
	}
	if 1 < uint32(h) {
		goto Y
	}
	dw = 0
	if h != 1 {
		bL = dw
		bM = dw
		goto d
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bL = dx
	bM = dx
d:
	br = *(*int64)(unsafe.Add(a, uint32(d)))
	bs = br ^ bL
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = bt ^ bM
	K = (bs<<(uint(aH)%64) | bs&aI<<(uint(aJ)%64) | (bs&aK<<(uint(aL)%64) | bs&aM<<(uint(aN)%64)) | (int64(uint64(br)>>(uint(aN)%64))&aM | int64(uint64(br)>>(uint(aL)%64))&aK | (int64(uint64(br)>>(uint(aJ)%64))&aI | int64(uint64(br)>>(uint(aH)%64))))) * (bu ^ -1)
	fp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	V = base.I64_rotl(K<<(uint(aH)%64)|K&aI<<(uint(aJ)%64)|(K&aK<<(uint(aL)%64)|K&aM<<(uint(aN)%64))|(int64(uint64(K)>>(uint(aN)%64))&aM|int64(uint64(K)>>(uint(aL)%64))&aK|(int64(uint64(K)>>(uint(aJ)%64))&aI|int64(uint64(K)>>(uint(aH)%64))))^(fp+cf)^(bu<<(uint(aH)%64)|bu&aI<<(uint(aJ)%64)|(bu&aK<<(uint(aL)%64)|bu&aM<<(uint(aN)%64))|(int64(uint64(bt)>>(uint(aN)%64))&aM|int64(uint64(bt)>>(uint(aL)%64))&aK|(int64(uint64(bt)>>(uint(aJ)%64))&aI|int64(uint64(bt)>>(uint(aH)%64)))))*bs, int64(23))
h:
	bv = V ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	P = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(V)>>(uint(bT)%64))&bS | int64(uint64(V)>>(uint(bR)%64))&bQ | (int64(uint64(V)>>(uint(bP)%64))&bO | int64(uint64(V)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P<<(uint(bN)%64) | P&bO<<(uint(bP)%64) | (P&bQ<<(uint(bR)%64) | P&bS<<(uint(bT)%64)) | (int64(uint64(P)>>(uint(bT)%64))&bS | int64(uint64(P)>>(uint(bR)%64))&bQ | (int64(uint64(P)>>(uint(bP)%64))&bO | int64(uint64(P)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	j = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = (j<<(uint(a9)%64) | j&ba<<(uint(bb)%64) | (j&bc<<(uint(bd)%64) | j&be<<(uint(bf)%64)) | (int64(uint64(j)>>(uint(bf)%64))&be | int64(uint64(j)>>(uint(bd)%64))&bc | (int64(uint64(j)>>(uint(bb)%64))&ba | int64(uint64(j)>>(uint(a9)%64))))) * (A ^ -1)
	ca = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a9)%64)|A&ba<<(uint(bb)%64)|(A&bc<<(uint(bd)%64)|A&be<<(uint(bf)%64))|(int64(uint64(A)>>(uint(bf)%64))&be|int64(uint64(A)>>(uint(bd)%64))&bc|(int64(uint64(A)>>(uint(bb)%64))&ba|int64(uint64(A)>>(uint(a9)%64)))))*j^(Q<<(uint(a9)%64)|Q&ba<<(uint(bb)%64)|(Q&bc<<(uint(bd)%64)|Q&be<<(uint(bf)%64))|(int64(uint64(Q)>>(uint(bf)%64))&be|int64(uint64(Q)>>(uint(bd)%64))&bc|(int64(uint64(Q)>>(uint(bb)%64))&ba|int64(uint64(Q)>>(uint(a9)%64))))), j))
	bj = f & ca
	fz = *(*int64)(unsafe.Add(a, uint32(e+bj)))
	dD = fz & -9187201950435737472
	if dD != 0 {
		c2 = bj
		dF = dD
		goto Z
	}
	c1 = bj
	cb = 8
aa:
	cc = (c1 + cb) & f
	fA = *(*int64)(unsafe.Add(a, uint32(e+cc)))
	dE = fA & -9187201950435737472
	if dE == 0 {
		c1 = cc
		cb = cb + 8
		goto aa
	}
	c2 = cc
	dF = dE
Z:
	c3 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dF)))>>3) + c2) & f
	dR = int32(*(*int8)(unsafe.Add(a, uint32(e+c3))))
	if dR < 0 {
		bk = c3
		goto ab
	}
	fB = *(*int64)(unsafe.Add(a, uint32(e)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fB&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(l-bj))&f) < 8 {
		goto ac
	}
	c4 = e + bk
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = int32(uint32(ca) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(e+(bk+-8)&f+8))) = uint8(c5)
	c = e + (bk^-1)*136
	if dS != 255 {
		goto ad
	}
	c6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c6)
	base.MemoryCopy(m, c, b, int32(136))
g:
	if l != f {
		l = l + 1
		goto V
	}
	if uint32(f) < 8 {
		goto ae
	}
	c8 = ch
af:
	c9 = c8
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, e+8, e, R)
	goto f
ac:
	c7 = int32(uint32(ca) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c7)
	goto g
X:
	if 16 < uint32(h) {
		goto ag
	}
	fq = *(*int64)(unsafe.Add(a, uint32(d)))
	fr = *(*int64)(unsafe.Add(a, uint32(C)))
	u = fq ^ fr
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	fs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = fs ^ ft
	L = (u<<(uint(aO)%64) | u&aP<<(uint(aQ)%64) | (u&aR<<(uint(aS)%64) | u&aT<<(uint(aU)%64)) | (int64(uint64(u)>>(uint(aU)%64))&aT | int64(uint64(u)>>(uint(aS)%64))&aR | (int64(uint64(u)>>(uint(aQ)%64))&aP | int64(uint64(u)>>(uint(aO)%64))))) * (v ^ -1)
	fu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	V = base.I64_rotl(L<<(uint(aO)%64)|L&aP<<(uint(aQ)%64)|(L&aR<<(uint(aS)%64)|L&aT<<(uint(aU)%64))|(int64(uint64(L)>>(uint(aU)%64))&aT|int64(uint64(L)>>(uint(aS)%64))&aR|(int64(uint64(L)>>(uint(aQ)%64))&aP|int64(uint64(L)>>(uint(aO)%64))))^(fu+cf)^(v<<(uint(aO)%64)|v&aP<<(uint(aQ)%64)|(v&aR<<(uint(aS)%64)|v&aT<<(uint(aU)%64))|(int64(uint64(v)>>(uint(aU)%64))&aT|int64(uint64(v)>>(uint(aS)%64))&aR|(int64(uint64(v)>>(uint(aQ)%64))&aP|int64(uint64(v)>>(uint(aO)%64)))))*u, int64(23))
	goto h
Y:
	cW = C + h
	if !(3 < uint32(h)) {
		fl = int64(*(*uint8)(unsafe.Add(a, uint32(cW+-1))))
		fm = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bL = fm
		bM = fl
		goto d
	}
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(cW+-4))))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bL = fo
	bM = fn
	goto d
ag:
	dy = *(*int64)(unsafe.Add(a, uint32(d)))
	cX = C + h + -16
	fv = *(*int64)(unsafe.Add(a, uint32(cX)))
	w = dy ^ fv
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	x = dz ^ fw
	N = (w<<(uint(aV)%64) | w&aW<<(uint(aX)%64) | (w&aY<<(uint(aZ)%64) | w&a0<<(uint(a1)%64)) | (int64(uint64(w)>>(uint(a1)%64))&a0 | int64(uint64(w)>>(uint(aZ)%64))&aY | (int64(uint64(w)>>(uint(aX)%64))&aW | int64(uint64(w)>>(uint(aV)%64))))) * (x ^ -1)
	dA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bA = C
	cY = h
	dB = base.I64_rotl(N<<(uint(aV)%64)|N&aW<<(uint(aX)%64)|(N&aY<<(uint(aZ)%64)|N&a0<<(uint(a1)%64))|(int64(uint64(N)>>(uint(a1)%64))&a0|int64(uint64(N)>>(uint(aZ)%64))&aY|(int64(uint64(N)>>(uint(aX)%64))&aW|int64(uint64(N)>>(uint(aV)%64))))^(dA+cf)^(x<<(uint(aV)%64)|x&aW<<(uint(aX)%64)|(x&aY<<(uint(aZ)%64)|x&a0<<(uint(a1)%64))|(int64(uint64(x)>>(uint(a1)%64))&a0|int64(uint64(x)>>(uint(aZ)%64))&aY|(int64(uint64(x)>>(uint(aX)%64))&aW|int64(uint64(x)>>(uint(aV)%64)))))*w, int64(23))
ah:
	fx = *(*int64)(unsafe.Add(a, uint32(bA)))
	y = dy ^ fx
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	fy = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	z = dz ^ fy
	O = (y<<(uint(a2)%64) | y&a3<<(uint(a4)%64) | (y&a5<<(uint(a6)%64) | y&a7<<(uint(a8)%64)) | (int64(uint64(y)>>(uint(a8)%64))&a7 | int64(uint64(y)>>(uint(a6)%64))&a5 | (int64(uint64(y)>>(uint(a4)%64))&a3 | int64(uint64(y)>>(uint(a2)%64))))) * (z ^ -1)
	dC = base.I64_rotl(O<<(uint(a2)%64)|O&a3<<(uint(a4)%64)|(O&a5<<(uint(a6)%64)|O&a7<<(uint(a8)%64))|(int64(uint64(O)>>(uint(a8)%64))&a7|int64(uint64(O)>>(uint(a6)%64))&a5|(int64(uint64(O)>>(uint(a4)%64))&a3|int64(uint64(O)>>(uint(a2)%64))))^(dB+dA)^(z<<(uint(a2)%64)|z&a3<<(uint(a4)%64)|(z&a5<<(uint(a6)%64)|z&a7<<(uint(a8)%64))|(int64(uint64(z)>>(uint(a8)%64))&a7|int64(uint64(z)>>(uint(a6)%64))&a5|(int64(uint64(z)>>(uint(a4)%64))&a3|int64(uint64(z)>>(uint(a2)%64)))))*y, int64(23))
	cZ = 16
	c0 = cY + -16
	if uint32(cZ) < uint32(c0) {
		bA = bA + cZ
		cY = c0
		dB = dC
		goto ah
	}
	V = dC
	goto h
ad:
	fC = *(*int64)(unsafe.Add(a, uint32(c)))
	fD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fD
	*(*int64)(unsafe.Add(a, uint32(b))) = fC
	fE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fE
	dT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dT
	dV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	eb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	eh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ej
	el = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = el
	en = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	ep = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	er = *(*int32)(unsafe.Add(a, uint32(b)+84))
	es = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = er
	et = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	ex = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ex
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ez
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eB
	eD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	eF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eH
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eJ
	eL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	eN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eP
	goto W
ae:
	c8 = f
	goto af
}
func Fn10310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a5, b, a6, D, E, a7, s, F, a8, a9, G, r, t, ba, o, p int32
	var u, H, I, J, bb, bc, bd, K, L, be, bf, bg, bh, f, N, O int32
	var bi, bj, g, P, v, Q, R, S, bk, bl, bm, T, U, bn, bo, bp int32
	var bq, h, V, W, br, bs, i, X, w, Y, Z, aa, bt, bu, bv, ab int32
	var ac, bw, bx, by, bz, j, ad, ae, bA, bB, k, af, x, ag, ah, ai int32
	var bC, bD, bE, aj, ak, bF, bG, al, am, bH, d, bI, bJ, an, q, bK int32
	var l, e, ao, ap, aq, bL, bM, bN, bO, y, ar, as, at, bP, bQ, bR int32
	var bS, bT, n, au, av, aw, bU, bV, ax, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, ay, b4, b5, c, az, z, aA, aB, aC int64
	var b6, b7, b8, b9, aD, ca, cb, aE, aF, A, aG, aH, aI, cc, cd, ce int64
	var cf, aJ, cg, ch, aK, aL, B, aM, aN, aO, ci, cj, ck, cl, aP, cm int64
	var cn, aQ, aR, C, aS, aT, aU, co, cp, cq, cr, aV, cs, ct, aW, aX int64
	var aY, aZ, a0, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, a1 int64
	var a2, a3, a4, cG, cH, cI, cJ int64
	a5 = m.G0
	b = a5 - 192
	m.G0 = b
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if D == 2 {
		goto p
	}
	E = D
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn10163(m, b+104, l2, E&3, a7)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == -1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 192
	return
p:
	E = a6
	goto q
r:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch a9 {
	default:
	case 1:
		goto s
	case 2:
		G = s
		goto m
	}
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	ay = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	r = base.I32_wrap_i64(ay)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == -1 {
		goto c
	}
	if r == 2 {
		goto t
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = b5
u:
	c = *(*int64)(unsafe.Add(a, uint32(b)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 2 {
		goto d
	}
	az = int64(uint64(c) >> 48)
	if t&p != 0 {
		goto v
	}
	u = 255
	H = 3600
	I = 60
	J = base.I32_wrap_i64(int64(uint64(c)>>32))&u*H + base.I32_wrap_i64(az)&u + base.I32_wrap_i64(int64(uint64(c)>>40))&u*I
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	K = bb*I + bc*H + bd
	if J == K {
		goto w
	}
	L = base.B2i32(uint32(J) <= uint32(K))
x:
	if L == 0 {
		goto e
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P == 2 {
		goto f
	}
	aF = int64(uint64(c) >> 48)
	if p&P&1 != 0 {
		goto y
	}
	v = 255
	Q = 3600
	R = 60
	S = base.I32_wrap_i64(int64(uint64(c)>>32))&v*Q + base.I32_wrap_i64(aF)&v + base.I32_wrap_i64(int64(uint64(c)>>40))&v*R
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	T = bk*R + bl*Q + bm
	if S == T {
		goto z
	}
	U = base.B2i32(uint32(S) < uint32(T))
A:
	if U == 0 {
		goto g
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if X == 2 {
		goto h
	}
	aL = int64(uint64(c) >> 48)
	if p&X&1 != 0 {
		goto B
	}
	w = 255
	Y = 3600
	Z = 60
	aa = base.I32_wrap_i64(int64(uint64(c)>>32))&w*Y + base.I32_wrap_i64(aL)&w + base.I32_wrap_i64(int64(uint64(c)>>40))&w*Z
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	ab = bt*Z + bu*Y + bv
	if aa == ab {
		goto C
	}
	ac = base.B2i32(uint32(ab) <= uint32(aa))
D:
	if ac == 0 {
		goto i
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == 2 {
		goto j
	}
	aR = int64(uint64(c) >> 48)
	if p&af&1 != 0 {
		goto E
	}
	x = 255
	ag = 3600
	ah = 60
	ai = base.I32_wrap_i64(int64(uint64(c)>>32))&x*ag + base.I32_wrap_i64(aR)&x + base.I32_wrap_i64(int64(uint64(c)>>40))&x*ah
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aj = bC*ah + bD*ag + bE
	if ai == aj {
		goto F
	}
	ak = base.B2i32(uint32(aj) < uint32(ai))
G:
	if ak == 0 {
		goto k
	}
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aq == -1 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn10435(m, b+104, aq, bL, p, o, l2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == -1 {
		goto c
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
b:
	if r != 2 {
		goto a
	}
H:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
m:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(G)
	goto n
s:
	if s&255 != 0 {
		goto n
	}
	G = 0
	goto m
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 2 {
		ax = at
		goto o
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10436(m, b+104, r, at)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT != 1 {
		goto I
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
J:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a4
	cG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a3
	cH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a2
	cI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a1
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cJ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	goto a
K:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cA
	bN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
t:
	Fn8853(m, b+104, b|4)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba != 0 {
		goto K
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	bg = Fn8850(m, l1, b+104)
	a = m.M
	if bg != 0 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	ca = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto M
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	O = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	cb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cb
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bf) {
		goto d
	}
	goto e
O:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(be) {
		goto d
	}
	goto e
v:
	z = 255
	aA = 3600
	aB = 60
	aC = az&z - base.I64_extend_i32_s(o) + int64(uint64(c)>>32)&z*aA + int64(uint64(c)>>40)&z*aB
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aD = b6*aA - b7 + b8*aB + b9
	if aC == aD {
		goto O
	}
	L = base.B2i32(aC <= aD)
	goto x
M:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bj = m.G0
	g = bj - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 191
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aE)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aE)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	bp = Fn8850(m, l1+16, b+104)
	a = m.M
	if bp != 0 {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	W = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	ch = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ch
	br = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bo) {
		goto f
	}
	goto g
S:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bn) {
		goto f
	}
	goto g
y:
	A = 255
	aG = 3600
	aH = 60
	aI = aF&A - base.I64_extend_i32_s(o) + int64(uint64(c)>>32)&A*aG + int64(uint64(c)>>40)&A*aH
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cd = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	aJ = cc*aG - cd + ce*aH + cf
	if aI == aJ {
		goto S
	}
	U = base.B2i32(aI < aJ)
	goto A
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bs = m.G0
	i = bs - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 191
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aK)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aK)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	by = Fn8850(m, l1+32, b+104)
	a = m.M
	if by != 0 {
		goto T
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	cm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	cn = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = cn
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
C:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bx) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
W:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bw) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
B:
	B = 255
	aM = 3600
	aN = 60
	aO = aL&B - base.I64_extend_i32_s(o) + int64(uint64(c)>>32)&B*aM + int64(uint64(c)>>40)&B*aN
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cj = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	aP = ci*aM - cj + ck*aN + cl
	if aO == aP {
		goto W
	}
	ac = base.B2i32(aP <= aO)
	goto D
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bB = m.G0
	k = bB - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 191
	aQ = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aQ)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aQ)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = b + 116
	am = 0
	bH = m.G0
	d = bH - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	bI = Fn8850(m, l1+48, d+12)
	a = m.M
	if bI == am {
		goto X
	}
	Fn8600(m, 20089860, 55, d+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bG) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bF) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
E:
	C = 255
	aS = 3600
	aT = 60
	aU = aR&C - base.I64_extend_i32_s(o) + int64(uint64(c)>>32)&C*aS + int64(uint64(c)>>40)&C*aT
	co = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	cp = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aV = co*aS - cp + cq*aT + cr
	if aU == aV {
		goto Y
	}
	ak = base.B2i32(aV < aU)
	goto G
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483629
	q = b + 104
	bK = m.G0
	l = bK - 48
	m.G0 = l
	e = Fn12722(m, 72)
	a = m.M
	if e == an {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	ct = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ct
	aW = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = l + 48
	goto b
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bJ
	cs = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(al))) = cs
	m.G0 = d + 32
	goto Z
aa:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	goto a
I:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n != 0 {
		goto ac
	}
	au = 0
ad:
	Fn10437(m, b+64, bR, bQ, bP, bS, au)
	a = m.M
	if n == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bU != 0 {
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = bV
	goto o
ac:
	au = b + 16
	goto ad
}
func Fn10785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, b, o, cr, cs, aD, aE, ct, c, cu, cv, I, cw, aF, aG, aH int32
	var aI, aJ, cx, aK, J, cy, cz, K, p, aL, cA, aM, ae, af, ag, aN int32
	var aO, aP, aQ, aR, ah, aS, aT, s, aU, D, t, cB, u, aV, cC, L int32
	var cD, cE, cF, N, aW, aX, aY, aZ, cG, cH, cI, cJ, ai, O, a0, a1 int32
	var a2, a3, aj, a4, cK, a5, cL, a6, f, cM, cN, a7, P, cO, cP, cQ int32
	var cR, v, a8, a9, cS, cT, cU, cV, Q, ba, cW, bb, e, cX, cY, cZ int32
	var ak, bc, al, g, bd, w, am, c0, x, R, be, c1, k, bf, c2, E int32
	var c3, bg, bh, y, c4, bi, bj, c5, bk, c6, bl, bm, c7, bn, an, bo int32
	var bp, c8, z, c9, ao, S, da, db, dc, A, T, bq, br, bs, U, dd int32
	var de, df, dg, bt, dh, i, bu, r, F, bv, bw, di, bx, by, bz, bA int32
	var dj, dk, dl, dm, ap, j, bB, G, aq, dn, do, ar, dp, V, W, dq int32
	var dr, bC, B, bD, bE, bF, bG, as, bH, ds, bI, dt, H, bJ, bK, du int32
	var l, dv, n, bL, bM, bN, dw, at, bO, dx, bP, dy, dz, dA, dB, dC int32
	var d, dD, dE, dF, X, au, bQ, bR, dG, av, dH, aw, q, dI, h, dJ int32
	var Y, bS, bT, ax, ay, az, aA, aB, dK, dL, Z, bU, bV, bW, bX, aC int32
	var dM, aa, bY, C, bZ, b0, ab, b1, b2, dN, ac, b3, b4, ad, b5, b6 int32
	var b7, b8 int32
	var dO, dP, dQ, dR, dS, dT, b9, dU, ca, cb, cc, cd, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, ce, cf, cg, ch, ci, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, cj, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, ck, cl, eB, cm int64
	var cn, co, cp, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	_, _ = c0, c7
	cq = m.G0
	b = cq - 176
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+87)))
	if cs&32 != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < aD {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = aD + 1
u:
	aE = 20190240
	ct = m.G0
	c = ct - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	cu = Fn9156(m, c+16, c+44)
	a = m.M
	if cu != 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cv
	dO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO
	I = Fn12722(m, 12)
	a = m.M
	if I == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cw
	dP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(I))) = dP
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, _consts[93])) = aI
	if aI != 0 {
		goto g
	}
	Fn2144(m, aE)
	a = m.M
g:
	m.G0 = c + 64
a:
	m.G0 = b + 176
	return
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aK == 0 {
		goto x
	}
	J = b + 128
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = cy
	aL = aK * 76
y:
	cA = *(*int32)(unsafe.Add(a, uint32(p+64)))
	if cA != K {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+60)))
	ae = 0
	if K == ae {
		ah = ae
		goto h
	}
	af = aM
	ag = cz
	aN = K
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aO != aP {
		goto B
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		af = af + aQ
		ag = ag + aQ
		aN = aR
		goto A
	}
	ah = ae
h:
	if ah == 0 {
		goto C
	}
z:
	aS = aL + -76
	if aS != 0 {
		p = p + 76
		aL = aS
		goto y
	}
x:
	if aJ == 255 {
		goto D
	}
	aT = aJ
E:
	if aT&255 != 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
G:
	D = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	cB = m.G0
	u = cB - 48
	m.G0 = u
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
H:
	cC = Fn1807(m, o, t, s)
	a = m.M
	if -1 < cC {
		b9 = 0
		goto I
	}
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cE = *(*int32)(unsafe.Add(a, _consts[89]))
	if cE == 2 {
		goto K
	}
	Fn8564(m, u+47)
	a = m.M
K:
	cF = *(*int32)(unsafe.Add(a, _consts[90]))
	if cD == cF {
		goto L
	}
	Fn8565(m, u+8, L)
	a = m.M
M:
	N = u + 8
	dQ = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dT
	b9 = 1
I:
	*(*int64)(unsafe.Add(a, uint32(D))) = b9
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	m.G0 = u + 48
	dU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if dU != 1 {
		goto N
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cd
	dV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cc
	dW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cb
	dX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ca
	dY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dY
	cG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cG
	goto a
w:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
O:
	dw = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = f
	at = *(*int32)(unsafe.Add(a, uint32(p)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bO {
		bP = at
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bO + 1
	dx = *(*int32)(unsafe.Add(a, uint32(p)+56))
	bP = dx
P:
	dy = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = bP
	dz = *(*int32)(unsafe.Add(a, uint32(p)+68))
	Fn10267(m, b+40, dz+8, l4, l5)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch dA + 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = dy
	if ac == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4
	if b4 != 0 {
		goto c
	}
	Fn2144(m, ac)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = dw
	if ad == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto d
	}
	Fn2144(m, ad)
	a = m.M
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
e:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	Fn9035(m, b+88)
	a = m.M
	goto k
S:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dv = m.G0
	n = dv - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 175
	cl = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cl)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cl)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	du = m.G0
	l = du - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 175
	ck = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ck)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ck)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dp = 0
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	if W == dp {
		goto ab
	}
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121]))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122]))) = dr + -1
	Fn2197(m, W)
	a = m.M
	B = W
ac:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	base.MemoryFill(m, B+16, int32(0), int32(8))
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3836)))
	bF = bE + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	as = B + -8
	*(*int32)(unsafe.Add(a, uint32(bG))) = as
	bH = B + -4
	ds = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG | ds&3
	bI = bD + 3824
	dt = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dt + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = as
	H = B
ad:
	if H == 0 {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	bK = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < bK {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = bK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
F:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	dj = Fn8815(m, b+40, bA, bz)
	a = m.M
	if dj != 0 {
		goto W
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	ex = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	dl = Fn8815(m, b+40, bA, bz)
	a = m.M
	if dl != 0 {
		goto V
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm
	ey = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB + 1
ag:
	G = Fn12723(m, 48)
	a = m.M
	if G == 0 {
		goto T
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	ez = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = ez
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	eA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = eA
	do = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = do
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto a
C:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+75)))
	if cH != 0 {
		goto ah
	}
	if o == 0 {
		goto ai
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+87))))
	if cJ&32 != 0 {
		goto aj
	}
ai:
	Fn4147(m, 16960634, 4552)
	a = m.M
	f = 0
ak:
	if f != 0 {
		goto al
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = cN + 88
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cM
	if P == 0 {
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cP = *(*int32)(unsafe.Add(a, _consts[89]))
	if cP == 2 {
		goto an
	}
	cQ = 0
	cR = m.G0
	v = cR - 16
	m.G0 = v
	a8 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cQ
	a9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 175
	cS = *(*int32)(unsafe.Add(a, _consts[89]))
	if cS != 2 {
		goto ao
	}
	Fn4273(m, a9)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = a8
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cU == cT {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = v + 16
an:
	cV = *(*int32)(unsafe.Add(a, _consts[90]))
	if cO == cV {
		goto aa
	}
	Q = b + 128
	ba = 0
	cW = m.G0
	bb = 48
	e = cW - bb
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ba)
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cX)
	Fn11411(m, e+36, e+47)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = d2
	m.G0 = e + bb
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d4 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eb
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c1
	goto a
B:
	ah = aO - aP
	goto h
D:
	aT = cx
	goto E
L:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, u+8)
	a = m.M
	goto M
al:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
aq:
	c2 = m.G0
	E = c2 - 16
	m.G0 = E
	c3 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if c3 != 20225472 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bg != -1 {
		bp = bg
		goto o
	}
ar:
	bh = Fn2165(m, k)
	a = m.M
	if bh != -1 {
		bp = bh
		goto o
	}
	y = Fn4125(m)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bi = *(*int32)(unsafe.Add(a, _consts[22]))
	if c4 == bi {
		goto as
	}
	Fn4105(m, y)
	a = m.M
	z = -1
b:
	m.G0 = E + 16
	if -1 < z {
		goto at
	}
	c9 = m.G0
	ao = c9 - 16
	m.G0 = ao
	S = Fn4125(m)
	a = m.M
	if S == 0 {
		cj = 0
		goto au
	}
	da = *(*int32)(unsafe.Add(a, uint32(S)+4))
	db = *(*int32)(unsafe.Add(a, _consts[89]))
	if db == 2 {
		goto av
	}
	Fn8564(m, ao+15)
	a = m.M
av:
	dc = *(*int32)(unsafe.Add(a, _consts[90]))
	if da == dc {
		goto aw
	}
	Fn8565(m, b+48, S)
	a = m.M
	cj = 1
au:
	*(*int64)(unsafe.Add(a, uint32(b+40))) = cj
	m.G0 = ao + 16
	ec = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ec != 1 {
		goto ax
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eg
ay:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
at:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto p
	}
	Fn2144(m, k)
	a = m.M
p:
	if -1 < z {
		goto k
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	U = b + 88
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	if dd == 3 {
		goto az
	}
	de = Fn8991(m, U)
	a = m.M
	bt = de
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bu + 1
aB:
	r = *(*int32)(unsafe.Add(a, _consts[123]))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F < 1073741824 {
		goto aC
	}
	if i != r {
		goto f
	}
	goto e
am:
	x = b + 128
	R = Fn12722(m, 8)
	a = m.M
	if R != 0 {
		goto aD
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[86]))
	if cZ <= cY {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
aE:
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto Y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
aF:
	w = Fn12723(m, 48)
	a = m.M
	if w == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	am = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = d3
	c0 = 0
	ce = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aj:
	ai = 0
	O = Fn1844(m, o, ai)
	a = m.M
	if O == ai {
		a6 = ai
		goto aG
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[23]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aj = O + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = aj
	a4 = O + -4
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | cK&3
	a5 = a0 + 3824
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = aj
	a6 = O
aG:
	f = a6
	goto ak
ao:
	Fn11406(m, v+4)
	a = m.M
	goto n
aD:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(R))) = 19765396
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(be)
	goto ap
o:
	c8 = Fn1813(m, f, k, bp)
	a = m.M
	z = c8
	goto b
as:
	bj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bj != 20193232 {
		goto aH
	}
	bl = 17036955
	bm = bi
aI:
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = y
	c7 = Fn4103(m, bm, bl, E)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		z = -1
		goto b
	}
	an = -1
	bo = bn + an
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		z = an
		goto b
	}
	Fn2144(m, y)
	a = m.M
	z = an
	goto b
aH:
	c5 = Fn2627(m, bj, 20193232)
	a = m.M
	if c5 != 0 {
		goto aJ
	}
	bk = 17036996
aK:
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = bk
	bm = c6
	goto aI
aJ:
	bk = 17036955
	goto aK
aw:
	Fn8570(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	A = b + 88
	T = Fn12722(m, 8)
	a = m.M
	if T != 0 {
		goto aL
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto ay
aL:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(T))) = 19765396
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bq)
	goto aM
q:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	df = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if df != 1 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dg != 0 {
		goto q
	}
	bt = b + 112
	goto aA
f:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ep = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ew
	di = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = di
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	if F == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	if F != 0 {
		goto s
	}
	Fn2144(m, r)
	a = m.M
	if i == r {
		goto e
	}
	goto f
s:
	if i == r {
		goto e
	}
	goto f
aN:
	H = 0
	goto ad
ab:
	bC = Fn4222(m, 20216096, 2)
	a = m.M
	if bC != 0 {
		B = bC
		goto ac
	}
	goto aN
R:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av + dG*72
	aw = l0 + 4
	q = b + 88
	dI = m.G0
	h = dI - 144
	m.G0 = h
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bS == bT {
		b2 = Y
		goto aO
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ay = Y
	az = bS
aP:
	aA = 72
	base.MemoryCopy(m, h+aA, az, aA)
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aB
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[86]))
	if dL <= dK {
		goto aQ
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU + 1
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if bX == -1 {
		goto aS
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if aC != bX {
		goto aT
	}
	Fn10260(m, h+128)
	a = m.M
aT:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+132))
	aa = dM + aC<<4
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	b0 = aC + bY
aU:
	*(*int32)(unsafe.Add(a, uint32(h)+136)) = b0
	ab = 72
	base.MemoryCopy(m, h, h+ab, ab)
	base.MemoryCopy(m, ay, h, ab)
	b1 = ay + ab
	if aB != bT {
		ay = b1
		az = aB
		goto aP
	}
	b2 = b1
aO:
	Fn10262(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aw))) = dJ
	dN = base.I32_div_u_s(b2-Y, int32(72))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dN
	Fn10263(m, q)
	a = m.M
	m.G0 = h + 144
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto l
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dC = m.G0
	d = dC - 80
	m.G0 = d
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn8955(m, d+8, dD, dE, dB)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if eB != 1 {
		goto aV
	}
	cm = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cp
	eC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eC
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = co
	eD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eD
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cn
	eE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eE
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = cm
	eF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eF
	dF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dF
aW:
	m.G0 = d + 80
	goto l
aX:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	X = Fn2567(m, 2)
	a = m.M
	if X == 0 {
		goto aX
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = au
	bR = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < bR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = bR + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto aW
a0:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8971(m, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	C = Fn12722(m, 48)
	a = m.M
	if C == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	*(*int32)(unsafe.Add(a, uint32(h)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = 3
	b0 = bZ
	goto aU
}
func Fn11040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cr, j, cs, w, ct, X, Y, A, B, aO, q, cu, C, Z, aP, aa int32
	var aQ, h, t, cv, D, i, aR, aS, cw, ab, ac, aT, ad, E, ae, af int32
	var cx, ag, ah, aU, ai, F, aj, ak, aV, al, aW, G, aX, aY, aZ, a0 int32
	var a1, am, a2, an, ao, r, ap, aq, ar, as, a3, a4, at, a5, au, x int32
	var av, a6, a7, a8, aw, a9, ba, H, ax, bb, bc, bd, be, bf, ay, az int32
	var aA, aB, aC, aD, u, bg, I, J, bh, bi, cy, bj, cz, K, bk, bl int32
	var bm, L, N, bn, bo, cA, cB, bp, bq, br, c, cC, k, bs, bt, bu int32
	var bv, bw, aE, bx, by, bz, bA, bB, bC, aF, bD, b, O, bE, bF, aG int32
	var P, cD, Q, cE, bG, v, bH, bI, bJ, l, y, cF, z, cG, cH, cI int32
	var cJ, cK, cL, cM, aH, bK, bL, bM, bN, bO, bP, aI, bQ, cN, bR, bS int32
	var aJ, n, aK, cO, cP, s, aL, bT, cQ, bU, aM, cR, cS, cT, cU, cV int32
	var bV, bW, bX, cW, bY, bZ, b0, b1, b2, R, cX, cY, b3, cZ, c0, c1 int32
	var b4, b5, b6, b7, b8, b9, S, c2, c3, ca, c4, c5, c6, cb, aN, cc int32
	var c7, c8, cd, ce, cf, cg, ch, T, c9, da, ci, db, dc, dd, cj, ck int32
	var cl, de, o, df, p, U, V, dg, g int32
	var dh, di, cm, dj, dk, d, e, f, cn, co, W, cp, cq int64
	cr = m.G0
	j = cr - 48
	m.G0 = j
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if cs != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = j + 48
	return
o:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = w * 12
	Y = Fn12723(m, X)
	a = m.M
	if Y == 0 {
		goto p
	}
	A = ct
	B = 0
	aO = w
q:
	if X == B {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if q != 0 {
		goto s
	}
	Z = 1
e:
	aP = 12
	aa = Y + B
	*(*int32)(unsafe.Add(a, uint32(aa))) = q
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = q
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = Z
	aQ = aO + -1
	if aQ != 0 {
		A = A + aP
		B = B + aP
		aO = aQ
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = h << 2
	if h != 0 {
		goto t
	}
	i = 4
f:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = dh
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aR)
	if aR != 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = j + 40
	if uint32(h) < 2 {
		goto a
	}
	if uint32(h) < 21 {
		goto v
	}
	aS = j + 44
	cw = m.G0
	ab = cw - 4096
	m.G0 = ab
	ac = h - int32(uint32(h)>>1)
	aT = 2000000
	if uint32(h) < uint32(aT) {
		goto w
	}
	ad = aT
x:
	if uint32(ad) < uint32(ac) {
		goto y
	}
	E = ad
z:
	if uint32(E) < 1025 {
		goto A
	}
	if 1073741823 < uint32(ac) {
		goto g
	}
	ae = E << 2
	if 2147483645 <= uint32(ae) {
		goto g
	}
	af = Fn12722(m, ae)
	a = m.M
	if af == 0 {
		goto B
	}
	Fn11016(m, i, h, af, E, base.B2i32(uint32(h) < 65), aS)
	a = m.M
	Fn12725(m, af)
	a = m.M
C:
	m.G0 = ab + 4096
a:
	c = Fn12723(m, 44)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	di = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = di
	cm = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cm
	dj = *(*int64)(unsafe.Add(a, uint32(j)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dk
	cC = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cC
	if base.I32_wrap_i64(cm) == 0 {
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch k {
	case 0:
		goto F
	case 1:
		aF = k
		goto h
	default:
	}
	bs = k + -1
	bt = 7
	bu = bs & bt
	if uint32(k+-2) < uint32(bt) {
		by = 1
		goto G
	}
	bv = bs & -8
	bw = 1
H:
	aE = bw << 8
	bx = bv + -8
	if bx != 0 {
		bv = bx
		bw = aE
		goto H
	}
	if bu == 0 {
		aF = aE
		goto h
	}
	by = aE
G:
	bz = bu
	bA = by
I:
	bB = bA << 1
	bC = bz + -1
	if bC != 0 {
		bz = bC
		bA = bB
		goto I
	}
	aF = bB
h:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
	if bD < 0 {
		goto i
	}
	b = Fn12723(m, 768)
	a = m.M
	if b == 0 {
		goto J
	}
	d = 4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	f = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O == 0 {
		goto j
	}
	bE = 7
	bF = k & bE
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = 0
K:
	if P == aG {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(cD+P<<2)))
	if uint32(O) <= uint32(Q) {
		goto M
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = cE + Q*12
	v = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if uint32(v) < uint32(k) {
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if uint32(k+-1) < uint32(bE) {
		bM = 0
		bN = bH
		goto O
	}
	bI = k & -8
	bJ = 0
	l = bH
P:
	y = 2
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l+z))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	aH = (((bJ<<(uint(y)%32)+cF<<(uint(z)%32)+cG)<<(uint(y)%32)+cH<<(uint(z)%32)+cI)<<(uint(y)%32)+cJ<<(uint(z)%32)+cK)<<(uint(y)%32) + cL<<(uint(z)%32) + cM
	bK = l + 8
	bL = bI + -8
	if bL != 0 {
		bI = bL
		bJ = aH
		l = bK
		goto P
	}
	if bF == 0 {
		aJ = aH
		goto Q
	}
	bM = aH
	bN = bK
O:
	bO = bF
	bP = bM
	aI = bN
R:
	bQ = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bR = bP<<(uint(bQ)%32) + cN
	bS = bO + -1
	if bS != 0 {
		bO = bS
		bP = bR
		aI = aI + bQ
		goto R
	}
	aJ = bR
Q:
	n = b + aJ&63*12
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if aK != cO {
		goto k
	}
	cP = m.G0
	s = cP - 16
	m.G0 = s
	aL = 4
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bU = bT << 1
	if uint32(aL) < uint32(bU) {
		goto S
	}
	aM = aL
T:
	Fn11030(m, s+aL, bT, cQ, aM, 4, 8)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cR != 1 {
		goto U
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, cS, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8594(m, 19621100, 63, 19621132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	U = 0
	V = 19621148
	dg = m.G0
	g = dg - 32
	m.G0 = g
	if uint32(v) < uint32(U) {
		goto V
	}
	if uint32(v) < uint32(k) {
		goto W
	}
	W = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(U) <= uint32(k) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = W | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = W | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	df = m.G0
	p = df - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Q
	co = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = co | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = co | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19621164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	de = m.G0
	o = de - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	cn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cn | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cn | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19623836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 4, 768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8594(m, 19621044, 75, 19621084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 44, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8571(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8571(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 4, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cu = *(*int32)(unsafe.Add(a, uint32(A+4)))
	C = Fn12723(m, q)
	a = m.M
	if C == 0 {
		goto Z
	}
	if q == 0 {
		Z = C
		goto e
	}
	base.MemoryCopy(m, C, cu, q)
	Z = C
	goto e
t:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = Fn12723(m, t)
	a = m.M
	if D == 0 {
		goto Y
	}
	if t == 0 {
		i = D
		goto f
	}
	base.MemoryCopy(m, D, cv, t)
	i = D
	goto f
v:
	bf = j + 40
	az = i
	aB = i + 4
	aD = 0
	ay = az
	aA = aB
	aC = aD
aa:
	u = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	I = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(I) <= uint32(u) {
		goto ab
	}
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(I) <= uint32(J) {
		goto ac
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = 12
	cy = *(*int32)(unsafe.Add(a, uint32(bh+J*bi)+8))
	bj = u * bi
	cz = *(*int32)(unsafe.Add(a, uint32(bh+bj)+8))
	if uint32(cz) <= uint32(cy) {
		goto ad
	}
	K = aC
	bk = J
ae:
	bl = i + K
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = bk
	if K != 0 {
		goto af
	}
	bp = i
ag:
	*(*int32)(unsafe.Add(a, uint32(bp))) = u
ad:
	bq = 4
	br = aA + bq
	if br != i+h<<2 {
		az = aA
		aB = br
		aD = aC + bq
		ay = az
		aA = aB
		aC = aD
		goto aa
	}
	goto a
u:
	if uint32(h) < 2 {
		goto a
	}
	if uint32(h) < 21 {
		goto ah
	}
	cx = m.G0
	ag = cx - 4096
	m.G0 = ag
	ah = h - int32(uint32(h)>>1)
	aU = 2000000
	if uint32(h) < uint32(aU) {
		goto ai
	}
	ai = aU
aj:
	if uint32(ai) < uint32(ah) {
		goto ak
	}
	F = ai
al:
	if uint32(F) < 1025 {
		goto am
	}
	if 1073741823 < uint32(ah) {
		goto l
	}
	aj = F << 2
	if 2147483645 <= uint32(aj) {
		goto l
	}
	ak = Fn12722(m, aj)
	a = m.M
	if ak == 0 {
		goto an
	}
	Fn11023(m, i, h, ak, F, base.B2i32(uint32(h) < 65))
	a = m.M
	Fn12725(m, ak)
	a = m.M
ao:
	m.G0 = ag + 4096
	goto a
B:
	Fn8633(m, 4, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11016(m, i, h, ab, 1024, base.B2i32(uint32(h) < 65), aS)
	a = m.M
	goto C
w:
	ad = h
	goto x
y:
	E = ac
	goto z
ah:
	aV = i + 4
	if h&1 == 0 {
		goto ap
	}
	am = aV
	a2 = i
aq:
	if t == 8 {
		goto a
	}
	ao = am + 4
	ap = am
	ar = a2
	an = ao
	r = ap
	aq = ar
ar:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(a3) <= uint32(as) {
		goto as
	}
	at = r
	au = a3
	av = aq
	a4 = at
	a5 = au
	x = av
at:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if x != i {
		goto au
	}
	a8 = i
av:
	*(*int32)(unsafe.Add(a, uint32(a8))) = as
as:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a9) <= uint32(aw) {
		goto aw
	}
	ba = a9
	H = an
ax:
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	ax = H + -4
	if ax != i {
		goto ay
	}
	bc = i
az:
	*(*int32)(unsafe.Add(a, uint32(bc))) = aw
aw:
	bd = 8
	be = r + bd
	if be != i+t {
		ao = an + bd
		ap = be
		ar = r + 4
		an = ao
		r = ap
		aq = ar
		goto ar
	}
	goto a
an:
	Fn8633(m, 4, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn11023(m, i, h, ag, 1024, base.B2i32(uint32(h) < 65))
	a = m.M
	goto ao
ai:
	ai = h
	goto aj
ak:
	F = ah
	goto al
ap:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aW) <= uint32(al) {
		goto aA
	}
	G = 0
	aX = aW
aB:
	*(*int32)(unsafe.Add(a, uint32(i+G+4))) = aX
	if G != 0 {
		goto aC
	}
	a1 = i
aD:
	*(*int32)(unsafe.Add(a, uint32(a1))) = al
aA:
	am = i + 8
	a2 = aV
	goto aq
aE:
	a1 = aZ + 4
	goto aD
aC:
	aY = G + -4
	aZ = aY + i
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(al) < uint32(a0) {
		G = aY
		aX = a0
		goto aB
	}
	goto aE
aF:
	a8 = x + 0
	goto av
au:
	a6 = x + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(as) < uint32(a7) {
		at = x
		au = a7
		av = a6
		a4 = at
		a5 = au
		x = av
		goto at
	}
	goto aF
aG:
	bc = ax
	goto az
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	if uint32(aw) < uint32(bb) {
		ba = bb
		H = ax
		goto ax
	}
	goto aG
aH:
	Fn8611(m, N, L, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn8611(m, u, L, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8611(m, J, I, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8611(m, u, I, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bp = i + bn + 4
	goto ag
af:
	bm = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(L) <= uint32(u) {
		goto aI
	}
	N = *(*int32)(unsafe.Add(a, uint32(bl+-4)))
	if uint32(L) <= uint32(N) {
		goto aH
	}
	bn = K + -4
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bo+N*12)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bo+bj)+8))
	if uint32(cA) < uint32(cB) {
		K = bn
		bk = N
		goto ae
	}
	goto aJ
j:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if cW == 1 {
		goto aK
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	if bY < 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + -1
	if bZ != 1 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b1 == 0 {
		goto aL
	}
	b2 = b1
	R = b0
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	if cX == 0 {
		goto aN
	}
	cY = *(*int32)(unsafe.Add(a, uint32(R+4)))
	Fn12725(m, cY)
	a = m.M
aN:
	b3 = b2 + -1
	if b3 != 0 {
		b2 = b3
		R = R + 12
		goto aM
	}
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ == 0 {
		goto aO
	}
	Fn12725(m, b0)
	a = m.M
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c0 == 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, c1)
	a = m.M
aP:
	if c == -1 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b4 + -1
	if b4 != 1 {
		goto c
	}
	Fn12725(m, c)
	a = m.M
c:
	b5 = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + b5
	if b6 != 1 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b8 == 0 {
		goto aQ
	}
	b9 = b8
	S = b7
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c2 == 0 {
		goto aS
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	Fn12725(m, c3)
	a = m.M
aS:
	ca = b9 + -1
	if ca != 0 {
		b9 = ca
		S = S + 12
		goto aR
	}
aQ:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4 == 0 {
		goto aT
	}
	Fn12725(m, b7)
	a = m.M
aT:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c5 == 0 {
		goto aU
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, c6)
	a = m.M
aU:
	if c == -1 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cb + -1
	if cb != 1 {
		goto d
	}
	Fn12725(m, c)
	a = m.M
d:
	aN = 0
aV:
	cc = b + aN
	c7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if c7 != 0 {
		c8 = *(*int32)(unsafe.Add(a, uint32(cc+4)))
		Fn12726(m, c8)
		a = m.M
	}
	cd = aN + 12
	if cd != 768 {
		aN = cd
		goto aV
	}
	Fn12726(m, b)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + -1
	if ce != 1 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cg == 0 {
		goto aW
	}
	ch = cg
	T = cf
aX:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if c9 == 0 {
		goto aY
	}
	da = *(*int32)(unsafe.Add(a, uint32(T+4)))
	Fn12725(m, da)
	a = m.M
aY:
	ci = ch + -1
	if ci != 0 {
		ch = ci
		T = T + 12
		goto aX
	}
aW:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if db == 0 {
		goto aZ
	}
	Fn12725(m, cf)
	a = m.M
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dc == 0 {
		goto a0
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, dd)
	a = m.M
a0:
	if c == -1 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj + -1
	if cj != 1 {
		goto m
	}
	Fn12725(m, c)
	a = m.M
m:
	goto b
k:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = cV + aK<<3
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(bV))) = aJ
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aK + bW
	bX = P + bW
	if bX != O {
		P = bX
		goto K
	}
	goto j
S:
	aM = bU
	goto T
U:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cU
	m.G0 = s + 16
	goto k
aK:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	cl = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = W | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = W | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	cq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cq | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cq | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	cp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cp | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cp | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cO, cP, b, cQ, q, aH, cR, cS, aZ, cT, cU, cV, a0, cW, cX, cY int32
	var cZ, Y, c0, c1, c2, c3, c4, c5, c6, k, c7, a1, c8, c9, da, a2 int32
	var a3, db, dc, aI, dd, aJ, a4, Z, a5, a6, de, df, dg, dh, di, dj int32
	var dk, dl, dm, a7, dn, aK, a8, do, dp, dq, l, dr, a9, ds, dt, du int32
	var ba, bb, dv, dw, aL, dx, aM, bc, aa, bd, be, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, bf, dH, dI, dJ, n, dK, bg, dL, dM, dN, bh, bi int32
	var dO, dP, aN, dQ, aO, bj, ab, bk, bl, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, bm, d0, r, bn, d1, d2, d3, bo, d4, d5, w, bp, bq, d6 int32
	var d7, d8, d9, br, ea, s, eb, ec, bs, ae, ed, ee, ef, eg, E, bt int32
	var bu, eh, ei, ej, ek, af, bv, el, bw, c, em, F, ag, bx, en, eo int32
	var ep, eq, er, es, by, et, eu, x, bz, bA, ev, ew, ex, ey, bB, ez int32
	var t, eA, eB, bC, ah, eC, eD, eE, eF, G, bD, bE, eG, eH, eI, eJ int32
	var ai, bF, eK, bG, d, eL, H, aj, bH, eM, eN, eO, o, eP, eQ, bI int32
	var ak, eR, eS, eT, eU, I, bJ, bK, eV, eW, eX, eY, al, bL, eZ, bM int32
	var e, e0, J, am, bN, aP, aQ, aR, bO, bP, K, L, N, bQ, bR, bS int32
	var bT, bU, bV, e1, e2, e3, e4, bW, an, e5, e6, e7, e8, O, bX, bY int32
	var e9, fa, fb, fc, ao, bZ, fd, b0, f, fe, P, ap, b1, ff, fg, fh int32
	var fi, fj, fk, b2, fl, fm, y, b3, b4, fn, fo, fp, fq, b5, fr, u int32
	var fs, ft, b6, aq, fu, fv, fw, fx, Q, b7, b8, fy, fz, fA, fB, ar int32
	var b9, fC, ca, g, fD, R, as, cb, fE, fF, fG, i, fH, fI, cc, at int32
	var fJ, fK, fL, fM, S, cd, ce, fN, fO, fP, fQ, au, cf, fR, cg, h int32
	var fS, T, av, ch, fT, fU, fV, fW, fX, ci, cj, aw, ck, cl, fY, aS int32
	var ax, fZ, f0, f1, f2, f3, f4, ay, az, aA, cm, cn, U, V, W, co int32
	var cp, z, aB, aT, aC, cq, cr, cs, ct, cu, cv, A, B, C, cw, cx int32
	var p, v, D, f5, f6, cy, aD, cz, cA, f7, X, f8, f9, ga, aE, cB int32
	var cC, gb, gc, cD, cE, cF, ac, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var aF, gm, gn, aU, cG, cH, gp, gq, aG, j, gr, ad, cI, cJ, gs, aV int32
	var cK, gt, gu, gv int32
	var aW, cL, aX, cM, aY, cN, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0 int64
	_, _, _, _, _ = d1, eq, fi, gt, gu
	cO = 0
	cP = m.G0
	b = cP - 304
	m.G0 = b
	cQ = m.G0
	q = cQ - 16
	m.G0 = q
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	if cO < aH {
		goto M
	}
	if aH == -1 {
		goto N
	}
	cR = Fn4712(m)
	a = m.M
	cS = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if cR == cS {
		goto O
	}
	if aZ&255 == 3 {
		goto P
	}
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+14)) = uint8(cT)
	Fn11401(m, q+14)
	a = m.M
P:
	cU = Fn4710(m)
	a = m.M
	if cU != 0 {
		goto Q
	}
R:
	cZ = Fn11403(m)
	a = m.M
	Y = cZ
d:
	m.G0 = q + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c0, 19763835, 5)
	a = m.M
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if c5 == 3 {
		goto S
	}
	c6 = m.G0
	k = c6 - 16
	m.G0 = k
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a1)
	if c7 != a1 {
		goto i
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = c8
	da = Fn4272(m)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(a2)
	if a2 == a3 {
		goto T
	}
	Fn4273(m, da)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = c9
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dc == db {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aW == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	aI = *(*int32)(unsafe.Add(a, _consts[130]))
	if 2 < uint32(aI) {
		goto V
	}
	dd = Fn11390(m, aI)
	a = m.M
	Z = dd
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + -1
	cL = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if a5 != 1 {
		goto X
	}
	Fn11391(m, Z)
	a = m.M
X:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cL
	if aW == cL {
		goto Y
	}
U:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a6)
	de = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = a6
	df = Fn4272(m)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dg == 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0
	Fn11404(m, l0+28, k+8)
	a = m.M
Z:
	Fn4273(m, df)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = de
	di = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if di == dh {
		goto aa
	}
	Fn8563(m)
	a = m.M
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dj != 1 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dk != 0 {
		goto j
	}
	m.G0 = k + 16
	a7 = l0 + 24
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(a7)))
	aK = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	do = Fn8678(m, b, 19763840, 4, b+8, 4947)
	a = m.M
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dp == 3 {
		goto ad
	}
	dq = m.G0
	l = dq - 16
	m.G0 = l
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	if dr != a9 {
		goto k
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ds
	du = Fn4272(m)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ba)
	if ba == bb {
		goto ae
	}
	Fn4273(m, du)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dt
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dw == dv {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aX == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = aX
	aL = *(*int32)(unsafe.Add(a, _consts[130]))
	if 2 < uint32(aL) {
		goto ag
	}
	dx = Fn11390(m, aL)
	a = m.M
	aa = dx
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd + -1
	cM = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if bd != 1 {
		goto ai
	}
	Fn11391(m, aa)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cM
	if aX == cM {
		goto aj
	}
af:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(be)
	dy = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = be
	dz = Fn4272(m)
	a = m.M
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dA == 3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	Fn11404(m, l0+28, l+8)
	a = m.M
ak:
	Fn4273(m, dz)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dy
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dC == dB {
		goto al
	}
	Fn8563(m)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dD != 1 {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dE != 0 {
		goto l
	}
	m.G0 = l + 16
	bf = l0 + 24
am:
	dH = Fn8678(m, do, 19763844, 5, bf, 4947)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dI == 3 {
		goto an
	}
	dJ = m.G0
	n = dJ - 16
	m.G0 = n
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bg)
	if dK != bg {
		goto m
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dL
	dN = Fn4272(m)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bh)
	if bh == bi {
		goto ao
	}
	Fn4273(m, dN)
	a = m.M
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dM
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dP == dO {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aY == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = aY
	aN = *(*int32)(unsafe.Add(a, _consts[130]))
	if 2 < uint32(aN) {
		goto aq
	}
	dQ = Fn11390(m, aN)
	a = m.M
	ab = dQ
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk + -1
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if bk != 1 {
		goto as
	}
	Fn11391(m, ab)
	a = m.M
as:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cN
	if aY == cN {
		goto at
	}
ap:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bl)
	dR = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bl
	dS = Fn4272(m)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dT == 3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	Fn11404(m, l0+28, n+8)
	a = m.M
au:
	Fn4273(m, dS)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = dR
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if dV == dU {
		goto av
	}
	Fn8563(m)
	a = m.M
av:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dW != 1 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dX != 0 {
		goto n
	}
	m.G0 = n + 16
	bm = l0 + 24
aw:
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	r = *(*int32)(unsafe.Add(a, uint32(d0+20)))
	if r == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
o:
	if r == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d1 = 0
	gw = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = gw
	d2 = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if d2 == 2 {
		br = 20515180
		goto ay
	}
	d3 = 20515176
	bo = b + 256
	d4 = 0
	d5 = m.G0
	w = d5 - 32
	m.G0 = w
	bp = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = d4
	bq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bp
	d6 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d6
	gx = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gx
	d7 = *(*int32)(unsafe.Add(a, _consts[132]))
	if d7 != 2 {
		goto az
	}
	Fn4273(m, bq)
	a = m.M
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bp
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if d9 == d8 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = w + 32
	br = 20515180
ay:
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	s = Fn4396(m, ea)
	a = m.M
	if s != 0 {
		goto aA
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = ec + 88
	ae = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb
	if ae == 0 {
		goto aB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ee = *(*int32)(unsafe.Add(a, _consts[89]))
	if ee == 2 {
		goto aC
	}
	ef = 0
	eg = m.G0
	E = eg - 16
	m.G0 = E
	bt = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ef
	bu = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 303
	eh = *(*int32)(unsafe.Add(a, _consts[89]))
	if eh != 2 {
		goto aD
	}
	Fn4273(m, bu)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bt
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if ej == ei {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = E + 16
aC:
	ek = *(*int32)(unsafe.Add(a, _consts[90]))
	if ed == ek {
		goto aE
	}
	af = b + 24
	bv = 0
	el = m.G0
	bw = 48
	c = el - bw
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bv)
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(em)
	Fn11411(m, c+36, c+47)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(af))) = gB
	m.G0 = c + bw
aF:
	en = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = en
	v = eo
	D = ep
a:
	if D != 1 {
		goto aG
	}
	if v != 0 {
		goto aH
	}
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = f6 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = p
	if aD == f5 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cz {
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA
	if cA != 0 {
		goto c
	}
	Fn2144(m, aD)
	a = m.M
c:
	Fn4156(m, r, r, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(int32(4947))<<32 | base.I64_extend_i32_u(b+12)
	Fn8591(m, b+256, 16999193, b+216)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = ga
aI:
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cC
	if cC != 0 {
		goto r
	}
	Fn2144(m, aE)
	a = m.M
r:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	gb = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gb
aJ:
	gc = Fn8678(m, dH, 19763849, 9, b+216, 4948)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cF = cD | cE
	if cD != 1 {
		aF = cF
		goto e
	}
	if cE&1 != 0 {
		aF = cF
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+10)))
	if gd&128 != 0 {
		goto aK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ac)))
	gf = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	gh = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, ge, 19630533, 2)
	a = m.M
	aF = gh
e:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if !(gm < 1) {
		gn = *(*int32)(unsafe.Add(a, uint32(b)+220))
		Fn12726(m, gn)
		a = m.M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH
	if cH != 0 {
		goto s
	}
	Fn2144(m, aU)
	a = m.M
s:
	if Y == 2 {
		goto aL
	}
	gp = 0
	gq = m.G0
	aG = gq - 16
	m.G0 = aG
	j = *(*int32)(unsafe.Add(a, _consts[133]))
	if j == gp {
		goto aM
	}
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != gr {
		goto aN
	}
	ad = j + 100
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	Fn4760(m, j)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs + -1
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = aV
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	Fn4763(m, j, 1, aV)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if j != cK+114856 {
		goto aP
	}
	base.MemoryCopy(m, j, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(cK+3700))) = j
f:
	m.G0 = aG + 16
aL:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = gv + -1
	m.G0 = b + 304
	return aF & 1
Q:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if aZ&255 == 3 {
		goto R
	}
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(cX)
	Fn11402(m, q+15)
	a = m.M
	cY = Fn11403(m)
	a = m.M
	Y = cY
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, q, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aH + 1
	a0 = 2
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if cW == cV {
		Y = a0
		goto d
	}
	Fn8563(m)
	a = m.M
	Y = a0
	goto d
b:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		p = A
		v = B
		D = C
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		p = A
		v = B
		D = C
		goto a
	}
	Fn2144(m, o)
	a = m.M
	p = A
	v = B
	D = C
	goto a
aQ:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8570(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dl != 1 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dm != 0 {
		goto v
	}
	a7 = l0 + 24
	goto ab
j:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11405(m, k, k+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10203(m, k+8, 17063712, 20103702, 20103736)
	a = m.M
	goto w
V:
	aJ = aI + -8
	a4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a4 + 1
	if a4 <= -1 {
		goto w
	}
	Z = aJ
	goto W
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dF != 1 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dG != 0 {
		goto u
	}
	bf = l0 + 24
	goto am
l:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11405(m, l, l+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10203(m, l+8, 17063712, 20103702, 20103736)
	a = m.M
	goto x
ag:
	aM = aL + -8
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
	if bc <= -1 {
		goto x
	}
	aa = aM
	goto ah
an:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dY != 1 {
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dZ != 0 {
		goto t
	}
	bm = l0 + 24
	goto aw
n:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto y
aq:
	aO = aN + -8
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
	if bj <= -1 {
		goto y
	}
	ab = aO
	goto ar
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	goto aJ
az:
	Fn11419(m, d3, w+8)
	a = m.M
	goto p
aA:
	eq = 0
	gC = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = gC
	er = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if er == 2 {
		bB = 20515212
		goto aX
	}
	es = 20515208
	by = b + 256
	et = 0
	eu = m.G0
	x = eu - 32
	m.G0 = x
	bz = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = et
	bA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bz
	ev = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ev
	gD = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = gD
	ew = *(*int32)(unsafe.Add(a, _consts[135]))
	if ew != 2 {
		goto aY
	}
	Fn4273(m, bA)
	a = m.M
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bz
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if ey == ex {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = x + 32
	bB = 20515212
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(bB)))
	t = Fn2167(m, s, ez)
	a = m.M
	if t != 0 {
		goto aZ
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = eB + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = eA
	if ah == 0 {
		goto a0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eD = *(*int32)(unsafe.Add(a, _consts[89]))
	if eD == 2 {
		goto a1
	}
	eE = 0
	eF = m.G0
	G = eF - 16
	m.G0 = G
	bD = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = eE
	bE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 303
	eG = *(*int32)(unsafe.Add(a, _consts[89]))
	if eG != 2 {
		goto a2
	}
	Fn4273(m, bE)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bD
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if eI == eH {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = G + 16
a1:
	eJ = *(*int32)(unsafe.Add(a, _consts[90]))
	if eC == eJ {
		goto aW
	}
	ai = b + 64
	bF = 0
	eK = m.G0
	bG = 48
	d = eK - bG
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bF)
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(eL)
	Fn11411(m, d+36, d+47)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = gH
	m.G0 = d + bG
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = eM
	L = eN
	N = eO
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		p = K
		v = L
		D = N
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		p = K
		v = L
		D = N
		goto a
	}
	Fn2144(m, s)
	a = m.M
	p = K
	v = L
	D = N
	goto a
aB:
	F = b + 24
	ag = Fn12722(m, 8)
	a = m.M
	if ag != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn11406(m, E+4)
	a = m.M
	goto q
a4:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19765396
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bx)
	goto aF
aY:
	Fn11419(m, es, x+8)
	a = m.M
	goto z
a5:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto B
	}
	Fn2144(m, t)
	a = m.M
B:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto C
	}
	Fn2144(m, s)
	a = m.M
C:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e2 = Fn5140(m, e1, 17056760, o)
	a = m.M
	if -1 < e2 {
		goto a6
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = e4 + 88
	an = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3
	if an == 0 {
		goto a7
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if e6 == 2 {
		goto a8
	}
	e7 = 0
	e8 = m.G0
	O = e8 - 16
	m.G0 = O
	bX = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = e7
	bY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 303
	e9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if e9 != 2 {
		goto a9
	}
	Fn4273(m, bY)
	a = m.M
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bX
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fb == fa {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = O + 16
a8:
	fc = *(*int32)(unsafe.Add(a, _consts[90]))
	if e5 == fc {
		goto aU
	}
	ao = b + 144
	bZ = 0
	fd = m.G0
	b0 = 48
	f = fd - b0
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bZ)
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(fe)
	Fn11411(m, f+36, f+47)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ao))) = gP
	m.G0 = f + b0
ba:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	A = ff
	B = fg
	C = fh
	goto b
aZ:
	o = Fn849(m, t)
	a = m.M
	if o != 0 {
		goto a5
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = eQ + 88
	ak = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = eP
	if ak == 0 {
		goto bb
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eS = *(*int32)(unsafe.Add(a, _consts[89]))
	if eS == 2 {
		goto bc
	}
	eT = 0
	eU = m.G0
	I = eU - 16
	m.G0 = I
	bJ = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = eT
	bK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b + 303
	eV = *(*int32)(unsafe.Add(a, _consts[89]))
	if eV != 2 {
		goto bd
	}
	Fn4273(m, bK)
	a = m.M
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = bJ
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if eX == eW {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = I + 16
bc:
	eY = *(*int32)(unsafe.Add(a, _consts[90]))
	if eR == eY {
		goto aV
	}
	al = b + 104
	bL = 0
	eZ = m.G0
	bM = 48
	e = eZ - bM
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bL)
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(e0)
	Fn11411(m, e+36, e+47)
	a = m.M
	gI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(al))) = gL
	m.G0 = e + bM
be:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		K = aP
		L = aQ
		N = aR
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		K = aP
		L = aQ
		N = aR
		goto g
	}
	Fn2144(m, t)
	a = m.M
	K = aP
	L = aQ
	N = aR
	goto g
a0:
	H = b + 64
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto bf
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn11406(m, G+4)
	a = m.M
	goto A
bf:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bH)
	goto a3
bb:
	J = b + 104
	am = Fn12722(m, 8)
	a = m.M
	if am != 0 {
		goto bg
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn11406(m, I+4)
	a = m.M
	goto E
bg:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(am))) = 19765396
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bN)
	goto be
a6:
	fi = 0
	gQ = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = gQ
	fj = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if fj == 2 {
		b5 = 20515196
		goto bh
	}
	fk = 20515192
	b2 = b + 256
	fl = 0
	fm = m.G0
	y = fm - 32
	m.G0 = y
	b3 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fl
	b4 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = b4
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b3
	fn = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = fn
	gR = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gR
	fo = *(*int32)(unsafe.Add(a, _consts[137]))
	if fo != 2 {
		goto bi
	}
	Fn4273(m, b4)
	a = m.M
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = b3
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fq == fp {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = y + 32
	b5 = 20515196
bh:
	fr = *(*int32)(unsafe.Add(a, uint32(b5)))
	u = Fn2167(m, o, fr)
	a = m.M
	if u != 0 {
		goto bj
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = ft + 88
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = fs
	if aq == 0 {
		goto bk
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fv = *(*int32)(unsafe.Add(a, _consts[89]))
	if fv == 2 {
		goto bl
	}
	fw = 0
	fx = m.G0
	Q = fx - 16
	m.G0 = Q
	b7 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fw
	b8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 303
	fy = *(*int32)(unsafe.Add(a, _consts[89]))
	if fy != 2 {
		goto bm
	}
	Fn4273(m, b8)
	a = m.M
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = b7
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fA == fz {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = Q + 16
bl:
	fB = *(*int32)(unsafe.Add(a, _consts[90]))
	if fu == fB {
		goto aT
	}
	ar = b + 184
	b9 = 0
	fC = m.G0
	ca = 48
	g = fC - ca
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(b9)
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(fD)
	Fn11411(m, g+36, g+47)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ar))) = gV
	m.G0 = g + ca
bn:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	A = fE
	B = fF
	C = fG
	goto b
a7:
	P = b + 144
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto bo
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn11406(m, O+4)
	a = m.M
	goto D
bo:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19765396
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(b1)
	goto ba
bi:
	Fn11419(m, fk, y+8)
	a = m.M
	goto F
bj:
	i = Fn849(m, u)
	a = m.M
	if i != 0 {
		goto bp
	}
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = fI + 88
	at = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fH
	if at == 0 {
		goto bq
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fK = *(*int32)(unsafe.Add(a, _consts[89]))
	if fK == 2 {
		goto br
	}
	fL = 0
	fM = m.G0
	S = fM - 16
	m.G0 = S
	cd = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fL
	ce = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b + 303
	fN = *(*int32)(unsafe.Add(a, _consts[89]))
	if fN != 2 {
		goto bs
	}
	Fn4273(m, ce)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = cd
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if fP == fO {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = S + 16
br:
	fQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if fJ == fQ {
		goto aS
	}
	au = b + 224
	cf = 0
	fR = m.G0
	cg = 48
	h = fR - cg
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cf)
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(fS)
	Fn11411(m, h+36, h+47)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(au))) = gZ
	m.G0 = h + cg
bt:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	U = fT
	V = fU
	W = fV
h:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		A = U
		B = V
		C = W
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		A = U
		B = V
		C = W
		goto b
	}
	Fn2144(m, u)
	a = m.M
	A = U
	B = V
	C = W
	goto b
bk:
	R = b + 184
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto bu
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn11406(m, Q+4)
	a = m.M
	goto G
bu:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19765396
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cb)
	goto bn
bv:
	z = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if z != 0 {
		goto bw
	}
	aT = 1
	aC = 0
I:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto J
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto J
	}
	Fn2144(m, i)
	a = m.M
J:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto K
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto K
	}
	Fn2144(m, u)
	a = m.M
K:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto L
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto L
	}
	Fn2144(m, o)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	aE = r
	goto aI
bp:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+87)))
	if fX&16 != 0 {
		goto bx
	}
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < ci {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ci + 1
by:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
bz:
	aw = Fn12723(m, 8)
	a = m.M
	if aw == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aw))) = i
	ay = 19765972
	az = aw
	aA = 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		U = ay
		V = az
		W = aA
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		U = ay
		V = az
		W = aA
		goto h
	}
	Fn2144(m, i)
	a = m.M
	U = ay
	V = az
	W = aA
	goto h
bq:
	T = b + 224
	av = Fn12722(m, 8)
	a = m.M
	if av != 0 {
		goto bB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn11406(m, S+4)
	a = m.M
	goto H
bB:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(av))) = 19765396
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ch)
	goto bt
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	ck = Fn3114(m, i, b+296)
	a = m.M
	if ck != 0 {
		goto bv
	}
	cl = b + 264
	fY = m.G0
	aS = fY - 16
	m.G0 = aS
	ax = Fn4125(m)
	a = m.M
	if ax == 0 {
		goto bC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if f0 == 2 {
		goto bD
	}
	Fn8564(m, aS+15)
	a = m.M
bD:
	f1 = *(*int32)(unsafe.Add(a, _consts[90]))
	if fZ == f1 {
		goto bE
	}
	Fn8565(m, cl, ax)
	a = m.M
bF:
	m.G0 = aS + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ay = f4
	az = f3
	aA = f2
	goto bA
bE:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8566(m, cl)
	a = m.M
	goto bF
bw:
	aB = Fn12723(m, z)
	a = m.M
	if aB == 0 {
		goto aQ
	}
	if z == 0 {
		aT = aB
		aC = z
		goto I
	}
	base.MemoryCopy(m, aB, ck, z)
	aT = aB
	aC = z
	goto I
aH:
	f8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Fn8567(m, v, f8, f9)
	a = m.M
	goto c
aG:
	f7 = m.G0
	X = f7 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(X))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(X)
	Fn8594(m, 16780778, X+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gi = *(*int32)(unsafe.Add(a, uint32(ac)))
	gj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	gl = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, gi, 19774971, 1)
	a = m.M
	aF = gl
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	Fn4738(m, 16915629, 16901368, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if Y != 1 {
		goto f
	}
	gt = Fn4272(m)
	a = m.M
	goto f
aP:
	Fn2361(m, j)
	a = m.M
	goto f
}
