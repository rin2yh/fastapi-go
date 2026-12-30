//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85"
	"math"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32) int32 {
	a := m.M
	var a0, n, T, a1, U, a2, a3, A, B, a4, V, i, a5, W, X, Y int32
	var a6, r, Z, a7, a8, a9, ba, bb, b, bc, aa, ab, bd, ac, s, ad int32
	var ae, be, t, bf, af, C, bg, ag, bh, bi, o, ah, D, E, ai, bj int32
	var u, bk, bl, bm, aj, ak, bn, al, am, bo, an, bp, bq, ao, c, br int32
	var bs, ap, bt, F, bu, aq, bv, bw, G, bx, by, bz, bA, ar, bB, bC int32
	var as, bD, bE, H, bF, bG, j, bH, v, bI, w, bJ, at, x, bK, I int32
	var l, au, av, aw, ax, J, ay, az, aA, K, aB, aC, bL, p, aD, e int32
	var L, q, N, aE, aF, bM, aG, d, bN, bO, aH, bP, O, bQ, aI, bR int32
	var bS, P, bT, bU, bV, bW, aJ, bX, bY, aK, bZ, b0, Q, b1, b2, k int32
	var b3, b4, f, aL, b5, aM, b6, b7, b8, b9, ca, aN, y, cb, cc, z int32
	var cd, ce, R, cf, aO, aP, aQ, cg, ch, aR, aS, aT, aU, aV, ci, cj int32
	var ck, cl, cm, cn, co, h, S, g int32
	var aW, aX, aY, aZ float64
	var cp, cq, cr, cs int64
	_, _, _, _ = bb, bg, bn, cf
	a0 = m.G0
	n = a0 - 16
	m.G0 = n
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if T != a1 {
		A = T
		goto o
	}
	U = 0
	a2 = Fn64(m, l0)
	a = m.M
	if a2 < U {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = a3
o:
	B = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = 2
	i = *(*int32)(unsafe.Add(a, uint32(a4+A<<(uint(V)%32))))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a5 != V {
		g = B
		goto a
	}
	W = 8
	*(*int32)(unsafe.Add(a, uint32(l0+W))) = A + 1
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+X)))
	a6 = m.G0
	r = a6 - 16
	m.G0 = r
	Z = *(*int32)(unsafe.Add(a, uint32(Y+X)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if a7&W != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = Fn4103(m, ba, 16944285, r)
	a = m.M
	b = a9
r:
	m.G0 = r + 16
	if b != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = B
a:
	m.G0 = n + 16
	return g
f:
	if f != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(b5+88)))
	if aM == aL {
		g = aL
		goto a
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b7 != b8 {
		g = b6
		goto a
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = ca + 88
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b9
	cb = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cc = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	z = 0
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = m.G0
	R = ce - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = n
	cf = Fn89(m, l0, cd, cc, z, cb, 0, 17005514, n)
	a = m.M
	m.G0 = R + 16
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		g = z
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		g = z
		goto a
	}
	Fn2144(m, y)
	a = m.M
	g = z
	goto a
u:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = Fn1132(m, b3)
	a = m.M
	f = b4
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = U
	goto a
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 5 < bc {
		goto k
	}
	aa = 95
	ab = Fn12678(m, b, aa)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bd == aa {
		goto v
	}
	ac = 0
w:
	if ac == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = 16867312
	be = m.G0
	t = be - 16
	m.G0 = t
	bf = Fn4117(m)
	a = m.M
	if bf != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	C = 0
	bg = Fn89(m, l0, ad, C, C, C, -1, ae, s)
	a = m.M
l:
	m.G0 = t + 16
	g = 0
	goto a
q:
	b = Y + 16
	goto r
k:
	al = 95
	am = Fn12678(m, b, al)
	a = m.M
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bo == al {
		goto y
	}
	an = 0
z:
	if an != 0 {
		goto A
	}
	bp = 0
	bq = m.G0
	ao = 48
	c = bq - ao
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[4])) = bp
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = Fn12685(m, b)
	a = m.M
	ap = b + bs + -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if br != ao {
		goto B
	}
	F = Fn4665(m, b, c+44, 0)
	a = m.M
	if -1 < F {
		G = F
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	if bu != 0 {
		G = F
		goto g
	}
	aq = 0
	bv = Fn1686(m, b, aq, aq)
	a = m.M
	j = bv
b:
	m.G0 = c + 48
	f = j
	goto f
v:
	ac = ab
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ag != 0 {
		o = ag
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+(af+-1)<<2)))
	o = bi
C:
	ah = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ah != -1 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != ai {
		goto E
	}
	u = 0
h:
	bk = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	bl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(o+20)))
	aj = bk + 1
	if aj != 0 {
		goto F
	}
	ak = -1
G:
	bn = Fn89(m, l0, ad, bl, u, bm, ak, ae, s)
	a = m.M
	goto l
D:
	u = ah + 1
	goto h
E:
	if ai == 0 {
		u = E - 0
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D+2708)))
	u = E - bj
	goto h
F:
	ak = aj
	goto G
A:
	if b&3 == 0 {
		l = b
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 0 {
		goto H
	}
	aD = b - b
I:
	e = Fn2362(m, aD+1)
	a = m.M
	if e == 0 {
		goto u
	}
	L = b
	q = e
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == 95 {
		aE = q
		goto K
	}
	if N == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(N)
	aE = q + 1
K:
	L = L + 1
	q = aE
	goto J
y:
	an = am
	goto z
g:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by != 0 {
		goto M
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	if bA == bz {
		goto N
	}
	ar = 0
	bB = Fn1686(m, b, ar, ar)
	a = m.M
	j = bB
	goto b
B:
	bw = Fn4666(m, b, c+44, 0)
	a = m.M
	G = bw
	goto g
M:
	if bt|32 != 106 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	as = 0
	aW = Fn5195(m, b, c+44, as)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aW
	if base.F64_ne(aW, float64(-1)) != 0 {
		goto P
	}
	bD = Fn4117(m)
	a = m.M
	if bD != 0 {
		j = as
		goto b
	}
P:
	cp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	bE = Fn971(m, c+8)
	a = m.M
	j = bE
	goto b
N:
	bC = Fn1648(m, G)
	a = m.M
	j = bC
	goto b
O:
	H = 0
	aX = Fn5195(m, b, H, H)
	a = m.M
	if base.F64_ne(aX, float64(-1)) != 0 {
		goto Q
	}
	bF = Fn4117(m)
	a = m.M
	if bF != 0 {
		j = H
		goto b
	}
Q:
	bG = Fn1336(m, aX)
	a = m.M
	j = bG
	goto b
e:
	aD = p - b
	goto I
d:
	au = l + -5
	av = l + -4
R:
	aw = 4
	ax = au + aw
	J = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = J
		goto R
	}
	aA = ax
	K = J
S:
	aB = 1
	aC = aA + aB
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bL != 0 {
		aA = aC
		K = K + aB
		goto S
	}
	p = aC
	goto e
H:
	v = b + 1
	if v&3 == 0 {
		l = v
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bI == 0 {
		p = v
		goto e
	}
	w = b + 2
	if w&3 == 0 {
		l = w
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bJ == 0 {
		p = w
		goto e
	}
	at = 3
	x = b + at
	if x&at == 0 {
		l = x
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bK == 0 {
		p = x
		goto e
	}
	I = b + 4
	if I&3 != 0 {
		p = I
		goto e
	}
	l = I
	goto d
L:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aF)
	bM = m.G0
	aG = 48
	d = bM - aG
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[4])) = aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bO = Fn12685(m, e)
	a = m.M
	aH = e + bO + -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aH
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bN != aG {
		goto T
	}
	O = Fn4665(m, e, d+44, 0)
	a = m.M
	if -1 < O {
		P = O
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if bQ != 0 {
		P = O
		goto i
	}
	aI = 0
	bR = Fn1686(m, e, aI, aI)
	a = m.M
	k = bR
c:
	m.G0 = d + 48
	Fn2365(m, e)
	a = m.M
	f = k
	goto f
i:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU != 0 {
		goto U
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	if bW == bV {
		goto V
	}
	aJ = 0
	bX = Fn1686(m, e, aJ, aJ)
	a = m.M
	k = bX
	goto c
T:
	bS = Fn4666(m, e, d+44, 0)
	a = m.M
	P = bS
	goto i
U:
	if bP|32 != 106 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	aK = 0
	aY = Fn5195(m, e, d+44, aK)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aY
	if base.F64_ne(aY, float64(-1)) != 0 {
		goto X
	}
	bZ = Fn4117(m)
	a = m.M
	if bZ != 0 {
		k = aK
		goto c
	}
X:
	cr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	b0 = Fn971(m, d+8)
	a = m.M
	k = b0
	goto c
V:
	bY = Fn1648(m, P)
	a = m.M
	k = bY
	goto c
W:
	Q = 0
	aZ = Fn5195(m, e, Q, Q)
	a = m.M
	if base.F64_ne(aZ, float64(-1)) != 0 {
		goto Y
	}
	b1 = Fn4117(m)
	a = m.M
	if b1 != 0 {
		k = Q
		goto c
	}
Y:
	b2 = Fn1336(m, aZ)
	a = m.M
	k = b2
	goto c
t:
	aQ = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	aR = Fn1567(m, ch, f)
	a = m.M
	if aR < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	if -1 < aR {
		goto Z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = B
	goto a
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f != 0 {
		goto aa
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, co, 16794695)
	a = m.M
	S = cn
n:
	g = S
	goto a
aa:
	h = Fn4698(m, cm, 36)
	a = m.M
	if h == 0 {
		S = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	*(*int32)(unsafe.Add(a, uint32(h+32))) = cl
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ck
	*(*int32)(unsafe.Add(a, uint32(h+24))) = cj
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ci
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	S = h
	goto n
}
func Fn210(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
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
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1135 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16915269)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn3722(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1135
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn210(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 18 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn223(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bt, 16875078)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bb, 16915269)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn3722(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1135
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn223(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bv, 16875042)
		a = m.M
		h = bu
		goto c
	}
	c = Fn4698(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn223(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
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
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1136 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16915269)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn3722(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1136
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn223(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 32 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn227(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bt, 16875078)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bb, 16915269)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn3722(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1136
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn227(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bv, 16875042)
		a = m.M
		h = bu
		goto c
	}
	c = Fn4698(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn227(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, d, H, I, j, r, J, K, aP, L, N, O, P, aQ, Q, R int32
	var aR, aS, aT, S, aU, aV, T, k, aW, U, aX, aY, V, v, W, aZ int32
	var e, f, X, Y, a0, a1, Z, l, a2, aa, a3, g, ab, a4, ac, a5 int32
	var ad, a6, ae, a7, a8, af, a9, w, s, n, x, ag, o, t, ah, ai int32
	var ba, aj, ak, al, am, bb, y, bc, u, bd, be, bf, bg, an, bh, bi int32
	var z, ao, bj, bk, bl, A, bm, ap, bn, aq, ar, B, C, D, bo, E int32
	var as, F, at, au, p, av, bp, bq, br, bs, bt, bu, bv, c, h, bw int32
	var aw, bx, ax, by, ay, bz, bA, az, b, aA, aB, bB, aC, aD, aE, bC int32
	var bD, aF, q, bE, aG, bF, i, aH, bG, aI, bH, aJ, bI, aK, bJ, bK int32
	var aL, bL, G, aM, bM, bN, aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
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
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aR {
		S = R
		goto q
	}
	aS = Fn64(m, l0)
	a = m.M
	if aS < 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = aT
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+S<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	if T == 0 {
		goto f
	}
	k = T
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 1137 {
		goto t
	}
	U = 8
	aX = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aY
	v = 1
g:
	if v == 0 {
		goto u
	}
	W = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + -1
h:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = bN
v:
	m.G0 = d + 16
	return aN
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16915269)
	a = m.M
	goto e
p:
	r = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(j+788)))
	K = 8192
	if uint32(J+K) < uint32(r) {
		P = 0
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aP != 0 {
		N = 1
		O = J
		goto x
	}
	Fn3722(m, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j+788)))
	N = base.B2i32(uint32(r) <= uint32(L+K))
	O = L
x:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(r))
w:
	m.G0 = r
	if P == 0 {
		goto e
	}
	goto d
u:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	X = 1137
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if Z == 0 {
		goto y
	}
	l = Z
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == X {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != 0 {
		l = aa
		goto z
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, a3, 16)
	a = m.M
	if g != 0 {
		goto B
	}
	w = -1
i:
	if w != 0 {
		goto j
	}
	s = l0 + 88
	n = l0 + 60
	x = f
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 4000 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto g
f:
	v = 0
	goto g
t:
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if V != 0 {
		k = V
		goto s
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aA + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto h
j:
	aM = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + -1
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	af = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(l+af))) = a9
	w = 0
	goto i
B:
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = a4 + f<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+ad)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	ae = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	*(*int32)(unsafe.Add(a, uint32(g+ae))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(a8+ad))) = g
	w = 0
	goto i
m:
	y = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc != 0 {
		b = y
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != bd {
		goto E
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if bf != 0 {
		b = y
		goto a
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+u<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(an+12)))
	z = Fn227(m, l0)
	a = m.M
	if z == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != bj {
		A = ao
		goto G
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+A<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bn != 19 {
		aq = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aq = ap
I:
	ar = aq
J:
	if ar == 0 {
		goto b
	}
	B = Fn228(m, l0)
	a = m.M
	if B == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D+-1 < C {
		p = C
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = D<<2 + bo + -4
	as = D
K:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(at+-4) < 3 {
		goto L
	}
	if at != 0 {
		p = F
		goto n
	}
L:
	au = as + -1
	if 0 < au {
		E = E + -4
		as = au
		goto K
	}
	p = F
n:
	if p == 0 {
		b = C
		goto a
	}
	av = 20
	bp = *(*int32)(unsafe.Add(a, uint32(p+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(p+24)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	if z != 0 {
		goto M
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bt, 16875078)
	a = m.M
	h = bs
c:
	if h == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if bw == 0 {
		b = h
		goto a
	}
N:
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
O:
	if ay == 0 {
		b = h
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aC = bz + -1
P:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aC + -1
	aN = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bb, 16915269)
	a = m.M
	goto m
D:
	t = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ai = 8192
	if uint32(ah+ai) < uint32(t) {
		am = 0
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if ba != 0 {
		ak = 1
		al = ah
		goto R
	}
	Fn3722(m, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ak = base.B2i32(uint32(t) <= uint32(aj+ai))
	al = aj
R:
	am = ak & base.B2i32(uint32(al+-16384) <= uint32(t))
Q:
	m.G0 = t
	if am == 0 {
		goto m
	}
	goto k
S:
	if b == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD <= x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aE = 1137
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if aF == 0 {
		goto T
	}
	q = aF
U:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == aE {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aG != 0 {
		q = aG
		goto U
	}
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, bF, 16)
	a = m.M
	if i != 0 {
		goto W
	}
	G = -1
o:
	if G == 0 {
		x = aD
		goto C
	}
	goto j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if bB == 0 {
		goto S
	}
	aC = aB
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		b = y
		goto a
	}
	az = Fn228(m, l0)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	b = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto J
M:
	if B == 0 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bv, 16875042)
		a = m.M
		h = bu
		goto c
	}
	c = Fn4698(m, br, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bq
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bh
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 12
	*(*int32)(unsafe.Add(a, uint32(c+4))) = z
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = b
	aL = 8
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bL
	G = 0
	goto o
W:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = b
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aI = bG + f<<2
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 28
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aK = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bK+aJ))) = i
	G = 0
	goto o
}
func Fn283(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, j, D, E, ac, F, G, H, I, ad, i, ae, af, s int32
	var ag, ah, ai, J, k, K, l, L, t, u, v, w, n, x, N, b int32
	var O, P, Q, c, aj, R, ak, al, am, y, an, z, g, ao, d, S int32
	var T, U, f, o, p, ap, q, aq, ar, as, at, V, au, av, W, aw int32
	var A, X, Y, r, Z, ax, ay, aa, az, aA, aB, aC, e, ab, aD int32
	_, _, _, _, _, _ = ah, am, an, ao, aA, aC
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		e = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2362(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1132(m, ag)
	a = m.M
	e = i
a:
	ab = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ad, 16915269)
	a = m.M
	goto d
f:
	j = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(j) {
		I = 0
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ac != 0 {
		G = 1
		H = D
		goto i
	}
	Fn3722(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(j) <= uint32(F+E))
	H = F
i:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(j))
h:
	m.G0 = j
	if I == 0 {
		goto d
	}
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		e = i
		goto a
	}
	J = Fn286(m, l0)
	a = m.M
	if J == 0 {
		goto j
	}
	k = 0
	K = 1
	l = s
	L = J
	t = k
	u = k
	v = k
	w = K
	n = k
	x = K
k:
	if n == x {
		goto l
	}
	b = l
	O = x
m:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = L
	P = 8
	Q = 1
	c = n + Q
	aj = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = Fn286(m, l0)
	a = m.M
	if R != 0 {
		l = b
		L = R
		t = t + 2
		u = u + 4
		v = v + P
		w = w + Q
		n = c
		x = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	if c == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		goto o
	}
n:
	Fn2365(m, b)
	a = m.M
	e = i
	goto a
p:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn1132(m, aB)
	a = m.M
	e = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af
	Fn2365(m, s)
	a = m.M
	e = i
	goto a
q:
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1132(m, az)
	a = m.M
	e = 0
	goto a
l:
	N = Fn2364(m, l, v)
	a = m.M
	if N == 0 {
		goto q
	}
	b = N
	O = t
	goto m
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto r
	}
	am = Fn4137(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto p
	}
	S = n + 0
	if 2147483646 < uint32(S) {
		goto e
	}
	if uint32(S) < 3 {
		X = 0
		goto s
	}
	T = 0
	U = T
	f = T
t:
	o = 4
	p = d + o
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	q = b + f
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ap+f))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(q+o)))
	*(*int32)(unsafe.Add(a, uint32(ar+f+o))) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	V = 8
	au = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(at+f+V))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 12
	aw = *(*int32)(unsafe.Add(a, uint32(q+W)))
	*(*int32)(unsafe.Add(a, uint32(av+f+W))) = aw
	A = U + o
	if c&-4 != A {
		U = A
		f = f + 16
		goto t
	}
	if c&3 == 0 {
		goto e
	}
	X = A
s:
	Y = w & 3
	r = X << 2
u:
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+r)))
	*(*int32)(unsafe.Add(a, uint32(ax+r))) = ay
	aa = Y + -1
	if aa != 0 {
		Y = aa
		r = r + Z
		goto u
	}
e:
	Fn2365(m, b)
	a = m.M
	e = d
	goto a
r:
	if c != 0 {
		goto v
	}
	y = 0
w:
	if !(uint32(y) < 4294967284) {
		an = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	z = y + 12
	g = Fn4698(m, al, z)
	a = m.M
	if g != 0 {
		goto x
	}
	ao = Fn4137(m)
	a = m.M
	d = 0
	goto b
v:
	y = c<<2 + -4
	goto w
x:
	if z == 0 {
		goto y
	}
	base.MemoryFill(m, g, int32(0), z)
y:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn285(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, j, D, E, ac, F, G, H, I, ad, i, ae, af, s int32
	var ag, ah, ai, J, k, K, l, L, t, u, v, w, n, x, N, b int32
	var O, P, Q, c, aj, R, ak, al, am, y, an, z, g, ao, d, S int32
	var T, U, f, o, p, ap, q, aq, ar, as, at, V, au, av, W, aw int32
	var A, X, Y, r, Z, ax, ay, aa, az, aA, aB, aC, e, ab, aD int32
	_, _, _, _, _, _ = ah, am, an, ao, aA, aC
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		e = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2362(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1132(m, ag)
	a = m.M
	e = i
a:
	ab = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ad, 16915269)
	a = m.M
	goto d
f:
	j = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(j) {
		I = 0
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ac != 0 {
		G = 1
		H = D
		goto i
	}
	Fn3722(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(j) <= uint32(F+E))
	H = F
i:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(j))
h:
	m.G0 = j
	if I == 0 {
		goto d
	}
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		e = i
		goto a
	}
	J = Fn284(m, l0)
	a = m.M
	if J == 0 {
		goto j
	}
	k = 0
	K = 1
	l = s
	L = J
	t = k
	u = k
	v = k
	w = K
	n = k
	x = K
k:
	if n == x {
		goto l
	}
	b = l
	O = x
m:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = L
	P = 8
	Q = 1
	c = n + Q
	aj = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = Fn284(m, l0)
	a = m.M
	if R != 0 {
		l = b
		L = R
		t = t + 2
		u = u + 4
		v = v + P
		w = w + Q
		n = c
		x = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	if c == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		goto o
	}
n:
	Fn2365(m, b)
	a = m.M
	e = i
	goto a
p:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn1132(m, aB)
	a = m.M
	e = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af
	Fn2365(m, s)
	a = m.M
	e = i
	goto a
q:
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1132(m, az)
	a = m.M
	e = 0
	goto a
l:
	N = Fn2364(m, l, v)
	a = m.M
	if N == 0 {
		goto q
	}
	b = N
	O = t
	goto m
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto r
	}
	am = Fn4137(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto p
	}
	S = n + 0
	if 2147483646 < uint32(S) {
		goto e
	}
	if uint32(S) < 3 {
		X = 0
		goto s
	}
	T = 0
	U = T
	f = T
t:
	o = 4
	p = d + o
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	q = b + f
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ap+f))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(q+o)))
	*(*int32)(unsafe.Add(a, uint32(ar+f+o))) = as
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	V = 8
	au = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(at+f+V))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 12
	aw = *(*int32)(unsafe.Add(a, uint32(q+W)))
	*(*int32)(unsafe.Add(a, uint32(av+f+W))) = aw
	A = U + o
	if c&-4 != A {
		U = A
		f = f + 16
		goto t
	}
	if c&3 == 0 {
		goto e
	}
	X = A
s:
	Y = w & 3
	r = X << 2
u:
	Z = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+r)))
	*(*int32)(unsafe.Add(a, uint32(ax+r))) = ay
	aa = Y + -1
	if aa != 0 {
		Y = aa
		r = r + Z
		goto u
	}
e:
	Fn2365(m, b)
	a = m.M
	e = d
	goto a
r:
	if c != 0 {
		goto v
	}
	y = 0
w:
	if !(uint32(y) < 4294967284) {
		an = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	z = y + 12
	g = Fn4698(m, al, z)
	a = m.M
	if g != 0 {
		goto x
	}
	ao = Fn4137(m)
	a = m.M
	d = 0
	goto b
v:
	y = c<<2 + -4
	goto w
x:
	if z == 0 {
		goto y
	}
	base.MemoryFill(m, g, int32(0), z)
y:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn317(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, H, h, l, I, J, am, K, L, N, O, an, i, ao, ap, u int32
	var aq, ar, as, P, Q, at, au, av, R, aw, v, ax, ay, az, j, S int32
	var aA, n, T, o, U, w, x, y, z, p, A, V, b, W, X, B int32
	var c, aB, Y, Z, aC, aD, aE, aa, aF, C, aG, aH, aI, k, ab, aJ int32
	var aK, aL, aM, D, aN, E, g, aO, d, ac, ad, ae, f, q, r, aP int32
	var s, aQ, aR, aS, aT, af, aU, aV, ag, aW, F, ah, ai, t, aj, aX int32
	var aY, ak, aZ, a0, a1, a2, e, al, a3 int32
	_, _, _, _, _, _ = ar, aM, aN, aO, a0, a2
	G = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H == 4000 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		e = i
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = Fn1132(m, aq)
	a = m.M
	e = i
a:
	al = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + -1
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto f
j:
	l = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = 8192
	if uint32(I+J) < uint32(l) {
		O = 0
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if am != 0 {
		L = 1
		N = I
		goto m
	}
	Fn3722(m, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h+788)))
	L = base.B2i32(uint32(l) <= uint32(K+J))
	N = K
m:
	O = L & base.B2i32(uint32(N+-16384) <= uint32(l))
l:
	m.G0 = l
	if O == 0 {
		goto f
	}
	goto e
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = i
		goto a
	}
	P = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	if Q == 4000 {
		goto n
	}
	at = Fn4805(m)
	a = m.M
	au = Fn3721(m, at, 1)
	a = m.M
	if au == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		j = 0
		goto b
	}
	R = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	v = Fn191(m, l0)
	a = m.M
	if v == 0 {
		goto g
	}
	ax = Fn70(m, l0, 22)
	a = m.M
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay == 0 {
		j = v
		goto b
	}
	az = Fn4117(m)
	a = m.M
	if az == 0 {
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	j = 0
b:
	S = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + -1
	if j == 0 {
		goto q
	}
	n = 0
	T = 1
	o = u
	U = j
	w = n
	x = n
	y = n
	z = T
	p = n
	A = T
r:
	if p == A {
		goto s
	}
	b = o
	W = A
t:
	*(*int32)(unsafe.Add(a, uint32(b+x))) = U
	X = 8
	B = 1
	c = p + B
	aB = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + B
	if Z == 4000 {
		goto u
	}
	aC = Fn4805(m)
	a = m.M
	aD = Fn3721(m, aC, 1)
	a = m.M
	if aD == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		k = 0
		goto c
	}
	aa = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = Fn191(m, l0)
	a = m.M
	if C == 0 {
		goto h
	}
	aG = Fn70(m, l0, 22)
	a = m.M
	if aG == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH == 0 {
		k = C
		goto c
	}
	aI = Fn4117(m)
	a = m.M
	if aI == 0 {
		k = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
w:
	k = 0
c:
	ab = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + -1
	if k != 0 {
		o = b
		U = k
		w = w + 2
		x = x + 4
		y = y + X
		z = z + B
		p = c
		A = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	if c == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		goto y
	}
x:
	Fn2365(m, b)
	a = m.M
	e = i
	goto a
z:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = Fn1132(m, a1)
	a = m.M
	e = d
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ap
	Fn2365(m, u)
	a = m.M
	e = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(R))) = aw
	goto p
A:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = Fn1132(m, aZ)
	a = m.M
	e = 0
	goto a
s:
	V = Fn2364(m, o, y)
	a = m.M
	if V == 0 {
		goto A
	}
	b = V
	W = w
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF
	goto w
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto B
	}
	aM = Fn4137(m)
	a = m.M
	d = 0
d:
	if d == 0 {
		goto z
	}
	ac = p + 0
	if 2147483646 < uint32(ac) {
		goto i
	}
	if uint32(ac) < 3 {
		ah = 0
		goto C
	}
	ad = 0
	ae = ad
	f = ad
D:
	q = 4
	r = d + q
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aP+f))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(aR+f+q))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	af = 8
	aU = *(*int32)(unsafe.Add(a, uint32(s+af)))
	*(*int32)(unsafe.Add(a, uint32(aT+f+af))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = 12
	aW = *(*int32)(unsafe.Add(a, uint32(s+ag)))
	*(*int32)(unsafe.Add(a, uint32(aV+f+ag))) = aW
	F = ae + q
	if c&-4 != F {
		ae = F
		f = f + 16
		goto D
	}
	if c&3 == 0 {
		goto i
	}
	ah = F
C:
	ai = z & 3
	t = ah << 2
E:
	aj = 4
	aX = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(aX+t))) = aY
	ak = ai + -1
	if ak != 0 {
		ai = ak
		t = t + aj
		goto E
	}
i:
	Fn2365(m, b)
	a = m.M
	e = d
	goto a
B:
	if c != 0 {
		goto F
	}
	D = 0
G:
	if !(uint32(D) < 4294967284) {
		aN = Fn4137(m)
		a = m.M
		d = 0
		goto d
	}
	E = D + 12
	g = Fn4698(m, aL, E)
	a = m.M
	if g != 0 {
		goto H
	}
	aO = Fn4137(m)
	a = m.M
	d = 0
	goto d
F:
	D = c<<2 + -4
	goto G
H:
	if E == 0 {
		goto I
	}
	base.MemoryFill(m, g, int32(0), E)
I:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto d
}
func Fn339(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, j, l, P, Q, aA, R, S, T, U, aB, k, aC, aD, w int32
	var aE, aF, aG, V, W, aH, aI, n, aJ, X, x, Y, aK, aL, aM, Z int32
	var y, aN, aO, aP, aa, aQ, aR, aS, ab, z, aT, aU, b, ac, aV, o int32
	var ad, p, ae, A, B, C, D, q, E, af, d, ag, ah, F, e, aW int32
	var ai, aj, aX, aY, r, aZ, ak, G, al, a0, a1, a2, am, H, a3, a4 int32
	var a5, an, a6, a7, a8, ao, I, a9, ba, c, ap, bb, bc, bd, be, J int32
	var bf, K, i, bg, f, aq, ar, as, h, s, t, bh, u, bi, bj, bk int32
	var bl, at, bm, bn, au, bo, L, av, aw, v, ax, bp, bq, ay, br, bs int32
	var bt, bu, g, az, bv int32
	_, _, _, _, _, _ = aF, be, bf, bg, bs, bu
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn1132(m, aE)
	a = m.M
	g = k
c:
	az = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + -1
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto h
l:
	l = m.G0
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = 8192
	if uint32(P+Q) < uint32(l) {
		U = 0
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aA != 0 {
		S = 1
		T = P
		goto o
	}
	Fn3722(m, j)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j+788)))
	S = base.B2i32(uint32(l) <= uint32(R+Q))
	T = R
o:
	U = S & base.B2i32(uint32(T+-16384) <= uint32(l))
n:
	m.G0 = l
	if U == 0 {
		goto h
	}
	goto g
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto c
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto p
	}
	aH = Fn4805(m)
	a = m.M
	aI = Fn3721(m, aH, 1)
	a = m.M
	if aI == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	n = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		b = n
		goto a
	}
	X = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = Fn372(m, l0)
	a = m.M
	if Y == 0 {
		goto i
	}
	aK = Fn374(m, l0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = n
a:
	ac = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV + -1
	if b == 0 {
		goto s
	}
	o = 0
	ad = 1
	p = w
	ae = b
	A = o
	B = o
	C = o
	D = ad
	q = o
	E = ad
t:
	if q == E {
		goto u
	}
	d = p
	ag = E
v:
	*(*int32)(unsafe.Add(a, uint32(d+B))) = ae
	ah = 8
	F = 1
	e = q + F
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + F
	if aj == 4000 {
		goto w
	}
	aX = Fn4805(m)
	a = m.M
	aY = Fn3721(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto x
	}
w:
	Fn95(m, l0)
	a = m.M
x:
	r = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		c = r
		goto b
	}
	ak = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn372(m, l0)
	a = m.M
	if al == 0 {
		goto j
	}
	a0 = Fn374(m, l0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c = r
b:
	ap = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + -1
	if c != 0 {
		p = d
		ae = c
		A = A + 2
		B = B + 4
		C = C + ah
		D = D + F
		q = e
		E = ag
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if e == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		goto A
	}
z:
	Fn2365(m, d)
	a = m.M
	g = k
	goto c
B:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn1132(m, bt)
	a = m.M
	g = f
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	Fn2365(m, w)
	a = m.M
	g = k
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = n
		goto a
	}
	aa = Fn372(m, l0)
	a = m.M
	if aa == 0 {
		goto d
	}
	aQ = Fn374(m, l0)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		goto d
	}
	aS = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aS == 0 {
		goto d
	}
	ab = 0
	z = Fn117(m, l0, aa, aQ, ab)
	a = m.M
	if z == ab {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = z
		goto a
	}
C:
	aU = Fn4117(m)
	a = m.M
	if aU == 0 {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
r:
	aM = Fn70(m, l0, 12)
	a = m.M
	if aM == 0 {
		goto i
	}
	Z = 0
	y = Fn117(m, l0, Y, aK, Z)
	a = m.M
	if y == Z {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = y
		goto a
	}
D:
	aO = Fn4117(m)
	a = m.M
	if aO == 0 {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = n
	goto a
E:
	Fn2365(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn1132(m, br)
	a = m.M
	g = 0
	goto c
u:
	af = Fn2364(m, p, C)
	a = m.M
	if af == 0 {
		goto E
	}
	d = af
	ag = A
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		c = r
		goto b
	}
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	a6 = Fn374(m, l0)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto e
	}
	a8 = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if a8 == 0 {
		goto e
	}
	ao = 0
	I = Fn117(m, l0, an, a6, ao)
	a = m.M
	if I == ao {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		c = I
		goto b
	}
F:
	ba = Fn4117(m)
	a = m.M
	if ba == 0 {
		c = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
y:
	a2 = Fn70(m, l0, 12)
	a = m.M
	if a2 == 0 {
		goto j
	}
	am = 0
	H = Fn117(m, l0, al, a0, am)
	a = m.M
	if H == am {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		c = H
		goto b
	}
G:
	a4 = Fn4117(m)
	a = m.M
	if a4 == 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c = r
	goto b
A:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto H
	}
	be = Fn4137(m)
	a = m.M
	f = 0
f:
	if f == 0 {
		goto B
	}
	aq = q + 0
	if 2147483646 < uint32(aq) {
		goto k
	}
	if uint32(aq) < 3 {
		av = 0
		goto I
	}
	ar = 0
	as = ar
	h = ar
J:
	s = 4
	t = f + s
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	u = d + h
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bh+h))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+s)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+s))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	at = 8
	bm = *(*int32)(unsafe.Add(a, uint32(u+at)))
	*(*int32)(unsafe.Add(a, uint32(bl+h+at))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	au = 12
	bo = *(*int32)(unsafe.Add(a, uint32(u+au)))
	*(*int32)(unsafe.Add(a, uint32(bn+h+au))) = bo
	L = as + s
	if e&-4 != L {
		as = L
		h = h + 16
		goto J
	}
	if e&3 == 0 {
		goto k
	}
	av = L
I:
	aw = D & 3
	v = av << 2
K:
	ax = 4
	bp = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(bp+v))) = bq
	ay = aw + -1
	if ay != 0 {
		aw = ay
		v = v + ax
		goto K
	}
k:
	Fn2365(m, d)
	a = m.M
	g = f
	goto c
H:
	if e != 0 {
		goto L
	}
	J = 0
M:
	if !(uint32(J) < 4294967284) {
		bf = Fn4137(m)
		a = m.M
		f = 0
		goto f
	}
	K = J + 12
	i = Fn4698(m, bd, K)
	a = m.M
	if i != 0 {
		goto N
	}
	bg = Fn4137(m)
	a = m.M
	f = 0
	goto f
L:
	J = e<<2 + -4
	goto M
N:
	if K == 0 {
		goto O
	}
	base.MemoryFill(m, i, int32(0), K)
O:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i
	goto f
}
func Fn343(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, j, l, K, L, aq, N, O, P, Q, ar, k, as, at, u int32
	var au, av, aw, R, S, ax, ay, az, T, U, v, aA, aB, aC, aD, w int32
	var aE, aF, aG, g, V, aH, n, W, o, X, x, y, z, A, p, B int32
	var Y, b, Z, aa, C, c, aI, ab, ac, aJ, aK, aL, ad, ae, D, aM int32
	var aN, aO, aP, E, aQ, aR, aS, h, af, aT, aU, aV, aW, F, aX, G int32
	var i, aY, d, ag, ah, ai, f, q, r, aZ, s, a0, a1, a2, a3, aj int32
	var a4, a5, ak, a6, H, al, am, t, an, a7, a8, ao, a9, ba, bb, bc int32
	var e, ap, bd int32
	_, _, _, _, _, _ = av, aW, aX, aY, ba, bc
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1132(m, au)
	a = m.M
	e = k
a:
	ap = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + -1
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ar, 16915269)
	a = m.M
	goto h
n:
	l = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(j+788)))
	L = 8192
	if uint32(K+L) < uint32(l) {
		Q = 0
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aq != 0 {
		O = 1
		P = K
		goto q
	}
	Fn3722(m, j)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = base.B2i32(uint32(l) <= uint32(N+L))
	P = N
q:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(l))
p:
	m.G0 = l
	if Q == 0 {
		goto h
	}
	goto g
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		e = k
		goto a
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S == 4000 {
		goto r
	}
	ax = Fn4805(m)
	a = m.M
	ay = Fn3721(m, ax, 1)
	a = m.M
	if ay == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		goto b
	}
	T = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	v = Fn372(m, l0)
	a = m.M
	if v == 0 {
		goto i
	}
	aA = Fn70(m, l0, 12)
	a = m.M
	if aA == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB == 0 {
		g = v
		goto c
	}
	aC = Fn4117(m)
	a = m.M
	if aC == 0 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	g = 0
c:
	V = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + -1
	if g == 0 {
		goto t
	}
	n = 0
	W = 1
	o = u
	X = g
	x = n
	y = n
	z = n
	A = W
	p = n
	B = W
u:
	if p == B {
		goto v
	}
	b = o
	Z = B
w:
	*(*int32)(unsafe.Add(a, uint32(b+y))) = X
	aa = 8
	C = 1
	c = p + C
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + C
	if ac == 4000 {
		goto x
	}
	aJ = Fn4805(m)
	a = m.M
	aK = Fn3721(m, aJ, 1)
	a = m.M
	if aK == 0 {
		goto y
	}
x:
	Fn95(m, l0)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		goto d
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = Fn372(m, l0)
	a = m.M
	if D == 0 {
		goto j
	}
	aM = Fn70(m, l0, 12)
	a = m.M
	if aM == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		h = D
		goto e
	}
	aO = Fn4117(m)
	a = m.M
	if aO == 0 {
		h = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	h = 0
e:
	af = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + -1
	if h != 0 {
		o = b
		X = h
		x = x + 2
		y = y + 4
		z = z + aa
		A = A + C
		p = c
		B = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI
	if c == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		goto A
	}
z:
	Fn2365(m, b)
	a = m.M
	e = k
	goto a
B:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = Fn1132(m, bb)
	a = m.M
	e = d
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at
	Fn2365(m, u)
	a = m.M
	e = k
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto b
	}
	w = Fn372(m, l0)
	a = m.M
	if w == 0 {
		goto k
	}
	aE = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aE == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF == 0 {
		g = w
		goto c
	}
	aG = Fn4117(m)
	a = m.M
	if aG == 0 {
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	goto b
C:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = Fn1132(m, a9)
	a = m.M
	e = 0
	goto a
v:
	Y = Fn2364(m, o, z)
	a = m.M
	if Y == 0 {
		goto C
	}
	b = Y
	Z = x
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto d
	}
	E = Fn372(m, l0)
	a = m.M
	if E == 0 {
		goto l
	}
	aQ = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aQ == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		h = E
		goto e
	}
	aS = Fn4117(m)
	a = m.M
	if aS == 0 {
		h = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto d
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto D
	}
	aW = Fn4137(m)
	a = m.M
	d = 0
f:
	if d == 0 {
		goto B
	}
	ag = p + 0
	if 2147483646 < uint32(ag) {
		goto m
	}
	if uint32(ag) < 3 {
		al = 0
		goto E
	}
	ah = 0
	ai = ah
	f = ah
F:
	q = 4
	r = d + q
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aZ+f))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(a1+f+q))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(s+aj)))
	*(*int32)(unsafe.Add(a, uint32(a3+f+aj))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(s+ak)))
	*(*int32)(unsafe.Add(a, uint32(a5+f+ak))) = a6
	H = ai + q
	if c&-4 != H {
		ai = H
		f = f + 16
		goto F
	}
	if c&3 == 0 {
		goto m
	}
	al = H
E:
	am = A & 3
	t = al << 2
G:
	an = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(d+an)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(a7+t))) = a8
	ao = am + -1
	if ao != 0 {
		am = ao
		t = t + an
		goto G
	}
m:
	Fn2365(m, b)
	a = m.M
	e = d
	goto a
D:
	if c != 0 {
		goto H
	}
	F = 0
I:
	if !(uint32(F) < 4294967284) {
		aX = Fn4137(m)
		a = m.M
		d = 0
		goto f
	}
	G = F + 12
	i = Fn4698(m, aV, G)
	a = m.M
	if i != 0 {
		goto J
	}
	aY = Fn4137(m)
	a = m.M
	d = 0
	goto f
H:
	F = c<<2 + -4
	goto I
J:
	if G == 0 {
		goto K
	}
	base.MemoryFill(m, i, int32(0), G)
K:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	d = i
	goto f
}
func Fn344(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aE, P, Q, R, S, aF, k, aG, aH, u int32
	var aI, aJ, aK, T, U, aL, aM, v, aN, V, W, X, Y, aO, Z, w int32
	var aP, aQ, aR, aa, ab, aS, ac, x, aT, aU, b, ad, aV, n, ae, o int32
	var af, y, z, A, B, p, C, ag, d, ah, ai, D, e, aW, aj, ak int32
	var aX, aY, E, aZ, al, am, an, ao, a0, ap, F, a1, a2, a3, aq, ar int32
	var a4, as, G, a5, a6, c, at, a7, a8, a9, ba, H, bb, I, i, bc int32
	var f, au, av, aw, h, q, r, bd, s, be, bf, bg, bh, ax, bi, bj int32
	var ay, bk, J, az, aA, t, aB, bl, bm, aC, bn, bo, bp, bq, g, aD int32
	var br int32
	_, _, _, _, _, _ = aJ, ba, bb, bc, bo, bq
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = Fn1132(m, aI)
	a = m.M
	g = k
c:
	aD = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = br + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aF, 16915269)
	a = m.M
	goto j
l:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aE != 0 {
		Q = 1
		R = N
		goto o
	}
	Fn3722(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
o:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
n:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		g = k
		goto c
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto p
	}
	aL = Fn4805(m)
	a = m.M
	aM = Fn3721(m, aL, 1)
	a = m.M
	if aM == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	v = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		b = v
		goto a
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn372(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	Y = Fn374(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	aO = Fn70(m, l0, 12)
	a = m.M
	if aO == 0 {
		goto d
	}
	Z = 0
	w = Fn117(m, l0, X, Y, Z)
	a = m.M
	if w == Z {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		b = w
		goto a
	}
r:
	aQ = Fn4117(m)
	a = m.M
	if aQ == 0 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ad = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + -1
	if b == 0 {
		goto s
	}
	n = 0
	ae = 1
	o = u
	af = b
	y = n
	z = n
	A = n
	B = ae
	p = n
	C = ae
t:
	if p == C {
		goto u
	}
	d = o
	ah = C
v:
	*(*int32)(unsafe.Add(a, uint32(d+z))) = af
	ai = 8
	D = 1
	e = p + D
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + D
	if ak == 4000 {
		goto w
	}
	aX = Fn4805(m)
	a = m.M
	aY = Fn3721(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto x
	}
w:
	Fn95(m, l0)
	a = m.M
x:
	E = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		c = E
		goto b
	}
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a0 = Fn70(m, l0, 12)
	a = m.M
	if a0 == 0 {
		goto e
	}
	ap = 0
	F = Fn117(m, l0, an, ao, ap)
	a = m.M
	if F == ap {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		c = F
		goto b
	}
y:
	a2 = Fn4117(m)
	a = m.M
	if a2 == 0 {
		c = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	at = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + -1
	if c != 0 {
		o = d
		af = c
		y = y + 2
		z = z + 4
		A = A + ai
		B = B + D
		p = e
		C = ah
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if e == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto A
	}
z:
	Fn2365(m, d)
	a = m.M
	g = k
	goto c
B:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn1132(m, bp)
	a = m.M
	g = f
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aH
	Fn2365(m, u)
	a = m.M
	g = k
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		b = v
		goto a
	}
	aa = Fn372(m, l0)
	a = m.M
	if aa == 0 {
		goto f
	}
	ab = Fn374(m, l0)
	a = m.M
	if ab == 0 {
		goto f
	}
	aS = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aS == 0 {
		goto f
	}
	ac = 0
	x = Fn117(m, l0, aa, ab, ac)
	a = m.M
	if x == ac {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = x
		goto a
	}
C:
	aU = Fn4117(m)
	a = m.M
	if aU == 0 {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	b = v
	goto a
D:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = Fn1132(m, bn)
	a = m.M
	g = 0
	goto c
u:
	ag = Fn2364(m, o, A)
	a = m.M
	if ag == 0 {
		goto D
	}
	d = ag
	ah = y
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		c = E
		goto b
	}
	aq = Fn372(m, l0)
	a = m.M
	if aq == 0 {
		goto g
	}
	ar = Fn374(m, l0)
	a = m.M
	if ar == 0 {
		goto g
	}
	a4 = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if a4 == 0 {
		goto g
	}
	as = 0
	G = Fn117(m, l0, aq, ar, as)
	a = m.M
	if G == as {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		c = G
		goto b
	}
E:
	a6 = Fn4117(m)
	a = m.M
	if a6 == 0 {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	c = E
	goto b
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto F
	}
	ba = Fn4137(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto B
	}
	au = p + 0
	if 2147483646 < uint32(au) {
		goto k
	}
	if uint32(au) < 3 {
		az = 0
		goto G
	}
	av = 0
	aw = av
	h = av
H:
	q = 4
	r = f + q
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	s = d + h
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bd+h))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bf+h+q))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = 8
	bi = *(*int32)(unsafe.Add(a, uint32(s+ax)))
	*(*int32)(unsafe.Add(a, uint32(bh+h+ax))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = 12
	bk = *(*int32)(unsafe.Add(a, uint32(s+ay)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+ay))) = bk
	J = aw + q
	if e&-4 != J {
		aw = J
		h = h + 16
		goto H
	}
	if e&3 == 0 {
		goto k
	}
	az = J
G:
	aA = B & 3
	t = az << 2
I:
	aB = 4
	bl = *(*int32)(unsafe.Add(a, uint32(f+aB)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+t))) = bm
	aC = aA + -1
	if aC != 0 {
		aA = aC
		t = t + aB
		goto I
	}
k:
	Fn2365(m, d)
	a = m.M
	g = f
	goto c
F:
	if e != 0 {
		goto J
	}
	H = 0
K:
	if !(uint32(H) < 4294967284) {
		bb = Fn4137(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn4698(m, a9, I)
	a = m.M
	if i != 0 {
		goto L
	}
	bc = Fn4137(m)
	a = m.M
	f = 0
	goto h
J:
	H = e<<2 + -4
	goto K
L:
	if I == 0 {
		goto M
	}
	base.MemoryFill(m, i, int32(0), I)
M:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i
	goto h
}
func Fn362(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, j, G, H, aq, I, J, K, L, ar, i, as, at, u int32
	var au, av, aw, N, O, ax, ay, az, P, Q, R, aA, S, k, T, aB int32
	var l, U, n, V, v, w, x, y, o, z, W, b, X, Y, A, c int32
	var aC, Z, aa, aD, aE, aF, ab, ac, ad, aG, ae, p, af, aH, aI, aJ int32
	var aK, B, aL, C, g, aM, d, ag, ah, ai, f, q, r, aN, s, aO int32
	var aP, aQ, aR, aj, aS, aT, ak, aU, D, al, am, t, an, aV, aW, ao int32
	var aX, aY, aZ, a0, e, ap, a1 int32
	_, _, _, _, _, _ = av, aK, aL, aM, aY, a0
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1132(m, au)
	a = m.M
	e = i
a:
	ap = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ar, 16915269)
	a = m.M
	goto d
j:
	j = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(j) {
		L = 0
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aq != 0 {
		J = 1
		K = G
		goto m
	}
	Fn3722(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(j) <= uint32(I+H))
	K = I
m:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(j))
l:
	m.G0 = j
	if L == 0 {
		goto d
	}
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		e = i
		goto a
	}
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto n
	}
	ax = Fn4805(m)
	a = m.M
	ay = Fn3721(m, ax, 1)
	a = m.M
	if ay == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		goto e
	}
	P = l0 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn70(m, l0, 23)
	a = m.M
	if R != 0 {
		k = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	S = Fn70(m, l0, 52)
	a = m.M
	if S != 0 {
		k = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
e:
	k = 0
f:
	T = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + -1
	if k == 0 {
		goto p
	}
	l = 0
	U = 1
	n = u
	V = k
	v = l
	w = l
	x = l
	y = U
	o = l
	z = U
q:
	if o == z {
		goto r
	}
	b = n
	X = z
s:
	*(*int32)(unsafe.Add(a, uint32(b+w))) = V
	Y = 8
	A = 1
	c = o + A
	aC = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + A
	if aa == 4000 {
		goto t
	}
	aD = Fn4805(m)
	a = m.M
	aE = Fn3721(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto g
	}
	ab = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn70(m, l0, 23)
	a = m.M
	if ad != 0 {
		p = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto g
	}
	ae = Fn70(m, l0, 52)
	a = m.M
	if ae != 0 {
		p = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
g:
	p = 0
h:
	af = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + -1
	if p != 0 {
		n = b
		V = p
		v = v + 2
		w = w + 4
		x = x + Y
		y = y + A
		o = c
		z = X
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	if c == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto w
	}
v:
	Fn2365(m, b)
	a = m.M
	e = i
	goto a
x:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = Fn1132(m, aZ)
	a = m.M
	e = d
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at
	Fn2365(m, u)
	a = m.M
	e = i
	goto a
y:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = Fn1132(m, aX)
	a = m.M
	e = 0
	goto a
r:
	W = Fn2364(m, n, x)
	a = m.M
	if W == 0 {
		goto y
	}
	b = W
	X = v
	goto s
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto z
	}
	aK = Fn4137(m)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto x
	}
	ag = o + 0
	if 2147483646 < uint32(ag) {
		goto i
	}
	if uint32(ag) < 3 {
		al = 0
		goto A
	}
	ah = 0
	ai = ah
	f = ah
B:
	q = 4
	r = d + q
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + f
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(aN+f))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(aP+f+q))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = 8
	aS = *(*int32)(unsafe.Add(a, uint32(s+aj)))
	*(*int32)(unsafe.Add(a, uint32(aR+f+aj))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = 12
	aU = *(*int32)(unsafe.Add(a, uint32(s+ak)))
	*(*int32)(unsafe.Add(a, uint32(aT+f+ak))) = aU
	D = ai + q
	if c&-4 != D {
		ai = D
		f = f + 16
		goto B
	}
	if c&3 == 0 {
		goto i
	}
	al = D
A:
	am = y & 3
	t = al << 2
C:
	an = 4
	aV = *(*int32)(unsafe.Add(a, uint32(d+an)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+t)))
	*(*int32)(unsafe.Add(a, uint32(aV+t))) = aW
	ao = am + -1
	if ao != 0 {
		am = ao
		t = t + an
		goto C
	}
i:
	Fn2365(m, b)
	a = m.M
	e = d
	goto a
z:
	if c != 0 {
		goto D
	}
	B = 0
E:
	if !(uint32(B) < 4294967284) {
		aL = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	C = B + 12
	g = Fn4698(m, aJ, C)
	a = m.M
	if g != 0 {
		goto F
	}
	aM = Fn4137(m)
	a = m.M
	d = 0
	goto b
D:
	B = c<<2 + -4
	goto E
F:
	if C == 0 {
		goto G
	}
	base.MemoryFill(m, g, int32(0), C)
G:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto b
}
func Fn385(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aw, P, Q, R, S, ax, k, ay, az, u int32
	var aA, aB, aC, T, U, aD, aE, V, aF, W, v, X, aG, aH, aI, w int32
	var aJ, aK, aL, Y, aM, aN, aO, x, aP, aQ, b, Z, aR, n, aa, o int32
	var ab, y, z, A, B, p, C, ac, c, ad, ae, D, d, aS, af, ag int32
	var aT, aU, ah, aV, ai, E, aj, aW, aX, aY, F, aZ, a0, a1, ak, a2 int32
	var a3, a4, G, a5, a6, e, al, a7, a8, a9, ba, H, bb, I, i, bc int32
	var f, am, an, ao, h, q, r, bd, s, be, bf, bg, bh, ap, bi, bj int32
	var aq, bk, J, ar, as, t, at, bl, bm, au, bn, bo, bp, bq, g, av int32
	var br int32
	_, _, _, _, _, _ = aB, ba, bb, bc, bo, bq
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay != 0 {
		g = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = Fn1132(m, aA)
	a = m.M
	g = k
a:
	av = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = br + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ax, 16915269)
	a = m.M
	goto j
n:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aw != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn3722(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
p:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto r
	}
	aD = Fn4805(m)
	a = m.M
	aE = Fn3721(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	V = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto k
	}
	aG = Fn70(m, l0, 12)
	a = m.M
	if aG == 0 {
		goto k
	}
	aH = Fn70(m, l0, 57)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
d:
	b = 0
b:
	Z = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + -1
	if b == 0 {
		goto u
	}
	n = 0
	aa = 1
	o = u
	ab = b
	y = n
	z = n
	A = n
	B = aa
	p = n
	C = aa
v:
	if p == C {
		goto w
	}
	c = o
	ad = C
x:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ab
	ae = 8
	D = 1
	d = p + D
	aS = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + D
	if ag == 4000 {
		goto y
	}
	aT = Fn4805(m)
	a = m.M
	aU = Fn3721(m, aT, 1)
	a = m.M
	if aU == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	ah = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		e = ah
		goto c
	}
	ai = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn395(m, l0)
	a = m.M
	if aj == 0 {
		goto l
	}
	aW = Fn70(m, l0, 12)
	a = m.M
	if aW == 0 {
		goto l
	}
	aX = Fn70(m, l0, 57)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
e:
	e = 0
c:
	al = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + -1
	if e != 0 {
		o = c
		ab = e
		y = y + 2
		z = z + 4
		A = A + ae
		B = B + D
		p = d
		C = ad
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS
	if d == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto C
	}
B:
	Fn2365(m, c)
	a = m.M
	g = k
	goto a
D:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn1132(m, bp)
	a = m.M
	g = f
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az
	Fn2365(m, u)
	a = m.M
	g = k
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		b = V
		goto b
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto f
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto f
	}
	aO = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aO == 0 {
		goto f
	}
	x = Fn118(m, l0, Y, aM)
	a = m.M
	if x == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		b = x
		goto b
	}
E:
	aQ = Fn4117(m)
	a = m.M
	if aQ == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
t:
	w = Fn118(m, l0, X, aH)
	a = m.M
	if w == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		b = w
		goto b
	}
F:
	aK = Fn4117(m)
	a = m.M
	if aK == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto d
G:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = Fn1132(m, bn)
	a = m.M
	g = 0
	goto a
w:
	ac = Fn2364(m, o, A)
	a = m.M
	if ac == 0 {
		goto G
	}
	c = ac
	ad = y
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		e = ah
		goto c
	}
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto g
	}
	a2 = Fn70(m, l0, 57)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto g
	}
	a4 = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if a4 == 0 {
		goto g
	}
	G = Fn118(m, l0, ak, a2)
	a = m.M
	if G == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		e = G
		goto c
	}
H:
	a6 = Fn4117(m)
	a = m.M
	if a6 == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
A:
	F = Fn118(m, l0, aj, aX)
	a = m.M
	if F == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == 0 {
		e = F
		goto c
	}
I:
	a0 = Fn4117(m)
	a = m.M
	if a0 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto e
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	ba = Fn4137(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto D
	}
	am = p + 0
	if 2147483646 < uint32(am) {
		goto m
	}
	if uint32(am) < 3 {
		ar = 0
		goto K
	}
	an = 0
	ao = an
	h = an
L:
	q = 4
	r = f + q
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bd+h))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bf+h+q))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = 8
	bi = *(*int32)(unsafe.Add(a, uint32(s+ap)))
	*(*int32)(unsafe.Add(a, uint32(bh+h+ap))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = 12
	bk = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+aq))) = bk
	J = ao + q
	if d&-4 != J {
		ao = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto m
	}
	ar = J
K:
	as = B & 3
	t = ar << 2
M:
	at = 4
	bl = *(*int32)(unsafe.Add(a, uint32(f+at)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+t))) = bm
	au = as + -1
	if au != 0 {
		as = au
		t = t + at
		goto M
	}
m:
	Fn2365(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bb = Fn4137(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn4698(m, a9, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bc = Fn4137(m)
	a = m.M
	f = 0
	goto h
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto h
}
func Fn387(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, ay, P, Q, R, S, az, k, aA, aB, u int32
	var aC, aD, aE, T, U, aF, aG, V, aH, W, v, X, aI, aJ, aK, aL int32
	var aM, w, aN, aO, aP, Y, aQ, Z, aR, aS, aT, aU, x, aV, aW, b int32
	var aa, aX, n, ab, o, ac, y, z, A, B, p, C, ad, c, ae, af int32
	var D, d, aY, ag, ah, aZ, a0, ai, a1, aj, E, ak, a2, a3, a4, a5 int32
	var a6, F, a7, a8, a9, al, ba, am, bb, bc, bd, be, G, bf, bg, e int32
	var an, bh, bi, bj, bk, H, bl, I, i, bm, f, ao, ap, aq, h, q int32
	var r, bn, s, bo, bp, bq, br, ar, bs, bt, as, bu, J, at, au, t int32
	var av, bv, bw, aw, bx, by, bz, bA, g, ax, bB int32
	_, _, _, _, _, _ = aD, bk, bl, bm, by, bA
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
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
j:
	k = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		g = k
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = Fn1132(m, aC)
	a = m.M
	g = k
a:
	ax = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB + -1
	return g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, az, 16915269)
	a = m.M
	goto j
p:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if ay != 0 {
		Q = 1
		R = N
		goto s
	}
	Fn3722(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
s:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
r:
	m.G0 = l
	if S == 0 {
		goto j
	}
	goto i
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto t
	}
	aF = Fn4805(m)
	a = m.M
	aG = Fn3721(m, aF, 1)
	a = m.M
	if aG == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	V = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto k
	}
	aI = Fn374(m, l0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		goto l
	}
	aK = Fn70(m, l0, 12)
	a = m.M
	if aK == 0 {
		goto k
	}
	aL = Fn70(m, l0, 57)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto l
	}
	w = Fn117(m, l0, X, aI, aL)
	a = m.M
	if w == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = w
		goto b
	}
v:
	aO = Fn4117(m)
	a = m.M
	if aO == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
b:
	aa = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + -1
	if b == 0 {
		goto w
	}
	n = 0
	ab = 1
	o = u
	ac = b
	y = n
	z = n
	A = n
	B = ab
	p = n
	C = ab
x:
	if p == C {
		goto y
	}
	c = o
	ae = C
z:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ac
	af = 8
	D = 1
	d = p + D
	aY = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + D
	if ah == 4000 {
		goto A
	}
	aZ = Fn4805(m)
	a = m.M
	a0 = Fn3721(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		e = ai
		goto c
	}
	aj = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto m
	}
	a2 = Fn374(m, l0)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto n
	}
	a4 = Fn70(m, l0, 12)
	a = m.M
	if a4 == 0 {
		goto m
	}
	a5 = Fn70(m, l0, 57)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		goto n
	}
	F = Fn117(m, l0, ak, a2, a5)
	a = m.M
	if F == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		e = F
		goto c
	}
C:
	a8 = Fn4117(m)
	a = m.M
	if a8 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	e = 0
c:
	an = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + -1
	if e != 0 {
		o = c
		ac = e
		y = y + 2
		z = z + 4
		A = A + af
		B = B + D
		p = d
		C = ae
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aY
	if d == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi == 0 {
		goto E
	}
D:
	Fn2365(m, c)
	a = m.M
	g = k
	goto a
F:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = Fn1132(m, bz)
	a = m.M
	g = f
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	Fn2365(m, u)
	a = m.M
	g = k
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = V
		goto b
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	aQ = Fn374(m, l0)
	a = m.M
	Z = l0 + 60
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR != 0 {
		goto d
	}
	aS = Fn70(m, l0, 57)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aT != 0 {
		goto d
	}
	aU = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aU == 0 {
		goto d
	}
	x = Fn117(m, l0, Y, aQ, aS)
	a = m.M
	if x == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV == 0 {
		b = x
		goto b
	}
G:
	aW = Fn4117(m)
	a = m.M
	if aW == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
H:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	by = Fn1132(m, bx)
	a = m.M
	g = 0
	goto a
y:
	ad = Fn2364(m, o, A)
	a = m.M
	if ad == 0 {
		goto H
	}
	c = ad
	ae = y
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		e = ai
		goto c
	}
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto e
	}
	ba = Fn374(m, l0)
	a = m.M
	am = l0 + 60
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if bb != 0 {
		goto e
	}
	bc = Fn70(m, l0, 57)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd != 0 {
		goto e
	}
	be = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if be == 0 {
		goto e
	}
	G = Fn117(m, l0, al, ba, bc)
	a = m.M
	if G == 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		e = G
		goto c
	}
I:
	bg = Fn4117(m)
	a = m.M
	if bg == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto g
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	bk = Fn4137(m)
	a = m.M
	f = 0
h:
	if f == 0 {
		goto F
	}
	ao = p + 0
	if 2147483646 < uint32(ao) {
		goto o
	}
	if uint32(ao) < 3 {
		at = 0
		goto K
	}
	ap = 0
	aq = ap
	h = ap
L:
	q = 4
	r = f + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+h))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+h+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+ar)))
	*(*int32)(unsafe.Add(a, uint32(br+h+ar))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	as = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+as)))
	*(*int32)(unsafe.Add(a, uint32(bt+h+as))) = bu
	J = aq + q
	if d&-4 != J {
		aq = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto o
	}
	at = J
K:
	au = B & 3
	t = at << 2
M:
	av = 4
	bv = *(*int32)(unsafe.Add(a, uint32(f+av)))
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aw = au + -1
	if aw != 0 {
		au = aw
		t = t + av
		goto M
	}
o:
	Fn2365(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bl = Fn4137(m)
		a = m.M
		f = 0
		goto h
	}
	I = H + 12
	i = Fn4698(m, bj, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bm = Fn4137(m)
	a = m.M
	f = 0
	goto h
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto h
}
func Fn390(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, j, l, N, O, aA, P, Q, R, S, aB, k, aC, aD, u int32
	var aE, aF, aG, T, U, aH, aI, V, aJ, W, v, X, Y, aK, aL, aM int32
	var w, aN, aO, aP, Z, aa, aQ, aR, aS, x, aT, aU, b, ab, aV, n int32
	var ac, o, ad, y, z, A, B, p, C, ae, c, af, ag, D, d, aW int32
	var ah, ai, aX, aY, aj, aZ, ak, E, al, am, a0, a1, a2, F, a3, a4 int32
	var a5, an, ao, a6, a7, a8, G, a9, ba, e, ap, bb, bc, bd, be, H int32
	var bf, I, i, bg, f, aq, ar, as, h, q, r, bh, s, bi, bj, bk int32
	var bl, at, bm, bn, au, bo, J, av, aw, t, ax, bp, bq, ay, br, bs int32
	var bt, bu, g, az, bv int32
	_, _, _, _, _, _ = aF, be, bf, bg, bs, bu
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		g = k
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn1132(m, aE)
	a = m.M
	g = k
a:
	az = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + -1
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto l
n:
	l = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = 8192
	if uint32(N+O) < uint32(l) {
		S = 0
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aA != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn3722(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Q = base.B2i32(uint32(l) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(l))
p:
	m.G0 = l
	if S == 0 {
		goto l
	}
	goto k
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		g = k
		goto a
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto r
	}
	aH = Fn4805(m)
	a = m.M
	aI = Fn3721(m, aH, 1)
	a = m.M
	if aI == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	V = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		b = V
		goto b
	}
	W = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto f
	}
	Y = Fn374(m, l0)
	a = m.M
	if Y == 0 {
		goto f
	}
	aK = Fn70(m, l0, 12)
	a = m.M
	if aK == 0 {
		goto f
	}
	aL = Fn70(m, l0, 57)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
g:
	b = 0
b:
	ab = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + -1
	if b == 0 {
		goto u
	}
	n = 0
	ac = 1
	o = u
	ad = b
	y = n
	z = n
	A = n
	B = ac
	p = n
	C = ac
v:
	if p == C {
		goto w
	}
	c = o
	af = C
x:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = ad
	ag = 8
	D = 1
	d = p + D
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + D
	if ai == 4000 {
		goto y
	}
	aX = Fn4805(m)
	a = m.M
	aY = Fn3721(m, aX, 1)
	a = m.M
	if aY == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	aj = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		e = aj
		goto c
	}
	ak = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto h
	}
	am = Fn374(m, l0)
	a = m.M
	if am == 0 {
		goto h
	}
	a0 = Fn70(m, l0, 12)
	a = m.M
	if a0 == 0 {
		goto h
	}
	a1 = Fn70(m, l0, 57)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
i:
	e = 0
c:
	ap = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + -1
	if e != 0 {
		o = c
		ad = e
		y = y + 2
		z = z + 4
		A = A + ag
		B = B + D
		p = d
		C = af
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aW
	if d == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		goto C
	}
B:
	Fn2365(m, c)
	a = m.M
	g = k
	goto a
D:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn1132(m, bt)
	a = m.M
	g = f
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	Fn2365(m, u)
	a = m.M
	g = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		b = V
		goto b
	}
	Z = Fn395(m, l0)
	a = m.M
	if Z == 0 {
		goto d
	}
	aa = Fn374(m, l0)
	a = m.M
	if aa == 0 {
		goto d
	}
	aQ = Fn70(m, l0, 57)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		goto d
	}
	aS = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aS == 0 {
		goto d
	}
	x = Fn117(m, l0, Z, aa, aQ)
	a = m.M
	if x == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		b = x
		goto b
	}
E:
	aU = Fn4117(m)
	a = m.M
	if aU == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
t:
	w = Fn117(m, l0, X, Y, aL)
	a = m.M
	if w == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		b = w
		goto b
	}
F:
	aO = Fn4117(m)
	a = m.M
	if aO == 0 {
		b = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto g
G:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn1132(m, br)
	a = m.M
	g = 0
	goto a
w:
	ae = Fn2364(m, o, A)
	a = m.M
	if ae == 0 {
		goto G
	}
	c = ae
	af = y
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		e = aj
		goto c
	}
	an = Fn395(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a6 = Fn70(m, l0, 57)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto e
	}
	a8 = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if a8 == 0 {
		goto e
	}
	G = Fn117(m, l0, an, ao, a6)
	a = m.M
	if G == 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		e = G
		goto c
	}
H:
	ba = Fn4117(m)
	a = m.M
	if ba == 0 {
		e = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
A:
	F = Fn117(m, l0, al, am, a1)
	a = m.M
	if F == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		e = F
		goto c
	}
I:
	a4 = Fn4117(m)
	a = m.M
	if a4 == 0 {
		e = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto i
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto J
	}
	be = Fn4137(m)
	a = m.M
	f = 0
j:
	if f == 0 {
		goto D
	}
	aq = p + 0
	if 2147483646 < uint32(aq) {
		goto m
	}
	if uint32(aq) < 3 {
		av = 0
		goto K
	}
	ar = 0
	as = ar
	h = ar
L:
	q = 4
	r = f + q
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + h
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bh+h))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bj+h+q))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	at = 8
	bm = *(*int32)(unsafe.Add(a, uint32(s+at)))
	*(*int32)(unsafe.Add(a, uint32(bl+h+at))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	au = 12
	bo = *(*int32)(unsafe.Add(a, uint32(s+au)))
	*(*int32)(unsafe.Add(a, uint32(bn+h+au))) = bo
	J = as + q
	if d&-4 != J {
		as = J
		h = h + 16
		goto L
	}
	if d&3 == 0 {
		goto m
	}
	av = J
K:
	aw = B & 3
	t = av << 2
M:
	ax = 4
	bp = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bp+t))) = bq
	ay = aw + -1
	if ay != 0 {
		aw = ay
		t = t + ax
		goto M
	}
m:
	Fn2365(m, c)
	a = m.M
	g = f
	goto a
J:
	if d != 0 {
		goto N
	}
	H = 0
O:
	if !(uint32(H) < 4294967284) {
		bf = Fn4137(m)
		a = m.M
		f = 0
		goto j
	}
	I = H + 12
	i = Fn4698(m, bd, I)
	a = m.M
	if i != 0 {
		goto P
	}
	bg = Fn4137(m)
	a = m.M
	f = 0
	goto j
N:
	H = d<<2 + -4
	goto O
P:
	if I == 0 {
		goto Q
	}
	base.MemoryFill(m, i, int32(0), I)
Q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	f = i
	goto j
}
func Fn503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, x, y, aw, z, ax, A, ay, B, C, D, az, aA, aB, E int32
	var F, G, k, H, I, c, J, aC, K, aD, L, N, aE, h, O, aF int32
	var aG, P, r, aH, j, i, aI, e, l, aJ, s, Q, aK, aL, aM, R int32
	var S, t, T, aN, aO, g, b, U, V, aP, W, X, Y, aQ, aR, aS int32
	var Z, aa, ab, n, ac, ad, ae, aT, af, aU, aV, aW, aX, ag, u, ah int32
	var aY, aZ, a0, o, a1, ai, aj, ak, al, a2, v, w, am, a3, p, an int32
	var ao, a4, ap, q, aq, ar, as, a5, at, a6, au, a7, a8, d int32
	_, _, _, _, _, _, _, _ = ay, aK, aL, aN, aO, aP, aX, a8
	av = m.G0
	f = av - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if y == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw != 0 {
		goto m
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if z == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto c
	}
m:
	A = Fn501(m, l0)
	a = m.M
	if -1 < A {
		d = A
		goto a
	}
	ay = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if D != 0 {
		goto n
	}
	az = Fn4118(m, 0, C)
	a = m.M
	E = az
o:
	if E == 0 {
		d = -1
		goto a
	}
	F = 0
	G = B + 88
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if k == F {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	c = Fn2628(m, l0, 20279616)
	a = m.M
	if c != 0 {
		goto p
	}
	J = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if K == J {
		L = J
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aD
q:
	if L != 0 {
		goto r
	}
	N = l1
s:
	d = N
a:
	m.G0 = f + 32
	return d
n:
	aA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aB = Fn4118(m, aA, C)
	a = m.M
	E = aB
	goto o
p:
	aE = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O+85))))
	if aF&8 == aE {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O+28)))
	P = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	if P != 0 {
		goto u
	}
t:
	r = 0
	aH = Fn850(m, h, c, r, r, r)
	a = m.M
	b = aH
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	if b != 0 {
		goto w
	}
	aP = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if Y != 0 {
		goto x
	}
	aQ = Fn4118(m, 0, X)
	a = m.M
	Z = aQ
y:
	if Z == 0 {
		goto d
	}
	aa = 0
	ab = W + 88
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if n == aa {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	d = l1
	goto a
r:
	N = -1
	goto s
u:
	j = 0
	i = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, j, j, j)
	a = m.M
	aI = m.G0
	e = aI - 64
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto z
	}
	if l == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aJ != 0 {
		g = 0
		goto b
	}
A:
	s = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == s {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aK = Fn4108(m, h, Q, 16878702, e+16)
	a = m.M
	g = s
b:
	m.G0 = e + 64
	b = g
	goto v
z:
	if l == 0 {
		g = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aM == 0 {
		g = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == t {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	aN = Fn4133(m, h, T, 16797469, e+48)
	a = m.M
	g = t
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aL = Fn4108(m, h, Q, 16878656, e)
	a = m.M
	g = s
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	aO = Fn4133(m, h, T, 16797426, e+32)
	a = m.M
	g = t
	goto b
d:
	d = -1
	goto a
w:
	if b != 20199428 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	if ae <= 1073741823 {
		goto E
	}
	d = l1
	goto a
x:
	aR = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aS = Fn4118(m, aR, X)
	a = m.M
	Z = aS
	goto y
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if aV&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = Fn4103(m, aW, 16973112, f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto d
	}
	u = -1
	ah = ag + u
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		d = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = u
	goto a
E:
	aT = 0
	af = ae + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = af
	if af != aT {
		d = l1
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
	d = l1
	goto a
F:
	if b != 0 {
		goto G
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	ap = -1
H:
	q = ap
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if -1 < q {
		d = q
		goto a
	}
	as = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if at == as {
		au = as
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = a6
I:
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = Fn4103(m, a7, 16791144, f+16)
	a = m.M
	goto d
G:
	aY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, a0, 16951298)
		a = m.M
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(o)) {
		a1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
		q = a1 * (1 - o&3)
		goto j
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = o & ai
	al = aj<<2 + b
	a2 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	v = a2
	w = al + 4
	am = aj + -1
J:
	if 3 < uint32(v) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	p = a3 | v<<30
	an = am + -1
	if 0 < an {
		v = p
		w = w + -4
		am = an
		goto J
	}
	if p < 0 {
		goto K
	}
	q = p * (1 - ak)
	goto j
e:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a4, 16803312)
	a = m.M
	goto i
K:
	if uint32(ak) < 2 {
		goto e
	}
	ao = -2147483648
	if p == ao {
		ap = ao
		goto H
	}
	goto e
	goto e
}
func Fn562(m *base.Module, l0 int32) int32 {
	a := m.M
	var a6, f, af, ag, ah, a7, ai, a8, k, aj, ak, r, al, E, am, d int32
	var F, an, G, H, ao, ap, aq, I, ar, a9, as, J, K, L, ba, bb int32
	var at, au, N, av, aw, ax, bc, O, l, P, bd, ay, az, s, aA, aB int32
	var i, aC, aD, t, aE, aF, aG, aH, be, u, Q, bf, bg, v, bh, aI int32
	var n, aJ, bi, R, e, bj, w, bk, bl, bm, aK, bn, bo, aL, aM, aN int32
	var bp, aO, bq, aP, br, x, S, bs, bt, y, bu, aQ, o, aR, aS, T int32
	var U, aT, aU, aV, V, aW, bv, aX, W, X, bw, z, Y, bx, by, A int32
	var bz, aY, p, aZ, Z, bA, b, aa, a0, ab, bB, bC, a1, bD, a2, bE int32
	var ac, bF, ad, bG, ae, bH, bI, bJ, bK, B, C, g, D, a3, a4, h int32
	var c int32
	var bL, bM, bN, j, bO float64
	var a5, q int64
	_, _ = bb, bK
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	if l0 != 0 {
		goto r
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if ah == af {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if a7 != 0 {
		c = af
		goto a
	}
s:
	ai = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	k = Fn3052(m, 16920368)
	a = m.M
	if k == ai {
		goto d
	}
	Fn4107(m, ag, a8, k)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	c = ai
a:
	m.G0 = f + 32
	return c
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20182860 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al <= 1073741823 {
		goto u
	}
	c = l0
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if E == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(E+72)))
	if am == 0 {
		goto v
	}
	d = m.T0[am].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d != 0 {
		goto w
	}
	c = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
	c = l0
	goto a
j:
	aS = 20182860
	T = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if T != 0 {
		goto x
	}
	U = r
y:
	if U != aS {
		goto z
	}
	X = 1
k:
	if X == 0 {
		goto A
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	bw = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if Y == bw {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))) = by + -1
	p = Y
l:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = bO
	aZ = p
C:
	c = aZ
	goto a
v:
	bi = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if bi == 0 {
		goto j
	}
	R = 0
	e = Fn507(m, l0)
	a = m.M
	if e == R {
		c = R
		goto a
	}
	bj = m.G0
	w = bj - 16
	m.G0 = w
	if e != 0 {
		goto D
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	j = float64(-1)
c:
	m.G0 = w + 16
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
	if base.F64_ne(j, float64(-1)) != 0 {
		goto E
	}
	aN = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aO == aN {
		aP = aN
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = bq
F:
	if aP != 0 {
		c = R
		goto a
	}
E:
	br = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if S == br {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = bt + -1
	o = S
n:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = j
	aR = o
H:
	c = aR
	goto a
w:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F == 20182860 {
		c = d
		goto a
	}
	an = 20182860
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto I
	}
	H = F
J:
	if H != an {
		goto K
	}
	K = 1
o:
	if K != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	L = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = Fn4103(m, ba, 16973653, f)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		c = L
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		c = L
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = L
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	N = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = 16
	ax = f + aw
	bc = m.G0
	O = bc - aw
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ax
	l = Fn3064(m, 17010658, ax)
	a = m.M
	if l != 0 {
		goto M
	}
	t = -1
e:
	m.G0 = O + 16
	if t == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		c = N
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		c = N
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = N
	goto a
f:
	K = J
	goto o
I:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aq < 1 {
		J = ap
		goto f
	}
	I = G + 16
	ar = aq
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a9 == an {
		goto P
	}
	as = ar + -1
	if as == 0 {
		J = ap
		goto f
	}
	I = I + 4
	ar = as
	goto O
Q:
	J = 0
	goto f
K:
	ao = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if ao != 0 {
		H = ao
		goto J
	}
	goto Q
P:
	K = 1
	goto o
N:
	bL = *(*float64)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	be = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if Q == be {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))) = bg + -1
	n = Q
q:
	Fn2197(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = bL
	aJ = n
S:
	c = aJ
	goto a
M:
	P = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	if av != 0 {
		goto T
	}
	ay = bd
U:
	az = 0
	s = Fn3416(m, l, ay, 1, az, az)
	a = m.M
	if s != 0 {
		goto V
	}
	i = -1
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		t = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		t = i
		goto e
	}
	Fn2144(m, l)
	a = m.M
	t = i
	goto e
V:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		i = P
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		i = P
		goto g
	}
	Fn2144(m, s)
	a = m.M
	i = P
	goto g
T:
	ay = av
	goto U
R:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		bh = Fn4137(m)
		a = m.M
		aJ = bh
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20182860
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aI {
		n = v
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aI + 1
	n = v
	goto q
D:
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == 0 {
		bm = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bm, 16951298)
		a = m.M
		j = float64(-1)
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(aK)) {
		bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
		j = base.F64_convert_i32_s(bn * (1 - aK&3))
		goto c
	}
	bM = Fn1695(m, e, w+8)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if !(a5 < 1025) {
		bo = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, bo, 16802109)
		a = m.M
		j = float64(-1)
		goto c
	}
	bN = Fn12583(m, bM, base.I32_wrap_i64(a5))
	a = m.M
	j = bN
	goto c
G:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		bu = Fn4137(m)
		a = m.M
		aR = bu
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20182860
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aQ {
		o = y
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aQ + 1
	o = y
	goto n
A:
	Z = 0
	bA = m.G0
	b = bA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if a0&268435456 == Z {
		goto W
	}
	ab = Fn3150(m, l0)
	a = m.M
	if ab == 0 {
		h = Z
		goto b
	}
	bB = Fn3114(m, ab, b+60)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = bB
	C = bC
	g = ab
h:
	D = Fn5196(m, B, C, 16802750, l0, l0, 549)
	a = m.M
	Fn515(m, b+16)
	a = m.M
	if g == 0 {
		h = D
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		h = D
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		h = D
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = D
b:
	m.G0 = b + 64
	c = h
	goto a
i:
	X = W
	goto k
x:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aV < 1 {
		W = aU
		goto i
	}
	V = T + 16
	aW = aV
X:
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if bv == aS {
		goto Y
	}
	aX = aW + -1
	if aX == 0 {
		W = aU
		goto i
	}
	V = V + 4
	aW = aX
	goto X
Z:
	W = 0
	goto i
z:
	aT = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aT != 0 {
		U = aT
		goto y
	}
	goto Z
Y:
	X = 1
	goto k
B:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		bz = Fn4137(m)
		a = m.M
		aZ = bz
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20182860
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aY {
		p = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aY + 1
	p = A
	goto l
W:
	if a0&134217728 != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
		B = l0 + 16
		C = a1
		g = 0
		goto h
	}
	if aa == 20152128 {
		goto aa
	}
	bD = Fn2627(m, aa, 20152128)
	a = m.M
	if bD == 0 {
		goto ab
	}
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = bE
	C = a2
	g = 0
	goto h
ab:
	ac = 0
	bF = Fn516(m, l0, b+16, ac)
	a = m.M
	if bF != 0 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = Fn740(m, bG, ad)
	a = m.M
	if ae == 0 {
		Fn515(m, b+16)
		a = m.M
		h = ac
		goto b
	}
	B = ae + 16
	C = ad
	g = ae
	goto h
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = Fn4103(m, bJ, 17044058, b)
	a = m.M
	h = ac
	goto b
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, r, ar, n, s, j, C, D, E, F, G, as, H, I, J, k int32
	var t, K, o, p, at, au, L, f, N, O, P, Q, u, R, av, S int32
	var aw, c, T, d, l, v, U, ax, V, W, X, w, ay, Y, q, Z int32
	var aa, x, e, az, b, aA, aB, aC, aD, g, ab, aE, ac, ad, ae, h int32
	var af, ag, ah, y, ai, aF, aj, aG, aH, ak, aI, al, z, aJ, aK, A int32
	var am, an, B, ao, ap, i int32
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if l3 == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = ar
f:
	j = 0
	C = Fn4244(m, l1, l2, j, l3, 20153104, j, 1, j, j, r+12)
	a = m.M
	if C == j {
		i = j
		goto a
	}
	D = C
	E = s
k:
	F = 0
	if l2 == F-E {
		I = F
		goto l
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	H = Fn2163(m, as)
	a = m.M
	if H < G {
		i = G
		goto a
	}
	I = H
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 0
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if p == K {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16]))) = au + -1
	Fn2197(m, p)
	a = m.M
	f = p
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = f + -4
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | av&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = t
	*(*int32)(unsafe.Add(a, uint32(f+8))) = t
	S = N + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	c = f
o:
	if c == 0 {
		i = t
		goto a
	}
	T = 0
	d = T
p:
	if d < k {
		goto q
	}
	i = c
a:
	m.G0 = r + 16
	return i
j:
	n = 0
	if l1 == n {
		s = n
		goto f
	}
	if uint32(l2) < 2 {
		D = l1
		E = n
		goto k
	}
	s = n
	goto f
r:
	c = K
	goto o
m:
	L = Fn4220(m, 20187664)
	a = m.M
	if L == 0 {
		goto r
	}
	f = L
	goto n
s:
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		i = B
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		i = B
		goto a
	}
	Fn2144(m, c)
	a = m.M
	i = B
	goto a
q:
	l = 0
	v = J
t:
	U = v + d
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch ax + -10 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	V = 1
	W = l + V
	if T-k+d+W != 0 {
		l = W
		v = v + V
		goto t
	}
	aa = k
	x = k
w:
	e = x - d
	if -1 < e {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, az, 16907705)
	a = m.M
b:
	goto s
c:
	if I != 0 {
		goto y
	}
	Z = d + l
z:
	aa = q
	x = Z
	goto w
u:
	q = d + l + 1
	goto c
v:
	X = d + l
	w = X + 1
	if k <= w {
		q = w
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	if ay == 10 {
		goto A
	}
	Y = w
B:
	q = Y
	goto c
A:
	Y = X + 2
	goto B
y:
	Z = q
	goto z
x:
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < e {
		goto C
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aB, 16907759)
	a = m.M
	h = aA
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if h != 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
C:
	if e == 0 {
		h = 20268832
		goto d
	}
	if !(uint32(e) < 2147483631) {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, aD, 16928966)
		a = m.M
		h = aC
		goto d
	}
	g = Fn2372(m, e+17)
	a = m.M
	if g == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = ab + 1
F:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(aE)
	ad = g
G:
	ae = ad
H:
	h = ae
	goto d
E:
	ac = Fn4137(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto G
	}
	ae = 0
	goto H
D:
	ah = 16
	y = h + ah
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(b+ah))) = y
	ai = 8
	aF = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+ai))) = e
	aj = J + d
	if aj == 0 {
		goto e
	}
	if x == d {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, y, aj, e)
e:
	if b == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if aH&33554432 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
I:
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if aI <= z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = z + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ+z<<2))) = b
	A = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	if A == 0 {
		d = aa
		goto p
	}
	goto b
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto h
J:
	aK = Fn1566(m, c, b)
	a = m.M
	A = aK
	goto h
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, o, y, r, s, i, z, j, A, t, B, C, D, k, d, l int32
	var p, E, u, F, G, v, e, n, H, U, V, W, f, X, I, J int32
	var Y, Z, c, K, L, aa, q, ab, N, O, w, P, b, g, ac, ad int32
	var ae, af, ag, ah, ai, Q, aj, ak, al, h, R, S, am, an, ao, x int32
	_, _ = ah, ao
	T = m.G0
	o = T - 16
	m.G0 = o
	if 1 <= l1 {
		goto g
	}
	e = 3
	n = 39
d:
	if e != 0 {
		goto h
	}
	c = 20275416
b:
	if c != 0 {
		goto i
	}
	x = 0
e:
	m.G0 = o + 16
	return x
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = l3
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = Fn4103(m, an, 16860438, o)
	a = m.M
	x = am
	goto e
g:
	y = 0
	r = 3
	s = l0
	i = y
	z = l1
	j = y
j:
	A = 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch t + -9 {
	case 0, 1, 4:
		k = i
		d = j
		l = A
		goto c
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto k
	case 25:
		goto l
	case 30:
		goto m
	default:
	}
	if t == 92 {
		k = i
		d = j
		l = A
		goto c
	}
k:
	if uint32((t+-127)&255) < 161 {
		goto n
	}
	B = 1
o:
	k = i
	d = j
	l = B
c:
	if l^2147483647 < r {
		goto f
	}
	p = l + r
	E = z + -1
	if E != 0 {
		r = p
		s = s + 1
		i = k
		z = E
		j = d
		goto j
	}
	u = 0
	F = base.B2i32(d != u)
	G = base.B2i32(l2 != u) & F & base.B2i32(k == u)
	if G != 0 {
		goto p
	}
	v = 39
q:
	if F == G {
		e = p
		n = v
		goto d
	}
	if d^2147483647 < p {
		goto f
	}
	e = p + d
	n = v
	goto d
l:
	D = 1
	k = i + D
	d = j
	l = D
	goto c
m:
	C = 1
	k = i
	d = j + C
	l = C
	goto c
n:
	B = 4
	goto o
p:
	v = 34
	goto q
i:
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if K&32 == 0 {
		goto r
	}
	if K&64 != 0 {
		goto s
	}
	L = 28
t:
	q = c + L
u:
	ab = 98
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(n)
	O = q + 2
	if l1 < N {
		S = O
		goto v
	}
	w = l0
	P = l1
	b = O
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g == n {
		goto x
	}
	if g != 92 {
		goto y
	}
x:
	ac = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(g)
	h = b + 2
a:
	R = P + -1
	if R != 0 {
		w = w + 1
		P = R
		b = h
		goto w
	}
	S = h
v:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(n)
	x = c
	goto e
h:
	H = 1
	if !(-1 < e) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, V, 16786371)
		a = m.M
		c = U
		goto b
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(H))%32)))) {
		W = Fn4137(m)
		a = m.M
		c = W
		goto b
	}
	f = Fn2372(m, 20+H*(e+1))
	a = m.M
	if f == 0 {
		X = Fn4137(m)
		a = m.M
		c = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20225472
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = I + 1
z:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	J = f + 16
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Y&-256 | 4 | 64 | 32
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+e))) = uint8(Z)
	c = f
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	q = aa
	goto u
s:
	L = 20
	goto t
y:
	switch g + -9 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	case 4:
		goto C
	}
	if 160 < uint32((g+-127)&255) {
		goto D
	}
	ag = 30812
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ag)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(g)>>(uint(Q)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+g&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(al)
	h = b + Q
	goto a
C:
	af = 29276
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	h = b + 2
	goto a
B:
	ae = 28252
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	h = b + 2
	goto a
A:
	ad = 29788
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	h = b + 2
	goto a
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	h = b + 1
	goto a
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, S, i, T, j, k, U, V, W, l, X, aQ, Y, n, o int32
	var p, Z, q, r, aa, ab, ac, s, ad, aR, ae, t, u, af, ag, aS int32
	var aT, v, aU, ah, ai, w, x, aV, f, aW, aX, g, y, aY, aZ, h int32
	var a0, aj, e, d, z, ak, al, am, A, B, an, ao, ap, C, aq, a1 int32
	var ar, D, E, F, as, G, H, at, au, av, I, aw, a2, ax, J, K int32
	var L, ay, N, O, az, aA, aB, P, aC, a3, aD, Q, R, aE, aF, aG int32
	var aH, a4, a5, aI, aJ, aK, aL, a6, aM, aN, c int32
	var a7, a8, a9, ba int64
	var bb, aO, bc, bd, be, bf, bg, bh, bi, bj, bk, bl float64
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	S = 20199428
	if uint32(l2+-4) < 4294967294 {
		c = S
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20158236 {
		goto r
	}
	T = 20158236
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto s
	}
	k = i
t:
	if k != T {
		goto u
	}
	o = 1
h:
	if o == 0 {
		goto v
	}
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
i:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if aW&1 == 0 {
		goto w
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto x
	}
	if l2 != 2 {
		goto j
	}
y:
	aM = 20150632
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aN {
		c = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aN + 1
	c = aM
a:
	m.G0 = b + 48
	return c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20182860 {
		goto z
	}
	Z = 20182860
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto A
	}
	r = p
B:
	if r != Z {
		goto C
	}
	u = 1
k:
	if u == 0 {
		goto D
	}
z:
	bb = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bb
	goto i
b:
	o = n
	goto h
s:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if W < 1 {
		n = V
		goto b
	}
	l = j + 16
	X = W
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ == T {
		goto F
	}
	Y = X + -1
	if Y == 0 {
		n = V
		goto b
	}
	l = l + 4
	X = Y
	goto E
G:
	n = 0
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if U != 0 {
		k = U
		goto t
	}
	goto G
F:
	o = 1
	goto h
D:
	af = b + 44
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&1 == 0 {
		goto H
	}
	aO = Fn1696(m, ag)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+24))) = aO
	v = 0
	if base.F64_ne(aO, float64(-1)) != 0 {
		x = v
		goto l
	}
	aU = Fn4117(m)
	a = m.M
	if aU != 0 {
		w = v
		goto c
	}
	x = v
l:
	if -1 < x {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = aV
	goto a
d:
	u = t
	goto k
A:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ac < 1 {
		t = ab
		goto d
	}
	s = q + 16
	ad = ac
I:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if aR == Z {
		goto J
	}
	ae = ad + -1
	if ae == 0 {
		t = ab
		goto d
	}
	s = s + 4
	ad = ae
	goto I
K:
	t = 0
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if aa != 0 {
		r = aa
		goto B
	}
	goto K
J:
	u = 1
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	x = -1
	goto l
H:
	ah = 20199428
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < ai {
		w = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ai + 1
	w = ah
	goto c
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = a6
	goto a
j:
	aK = 20150616
	aL = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aL {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aL + 1
	c = aK
	goto a
w:
	if f == 20182860 {
		goto M
	}
	am = 20182860
	A = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if A != 0 {
		goto N
	}
	B = f
O:
	if B != am {
		goto P
	}
	E = 1
m:
	if E == 0 {
		goto Q
	}
M:
	be = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bf = Fn1341(m, l1)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+32))
	aJ = base.F64_eq(be, bf) & base.F64_eq(bg, float64(0))
R:
	if base.B2i32(l2 != 2) == aJ {
		goto y
	}
	goto j
x:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aX = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if y == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = aZ + -1
	e = y
n:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = bd
	d = e
T:
	if d == 0 {
		c = 0
		goto a
	}
	z = Fn2159(m, d, l1, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		c = z
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		c = z
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = z
	goto a
S:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		a0 = Fn4137(m)
		a = m.M
		d = a0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aj {
		e = h
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aj + 1
	e = h
	goto n
Q:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 20158236 {
		goto o
	}
	as = 20158236
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto U
	}
	H = F
V:
	if H != as {
		goto W
	}
	K = 1
p:
	if K == 0 {
		c = S
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L == 20158236 {
		goto o
	}
	ay = 20158236
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if N != 0 {
		goto X
	}
	O = L
Y:
	if O != ay {
		goto Z
	}
	R = 1
q:
	if R == 0 {
		goto aa
	}
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
ab:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+32))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aJ = base.F64_eq(bi, bj) & base.F64_eq(bk, bl)
	goto R
e:
	E = D
	goto m
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ap < 1 {
		D = ao
		goto e
	}
	C = A + 16
	aq = ap
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 == am {
		goto ad
	}
	ar = aq + -1
	if ar == 0 {
		D = ao
		goto e
	}
	C = C + 4
	aq = ar
	goto ac
ae:
	D = 0
	goto e
P:
	an = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if an != 0 {
		B = an
		goto O
	}
	goto ae
ad:
	E = 1
	goto m
aa:
	aE = b + 40
	aF = b + 8
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if aH == 20182860 {
		goto af
	}
	a4 = Fn2627(m, aH, 20182860)
	a = m.M
	if a4 == 0 {
		goto ag
	}
af:
	bh = *(*float64)(unsafe.Add(a, uint32(aG+8)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = bh
ah:
	aI = 0
ai:
	if aI < 0 {
		goto L
	}
	goto ab
f:
	K = J
	goto p
U:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 1 {
		J = au
		goto f
	}
	I = G + 16
	aw = av
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == as {
		goto ak
	}
	ax = aw + -1
	if ax == 0 {
		J = au
		goto f
	}
	I = I + 4
	aw = ax
	goto aj
al:
	J = 0
	goto f
W:
	at = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if at != 0 {
		H = at
		goto V
	}
	goto al
ak:
	K = 1
	goto p
g:
	R = Q
	goto q
X:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aB < 1 {
		Q = aA
		goto g
	}
	P = N + 16
	aC = aB
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a3 == ay {
		goto an
	}
	aD = aC + -1
	if aD == 0 {
		Q = aA
		goto g
	}
	P = P + 4
	aC = aD
	goto am
ao:
	Q = 0
	goto g
Z:
	az = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if az != 0 {
		O = az
		goto Y
	}
	goto ao
an:
	R = 1
	goto q
ag:
	a5 = Fn1342(m, aE, aF)
	a = m.M
	if 0 <= a5 {
		goto ah
	}
	aI = -1
	goto ai
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, W, X, j, x, Y, Z, aa, ab, ac, k, y, l, z int32
	var A, B, t, g, C, ad, n, D, ae, af, ag, ah, ai, aj, E, o int32
	var ak, al, F, am, p, c, an, ao, ap, aq, ar, e, G, as, H, h int32
	var u, f, at, I, q, v, J, K, L, N, r, au, O, P, av, aw int32
	var Q, s, w, R, i, S, T, d int32
	_ = ac
	U = m.G0
	b = U - 96
	m.G0 = b
	if l2 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	X = m.G0
	j = X - 16
	m.G0 = j
	x = 1
	if l2 == 0 {
		k = x
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 20190240 {
		goto j
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto h
	}
	d = -1
a:
	m.G0 = b + 96
	return d
h:
	y = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	if l == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b+C))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 76
	ad = m.G0
	n = ad - C
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	D = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&D != 0 {
		goto l
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ah, 16924329)
	a = m.M
	E = ag
m:
	m.G0 = n + 16
	if E == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(o+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&8 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
i:
	I = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	if q == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	N = l0 + 40
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	if r == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = aw
	Q = l0 + 52
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	i = 0
	if s == i {
		d = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		d = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		d = i
		goto a
	}
	Fn2144(m, s)
	a = m.M
	d = i
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		k = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4103(m, ab, 16806929, j)
	a = m.M
	k = aa
	goto c
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = Fn4230(m, l1, l1+16, ai, 16970145, n+12, 0)
	a = m.M
	E = aj
	goto m
n:
	am = Fn516(m, o, b+32, 0)
	a = m.M
	if am != 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if -1 < c {
		goto q
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16907759)
	a = m.M
	f = an
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	Fn515(m, b+32)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		d = g
		goto a
	}
	goto i
q:
	if p == 0 {
		goto r
	}
	if c == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		f = ap*24 + 20268852
		goto b
	}
r:
	if c == 0 {
		f = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ar, 16928966)
		a = m.M
		f = aq
		goto b
	}
	e = Fn2372(m, c+17)
	a = m.M
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = G + 1
t:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(as)
	h = e
u:
	if p == 0 {
		u = h
		goto g
	}
	if c == 0 {
		u = h
		goto g
	}
	base.MemoryCopy(m, h+16, p, c)
	f = h
	goto b
g:
	f = u
	goto b
s:
	H = Fn4137(m)
	a = m.M
	if H != 0 {
		h = H
		goto u
	}
	u = 0
	goto g
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, k, D, E, c, l, n, o, p, q, F, G, H, I, J int32
	var K, r, s, e, t, f, u, g, h, i, L, N, O, P, v, w int32
	var x, y, z, A, j, B, d int32
	_ = P
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l2 != 20198636 {
		goto l
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
m:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
e:
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if -1 < q {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+87))))
	if F&64 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4123(m, G, b+12, b+8, b+4)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = I
	h = J
	i = H
h:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4101(m, L, h, g, i)
	a = m.M
	d = 0
a:
	m.G0 = b + 16
	return d
l:
	if l2 == 0 {
		c = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == 20429180 {
		c = l2
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, E, 16799971)
	a = m.M
	d = -1
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if w != 0 {
		goto j
	}
	Fn2144(m, l0)
	a = m.M
j:
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, l1)
	a = m.M
b:
	z = -1
	if c == 0 {
		d = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	j = -1
	B = A + j
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = j
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = j
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4103(m, O, 16857679, b)
	a = m.M
	goto i
g:
	if q&1073741824 == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if l1 != 20198636 {
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, K, 16911803)
		a = m.M
		goto i
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if c != 0 {
		g = l0
		h = e
		i = c
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = l0
	h = e
	i = f
	goto h
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, Z, u, v, aa, ab, ac, w, ad, aZ, ae, x, y, a0, a1, a2 int32
	var j, a3, a4, a5, af, a6, a7, ag, a8, ah, a9, ai, aj, z, ak, A int32
	var B, al, am, an, C, ao, ba, ap, D, E, bb, bc, bd, k, be, bf int32
	var bg, aq, bh, bi, ar, bj, as, bk, at, au, bl, bm, av, F, aw, ax int32
	var ay, az, G, l, aA, aB, aC, H, n, aD, aE, I, aF, aG, o, bn int32
	var p, J, bo, bp, q, bq, br, aH, h, K int32
	var bs, bt, bu, e, b, bv, bw, bx, f, L, c, aI, aJ, d, N, aK float64
	var aL, r, O, P float64
	var aM, aN, i, Q, g, aO, aP, aQ, aR, R, aS, aT, aU, S, T, U int64
	var aV, aW, V, W, s, X, aX, Y, aY int64
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20182860 {
		goto q
	}
	Z = 20182860
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto r
	}
	v = t
s:
	if v != Z {
		goto t
	}
	y = 1
g:
	if y == 0 {
		goto u
	}
q:
	bs = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = bs
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20182860 {
		goto v
	}
	ak = 20182860
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto w
	}
	B = z
x:
	if B != ak {
		goto y
	}
	E = 1
i:
	if E == 0 {
		goto z
	}
v:
	bv = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	L = bv
A:
	if base.F64_ne(L, float64(0)) != 0 {
		c = L
		goto j
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, bm, 16875756)
	a = m.M
	return bl
d:
	return K
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&1 == 0 {
		goto B
	}
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	if l0 != 0 {
		goto C
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	e = float64(-1)
a:
	m.G0 = j + 16
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto h
	}
	ag = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ah == ag {
		ai = ag
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = a9
D:
	if ai == 0 {
		b = float64(-1)
		goto h
	}
	return 0
e:
	y = x
	goto g
r:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ac < 1 {
		x = ab
		goto e
	}
	w = u + 16
	ad = ac
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aZ == Z {
		goto F
	}
	ae = ad + -1
	if ae == 0 {
		x = ab
		goto e
	}
	w = w + 4
	ad = ae
	goto E
G:
	x = 0
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if aa != 0 {
		v = aa
		goto s
	}
	goto G
F:
	y = 1
	goto g
B:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aj {
		K = 20199428
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aj + 1
	return 20199428
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&1 == 0 {
		a5 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, a5, 16951298)
		a = m.M
		e = float64(-1)
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(af)) {
		a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = base.F64_convert_i32_s(a6 * (1 - af&3))
		goto a
	}
	bt = Fn1695(m, l0, j+8)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if !(aM < 1025) {
		a7 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, a7, 16802109)
		a = m.M
		e = float64(-1)
		goto a
	}
	bu = Fn12583(m, bt, base.I32_wrap_i64(aM))
	a = m.M
	e = bu
	goto a
j:
	i = base.I64_reinterpret_f64(c)
	Q = i << 1
	if Q == 0 {
		goto k
	}
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	g = base.I64_reinterpret_f64(b)
	av = 2047
	F = base.I32_wrap_i64(int64(uint64(g)>>52)) & av
	if F != av {
		goto H
	}
k:
	aI = base.F64_mul(b, c)
	d = base.F64_div(aI, aI)
b:
	N = base.F64_div(base.F64_sub(b, d), c)
	if base.F64_eq(d, float64(0)) != 0 {
		r = N
		goto I
	}
	aK = float64(0)
	if base.F64_lt(d, aK)^base.F64_lt(c, aK) != 0 {
		goto J
	}
	aL = N
K:
	r = aL
I:
	if base.F64_eq(r, float64(0)) != 0 {
		goto L
	}
	O = base.F64_floor(r)
	if base.F64_gt(base.F64_sub(r, O), float64(0.5)) == 0 {
		P = O
		goto l
	}
	P = base.F64_add(O, float64(1))
l:
	bn = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if J == bn {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))) = bp + -1
	h = J
m:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = P
	K = h
	goto d
z:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		goto N
	}
	bd = m.G0
	k = bd - 16
	m.G0 = k
	if l1 != 0 {
		goto O
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	f = float64(-1)
c:
	m.G0 = k + 16
	if base.F64_ne(f, float64(-1)) != 0 {
		L = f
		goto A
	}
	ar = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if as == ar {
		at = ar
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bk
P:
	if at == 0 {
		c = float64(-1)
		goto j
	}
	return 0
f:
	E = D
	goto i
w:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if an < 1 {
		D = am
		goto f
	}
	C = A + 16
	ao = an
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if ba == ak {
		goto R
	}
	ap = ao + -1
	if ap == 0 {
		D = am
		goto f
	}
	C = C + 4
	ao = ap
	goto Q
S:
	D = 0
	goto f
y:
	al = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if al != 0 {
		B = al
		goto x
	}
	goto S
R:
	E = 1
	goto i
N:
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < au {
		K = 20199428
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = au + 1
	return 20199428
O:
	be = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&1 == 0 {
		bg = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bg, 16951298)
		a = m.M
		f = float64(-1)
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(aq)) {
		bh = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = base.F64_convert_i32_s(bh * (1 - aq&3))
		goto c
	}
	bw = Fn1695(m, l1, k+8)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(aN < 1025) {
		bi = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, bi, 16802109)
		a = m.M
		f = float64(-1)
		goto c
	}
	bx = Fn12583(m, bw, base.I32_wrap_i64(aN))
	a = m.M
	f = bx
	goto c
H:
	aO = g << 1
	if uint64(Q) < uint64(aO) {
		goto T
	}
	if aO == Q {
		goto U
	}
	aJ = b
V:
	d = aJ
	goto b
T:
	aw = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if F != 0 {
		goto W
	}
	ax = 0
	aP = g << 12
	if aP < 0 {
		G = ax
		goto X
	}
	aQ = aP
	ay = ax
Y:
	az = ay + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ay = az
		goto Y
	}
	G = az
X:
	R = g << (uint(base.I64_extend_i32_u(1-G)) % 64)
	l = G
Z:
	if aw != 0 {
		goto aa
	}
	aA = 0
	aS = i << 12
	if aS < 0 {
		H = aA
		goto ab
	}
	aT = aS
	aB = aA
ac:
	aC = aB + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		aB = aC
		goto ac
	}
	H = aC
ab:
	S = i << (uint(base.I64_extend_i32_u(1-H)) % 64)
	n = H
ad:
	if l <= n {
		V = R
		I = l
		goto n
	}
	T = R
	aD = l
ae:
	U = T - S
	if U < 0 {
		aV = T
		goto o
	}
	if U != 0 {
		aV = U
		goto o
	}
	d = base.F64_mul(b, float64(0))
	goto b
U:
	aJ = base.F64_mul(b, float64(0))
	goto V
W:
	R = g&4503599627370495 | 4503599627370496
	l = F
	goto Z
aa:
	S = i&4503599627370495 | 4503599627370496
	n = aw
	goto ad
n:
	W = V - S
	if W < 0 {
		s = V
		goto p
	}
	if W != 0 {
		s = W
		goto p
	}
	d = base.F64_mul(b, float64(0))
	goto b
af:
	V = aW
	I = n
	goto n
o:
	aW = aV << 1
	aE = aD + -1
	if n < aE {
		T = aW
		aD = aE
		goto ae
	}
	goto af
p:
	if 4503599627370495 < uint64(s) {
		Y = s
		o = I
		goto ag
	}
	X = s
	aF = I
ah:
	aG = aF + -1
	aX = X << 1
	if uint64(X) < 2251799813685248 {
		X = aX
		aF = aG
		goto ah
	}
	Y = aX
	o = aG
ag:
	if o < 1 {
		goto ai
	}
	aY = Y + -4503599627370496 | base.I64_extend_i32_u(o)<<52
aj:
	d = base.F64_reinterpret_i64(aY | g&int64(-9223372036854775807-1))
	goto b
ai:
	aY = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto aj
J:
	aL = base.F64_add(N, float64(-1))
	goto K
L:
	P = base.F64_copysign(float64(0), base.F64_div(b, c))
	goto l
M:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		bq = *(*int32)(unsafe.Add(a, _consts[1]))
		br = Fn1132(m, bq)
		a = m.M
		return br
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20182860
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aH {
		h = q
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aH + 1
	h = q
	goto m
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, o, K, y, z, b, c, p, A, B, C, D, e, E, d, q int32
	var r, L, N, O, P, F, s, Q, R, S, T int32
	var U, t, V, f, g, G, W, u, X, h, i, H, Y, v, Z, j int64
	var k, I, aa, w, ab, l, n, J int64
	_, _, _, _, _, _, _, _ = L, N, O, P, Q, R, S, T
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 2 < uint32(x+-3) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		c = o
		goto c
	}
	if 524287 < uint32(l1) {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if K != 0 {
		goto g
	}
	y = 4096
h:
	b = y
b:
	if uint32(l1) < uint32(b^-1) {
		goto i
	}
	c = l1
c:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p != l0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = 0
l:
	e = l0
	E = A
	d = c
m:
	if x != 4 {
		goto n
	}
	if e == 0 {
		goto a
	}
	if uint32(d) < 1073741824 {
		goto a
	}
	q = e
	r = d
o:
	if q == 0 {
		goto d
	}
	L = 0
	U = *(*int64)(unsafe.Add(a, _consts[24]))
	t = U + -1073741824
	*(*int64)(unsafe.Add(a, _consts[24])) = t
	V = *(*int64)(unsafe.Add(a, _consts[25]))
	f = V
p:
	if t <= f {
		goto q
	}
	N = 0
	g = *(*int64)(unsafe.Add(a, _consts[25]))
	if g == f {
		goto r
	}
	G = g
s:
	*(*int64)(unsafe.Add(a, _consts[25])) = G
	if g != f {
		f = g
		goto p
	}
q:
	O = 0
	W = *(*int64)(unsafe.Add(a, _consts[26]))
	u = W + -1073741824
	*(*int64)(unsafe.Add(a, _consts[26])) = u
	X = *(*int64)(unsafe.Add(a, _consts[27]))
	h = X
t:
	if u <= h {
		goto d
	}
	P = 0
	i = *(*int64)(unsafe.Add(a, _consts[27]))
	if i == h {
		goto u
	}
	H = i
v:
	*(*int64)(unsafe.Add(a, _consts[27])) = H
	if i != h {
		h = i
		goto t
	}
d:
	F = 1073741824
	if r < F {
		q = q + F
		r = r + -1073741824
		goto o
	}
a:
	return
f:
	if 2097152 <= uint32(l1) {
		goto w
	}
	b = 65536
	goto b
g:
	y = 65536
	goto h
w:
	if !(8388608 <= uint32(l1)) {
		b = 262144
		goto b
	}
	if uint32(l1) < 33554432 {
		goto x
	}
	z = 4194304
y:
	b = z
	goto b
x:
	z = 1048576
	goto y
i:
	c = (l1 + b + -1) & (0 - b)
	goto c
j:
	B = l0 - p
	if l2 != 0 {
		goto z
	}
	C = 0
A:
	if o != 0 {
		goto B
	}
	D = B
C:
	e = p
	E = C
	d = D + c
	goto m
k:
	A = c
	goto l
z:
	C = c - B
	goto A
B:
	D = 0
	goto C
n:
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto D
	}
	s = 0
E:
	if s == 0 {
		goto e
	}
	Q = 0
	Y = *(*int64)(unsafe.Add(a, _consts[24]))
	v = Y - base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, _consts[24])) = v
	Z = *(*int64)(unsafe.Add(a, _consts[25]))
	j = Z
F:
	if v <= j {
		goto e
	}
	R = 0
	k = *(*int64)(unsafe.Add(a, _consts[25]))
	if k == j {
		goto G
	}
	I = k
H:
	*(*int64)(unsafe.Add(a, _consts[25])) = I
	if k != j {
		j = k
		goto F
	}
e:
	if d == 0 {
		goto a
	}
	S = 0
	aa = *(*int64)(unsafe.Add(a, _consts[26]))
	w = aa - base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, _consts[26])) = w
	ab = *(*int64)(unsafe.Add(a, _consts[27]))
	l = ab
I:
	if w <= l {
		goto a
	}
	T = 0
	n = *(*int64)(unsafe.Add(a, _consts[27]))
	if n == l {
		goto J
	}
	J = n
K:
	*(*int64)(unsafe.Add(a, _consts[27])) = J
	if n != l {
		l = n
		goto I
	}
	goto a
r:
	G = t
	goto s
u:
	H = u
	goto v
D:
	s = E
	goto E
G:
	I = v
	goto H
J:
	J = w
	goto K
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, A, S, u, B, C, D, v, g, c, T, h, au, U, E, V int32
	var W, X, Y, F, Z, w, G, H, I, i, j, d, aa, ab, k, av int32
	var ac, J, ad, ae, af, ag, ah, K, ai, x, L, N, O, l, n, e int32
	var aj, o, aw, ak, al, P, am, an, ao, ap, Q, aq, p, q, f, R int32
	var r, ax, ar, y, z, ay, as, at, s, t int32
	_, _, _, _ = au, av, aw, ax
	if l1 == 0 {
		return 0
	}
	b = 32 - l3
	if l3 != 1 {
		goto f
	}
	A = l2
	S = 0
g:
	if uint32(A) < uint32(l1) {
		goto h
	}
	u = 0
i:
	B = l0 + u<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto b
	}
	D = base.I32_ctz(C ^ -1)
	if uint32(b) < uint32(D) {
		goto b
	}
	v = D
	g = int32(1) << (uint(D) % 32)
	c = C
j:
	if g&c == 0 {
		goto k
	}
	T = 1
	E = v + T
	V = g << (uint(T) % 32)
	W = c
l:
	if uint32(E) <= uint32(b) {
		v = E
		g = V
		c = W
		goto j
	}
b:
	X = 1
	Y = S + X
	if Y != l1 {
		A = u + X
		S = Y
		goto g
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + t<<5
	return 1
f:
	if uint32(l3) < 32 {
		goto m
	}
	F = l2
	Z = 0
n:
	if uint32(F) < uint32(l1) {
		goto o
	}
	w = 0
p:
	G = l0 + w<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto c
	}
	I = base.I32_ctz(H ^ -1)
	if uint32(b) < uint32(I) {
		goto c
	}
	i = I
	j = int32(-1) << (uint(I) % 32)
	d = H
q:
	aa = j & d
	if aa == 0 {
		goto r
	}
	ab = 32 - (i + base.I32_clz(aa))
	J = ab + i
	ad = j << (uint(ab) % 32)
	ae = d
s:
	if uint32(J) <= uint32(b) {
		i = J
		j = ad
		d = ae
		goto q
	}
c:
	af = 1
	ag = Z + af
	if ag != l1 {
		F = w + af
		Z = ag
		goto n
	}
	return 0
h:
	u = A
	goto i
k:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	au = base.B2i32(h == c)
	if h == c {
		goto t
	}
	U = h
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	if h == c {
		s = v
		t = u
		goto a
	}
	E = v
	V = g
	W = h
	goto l
t:
	U = g | c
	goto u
m:
	if l3 == 0 {
		goto v
	}
	ah = -1
	K = l2
	ai = 0
w:
	if uint32(K) < uint32(l1) {
		goto x
	}
	x = 0
y:
	L = l0 + x<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	O = base.I32_ctz(N ^ -1)
	if uint32(b) < uint32(O) {
		goto d
	}
	l = O
	n = int32(int64(ah<<(uint(l3)%32))^int64(ah)) << (uint(O) % 32)
	e = N
z:
	aj = n & e
	if aj != 0 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = base.B2i32(o == e)
	if o == e {
		goto B
	}
	ak = o
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	if o == e {
		s = l
		t = x
		goto a
	}
	P = l
	am = n
	an = o
D:
	if uint32(P) <= uint32(b) {
		l = P
		n = am
		e = an
		goto z
	}
d:
	ao = 1
	ap = ai + ao
	if ap != l1 {
		K = x + ao
		ai = ap
		goto w
	}
	return 0
o:
	w = F
	goto p
r:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	av = base.B2i32(k == d)
	if k == d {
		goto E
	}
	ac = k
F:
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	if k == d {
		s = i
		t = w
		goto a
	}
	J = i
	ad = j
	ae = k
	goto s
E:
	ac = j | d
	goto F
v:
	Q = l2
	aq = l1
G:
	if uint32(Q) < uint32(l1) {
		goto H
	}
	p = 0
I:
	q = l0 + p<<2
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == -1 {
		goto e
	}
	R = base.I32_ctz(f ^ -1)
	if uint32(b) < uint32(R) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = base.B2i32(r == f)
	if r == f {
		goto J
	}
	ar = r
K:
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if r == f {
		s = R
		t = p
		goto a
	}
	y = r
L:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = base.B2i32(z == y)
	if z == y {
		goto M
	}
	as = z
N:
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if ay == 0 {
		y = z
		goto L
	}
	s = R
	t = p
	goto a
x:
	x = K
	goto y
A:
	al = 32 - (l + base.I32_clz(aj))
	P = al + l
	am = n << (uint(al) % 32)
	an = e
	goto D
B:
	ak = n | e
	goto C
O:
	return 0
e:
	at = aq + -1
	if at != 0 {
		Q = p + 1
		aq = at
		goto G
	}
	goto O
H:
	p = Q
	goto I
J:
	ar = f
	goto K
M:
	as = y
	goto N
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, i, s, P, t, Q, R, u, v, S, T, w, U, x, j int32
	var d, y, V, c, z, A, B, C, h, W, e, f, D, E, F, G int32
	var H, k, l, g, I, n, o, J, K, p, b, L, N, O, X int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = base.B2i32(q == 32776)
	i = l2 + 14
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == s&1 {
		w = s
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	t = P + 176
	Q = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l2+12))))
	u = Q * R
	if q == 32776 {
		goto d
	}
	v = 0 - u
e:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = T
c:
	U = w&254 | r
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2+52))) = x
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2+48))) = j
	if j == x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 512 < uint32(d) {
		goto a
	}
	y = d + 3
	V = *(*int32)(unsafe.Add(a, uint32(l0+y&-4+196)))
	if V == l2 {
		goto a
	}
	c = int32(uint32(y) >> 2)
	if uint32(d) < 5 {
		g = 0
		goto h
	}
	if 16 < uint32(d) {
		goto i
	}
	C = (c + 1) & 14
j:
	h = l1 + -12
k:
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	e = W + 3
	f = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto l
	}
	D = 1
	if 7 < uint32(e) {
		goto m
	}
	E = D
n:
	k = E
b:
	if uint32(h) <= uint32(l0+712) {
		goto o
	}
	if C == k {
		h = h + -12
		goto k
	}
o:
	if uint32(f) < uint32(c) {
		goto p
	}
	l = c
q:
	if uint32(c) < uint32(l) {
		goto a
	}
	g = l
h:
	I = c - g
	n = (I + 1) & 7
	if n == 0 {
		p = g
		goto r
	}
	o = g<<2 + l0 + 196
	J = n
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	K = J + -1
	if K != 0 {
		o = o + 4
		J = K
		goto s
	}
	p = g + n
r:
	if uint32(I) < 7 {
		goto a
	}
	b = l0 + p<<2
	L = c - p + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+220))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+216))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+212))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+204))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+200))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+196))) = l2
	N = L + -8
	if N != 0 {
		b = b + 32
		L = N
		goto t
	}
a:
	O = l0 + 164
	X = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = X + 1
	return
d:
	v = u
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l2
	goto g
i:
	if uint32(d) < 65 {
		goto u
	}
	z = c
v:
	A = z + -1
	B = base.I32_clz(A)
	C = int32(uint32(A)>>(uint(29-B)%32))&3 - B<<2 + 121
	goto j
u:
	z = (c + 3) & 60
	goto v
l:
	if uint32(e) <= 32771 {
		goto w
	}
	k = 73
	goto b
m:
	E = (f + D) & 14
	goto n
w:
	if uint32(e) < 68 {
		goto x
	}
	F = f
y:
	G = F + -1
	H = base.I32_clz(G)
	k = int32(uint32(G)>>(uint(29-H)%32))&3 - H<<2 + 121
	goto b
x:
	F = (f + 3) & 60
	goto y
p:
	l = f + 1
	goto q
}
func Fn2417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, ah, o, d, ai, aj, v, ak, w, al, x, y, am, an, p, g int32
	var ao, ap, z, aq, A, ar, B, C, as, at, q, b, au, av, u, D int32
	var aw, E, ax, F, G, ay, H, r, I, J, K, L, N, O, az, P int32
	var h, Q, s, t, aA, aB, R, i, j, c, k, S, T, aC, e, U int32
	var aD, V, W, aE, X, aF, aG, aH, aI, aJ, f, aK, l, Y, Z, aL int32
	var aa, ab, ac, aM, ad, ae, af, n int32
	_ = aJ
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = m.G0
	o = ah - 16
	m.G0 = o
	d = Fn1653(m, ag, o+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ai == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aj, 16900847)
	a = m.M
j:
	m.G0 = o + 16
	if d != -1 {
		goto k
	}
	v = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if w == v {
		x = v
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = al
l:
	if x != 0 {
		goto d
	}
k:
	y = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	an = m.G0
	p = an - 16
	m.G0 = p
	g = Fn1653(m, am, p+y)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ao == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ap, 16900847)
	a = m.M
m:
	m.G0 = p + 16
	if g != -1 {
		goto n
	}
	z = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if A == z {
		B = z
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = ar
o:
	if B != 0 {
		goto d
	}
n:
	C = 16
	as = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	at = m.G0
	q = at - C
	m.G0 = q
	b = Fn1653(m, as, q+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if au == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, av, 16900847)
	a = m.M
p:
	m.G0 = q + 16
	if b == -2147483648 {
		goto a
	}
	u = 0 - b
	if b != -1 {
		goto q
	}
	D = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if E == D {
		F = D
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ax
r:
	if F != 0 {
		goto d
	}
s:
	if uint32(d^2147483647) < uint32(u) {
		goto a
	}
	K = 0
	if d <= g {
		h = K
		goto e
	}
	if -1 < b {
		h = K
		goto e
	}
	L = d
	N = g
	O = u
t:
	az = base.I32_div_u_s(L+(N^-1), O)
	P = az + 1
	if P < 0 {
		goto a
	}
	h = P
e:
	Q = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	if t == Q {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = aB + -1
	Fn2197(m, t)
	a = m.M
	i = t
v:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h
	*(*int32)(unsafe.Add(a, uint32(i+12))) = u
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d - b + h*b
	return i
b:
	return n
a:
	j = 0
	c = Fn2147(m, 20212000)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
w:
	T = 16
	*(*int32)(unsafe.Add(a, uint32(c+T))) = k
	aC = m.G0
	e = aC - T
	m.G0 = e
	U = Fn524(m, k, 20252448, 4)
	a = m.M
	if U != 20199428 {
		f = U
		goto x
	}
	aD = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	if W != 0 {
		goto g
	}
	Fn2144(m, 20199428)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, _consts[28]))
	X = 12
	aF = *(*int32)(unsafe.Add(a, uint32(aE+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+X)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = Fn4103(m, aI, 17045799, e)
	a = m.M
	f = aD
x:
	m.G0 = e + 16
	if f == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = Fn532(m, f, aK)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	if l == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = Fn531(m, aL, l)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	if aa == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ad = Fn555(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ad
	if ad == 0 {
		goto c
	}
	return c
d:
	G = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ay + 88
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if r == G {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	goto a
q:
	if b < 1 {
		goto s
	}
	if uint32(d^-2147483648) < uint32(b) {
		goto a
	}
	if g <= d {
		h = 0
		goto e
	}
	L = g
	N = d
	O = b
	goto t
u:
	R = Fn2147(m, 20211712)
	a = m.M
	if R == 0 {
		n = Q
		goto b
	}
	i = R
	goto v
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		n = j
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		n = j
		goto b
	}
	Fn2144(m, c)
	a = m.M
	n = j
	goto b
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, o, n, Z, p, w, x, h, y, q, i, aa, ab, z, j, ac int32
	var ad, r, ae, af, s, ag, d, ah, ai, aj, A, ak, al, e, am, an int32
	var ao, B, ap, g, f, t, aq, ar, C, D, E, as, at, k, F, c int32
	var G, u, H, I, au, av, J, K, b, L, aw, N, O, P, Q, R int32
	var S, T, v, U, ax, V, ay, W, X, l int32
	_, _ = ak, ap
	Y = m.G0
	o = Y - 16
	m.G0 = o
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	w = l1 + 16
	x = Z + n
i:
	h = 0
	y = 1
	q = Fn4244(m, w, n, l2, h, 20212732, y, y, h, h, o+8)
	a = m.M
	if q == h {
		l = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		s = i
		goto d
	}
	z = 0
	if x == 1 {
		g = i
		f = z
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if j == 20198636 {
		g = i
		f = z
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&16 == 0 {
		goto j
	}
	g = i
	f = j
b:
	t = 20198636
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	if C == aq {
		c = t
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if D == 1 {
		c = t
		goto c
	}
	E = D & -2
	as = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if as == 20184656 {
		goto k
	}
	Fn4147(m, 16961025, 405)
	a = m.M
	k = 0
l:
	if k == 0 {
		c = t
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
m:
	c = k
c:
	G = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&4 == G {
		K = H
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	au = *(*int32)(unsafe.Add(a, uint32(I+16)))
	av = *(*int32)(unsafe.Add(a, uint32(I+12)))
	J = au + av
	K = H + J<<2 + (J+3)&-4 + 4
n:
	b = Fn4221(m, K, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != G))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
o:
	Fn2197(m, b)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aw&4 == 0 {
		goto e
	}
	Fn1893(m, b, l0)
	a = m.M
e:
	if b == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if f == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
f:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = b + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = b + -4
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | ax&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	V = Q + 3824
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = v
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		l = b
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		l = b
		goto a
	}
	Fn2144(m, c)
	a = m.M
	l = b
a:
	m.G0 = o + 16
	return l
g:
	l = 0
	goto a
j:
	al = m.G0
	e = al - 16
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 20198636 {
		goto s
	}
	B = 16920033
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17047498
	*(*int32)(unsafe.Add(a, uint32(e))) = 16893927
	ap = Fn4103(m, am, 16847981, e)
	a = m.M
	m.G0 = e + 16
	goto g
d:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 20198636 {
		goto u
	}
	A = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16893927
	ak = Fn4103(m, ah, 16847981, d)
	a = m.M
	m.G0 = d + 16
	goto g
w:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(r+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		g = r
		f = 0
		goto b
	}
	s = r
	goto d
h:
	p = l1 + 16
	if p == 0 {
		goto x
	}
	if n == 1 {
		goto w
	}
x:
	w = p
	x = n
	goto i
u:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	A = aj
	goto v
s:
	an = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	B = ao
	goto t
k:
	at = *(*int32)(unsafe.Add(a, uint32(E+52)))
	k = at
	goto l
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, s, t, u, v, w, g, x, c, y, z, ah, h, b, ai, aj int32
	var A, ak, B, C, i, D, E, j, F, G, al, H, I, am, J, K int32
	var k, l, n, L, N, O, P, Q, o, R, S, T, U, an, ao, V int32
	var W, X, Y, ap, Z, aa, p, ab, d, ac, q, aq, r, ad, ae, af int32
	var e, f int32
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ag == 20214160 {
		goto i
	}
	s = l0 + 20
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = l2
	w = l2
k:
	g = v & t
	if uint32(t) < uint32(g+9) {
		goto l
	}
	x = 10
m:
	c = u + g<<3
	y = x
n:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 0 {
		goto c
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return f
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = l2
	aa = l2
o:
	p = Z & Y
	if uint32(Y) < uint32(p+9) {
		goto p
	}
	ab = 10
q:
	d = ap + p<<3
	ac = ab
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto s
	}
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	goto j
l:
	x = 1
	goto m
d:
	goto t
u:
	W = 5
	X = int32(uint32(w) >> (uint(W) % 32))
	v = X + g*W + 1
	w = X
	goto k
c:
	if z != l2 {
		goto e
	}
	h = 1
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == l1 {
		e = c
		f = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 20225472 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aj != 20225472 {
		goto b
	}
	A = 8
	ak = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	B = *(*int32)(unsafe.Add(a, uint32(b+A)))
	if ak != B {
		goto b
	}
	C = 16
	i = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	D = 2
	E = 7
	j = *(*int32)(unsafe.Add(a, uint32(b+C)))
	F = int32(uint32(j)>>(uint(D)%32)) & E
	if int32(uint32(i)>>(uint(D)%32))&E != F {
		goto b
	}
	if j&32 == 0 {
		goto v
	}
	if j&64 != 0 {
		goto w
	}
	G = 28
x:
	H = b + G
y:
	if i&32 == 0 {
		goto z
	}
	if i&64 != 0 {
		goto A
	}
	I = 28
B:
	J = l1 + I
C:
	K = F * B
	k = 0
	if K == k {
		o = k
		goto f
	}
	l = H
	n = J
	L = K
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != O {
		goto E
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		l = l + P
		n = n + P
		L = Q
		goto D
	}
	o = k
f:
	if o == 0 {
		e = c
		f = h
		goto a
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 1
F:
	S = Fn2162(m, b, l1, 2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if 0 <= S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return -1
e:
	V = y + -1
	if V != 0 {
		c = c + 8
		y = V
		goto n
	}
	goto u
v:
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = al
	goto y
w:
	G = 20
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	J = am
	goto C
A:
	I = 20
	goto B
E:
	o = N - O
	goto f
G:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if u != an {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao != b {
		goto d
	}
	if S != 0 {
		e = c
		f = h
		goto a
	}
	goto e
p:
	ab = 1
	goto q
h:
	ae = 5
	af = int32(uint32(aa) >> (uint(ae) % 32))
	Z = af + p*ae + 1
	aa = af
	goto o
s:
	if q == l1 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		return 1
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq != l2 {
		goto H
	}
	r = Fn2162(m, q, l1, 2)
	a = m.M
	if r != 0 {
		e = d
		f = r | r>>31
		goto a
	}
H:
	ad = ac + -1
	if ad != 0 {
		d = d + 8
		ac = ad
		goto r
	}
	goto h
	goto h
}
func Fn2486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bo, d, k, u, v, w, ae, af, ag, x, ah, bp, ai, y, z, aj int32
	var c, o, A, ak, al, am, an, bq, br, ao, ap, bs, bt, aq, B, C int32
	var bu, g, bv, ar, p, bw, bx, b, q, as, D, E, at, au, av, F int32
	var aw, by, ax, G, H, ay, az, aA, I, J, aB, aC, aD, K, aE, bz int32
	var aF, L, N, bA, aG, aH, bB, aI, bC, bD, bE, aJ, aK, aL, aM, aN int32
	var O, bF, bG, e, P, Q, bH, aO, bI, aP, bJ, aQ, aR, aS, bK, l int32
	var r, R, bL, aT, bM, s, S, aU, aV, aW, n, T, aX, aY, bN, U int32
	var V, W, X, bO, aZ, h, a0, bP, Y, a1, bQ, f, a2, i, bR, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bS, bd, Z, aa, t, ab, be int32
	var bf, bT, ac, bg, bh, bi, bj, bk, bl, ad, bm, bU, bn, bV, j int32
	bo = m.G0
	d = bo - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20213584 {
		c = k
		goto j
	}
	if k == 20214160 {
		c = k
		goto j
	}
	u = 20213584
	v = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if v != 0 {
		goto t
	}
	w = k
u:
	if w != u {
		goto v
	}
	z = 1
k:
	if z != 0 {
		goto w
	}
	aj = 20214160
x:
	c = aj
j:
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(c+84)))
	ak = 1
	al = int32(uint32(A)>>14)&ak + base.B2i32(A&24 != o)
	am = 3
	an = al << (uint(am) % 32)
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = (bq + br*ak + am) & -4
	if A&4 == o {
		B = ao
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+444)))
	bs = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	aq = bs + bt
	B = ao + aq<<2 + (aq+3)&-4 + 4
y:
	C = Fn2372(m, B+an)
	a = m.M
	if C != 0 {
		goto z
	}
	bu = Fn4137(m)
	a = m.M
	b = bu
A:
	if b == 0 {
		j = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20213584 {
		goto c
	}
	if q == 20214160 {
		goto c
	}
	as = 20213584
	D = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if D != 0 {
		goto B
	}
	E = q
C:
	if E != as {
		goto D
	}
	H = 1
l:
	if H != 0 {
		goto c
	}
	ay = l1 + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 20214160
	I = *(*int32)(unsafe.Add(a, uint32(az+172)))
	if I != 0 {
		goto E
	}
	J = az
F:
	if J != aA {
		goto G
	}
	N = 1
m:
	if N == 0 {
		goto H
	}
c:
	bA = Fn2476(m, b, l1)
	a = m.M
	t = bA
d:
	if -1 < t {
		goto I
	}
J:
	ab = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < be {
		j = ab
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		j = ab
		goto a
	}
	Fn2144(m, b)
	a = m.M
	j = ab
a:
	m.G0 = d + 16
	return j
e:
	z = y
	goto k
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if ag < 1 {
		y = af
		goto e
	}
	x = v + 16
	ah = ag
K:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp == u {
		goto L
	}
	ai = ah + -1
	if ai == 0 {
		y = af
		goto e
	}
	x = x + 4
	ah = ai
	goto K
M:
	y = 0
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if ae != 0 {
		w = ae
		goto u
	}
	goto M
L:
	z = 1
	goto k
w:
	aj = u
	goto x
z:
	if al == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
N:
	g = C + an
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if bv&64 == 0 {
		goto O
	}
	Fn4218(m, g)
	a = m.M
O:
	ar = B + -8
	if ar == 0 {
		goto P
	}
	base.MemoryFill(m, g+8, int32(0), ar)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bw != 0 {
		goto Q
	}
	if 1073741823 < p {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
R:
	Fn2197(m, g)
	a = m.M
S:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if bx&4 == 0 {
		goto T
	}
	Fn1893(m, g, c)
	a = m.M
T:
	b = g
	goto A
Q:
	if 1073741823 < p {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
U:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = o
	goto S
I:
	bT = Fn2497(m, b, l0)
	a = m.M
	if -1 < bT {
		goto V
	}
	ac = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		j = ac
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		j = ac
		goto a
	}
	Fn2144(m, b)
	a = m.M
	j = ac
	goto a
H:
	aG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aG == 20190240 {
		goto W
	}
	if aG != 20193232 {
		goto X
	}
W:
	aH = 8
	bB = *(*int32)(unsafe.Add(a, uint32(b+aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+aH)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if (bB+aI)*5 < bC*3 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bE = Fn2437(m, b, (bD+aI)<<1)
	a = m.M
	if bE != 0 {
		goto J
	}
Y:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
Z:
	aK = d + 12
	aL = d + 8
	aM = 4
	aN = d + aM
	O = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	if O == 20193232 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bF&536870912 != 0 {
		goto f
	}
	bG = Fn2627(m, O, 20193232)
	a = m.M
	if bG != 0 {
		goto f
	}
	a0 = 0
aa:
	if a0 == 0 {
		t = aJ
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
ab:
	bQ = Fn2436(m, b, Y, bP)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	t = -1
	goto d
g:
	H = G
	goto l
B:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if av < 1 {
		G = au
		goto g
	}
	F = D + 16
	aw = av
ac:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if by == as {
		goto ad
	}
	ax = aw + -1
	if ax == 0 {
		G = au
		goto g
	}
	F = F + 4
	aw = ax
	goto ac
ae:
	G = 0
	goto g
D:
	at = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if at != 0 {
		E = at
		goto C
	}
	goto ae
ad:
	H = 1
	goto l
h:
	N = L
	goto m
E:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if aD < 1 {
		L = aC
		goto h
	}
	K = I + 16
	aE = aD
af:
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if bz == aA {
		goto ag
	}
	aF = aE + -1
	if aF == 0 {
		L = aC
		goto h
	}
	K = K + 4
	aE = aF
	goto af
ah:
	L = 0
	goto h
G:
	aB = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if aB != 0 {
		J = aB
		goto F
	}
	goto ah
ag:
	N = 1
	goto m
X:
	f = Fn571(m, l1)
	a = m.M
	if f != 0 {
		goto ai
	}
	aa = -1
n:
	t = aa
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if P == 0 {
		goto aj
	}
	Q = 0
	if e < Q {
		h = Q
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bH <= e {
		h = Q
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO+5))))
	aP = P + 4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aQ = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+bJ<<(uint(aQ)%32)+e))))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(int64(aO)+int64(int32(1)<<(uint(bI)%32)))+aR<<3+20)))
	bK = *(*int32)(unsafe.Add(a, uint32(aP+aR<<(uint(aQ)%32))))
	U = aS + 12
	V = e
	W = bK
	X = aS
o:
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = V + 1
	if aL == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
ak:
	if aN == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
al:
	aZ = 1
	if d == 0 {
		h = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	h = aZ
b:
	a0 = h
	goto aa
aj:
	l = 0
	if e < l {
		h = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	R = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if R <= e {
		h = l
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	aT = int32(int64(r)+int64(int32(1)<<(uint(bL)%32))) + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	if bM == 0 {
		goto am
	}
	s = aT + e<<3
	S = e
an:
	aU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aU != 0 {
		goto ao
	}
	aV = S + 1
	if R != aV {
		s = s + 8
		S = aV
		goto an
	}
	h = l
	goto b
am:
	n = aT + e*12
	T = e
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aX != 0 {
		goto aq
	}
	aY = T + 1
	if R != aY {
		n = n + 12
		T = aY
		goto ap
	}
	h = l
	goto b
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	U = aW + 12
	V = S
	W = aU
	X = aW
	goto o
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	U = n
	V = T
	W = aX
	X = bN
	goto o
ai:
	a2 = Fn572(m, f)
	a = m.M
	if a2 == 0 {
		goto p
	}
	i = a2
ar:
	bR = Fn2470(m, b, i)
	a = m.M
	if bR == 0 {
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	a5 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		Z = a5
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		Z = a5
		goto i
	}
	Fn2144(m, i)
	a = m.M
	aa = -1
	goto n
i:
	aa = Z
	goto n
p:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	bS = Fn4117(m)
	a = m.M
	if bS != 0 {
		goto at
	}
	bd = 0
au:
	Z = bd
	goto i
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	ba = Fn572(m, f)
	a = m.M
	if ba != 0 {
		i = ba
		goto ar
	}
	goto p
at:
	bd = -1
	goto au
V:
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+3836)))
	bk = bj + 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = b + -8
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = b + -4
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | bU&3
	bn = bi + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	j = b
	goto a
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, e, w, ad, f, x, y, k, g, z, A, l, n, B, ae, C int32
	var o, D, E, p, b, af, F, c, G, ag, ah, ai, h, q, H, i int32
	var I, d, J, K, aj, r, L, N, ak, O, P, al, am, an, Q, s int32
	var R, t, ao, S, T, ap, aq, ar, U, as, at, au, u, av, aw, ax int32
	var ay, az, V, aA, aB, aC, W, v, X, Y, aD, Z, aE, aF, aa, aG int32
	var ab, j int32
	_, _, _ = ae, ah, az
	ac = m.G0
	e = ac - 16
	m.G0 = e
	w = l1 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 20217284
d:
	f = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == f {
		p = f
		b = f
		goto e
	}
	k = 0
	g = y
	z = k
	A = k
	l = x + 8
	n = k
f:
	B = n + 1
	ae = base.B2i32(g == 16945670)
	if g == 16945670 {
		goto g
	}
	C = n
h:
	if g == 16945670 {
		goto i
	}
	o = z
j:
	D = A + 1
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E != 0 {
		g = E
		z = o
		A = D
		l = l + 8
		n = C
		goto f
	}
	p = o
	b = D
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if af&16 != 0 {
		u = f
		goto k
	}
	F = b - p + 1
	if 107374182 < uint32(F) {
		goto b
	}
	c = Fn2362(m, F*20)
	a = m.M
	if c == 0 {
		goto b
	}
	G = 0
	if G < b {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
m:
	N = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1+N))) = ak
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = 1124
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 1125
	O = 20
	P = 4
	*(*int32)(unsafe.Add(a, uint32(l1+O))) = P
	*(*int32)(unsafe.Add(a, uint32(l1+128))) = 20216096
	*(*int32)(unsafe.Add(a, uint32(l1+156))) = 1126
	*(*int32)(unsafe.Add(a, uint32(l1+116))) = 20215216
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = c
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = 1127
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = l3 | 16384
	al = *(*int32)(unsafe.Add(a, uint32(l2+P)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = al
	am = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = (b+(am^-1))<<2 + O
	an = Fn4217(m, l1)
	a = m.M
	if an == 0 {
		goto c
	}
	Q = l1 + -8
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	if s == 0 {
		goto c
	}
	R = -4
	t = l1 + R
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	S = ao & R
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	T = s + 4
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap&3 | S
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	U = ar + 3824
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = as + -1
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at & 1
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < au {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
n:
	u = c
k:
	av = Fn4809(m)
	a = m.M
	aw = Fn2717(m, l0, l1, 1, base.B2i32(l0 == av))
	a = m.M
	if -1 < aw {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	az = Fn4103(m, ay, 16858965, e)
	a = m.M
p:
	ab = -1
	if u == 0 {
		j = ab
		goto a
	}
	Fn2365(m, u)
	a = m.M
	j = ab
a:
	m.G0 = e + 16
	return j
g:
	C = B
	goto h
i:
	o = B
	goto j
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	h = ai
	q = 16
	H = b
	i = G
q:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == 16945670 {
		r = i
		goto r
	}
	d = c + i*20
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = J
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	K = 4
	*(*int32)(unsafe.Add(a, uint32(d+K))) = 6
	aj = *(*int32)(unsafe.Add(a, uint32(h+K)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aj
	r = i + J
r:
	L = H + -1
	if L != 0 {
		h = h + 8
		q = q + 4
		H = L
		i = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+r*20))) = 0
	goto m
b:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn1132(m, ag)
	a = m.M
	j = -1
	goto a
o:
	V = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if aA&2 == V {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	W = aC + -1
	v = aB + W*28
	X = v + 91548
	if 10 < uint32(W) {
		goto t
	}
	Y = v + 97240
u:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	if aD == l1 {
		goto v
	}
	Z = Y
w:
	aE = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	aa = aE
x:
	aG = Fn2547(m, l2, aa, b, p)
	a = m.M
	if -1 < aG {
		j = V
		goto a
	}
	goto p
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	aa = aF
	goto x
t:
	Y = X
	goto u
v:
	Z = X
	goto w
}
func Fn2597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ad, z, A, ae, af, ag, b, ah, ai, B, f, aj, ak, al, am int32
	var an, i, j, ao, ap, aq, o, ar, as, C, D, g, E, F, p, at int32
	var G, q, h, H, k, d, r, I, J, K, L, s, N, t, O, l int32
	var u, v, P, Q, R, au, S, T, U, w, e, V, n, W, X, Y int32
	var Z, aa, x, ab, av, ac, aw, y int32
	_, _ = ah, al
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 == 1 {
		goto e
	}
	if c != 0 {
		goto c
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ad != 20216096 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto f
	}
	return l0
c:
	A = 20309452
	if l1 < 1 {
		y = A
		goto a
	}
	if c == 0 {
		y = A
		goto a
	}
	ae = base.I32_div_u_s(int32(2147483647), l1)
	if c <= ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn1132(m, af)
	a = m.M
	return ag
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	return l0
a:
	return y
g:
	b = c * l1
	if !(-1 < b) {
		ah = 0
		ai = m.G0
		B = 16
		f = ai - B
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f))) = 16960884
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		ak = *(*int32)(unsafe.Add(a, _consts[6]))
		al = Fn4108(m, aj, ak, 16879944, f)
		a = m.M
		m.G0 = f + B
		return 0
	}
	if 20 < uint32(b) {
		goto h
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	i = an + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if j == am {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = ap + -1
	Fn2197(m, j)
	a = m.M
	q = j
i:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	h = q
j:
	H = 16
	k = l0 + H
	d = h + H
	if c != 1 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto l
	}
	J = I + l1
	if 1073741823 < J {
		goto m
	}
	K = J
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
l:
	L = d + b<<2
	if uint32(L) <= uint32(d) {
		goto b
	}
	s = d
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	N = s + 4
	if uint32(N) < uint32(L) {
		s = N
		goto o
	}
b:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = h + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = h + -4
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | av&3
	ac = X + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	y = h
	goto a
p:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn1132(m, at)
	a = m.M
	if G != 0 {
		h = G
		goto j
	}
	return 0
d:
	aq = 20216096
	if -1 < b {
		goto q
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	p = 0
r:
	if p != 0 {
		q = p
		goto i
	}
	return 0
h:
	if 536870907 < uint32(b) {
		goto p
	}
	goto d
q:
	o = 0
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	C = 3
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Fn4221(m, (ar+as*b+C)&-4, (int32(uint32(D)>>14)&1+base.B2i32(D&24 != o))<<(uint(C)%32))
	a = m.M
	if g == o {
		F = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = aq
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = E + 1
t:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	F = g
s:
	p = F
	goto r
k:
	t = c << 2
	O = k + t
	if uint32(O) <= uint32(k) {
		goto u
	}
	l = k
	u = d
v:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		S = v
		goto w
	}
	Q = P + l1
	if 1073741823 < Q {
		goto x
	}
	R = Q
y:
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	S = au
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	T = 4
	U = l + T
	if uint32(U) < uint32(O) {
		l = U
		u = u + T
		goto v
	}
u:
	w = b << 2
	if w <= t {
		goto b
	}
	e = t
z:
	V = w - e
	if e < V {
		goto A
	}
	n = V
B:
	if n == 0 {
		goto C
	}
	base.MemoryCopy(m, d+e, d, n)
C:
	W = n + e
	if W < w {
		e = W
		goto z
	}
	goto b
m:
	K = 1342177280
	goto n
x:
	R = 1342177280
	goto y
A:
	n = e
	goto B
}
func Fn2730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, e, N, f, g, q, r, h, s, O, t, u, i, j, v int32
	var w, k, x, P, y, z, A, Q, b, R, S, T, l, n, B, C int32
	var o, D, U, E, F, G, H, p, V, I, J, W, X, K, Y, Z int32
	var aa, c int32
	_, _ = V, aa
	L = m.G0
	d = L - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if -1 < N {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if f != 0 {
		goto h
	}
	g = l1
i:
	if g == l0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if q != 0 {
		g = q
		goto i
	}
	if l0 == 20217688 {
		goto d
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if i != 0 {
		goto j
	}
	j = e
k:
	if j == l0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if v != 0 {
		j = v
		goto k
	}
	if l0 == 20217688 {
		goto e
	}
g:
	A = 0
	Q = Fn2158(m, l1, 20277432, d+12)
	a = m.M
	if Q < A {
		c = A
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	if -1 < S {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == T {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if l != 0 {
		goto l
	}
	n = b
m:
	if n == l0 {
		c = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto m
	}
	if l0 == 20217688 {
		c = b
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H+84)))
	V = base.B2i32(-1 < p)
	if -1 < p {
		goto n
	}
	I = l1
o:
	J = 12
	W = *(*int32)(unsafe.Add(a, uint32(I+J)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if -1 < p {
		goto p
	}
	K = 16917849
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4103(m, Z, 17019407, d)
	a = m.M
	c = Y
a:
	m.G0 = d + 16
	return c
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= 1073741823 {
		goto r
	}
	c = l1
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r < 1 {
		goto c
	}
	h = f + 16
	s = r
s:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == l0 {
		goto d
	}
	t = s + -1
	if t == 0 {
		goto c
	}
	h = h + 4
	s = t
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	c = e
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if w < 1 {
		goto g
	}
	k = i + 16
	x = w
t:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P == l0 {
		goto e
	}
	y = x + -1
	if y == 0 {
		goto g
	}
	k = k + 4
	x = y
	goto t
l:
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if C < 1 {
		goto b
	}
	o = l + 16
	D = C
u:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U == l0 {
		c = b
		goto a
	}
	E = D + -1
	if E != 0 {
		o = o + 4
		D = E
		goto u
	}
	goto b
n:
	I = H
	goto o
p:
	K = 16905797
	goto q
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, aE, K, aF, aG, aH, aI, h, r, L, aJ, s, aK, aL, b int32
	var t, u, N, O, v, P, aM, Q, w, x, R, S, y, T, aN, U int32
	var aO, aP, aQ, aR, aS, aT, aU, V, W, aV, X, aW, aX, aY, aZ, k int32
	var l, a0, a1, Y, e, Z, aa, ab, ac, ad, z, ae, a2, af, a3, i int32
	var A, f, a4, a5, B, ag, g, ah, ai, aj, a6, C, ak, j, al, n int32
	var o, am, p, a7, an, a8, ao, a9, D, ba, ap, aq, ar, E, F, as int32
	var bb, at, au, G, bc, bd, H, av, I, aw, q, be, ax, bf, ay, bg int32
	var az, aA, aB, J, aC, bh, c int32
	_, _, _ = aI, aS, be
	aD = m.G0
	d = aD - 32
	m.G0 = d
	if l1 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aE, 16912997)
	a = m.M
	c = -1
a:
	m.G0 = d + 32
	return c
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(K+84)))
	if !(aF < 0) {
		aG = *(*int32)(unsafe.Add(a, uint32(K+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = aG
		aH = *(*int32)(unsafe.Add(a, _consts[0]))
		aI = Fn4103(m, aH, 16801575, d)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16964689
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	h = -1
	r = 16
	L = d + r
	aJ = m.G0
	s = aJ - r
	m.G0 = s
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	aL = Fn5018(m, aK, 16965161, 16984598, L)
	a = m.M
	m.G0 = s + r
	if aL < 0 {
		c = h
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if t != 0 {
		goto l
	}
	u = l1
m:
	if u == 20198044 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if N != 0 {
		u = N
		goto m
	}
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aO&1 != 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aP&1 == 0 {
		goto c
	}
n:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn4103(m, aR, 16842205, aQ)
	a = m.M
	c = h
	goto a
c:
	aT = Fn2758(m, b, l1, 16964689, 1)
	a = m.M
	if aT == 0 {
		c = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if aU&4 == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if V != 0 {
		A = V
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(W+16)))
	X = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	if aW == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W+444)))
	aY = Fn1895(m, aX, X)
	a = m.M
	i = aY
g:
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = i
	if i == 0 {
		c = h
		goto a
	}
	A = i
p:
	f = *(*int32)(unsafe.Add(a, uint32(A+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	if f != l0+a5 {
		q = 0
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ag = B << 2
	g = Fn2362(m, ag+(B+3)&508+4)
	a = m.M
	if g == 0 {
		goto r
	}
	ah = 1
	ai = g + ah
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ah))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a6)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == aj {
		goto s
	}
	ak = 4
	base.MemoryCopy(m, g+ag+ak, f+C<<2+ak, C)
s:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 0 {
		goto h
	}
	al = j & 3
	if uint32(j) < 4 {
		aq = 0
		goto t
	}
	n = 0
u:
	o = g + n
	am = 4
	p = f + n
	a7 = *(*int32)(unsafe.Add(a, uint32(p+am)))
	*(*int32)(unsafe.Add(a, uint32(o+am))) = a7
	an = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(p+an)))
	*(*int32)(unsafe.Add(a, uint32(o+an))) = a8
	ao = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(p+ao)))
	*(*int32)(unsafe.Add(a, uint32(o+ao))) = a9
	D = 16
	ba = *(*int32)(unsafe.Add(a, uint32(p+D)))
	*(*int32)(unsafe.Add(a, uint32(o+D))) = ba
	ap = n + D
	if j<<2&1008 != ap {
		n = ap
		goto u
	}
	if al == 0 {
		goto h
	}
	aq = j & 252
t:
	ar = aq<<2 + 4
	E = f + ar
	F = g + ar
	as = al
v:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	at = 4
	au = as + -1
	if au != 0 {
		E = E + at
		F = F + at
		as = au
		goto v
	}
h:
	*(*int32)(unsafe.Add(a, uint32(A+28))) = g
	G = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	H = l0 + bd
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(G)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if av == G {
		q = G
		goto d
	}
	I = 0
	aw = av << 2
	if aw == I {
		q = I
		goto d
	}
	base.MemoryFill(m, H+4, int32(0), aw)
	q = I
d:
	ax = q
w:
	if ax < 0 {
		c = h
		goto a
	}
o:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bf&2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ay {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if bg&2 == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	aB = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if J != 0 {
		goto j
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if w != 0 {
		goto x
	}
	x = b
y:
	if x == 20198044 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if R == 0 {
		goto b
	}
	x = R
	goto y
l:
	O = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if O < 1 {
		goto b
	}
	v = t + 16
	P = O
z:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == 20198044 {
		goto f
	}
	Q = P + -1
	if Q == 0 {
		goto b
	}
	v = v + 4
	P = Q
	goto z
x:
	S = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if S < 1 {
		goto b
	}
	y = w + 16
	T = S
A:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if aN == 20198044 {
		goto c
	}
	U = T + -1
	if U != 0 {
		y = y + 4
		T = U
		goto A
	}
	goto b
q:
	aZ = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	if l == aZ {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = a1 + -1
	Fn2197(m, l)
	a = m.M
	e = l
C:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	ae = e + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | a2&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z
	af = aa + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	i = e
	goto g
B:
	Y = Fn4220(m, 20190240)
	a = m.M
	if Y != 0 {
		e = Y
		goto C
	}
	Fn1777(m, 20193444)
	a = m.M
	i = 0
	goto g
r:
	be = Fn4137(m)
	a = m.M
	ax = -1
	goto w
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[41]))))
	if aC == 255 {
		c = aB
		goto a
	}
	bh = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[41]))) = uint8(bh)
	c = aB
	goto a
	goto j
}
func Fn3092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, D, c, X, Y, Z, aa, ab, i, E, F, q, G, H, I, J int32
	var j, d, ac, ad, ae, af, ag, f, K, ah, L, k, x, h, N, ai int32
	var l, e, aj, ak, g, O, y, al, am, P, r, n, z, Q, s, an int32
	var o, R, t, ao, u, S, A, p, T, v, ap, U, V, aq, ar, b int32
	var as, B, at, au, C, av, w int32
	_ = ak
	W = m.G0
	D = 16
	c = W - D
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&D != 0 {
		goto j
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn3052(m, 16885718)
	a = m.M
	if i == Z {
		goto c
	}
	Fn4107(m, ab, aa, i)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	w = 0
d:
	m.G0 = c + 16
	return w
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = 96
	if q&G != G {
		goto k
	}
	H = l0 + 20
	if H == 0 {
		goto f
	}
	J = 8
	j = H
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if -1 < d {
		goto m
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ad, 16907759)
	a = m.M
	h = ac
a:
	w = h
	goto d
f:
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	N = 28
p:
	l = l0 + N
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch int32(uint32(q)>>2)&7 + -1 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	if e < 1073741824 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = Fn1132(m, aj)
	a = m.M
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	b = O
b:
	if b != 0 {
		goto w
	}
	w = 0
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
		goto f
	}
	J = 20
	j = I
	goto l
m:
	if j == 0 {
		goto x
	}
	if d == 1 {
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		h = ae*24 + 20268852
		goto a
	}
x:
	if d == 0 {
		h = 20268832
		goto a
	}
	if !(uint32(d) < 2147483631) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ag, 16928966)
		a = m.M
		h = af
		goto a
	}
	f = Fn2372(m, d+17)
	a = m.M
	if f == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = K + 1
z:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(ah)
	k = f
A:
	if j == 0 {
		x = k
		goto e
	}
	if d == 0 {
		x = k
		goto e
	}
	base.MemoryCopy(m, k+16, j, d)
	h = k
	goto a
e:
	h = x
	goto a
y:
	L = Fn4137(m)
	a = m.M
	if L != 0 {
		k = L
		goto A
	}
	x = 0
	goto e
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = ai
	goto q
o:
	N = 20
	goto p
t:
	ar = Fn3096(m, l0, l, e, l1, l2, c+12)
	a = m.M
	b = ar
	goto b
r:
	aq = Fn3095(m, l0, l, e, l1, l2, c+12)
	a = m.M
	b = aq
	goto b
s:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(g+256)))
	if y == 0 {
		P = g
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+264)))
	if al == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(y+20)))
	r = am
D:
	if 1 <= e {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	b = g
	goto b
u:
	g = Fn743(m, e<<1, 0)
	a = m.M
	if g != 0 {
		goto B
	}
	goto v
g:
	r = P
	goto D
C:
	P = y + 16
	goto g
E:
	if e == 1 {
		p = r
		T = 0
		goto h
	}
	n = r
	z = 0
F:
	Q = l + z
	s = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if s < 0 {
		goto G
	}
	o = n + 1
	R = s
H:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	t = int32(*(*int8)(unsafe.Add(a, uint32(Q+1))))
	if -1 < t {
		goto I
	}
	ao = t & 191
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(ao)
	u = o + 2
	S = int32(uint32(t&192)>>6) | -64
J:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(S)
	A = z + 2
	if e&2147483646 != A {
		n = u
		z = A
		goto F
	}
	if e&1 != 0 {
		p = u
		T = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	b = g
	goto b
h:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l+T))))
	if -1 < v {
		goto K
	}
	ap = v & 191
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ap)
	U = p + 2
	V = int32(uint32(v&192)>>6) | -64
L:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	b = g
	goto b
G:
	an = s & 191
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(an)
	o = n + 2
	R = int32(uint32(s&192)>>6) | -64
	goto H
I:
	u = o + 1
	S = t
	goto J
K:
	U = p + 1
	V = v
	goto L
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if B == 0 {
		C = b
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if at == 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = au
i:
	av = Fn744(m, b, as-C)
	a = m.M
	w = av
	goto d
M:
	C = B + 16
	goto i
}
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, f, y, g, i, j, r, z, A, d, k, b, l, c, B, C int32
	var s, t, D, E, F, n, o, G, H, I, J, e, u, p, v, w int32
	var K, L, q, x int32
	h = 0
	f = h
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if y != 0 {
		f = f + 4
		goto d
	}
	g = (f + 0) >> 2
	switch l5 + -1 {
	case 0:
		i = h
		j = 0
		goto a
	case 1:
		goto e
	default:
		x = -3
	case 5:
		goto f
	}
g:
	return x
a:
	if g <= 536870910 {
		goto h
	}
	return -1
f:
	i = h
	j = 1
	goto a
e:
	i = 1
	j = 0
	goto a
h:
	r = g<<2 + 4
	if l4 == 0 {
		goto i
	}
	z = Fn2358(m, r)
	a = m.M
	d = z
j:
	if d != 0 {
		goto k
	}
	return -1
i:
	A = Fn2362(m, r)
	a = m.M
	d = A
	goto j
k:
	if g < 1 {
		p = d
		goto l
	}
	k = l0
	b = d
	l = 0
m:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(c) <= 127 {
		goto c
	}
	if 2047 < uint32(c) {
		goto n
	}
	B = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(B)
	C = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	e = b + 2
b:
	u = l + 1
	if g != u {
		k = k + 4
		b = e
		l = u
		goto m
	}
	p = e
l:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(v)
	w = p - d + 1
	if l4 == v {
		goto o
	}
	K = Fn2360(m, d, w)
	a = m.M
	q = K
p:
	if q != 0 {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
r:
	if l4 == 0 {
		goto s
	}
	Fn2361(m, d)
	a = m.M
	return -1
c:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	e = b + 1
	goto b
n:
	if j|base.B2i32(c&-2048 != 55296) != 0 {
		goto t
	}
	if i&base.B2i32(c&57216 == 56448) != 0 {
		goto c
	}
	if l2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
u:
	if l3 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16862645
v:
	if l4 == 0 {
		goto w
	}
	Fn2361(m, d)
	a = m.M
	return -2
t:
	if 65535 < uint32(c) {
		goto x
	}
	s = 63
	t = 128
	D = c&s | t
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(D)
	E = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	F = int32(uint32(c)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(F)
	e = b + 3
	goto b
w:
	Fn2365(m, d)
	a = m.M
	return -2
x:
	n = 63
	o = 128
	G = c&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(G)
	H = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	I = int32(uint32(c)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(I)
	J = int32(uint32(c)>>12)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(J)
	e = b + 4
	goto b
o:
	L = Fn2364(m, d, w)
	a = m.M
	q = L
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	x = 0
	goto g
s:
	Fn2365(m, d)
	a = m.M
	return -1
}
func Fn3137(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, P, Q, R, j, y, z, n, A, S, e, c, T, o, U int32
	var V, W, X, Y, g, B, Z, C, k, p, h, D, aa, ab, ac, f int32
	var q, ad, ae, E, r, b, s, F, t, u, af, ag, ah, d, G, ai int32
	var aj, ak, al, am, an, v, ao, H, ap, aq, ar, as, at, au, I, av int32
	var aw, i, ax, ay, az, aA, aB, aC, J, aD, aE, aF, aG, aH, l, K int32
	var L, w, aI, aJ, x, aK int32
	_, _ = ak, av
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto g
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn3052(m, 16885718)
	a = m.M
	if j == P {
		goto b
	}
	Fn4107(m, R, Q, j)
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
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n&32 == 0 {
		goto h
	}
	if n&64 != 0 {
		goto i
	}
	A = 28
j:
	e = l0 + A
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	return T
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = S
	goto k
i:
	A = 20
	goto j
l:
	o = int32(uint32(n)>>2) & 7
	if o != 1 {
		goto m
	}
	if -1 < c {
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, V, 16907759)
	a = m.M
	h = U
a:
	return h
m:
	D = o<<1 + 2
	aa = base.I32_div_u_s(int32(2147483647), D)
	if c <= aa {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1132(m, ab)
	a = m.M
	return ac
n:
	if e == 0 {
		goto p
	}
	if c == 1 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		h = W*24 + 20268852
		goto a
	}
p:
	if c == 0 {
		h = 20268832
		goto a
	}
	if !(uint32(c) < 2147483631) {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, Y, 16928966)
		a = m.M
		h = X
		goto a
	}
	g = Fn2372(m, c+17)
	a = m.M
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = B + 1
r:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+16))) = uint8(Z)
	k = g
s:
	if e == 0 {
		p = k
		goto c
	}
	if c == 0 {
		p = k
		goto c
	}
	base.MemoryCopy(m, k+16, e, c)
	h = k
	goto a
c:
	h = p
	goto a
q:
	C = Fn4137(m)
	a = m.M
	if C != 0 {
		k = C
		goto s
	}
	p = 0
	goto c
o:
	f = Fn743(m, c*D, 0)
	a = m.M
	if f == 0 {
		return 0
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if q == 0 {
		E = f
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if ad == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+20)))
	r = ae
u:
	if c < 1 {
		L = r
		goto v
	}
	b = r
	s = e
	F = c
	t = e
	u = e
w:
	switch o + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	d = ah
z:
	if 255 < uint32(d) {
		goto A
	}
	G = d
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	l = b + 1
e:
	K = F + -1
	if K != 0 {
		b = l
		s = s + 4
		F = K
		t = t + 1
		u = u + 2
		goto w
	}
	L = l
v:
	w = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if w == 0 {
		x = f
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aI == 0 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w+20)))
	x = aJ
f:
	aK = Fn744(m, f, L-x)
	a = m.M
	return aK
d:
	r = E
	goto u
t:
	E = q + 16
	goto d
A:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ai)
	if 65535 < uint32(d) {
		goto D
	}
	aj = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aj)
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(d)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	v = 15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(d)>>8)&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ao)
	H = 4
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>(uint(H)%32))&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+d&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(as)
	l = b + 6
	goto e
y:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	d = ag
	goto z
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = af
	goto B
D:
	at = 48
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(at)
	au = 12373
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(au)
	I = 4
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	i = 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>20)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>16)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[19]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(d)>>12)&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	J = 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>(uint(J)%32))&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(d)>>(uint(I)%32))&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[19]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+d&i))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(aH)
	l = b + 10
	goto e
C:
	x = w + 16
	goto f
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, S, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20228640 {
		goto n
	}
	if q != 20228852 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20228640 {
		goto p
	}
	if t != 20228852 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn860(m, S, b, c, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, P, 16804332)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, Q, 16804332)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 20228640 {
		goto s
	}
	if z != 20228852 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 20198636 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, R, 16804332)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20228640 {
		goto n
	}
	if q != 20228852 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20228640 {
		goto p
	}
	if t != 20228852 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	i = Fn538(m, b, c, d, 17039137)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, P, 16804332)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, Q, 16804332)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 20228640 {
		goto s
	}
	if z != 20228852 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 20198636 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, R, 16804332)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20228640 {
		goto n
	}
	if q != 20228852 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 20198636 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20228640 {
		goto p
	}
	if t != 20228852 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 20198636 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	i = Fn553(m, b, c, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, P, 16804332)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, Q, 16804332)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 20228640 {
		goto s
	}
	if z != 20228852 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 20198636 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, R, 16804332)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, N, b, f, r, O, l, s, P, Q, R, S, T, n, U int32
	var V, t, W, X, o, c, u, d, v, Y, Z, w, x, aa, g, ab int32
	var ac, y, z, ad, h, ae, af, A, B, ag, i, ah, ai, C, D, aj int32
	var j, ak, al, E, F, am, k, an, ao, G, H, e, I, J, K, L int32
	_, _ = S, W
	if l1 == 0 {
		return 20198636
	}
	p = 16879720
	q = 0
	N = m.G0
	b = N - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(r) <= uint32(b) {
		n = q
		goto e
	}
	if uint32(b) < uint32(r+-16384) {
		n = q
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(b) < uint32(O) {
		goto l
	}
	l = f + 44
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	Q = base.I32_div_s(P-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	S = Fn4108(m, f, R, 16857192, b+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T + -1
m:
	n = base.B2i32(s == 0)
e:
	m.G0 = b + 112
	if n != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	o = 0
	c = Fn2626(m, X, o, o)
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	Z = Fn2171(m, c, Y, d)
	a = m.M
	if Z == -1 {
		e = d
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
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn3540(m, l0, aa)
	a = m.M
	if g == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ac = Fn2171(m, c, ab, g)
	a = m.M
	if ac == -1 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn1648(m, ad)
	a = m.M
	if h == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	af = Fn2171(m, c, ae, h)
	a = m.M
	if af < 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1648(m, ag)
	a = m.M
	if i == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	ai = Fn2171(m, c, ah, i)
	a = m.M
	if ai < 0 {
		e = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1648(m, aj)
	a = m.M
	if j == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	al = Fn2171(m, c, ak, j)
	a = m.M
	if al < 0 {
		e = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1648(m, am)
	a = m.M
	if k == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ao = Fn2171(m, c, an, k)
	a = m.M
	if ao < 0 {
		e = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	return c
b:
	return 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	V = base.I32_div_s(U-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	t = b + 32
	W = Fn12657(m, t, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = u
	goto o
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
c:
	goto d
	goto d
}
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, h, a0, a1, a2, a3, G, H, I, p, q, a4, a5, J, c, K int32
	var L, N, O, P, Q, R, S, C, T, a6, U, a7, r, s, l, V int32
	var a8, a9, t, W, ba, i, X, Y, D, Z, aa, bb, bc, ab, ac, b int32
	var ad, bd, ae, af, ag, ah, u, be, ai, aj, ak, al, am, bf, an, bg int32
	var v, ao, ap, bh, w, aq, ar, x, y, bi, bj, as, d, at, au, av int32
	var aw, ax, ay, az, aA, E, aB, bk, aC, bl, z, A, aD, F, j, aE int32
	var bm, n, aF, k, aG, bn, f, bo, aH, aI, aJ, o, aK, aL, aM, aN int32
	var aO, aP, bp, bq, g, B, aQ, aR, aS, aT, aU, aV, aW, e int32
	var aX, aY, br, bs int64
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a0 == 20233416 {
		goto n
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a2, 16949973)
	a = m.M
	e = a1
a:
	m.G0 = h + 16
	return e
n:
	a3 = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+136)))
	if H != 0 {
		l = H
		goto f
	}
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	if q == I {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50]))) = a5 + -1
	Fn2197(m, q)
	a = m.M
	c = q
p:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aX
	*(*int64)(unsafe.Add(a, uint32(c+8))) = aX
	K = Fn4292(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	if K != 0 {
		goto q
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = L
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		r = L
		goto c
	}
	Fn2144(m, c)
	a = m.M
	s = 0
r:
	if s != 0 {
		goto s
	}
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	V = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l+V)))
	a9 = Fn4294(m, a8, l0, h+V)
	a = m.M
	if a9+-1 < 0 {
		e = a3
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != 0 {
		goto t
	}
	i = 0
g:
	X = 20233756
	Y = 0
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	if D&4 == Y {
		ac = Z
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	bb = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bb + bc
	ac = Z + ab<<2 + (ab+3)&-4 + 4
u:
	b = Fn4221(m, ac, (int32(uint32(D)>>14)&1+base.B2i32(D&24 != Y))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = X
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = ad + 1
v:
	Fn2197(m, b)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bd&4 == 0 {
		goto h
	}
	Fn1893(m, b, X)
	a = m.M
h:
	if b == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < af {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	if i == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
j:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	u = b + -8
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == ah {
		goto y
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(G+136))) = s
	l = s
	goto f
c:
	s = r
	goto r
o:
	J = Fn4220(m, 20233072)
	a = m.M
	if J == 0 {
		r = I
		goto c
	}
	c = J
	goto p
q:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	C = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = C
	T = c + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | a6&3
	U = P + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	r = c
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		i = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = ba
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	if b != 0 {
		goto z
	}
	e = 0
	goto a
y:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = b + -4
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bf&3
	an = ai + 3824
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = u
	goto i
z:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bh
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(w+136)))
	if aq != 0 {
		aD = aq
		goto A
	}
	ar = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	if y == ar {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50]))) = bj + -1
	Fn2197(m, y)
	a = m.M
	d = y
C:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d+16))) = aY
	*(*int64)(unsafe.Add(a, uint32(d+8))) = aY
	at = Fn4292(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = at
	if at != 0 {
		goto D
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		z = au
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		z = au
		goto d
	}
	Fn2144(m, d)
	a = m.M
	A = 0
E:
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w+136))) = A
	aD = A
A:
	F = aD + 12
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = 0
	bm = m.G0
	n = bm - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	aF = Fn2165(m, l0)
	a = m.M
	if aF == -1 {
		g = aE
		goto b
	}
	k = 0
	aG = j + 8
	bn = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = Fn4284(m, bn, k, aF, l0, l1, n+12)
	a = m.M
	if f == k {
		g = k
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if f != bo {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ <= 1073741823 {
		goto G
	}
	g = j
b:
	m.G0 = n + 16
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	br = *(*int64)(unsafe.Add(a, uint32(w+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(w+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = bs
	B = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	if B == 0 {
		e = b
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		e = b
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR == 0 {
		aV = B
		aW = b
		goto m
	}
	e = b
	goto a
m:
	Fn2144(m, aV)
	a = m.M
	e = aW
	goto a
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS <= 1073741823 {
		goto H
	}
	e = 0
	goto a
d:
	A = z
	goto E
B:
	as = Fn4220(m, 20233072)
	a = m.M
	if as == 0 {
		z = ar
		goto d
	}
	d = as
	goto C
D:
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+3836)))
	az = ay + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = d + -8
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = d + -4
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA | bk&3
	aC = ax + 3824
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	*(*int32)(unsafe.Add(a, uint32(az))) = E
	z = d
	goto d
F:
	o = Fn4220(m, 20235504)
	a = m.M
	if o != 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		g = k
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		g = k
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = k
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	g = j
	goto b
I:
	aM = o + 8
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	aN = 16
	aO = o + aN
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	Fn4215(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = f
	bp = *(*int32)(unsafe.Add(a, uint32(j+aN)))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bp + base.B2i32(bq != aP)
	g = o
	goto b
H:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = 0
	if aT != 0 {
		e = aU
		goto a
	}
	aV = b
	aW = aU
	goto m
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, t, Z, aa, ab, ac, u, v, w, x, j, ad, c, h, ae int32
	var af, ag, d, k, ah, y, l, z, ai, aj, A, ak, n, B, C, D int32
	var al, am, E, an, o, f, g, F, G, ao, H, p, I, J, ap, e int32
	var K, i, aq, L, q, N, O, P, Q, R, S, ar, T, U, V, W int32
	var r, as, X, s int32
	var at float64
	Y = m.G0
	b = Y - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+3820)))
	if t == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	u = 32
	at = *(*float64)(unsafe.Add(a, uint32(l3+u)))
	*(*float64)(unsafe.Add(a, uint32(b+56))) = at
	v = 16
	w = b + v
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 16881351
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 16842194
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+u))) = 16927203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16950123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16885788
	x = 16781202
	j = 0
	ad = m.G0
	c = ad - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	h = Fn4648(m, x, j)
	a = m.M
	if h < j {
		d = j
		goto c
	}
	if h != 0 {
		goto i
	}
	d = 20198636
c:
	m.G0 = c + 16
	if d != 0 {
		goto j
	}
	k = 0
	ah = m.G0
	y = 16
	l = ah - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	Fn4120(m, 16838140, k, k)
	a = m.M
	m.G0 = l + y
a:
	m.G0 = b + 80
	return
b:
	r = 0
	as = m.G0
	X = 16
	s = as - X
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	Fn4120(m, 16838140, r, r)
	a = m.M
	m.G0 = s + X
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	F = l0 + 3820
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if ao < 1 {
		goto k
	}
	H = 0
	p = H
	I = H
	J = G
l:
	ap = *(*int32)(unsafe.Add(a, uint32(J+12)))
	e = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
m:
	i = Fn859(m, e, b+72, 2, 0)
	a = m.M
	if i != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aq = m.G0
	L = 16
	q = aq - L
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	Fn4120(m, 16982435, b, 0)
	a = m.M
	m.G0 = q + L
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	R = I + 1
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if R < ar {
		p = p + 4
		I = R
		J = S
		goto l
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if f == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
h:
	D = Fn12685(m, l1)
	a = m.M
	if -1 < D {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, am, 16900328)
	a = m.M
	o = al
p:
	if o == 0 {
		goto b
	}
	f = 0
	g = o
	goto e
j:
	z = Fn12685(m, l1)
	a = m.M
	if -1 < z {
		goto q
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aj, 16900328)
	a = m.M
	n = ai
r:
	if n != 0 {
		f = d
		g = n
		goto e
	}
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
	goto b
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	if h == 1 {
		af = Fn4649(m, c+8, c+4)
		a = m.M
		d = af
		goto c
	}
	ag = Fn4650(m, c+8, c+4, 0, h)
	a = m.M
	d = ag
	goto c
q:
	A = 0
	ak = Fn3050(m, l1, z, 1, A, A)
	a = m.M
	n = ak
	goto r
o:
	E = 0
	an = Fn3050(m, l1, D, 1, E, E)
	a = m.M
	o = an
	goto p
n:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
}
func Fn4429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, ax, d, ay, az, aA, f, aB, aC, aD, I, aE, aF, g, z int32
	var aG, J, aH, K, aI, aJ, L, aK, h, aL, aM, aN, N, aO, aP, A int32
	var O, aQ, j, P, aR, aS, k, l, Q, aT, n, aU, R, S, T, U int32
	var V, aV, W, B, X, Y, w, Z, aW, o, aX, aa, ab, aY, aZ, ac int32
	var E, ad, a0, p, ae, a1, a2, q, r, af, a3, s, a4, ag, ah, ai int32
	var aj, ak, a5, al, C, am, an, x, ao, a6, t, a7, ap, aq, ar, a8 int32
	var u, a9, ba, v, F, y, D, bb, as, at, G, bc, bd, be, H, bf int32
	var bg, au, av, e, c int32
	var i int64
	_, _, _, _, _ = aE, aO, bb, bc, bg
	aw = m.G0
	b = aw - 96
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto j
	}
	ax = Fn4245(m, 16798892, l2, 1, 2)
	a = m.M
	if ax != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = b + 96
	return c
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 != 0 {
		goto k
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 20198636 {
		goto l
	}
	I = 16920033
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(f))) = 16798892
	aE = Fn4103(m, aB, 16847981, f)
	a = m.M
	m.G0 = f + 16
	c = 0
	goto a
k:
	if l2 < 2 {
		g = 20198636
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = aF
n:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aG+80)))
	if J != 0 {
		goto o
	}
	K = 0
p:
	if K == 0 {
		goto q
	}
	aI = Fn516(m, g, b+24, 0)
	a = m.M
	if aI != 0 {
		c = z
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ac = L
	E = 0
r:
	if E != 0 {
		goto s
	}
	ad = d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if ac != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	a0 = m.G0
	p = a0 - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	ae = p + 12
	Fn2994(m, ae)
	a = m.M
	a1 = Fn3065(m, ae, 16945859, b)
	a = m.M
	if -1 < a1 {
		goto v
	}
	Fn2998(m, p+12)
	a = m.M
	q = 0
w:
	m.G0 = p + 48
	if q == 0 {
		goto x
	}
	r = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, _consts[51]))
	s = Fn4143(m, af, a3, q, d, r, r)
	a = m.M
	if s == r {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Fn4107(m, af, a4, s)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		c = r
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		c = r
		goto a
	}
	Fn2144(m, q)
	a = m.M
	c = r
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	I = aD
	goto m
q:
	if g == 20198636 {
		goto y
	}
	aK = m.G0
	h = aK - 16
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 20198636 {
		goto z
	}
	N = 16920033
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(h))) = 16798892
	aO = Fn4103(m, aL, 16847981, h)
	a = m.M
	m.G0 = h + 16
	c = z
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	K = base.B2i32(aH != 0)
	goto p
y:
	aP = Fn4386(m, d, b+72)
	a = m.M
	switch aP {
	default:
	case 1, 2:
		A = 16983107
		goto c
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = aY
	E = aZ
	goto r
z:
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	N = aN
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	O = b + 16
	aQ = m.G0
	j = aQ - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	P = j + 12
	Fn2994(m, P)
	a = m.M
	aR = Fn3065(m, P, A, O)
	a = m.M
	if -1 < aR {
		goto E
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
F:
	m.G0 = j + 48
	if k == 0 {
		goto G
	}
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	n = Fn4143(m, Q, aT, k, d, l, l)
	a = m.M
	if n == l {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4107(m, Q, aU, n)
	a = m.M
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
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		c = l
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		c = l
		goto a
	}
	Fn2144(m, k)
	a = m.M
	c = l
	goto a
D:
	A = 16945859
	goto c
C:
	A = 16983138
	goto c
B:
	A = 16894884
	goto c
G:
	V = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aV + 88
	B = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if B == V {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, B)
	a = m.M
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
	o = Fn4143(m, Z, aW, w, d, w, w)
	a = m.M
	if o == w {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn4107(m, Z, aX, o)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	c = w
	goto a
E:
	aS = Fn3011(m, j+12)
	a = m.M
	k = aS
	goto F
s:
	ad = E
	goto t
u:
	ar = b + 72
	a8 = m.G0
	u = a8 - 32
	m.G0 = u
	a9 = *(*int32)(unsafe.Add(a, uint32(b+76)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+80)))
	v = Fn4622(m, a9, ba)
	a = m.M
	if v != 0 {
		goto H
	}
	Fn4127(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	y = Fn3070(m, 16945859, u)
	a = m.M
	if y == 0 {
		goto I
	}
	D = 0
	bb = Fn4145(m, y, F, D)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		e = D
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		e = D
		goto b
	}
	Fn2144(m, y)
	a = m.M
	e = D
b:
	m.G0 = u + 32
	if g == 20198636 {
		c = e
		goto a
	}
	Fn515(m, b+24)
	a = m.M
	c = e
	goto a
x:
	ak = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = a5 + 88
	C = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if C == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, C)
	a = m.M
h:
	x = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
	t = Fn4143(m, ao, a6, x, d, x, x)
	a = m.M
	if t == x {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4107(m, ao, a7, t)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	c = x
	goto a
v:
	a2 = Fn3011(m, p+12)
	a = m.M
	q = a2
	goto w
H:
	bd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bd != 20157512 {
		goto J
	}
	e = v
	goto b
I:
	Fn4127(m)
	a = m.M
	G = 0
	bc = Fn4145(m, G, F, G)
	a = m.M
	e = G
	goto b
J:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	H = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn4103(m, bf, 16801038, u+16)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		e = H
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		e = H
		goto b
	}
	Fn2144(m, v)
	a = m.M
	e = H
	goto b
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, af, ag, c, t, ah, u, ai, v, aj, ak, w, x, y int32
	var al, z, am, A, an, ao, B, ap, d, aq, ar, C, as, D, E, g int32
	var h, F, G, H, i, I, at, J, j, k, au, av, aw, K, ax, l int32
	var L, n, o, N, O, P, p, Q, ay, R, q, r, az, aA, S, aB int32
	var aC, T, U, aD, V, e, W, X, aE, aF, Y, aG, f, Z, aa, ab int32
	var ac int32
	var s, aH, aI, aJ, aK, aL, aM int64
	_ = ad
	ad = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = af
	c = m.T0[l0].(func(*base.Module) int32)(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = ag
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	t = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if u == t {
		v = t
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = ai
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ak + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if v == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aH
	ab = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ab
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aJ
	ac = -1
m:
	m.G0 = b + 32
	return ac
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	ac = 0
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto a
j:
	y = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if z == y {
		A = y
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = am
n:
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[1]))
		B = ao + 88
		ap = *(*int32)(unsafe.Add(a, uint32(B)))
		*(*int32)(unsafe.Add(a, uint32(B))) = an
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[1]))
		C = ar + 88
		as = *(*int32)(unsafe.Add(a, uint32(C)))
		*(*int32)(unsafe.Add(a, uint32(C))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
		D = 3
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
		goto a
	}
	if d == 20197680 {
		goto o
	}
	E = 20197680
	g = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if g != 0 {
		goto p
	}
	h = d
q:
	if h != E {
		goto r
	}
	k = 1
g:
	if k == 0 {
		goto s
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto f
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if au != 17280672 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aw + 88
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	goto a
c:
	k = j
	goto g
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if H < 1 {
		j = G
		goto c
	}
	i = g + 16
	I = H
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at == E {
		goto v
	}
	J = I + -1
	if J == 0 {
		j = G
		goto c
	}
	i = i + 4
	I = J
	goto u
w:
	j = 0
	goto c
r:
	F = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if F != 0 {
		h = F
		goto q
	}
	goto w
v:
	k = 1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l == 20198044 {
		goto x
	}
	L = 20198044
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto y
	}
	o = l
z:
	if o != L {
		goto A
	}
	r = 1
h:
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[1]))
		S = aA + 88
		aB = *(*int32)(unsafe.Add(a, uint32(S)))
		*(*int32)(unsafe.Add(a, uint32(S))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
		goto a
	}
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if aC != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
i:
	U = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aD + 88
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if e == U {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aF + 88
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	goto a
e:
	r = q
	goto h
y:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P < 1 {
		q = O
		goto e
	}
	p = n + 16
	Q = P
C:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay == L {
		goto D
	}
	R = Q + -1
	if R == 0 {
		q = O
		goto e
	}
	p = p + 4
	Q = R
	goto C
E:
	q = 0
	goto e
A:
	N = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if N != 0 {
		o = N
		goto z
	}
	goto E
D:
	r = 1
	goto h
B:
	T = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if T != 0 {
		goto f
	}
	goto i
	goto i
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, ap, aq, A, s, ar, as, B, at, au, t, C, av, D, E int32
	var F, G, H, b, aw, ax, l, n, ay, az, I, J, u, f, K, L int32
	var N, O, P, v, Q, aA, R, aB, c, w, S, T, g, x, U, aC int32
	var V, aD, W, X, aE, Y, h, y, Z, aF, aa, ab, aG, ac, aH, ad int32
	var aI, o, aJ, ae, af, ag, i, d, aK, ah, aL, ai, z, aj, ak, aM int32
	var p, aN, al, am, an, j, e, aO, ao, k int32
	_, _, _, _, _, _, _, _ = au, av, aI, aJ, aK, aM, aN, aO
	q = 0
	r = -1
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = m.G0
	A = 16
	s = aq - A
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ar = Fn5018(m, ap, 16925528, q, q)
	a = m.M
	m.G0 = s + A
	if ar < 0 {
		k = r
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))))
	if as == 4 {
		goto j
	}
	B = 0
	at = Fn4604(m, l0+114052, 1888, B)
	a = m.M
	if at < B {
		k = r
		goto a
	}
j:
	au = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if t != 0 {
		goto k
	}
	C = 1
l:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(C)
	if t == 0 {
		goto m
	}
	av = Fn4595(m, 20243960, -1, 0)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if D != 0 {
		goto n
	}
	b = 0
o:
	if b != 0 {
		goto p
	}
	c = 20309452
b:
	if c == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if w == 0 {
		goto c
	}
	S = 0
	T = base.B2i32(l1 != S)
	if l2 == S {
		goto r
	}
	g = w
	x = b<<2 + c + 12
s:
	U = g + 72
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l1
	V = g + 80
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
t:
	*(*int32)(unsafe.Add(a, uint32(V))) = l2
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	X = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55]))) = T - base.B2i32(aC != 0) + aE
	Y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if Y != 0 {
		g = Y
		x = x + -4
		goto s
	}
c:
	aI = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aJ = base.B2i32(o == 1)
	if o == 1 {
		goto u
	}
	ae = o
v:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ae)
	if o == 1 {
		goto d
	}
	af = 20243960
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ag&1 == 0 {
		goto e
	}
	i = ag
w:
	if i&2 == 0 {
		goto x
	}
	Fn4674(m, af, 1904, af)
	a = m.M
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if aL != 0 {
		goto y
	}
	ai = 0
z:
	z = Fn4511(m, 6, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		k = z
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		k = z
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return z
a:
	return k
k:
	C = t
	goto l
n:
	E = D
	F = 0
A:
	G = F + 1
	H = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if H != 0 {
		E = H
		F = G
		goto A
	}
	b = G
	goto o
q:
	aM = 920
	p = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aN = base.B2i32(p == 1)
	if p == 1 {
		goto B
	}
	al = p
C:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(al)
	if p == 1 {
		goto f
	}
	am = 20243960
	an = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if an&1 == 0 {
		goto g
	}
	j = an
D:
	if j&2 == 0 {
		goto E
	}
	Fn4674(m, am, 1904, am)
	a = m.M
f:
	k = r
	goto a
p:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto F
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	l = ax + b<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if n == aw {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = az + -1
	Fn2197(m, n)
	a = m.M
	u = n
G:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	f = u
H:
	K = b << 2
	if K == 0 {
		goto I
	}
	base.MemoryFill(m, f+16, int32(0), K)
I:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = f + -4
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aA&3
	R = L + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	c = f
	goto b
i:
	c = 0
	goto b
J:
	J = Fn4137(m)
	a = m.M
	if J != 0 {
		f = J
		goto H
	}
	goto i
h:
	I = Fn4222(m, 20216096, b)
	a = m.M
	if I != 0 {
		u = I
		goto G
	}
	goto i
F:
	if 536870907 < uint32(b) {
		goto J
	}
	goto h
r:
	h = w
	y = b<<2 + c + 12
K:
	Z = h + 80
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = h + 72
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55]))) = T - base.B2i32(aG != aa) + aH
	ad = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ad != 0 {
		h = ad
		y = y + -4
		goto K
	}
	goto c
u:
	ae = 0
	goto v
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto e
x:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aK = base.B2i32(d == i&255)
	if d == i&255 {
		goto M
	}
	ah = d
N:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ah)
	if d == i&255 {
		goto d
	}
	if d&1 != 0 {
		i = d
		goto w
	}
	goto L
M:
	ah = 0
	goto N
y:
	ai = 24607
	goto z
B:
	al = 0
	goto C
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto g
E:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aO = base.B2i32(e == j&255)
	if e == j&255 {
		goto P
	}
	ao = e
Q:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ao)
	if e == j&255 {
		goto f
	}
	if e&1 != 0 {
		j = e
		goto D
	}
	goto O
P:
	ao = 0
	goto Q
}
func Fn5024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, d, ap, aq, ar, as, at, au, l, av, n, u, aw, g, v, ax int32
	var ay, az, F, G, h, aA, H, I, aB, J, aC, K, L, aD, N, O int32
	var P, aE, j, Q, R, S, o, p, w, aF, aG, T, e, x, aH, f int32
	var aI, U, aJ, aK, aL, aM, aN, y, q, aO, V, aP, aQ, aR, aS, aT int32
	var z, W, k, X, b, i, A, r, Y, Z, aa, s, ab, ac, ad, ae int32
	var af, aU, B, aV, aW, C, aX, aY, aZ, ag, ah, a0, D, t, ai, aj int32
	var ak, al, am, E, an, c int32
	_, _, _, _, _ = as, aD, aG, aN, aT
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 20290096
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn4103(m, ar, 17050044, d)
	a = m.M
	c = -1
a:
	m.G0 = d + 32
	return c
m:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(at+8)))
	l = *(*int32)(unsafe.Add(a, uint32(au+3840)))
	if l == 0 {
		av = *(*int32)(unsafe.Add(a, _consts[32]))
		Fn4116(m, av, 16922840)
		a = m.M
		c = -1
		goto a
	}
	n = 20290096
	u = d + 28
	aw = m.G0
	g = aw - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if v == 20193232 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ax&536870912 != 0 {
		goto d
	}
	ay = Fn2627(m, v, 20193232)
	a = m.M
	if ay != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
g:
	m.G0 = g + 16
	if w != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	aG = Fn4103(m, aF, 16970224, d+16)
	a = m.M
n:
	T = -1
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if e == 0 {
		c = T
		goto a
	}
	x = 20537608
	aH = m.G0
	f = aH - 32
	m.G0 = f
	aI = Fn2608(m, x)
	a = m.M
	U = Fn1801(m, aI, 20294820)
	a = m.M
	if U != 0 {
		goto o
	}
	aJ = Fn4117(m)
	a = m.M
	if aJ != 0 {
		b = 0
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(f))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn4103(m, aM, 16858998, f)
	a = m.M
	b = aL
b:
	m.G0 = f + 32
	if b == 0 {
		goto p
	}
	i = 0
q:
	if l0 == i {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+i<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(b+i<<2+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b+i<<2+16))) = A
	if r == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa == 0 {
		ae = r
		goto h
	}
c:
	af = i + 1
	if af != 22 {
		i = af
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(aU+3840)))
	if B != 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, aV, 16922840)
	a = m.M
	t = -1
u:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		c = t
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		c = t
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = t
	goto a
d:
	az = *(*int32)(unsafe.Add(a, _consts[56]))
	if az != 20225472 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[57]))
	if F != -1 {
		P = F
		goto j
	}
v:
	G = Fn2165(m, n)
	a = m.M
	if G != -1 {
		P = G
		goto j
	}
	h = Fn4125(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if aA == H {
		goto w
	}
	Fn4105(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto g
j:
	aE = Fn1781(m, l, n, P, g+12)
	a = m.M
	if aE != -3 {
		goto x
	}
	o = 0
	p = -1
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	w = p
	goto g
w:
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if I != 20193232 {
		goto y
	}
	K = 17036955
	L = H
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aD = Fn4103(m, L, K, g)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	goto e
y:
	aB = Fn2627(m, I, 20193232)
	a = m.M
	if aB != 0 {
		goto A
	}
	J = 17036996
B:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J
	L = aC
	goto z
A:
	J = 17036955
	goto B
x:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j == 0 {
		Q = 0
		o = Q
		p = Q
		goto f
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		o = j
		p = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	o = j
	p = R
	goto f
p:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		c = T
		goto a
	}
	E = -1
	an = am + E
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		c = E
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = E
	goto a
o:
	y = 0
	q = Fn1656(m, U)
	a = m.M
	if q < y {
		b = y
		goto b
	}
	aO = Fn2608(m, x)
	a = m.M
	V = Fn1801(m, aO, 20294852)
	a = m.M
	if V != 0 {
		goto C
	}
	aP = Fn4117(m)
	a = m.M
	if aP != 0 {
		b = y
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn4103(m, aS, 16858998, f+16)
	a = m.M
	b = aR
	goto b
C:
	z = 0
	W = Fn1656(m, V)
	a = m.M
	if W < z {
		b = z
		goto b
	}
	k = Fn4222(m, x, q)
	a = m.M
	if k == 0 {
		b = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = W
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	if q == 0 {
		goto k
	}
	X = q << 2
	if X == 0 {
		goto k
	}
	base.MemoryFill(m, k+16, int32(0), X)
k:
	b = k
	goto b
h:
	Fn2144(m, ae)
	a = m.M
	goto c
r:
	s = *(*int32)(unsafe.Add(a, uint32(b+l0<<2+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b+l0<<2+16))) = l1
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	ae = s
	goto h
t:
	aW = 20290096
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if aX&32 != 0 {
		goto E
	}
	if C == 20193232 {
		goto F
	}
	aY = Fn2627(m, C, 20193232)
	a = m.M
	if aY == 0 {
		goto G
	}
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aZ, 16792923)
	a = m.M
	D = -1
l:
	t = D
	goto u
E:
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ag + 1
H:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
I:
	a0 = Fn1792(m, B, aW, b)
	a = m.M
	D = a0
	goto l
G:
	Fn4147(m, 16960634, 2799)
	a = m.M
	D = -1
	goto l
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, F, k, G, h, o, f, H, I, J, c, ar, as, at int32
	var p, au, K, L, N, O, av, z, A, P, aw, q, Q, R, ax, S int32
	var i, T, U, V, ay, W, az, X, aA, aB, Y, r, Z, s, aC, t int32
	var aa, ab, aD, aE, aF, ac, aG, aH, aI, aJ, aK, u, ad, B, C, v int32
	var w, aL, l, D, ae, af, j, E, aM, aN, aO, aP, ag, ah, aQ, aR int32
	var aS, ai, aj, aT, aU, n, x, ak, aV, aW, aX, g, aY, aZ, a0, a1 int32
	var a2, a3, a4, y, al, am, d, an, ao, e int32
	_, _, _ = aK, aR, a3
	ap = m.G0
	b = ap - 48
	m.G0 = b
	if l3 != 0 {
		goto p
	}
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-2) < 3 {
		h = l1
		goto r
	}
h:
	k = 0
	G = Fn4244(m, l1, l2, k, l3, 20436476, 2, 4, k, k, b+16)
	a = m.M
	if G == k {
		e = k
		goto a
	}
	h = G
r:
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	H = F + l2
	I = H + -2
	if I != 0 {
		goto s
	}
	v = 0
	w = -1
d:
	aL = Fn5492(m, f, o, v, w, 20198636)
	a = m.M
	j = aL
e:
	E = 0
	if j < E {
		e = E
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 20187664 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&2 != 0 {
		goto u
	}
	Fn4147(m, 16960581, 534)
	a = m.M
	ag = -1
v:
	if 0 <= ag {
		goto c
	}
	e = 0
a:
	m.G0 = b + 48
	return e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aq
	goto q
w:
	l = Fn862(m, C, o)
	a = m.M
	if l != 0 {
		goto x
	}
	e = 0
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		goto y
	}
	r = 0
	Z = I
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if s != 0 {
		goto A
	}
	B = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if C != 20198636 {
		goto w
	}
	v = r
	w = B
	goto d
y:
	c = Fn507(m, J)
	a = m.M
	if c == 0 {
		goto C
	}
	if c != 0 {
		goto D
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	S = -1
E:
	i = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if i != -1 {
		goto F
	}
C:
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
G:
	if X == 0 {
		goto l
	}
	e = 0
	goto a
H:
	Y = H + -3
	if Y != 0 {
		r = i
		Z = Y
		goto z
	}
	v = i
	w = -1
	goto d
l:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aB, 16908656)
	a = m.M
	e = aA
	goto a
F:
	if -1 < i {
		goto H
	}
	goto l
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, at, 16951298)
		a = m.M
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		au = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = au * (1 - p&3)
		goto j
	}
	K = 3
	L = int32(uint32(p) >> (uint(K) % 32))
	N = p & K
	O = L<<2 + c
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	z = av
	A = O + 4
	P = L + -1
I:
	if 3 < uint32(z) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	q = aw | z<<30
	Q = P + -1
	if 0 < Q {
		z = q
		A = A + -4
		P = Q
		goto I
	}
	if q < 0 {
		goto J
	}
	i = q * (1 - N)
	goto j
f:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ax, 16803312)
	a = m.M
	goto i
J:
	if uint32(N) < 2 {
		goto f
	}
	R = -2147483648
	if q == R {
		S = R
		goto E
	}
	goto f
A:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	if s == 20198636 {
		u = 1
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if ab == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+132)))
	if aD == 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn505(m, s, aF)
	a = m.M
	if ac != -1 {
		goto K
	}
	aG = Fn4117(m)
	a = m.M
	if aG != 0 {
		u = aE
		goto g
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	u = 1
g:
	m.G0 = t + 16
	if u == 0 {
		e = 0
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 1 {
		v = r
		w = ad
		goto d
	}
	B = ad
	goto B
m:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn4103(m, aJ, 17044222, t)
	a = m.M
	u = aI
	goto g
x:
	D = Fn5492(m, f, l, r, B, C)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		j = D
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		j = D
		goto e
	}
	Fn2144(m, l)
	a = m.M
	j = D
	goto e
c:
	e = 20198636
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 20198044 {
		goto n
	}
	aQ = Fn2627(m, ah, 20198044)
	a = m.M
	if aQ != 0 {
		goto n
	}
	aR = Fn4136(m)
	a = m.M
	ai = 0
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = 0
	aU = m.G0
	n = aU - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == aT {
		goto M
	}
	if aj != 0 {
		goto N
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ak == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aV == 0 {
		goto o
	}
	d = 0
b:
	m.G0 = n + 16
	if d == 0 {
		e = E
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
u:
	aP = Fn1565(m, f, j, o)
	a = m.M
	ag = aP
	goto v
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = aS
	goto L
N:
	g = Fn2167(m, f, aj)
	a = m.M
	if g != 0 {
		goto O
	}
	d = 0
	goto b
o:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, x, aX, 16920368)
	a = m.M
	d = aW
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	aY = Fn2184(m, g)
	a = m.M
	if aY != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = Fn4108(m, x, a2, 16927714, n)
	a = m.M
	y = a1
Q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		d = y
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		d = y
		goto b
	}
	Fn2144(m, g)
	a = m.M
	d = y
	goto b
P:
	a4 = Fn868(m, x, g, 16984602, b)
	a = m.M
	y = a4
	goto Q
}
func Fn5496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, F, k, G, h, o, f, H, I, J, c, ar, as, at int32
	var p, au, K, L, N, O, av, z, A, P, aw, q, Q, R, ax, S int32
	var i, T, U, V, ay, W, az, X, aA, aB, Y, r, Z, s, aC, t int32
	var aa, ab, aD, aE, aF, ac, aG, aH, aI, aJ, aK, u, ad, B, C, v int32
	var w, aL, l, D, ae, af, j, E, aM, aN, aO, aP, ag, ah, aQ, aR int32
	var aS, ai, aj, aT, aU, n, x, ak, aV, aW, aX, g, aY, aZ, a0, a1 int32
	var a2, a3, a4, y, al, am, d, an, ao, e int32
	_, _, _ = aK, aR, a3
	ap = m.G0
	b = ap - 48
	m.G0 = b
	if l3 != 0 {
		goto p
	}
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-2) < 3 {
		h = l1
		goto r
	}
h:
	k = 0
	G = Fn4244(m, l1, l2, k, l3, 20436652, 2, 4, k, k, b+16)
	a = m.M
	if G == k {
		e = k
		goto a
	}
	h = G
r:
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	H = F + l2
	I = H + -2
	if I != 0 {
		goto s
	}
	v = 0
	w = -1
d:
	aL = Fn5495(m, f, o, v, w, 20198636)
	a = m.M
	j = aL
e:
	E = 0
	if j < E {
		e = E
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 20187664 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&2 != 0 {
		goto u
	}
	Fn4147(m, 16960581, 534)
	a = m.M
	ag = -1
v:
	if 0 <= ag {
		goto c
	}
	e = 0
a:
	m.G0 = b + 48
	return e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aq
	goto q
w:
	l = Fn862(m, C, o)
	a = m.M
	if l != 0 {
		goto x
	}
	e = 0
	goto a
s:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		goto y
	}
	r = 0
	Z = I
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if s != 0 {
		goto A
	}
	B = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if C != 20198636 {
		goto w
	}
	v = r
	w = B
	goto d
y:
	c = Fn507(m, J)
	a = m.M
	if c == 0 {
		goto C
	}
	if c != 0 {
		goto D
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	S = -1
E:
	i = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if i != -1 {
		goto F
	}
C:
	V = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if W == V {
		X = V
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = az
G:
	if X == 0 {
		goto l
	}
	e = 0
	goto a
H:
	Y = H + -3
	if Y != 0 {
		r = i
		Z = Y
		goto z
	}
	v = i
	w = -1
	goto d
l:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aB, 16908656)
	a = m.M
	e = aA
	goto a
F:
	if -1 < i {
		goto H
	}
	goto l
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, at, 16951298)
		a = m.M
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		au = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = au * (1 - p&3)
		goto j
	}
	K = 3
	L = int32(uint32(p) >> (uint(K) % 32))
	N = p & K
	O = L<<2 + c
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	z = av
	A = O + 4
	P = L + -1
I:
	if 3 < uint32(z) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	q = aw | z<<30
	Q = P + -1
	if 0 < Q {
		z = q
		A = A + -4
		P = Q
		goto I
	}
	if q < 0 {
		goto J
	}
	i = q * (1 - N)
	goto j
f:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ax, 16803312)
	a = m.M
	goto i
J:
	if uint32(N) < 2 {
		goto f
	}
	R = -2147483648
	if q == R {
		S = R
		goto E
	}
	goto f
A:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	if s == 20198636 {
		u = 1
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+48)))
	if ab == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+132)))
	if aD == 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn505(m, s, aF)
	a = m.M
	if ac != -1 {
		goto K
	}
	aG = Fn4117(m)
	a = m.M
	if aG != 0 {
		u = aE
		goto g
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	u = 1
g:
	m.G0 = t + 16
	if u == 0 {
		e = 0
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 1 {
		v = r
		w = ad
		goto d
	}
	B = ad
	goto B
m:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn4103(m, aJ, 17044222, t)
	a = m.M
	u = aI
	goto g
x:
	D = Fn5495(m, f, l, r, B, C)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		j = D
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		j = D
		goto e
	}
	Fn2144(m, l)
	a = m.M
	j = D
	goto e
c:
	e = 20198636
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 20198044 {
		goto n
	}
	aQ = Fn2627(m, ah, 20198044)
	a = m.M
	if aQ != 0 {
		goto n
	}
	aR = Fn4136(m)
	a = m.M
	ai = 0
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = 0
	aU = m.G0
	n = aU - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == aT {
		goto M
	}
	if aj != 0 {
		goto N
	}
M:
	ak = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if ak == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aV == 0 {
		goto o
	}
	d = 0
b:
	m.G0 = n + 16
	if d == 0 {
		e = E
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
u:
	aP = Fn1565(m, f, j, o)
	a = m.M
	ag = aP
	goto v
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = aS
	goto L
N:
	g = Fn2167(m, f, aj)
	a = m.M
	if g != 0 {
		goto O
	}
	d = 0
	goto b
o:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, x, aX, 16920368)
	a = m.M
	d = aW
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	aY = Fn2184(m, g)
	a = m.M
	if aY != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = Fn4108(m, x, a2, 16927714, n)
	a = m.M
	y = a1
Q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		d = y
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		d = y
		goto b
	}
	Fn2144(m, g)
	a = m.M
	d = y
	goto b
P:
	a4 = Fn868(m, x, g, 16984602, b)
	a = m.M
	y = a4
	goto Q
}
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, af, D, r, ag, s, k, ah, E, ai, F, aj, ak, al, G int32
	var am, an, f, ao, c, ap, p, aq, ar, as, g, H, at, I, au, J int32
	var av, i, K, aw, ax, q, L, d, ay, az, aA, aB, h, N, aC, O int32
	var P, Q, l, e, t, u, v, aD, aE, w, R, x, S, y, T, U int32
	var V, W, z, X, Y, Z, j, aa, aF, ab, n, aG, ac, A, B, aH int32
	var ad, C, aI, aJ, o int32
	_, _ = ax, aJ
	ae = m.G0
	b = ae - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	D = l1 + 92
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if af-r < l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + l2
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c = ag + r
l:
	if 4 < uint32(l2) {
		goto m
	}
	g = l2
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 1 {
		i = H
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	I = at<<8 | H
	if g == 2 {
		i = I
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	J = au<<16 | I
	if g == 3 {
		i = J
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	i = av<<24 | J
f:
	K = -1
	if K < i {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = Fn4103(m, aw, 16841542, b)
	a = m.M
b:
	o = -1
e:
	m.G0 = b + 16
	return o
k:
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if k <= l2^2147483647 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ah, 17032977)
	a = m.M
	f = -1
a:
	if f < 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = ao
	goto l
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if E < 0 {
		goto j
	}
	if E <= k {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ai, 16921336)
	a = m.M
	f = -1
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, al, 16950429)
	a = m.M
	f = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = F
	if F-k < l2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = k + l2
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + k
	f = l2
	goto a
q:
	G = Fn5693(m, l0, l1, l2)
	a = m.M
	if !(0 <= G) {
		f = -1
		goto a
	}
	if !(uint32(l2) <= uint32(G)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, am, 16950429)
		a = m.M
		f = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	f = l2
	goto a
n:
	q = i | i>>31
	L = 1048576
	if uint32(q) < uint32(L) {
		goto r
	}
	d = L
s:
	if -1 < d {
		goto t
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, az, 16907759)
	a = m.M
	l = ay
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		o = K
		goto e
	}
	t = d
	v = 0
	e = t
	u = v
u:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn5682(m, l0, l1, aD+u+16, e-u)
	a = m.M
	if -1 < aE {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto b
	}
	x = -1
	S = R + x
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	if S != 0 {
		o = x
		goto e
	}
	Fn2144(m, w)
	a = m.M
	o = x
	goto e
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ap != 0 {
		goto d
	}
	p = 4
	if l2 == 5 {
		g = p
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if aq != 0 {
		goto d
	}
	if l2 == 6 {
		g = p
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ar != 0 {
		goto d
	}
	if l2 == 7 {
		g = p
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if as != 0 {
		goto d
	}
	g = p
	goto c
r:
	d = q
	goto s
t:
	if d == 0 {
		l = 20268832
		goto g
	}
	if !(uint32(d) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, aB, 16928966)
		a = m.M
		l = aA
		goto g
	}
	h = Fn2372(m, d+17)
	a = m.M
	if h == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = N + 1
x:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d+16))) = uint8(aC)
	P = h
y:
	Q = P
z:
	l = Q
	goto g
w:
	O = Fn4137(m)
	a = m.M
	if O != 0 {
		P = O
		goto y
	}
	Q = 0
	goto z
A:
	Z = 8
	j = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = j + Z
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	aG = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if n != aG {
		ad = aa
		C = n
		goto B
	}
	ac = int32(uint32(n)>>3) + 6
	if uint32(n^2147483647) < uint32(ac) {
		goto h
	}
	A = ac + n
	if 536870911 < uint32(A) {
		goto h
	}
	B = Fn2364(m, aa, A<<2)
	a = m.M
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = A
	*(*int32)(unsafe.Add(a, uint32(j+12))) = B
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ad = B
	C = aH
B:
	*(*int32)(unsafe.Add(a, uint32(ab))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(ad+C<<2))) = aF
	o = 0
	goto e
v:
	if q <= e {
		goto A
	}
	y = b + 12
	T = q - e
	if e < T {
		goto C
	}
	U = T
D:
	V = U + e
	W = Fn779(m, y, V)
	a = m.M
	if -1 < W {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, z)
	a = m.M
i:
	if 0 <= W {
		t = V
		v = e
		e = t
		u = v
		goto u
	}
	goto b
C:
	U = e
	goto D
h:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = Fn1132(m, aI)
	a = m.M
	goto b
	goto b
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aB, b, aC, L, aD, N, H, aE, o, O, P, Q, aF, aG, q int32
	var v, R, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, aQ, w, S, T int32
	var h, aR, U, V, W, x, aS, i, aT, aU, X, I, aV, Y, f, aW int32
	var r, aX, s, y, Z, aY, aZ, a0, j, a1, a2, a3, a4, a5, a6, a7 int32
	var z, aa, ab, c, ac, ad, ae, af, ag, t, ah, ai, d, A, a8, aj int32
	var B, C, a9, u, D, ak, ba, bb, bc, k, bd, be, bf, bg, bh, bi int32
	var bj, E, al, am, e, J, an, l, bk, K, ao, F, ap, aq, ar, as int32
	var at, au, av, aw, n, ax, ay, az, aA, p int32
	_, _, _ = aP, a6, bi
	G = 0
	aB = m.G0
	b = aB - 48
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	L = b + 32
	aD = m.G0
	N = 16
	H = aD - N
	m.G0 = H
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = L
	o = Fn875(m, aE, G, aC, L)
	a = m.M
	m.G0 = H + N
	if o == 0 {
		p = G
		goto b
	}
	if o != 20198636 {
		x = 0
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	P = 16
	Q = b + P
	aF = 0
	aG = m.G0
	q = aG - P
	m.G0 = q
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == aF {
		goto o
	}
	g = Fn2166(m, O, 16961989)
	a = m.M
	if g != 0 {
		goto p
	}
	h = 0
c:
	m.G0 = q + 16
	if h != 0 {
		x = h
		goto i
	}
	aR = 0
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < U {
		p = aR
		goto b
	}
	V = 0
	W = U + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = W
	if W != 0 {
		p = V
		goto b
	}
	az = 20198636
	aA = V
q:
	Fn2144(m, az)
	a = m.M
	p = aA
b:
	m.G0 = b + 48
	return p
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	i = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if i != 0 {
		goto r
	}
	d = x
g:
	if d != 0 {
		goto s
	}
	n = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		p = n
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		p = n
		goto b
	}
	az = o
	aA = n
	goto q
o:
	R = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if R == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aH != 0 {
		h = 0
		goto c
	}
t:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, v, aJ, 16920368)
	a = m.M
	h = aI
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	aK = Fn2184(m, g)
	a = m.M
	if aK != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = Fn4108(m, v, aO, 16927714, q)
	a = m.M
	w = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = w
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		h = w
		goto c
	}
	Fn2144(m, g)
	a = m.M
	h = w
	goto c
u:
	aQ = Fn868(m, v, g, 16985065, Q)
	a = m.M
	w = aQ
	goto v
r:
	if x != 0 {
		f = x
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16961597
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aU = m.G0
	X = 16
	I = aU - X
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn868(m, aV, aT, 16847754, b)
	a = m.M
	m.G0 = I + X
	if Y != 0 {
		f = Y
		goto j
	}
	t = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = t
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		d = t
		goto g
	}
	Fn2144(m, i)
	a = m.M
	d = t
	goto g
j:
	aW = Fn5906(m, l0, i, f)
	a = m.M
	if aW != 0 {
		t = f
		goto k
	}
	r = 0
	aX = m.G0
	s = aX - 16
	m.G0 = s
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == r {
		goto w
	}
	j = Fn2166(m, f, 16915345)
	a = m.M
	if j != 0 {
		goto x
	}
	c = 0
d:
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if c == 0 {
		t = r
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l2
	n = i
	goto f
w:
	Z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if Z == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aY != 0 {
		c = 0
		goto d
	}
z:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, y, a0, 16920368)
	a = m.M
	c = aZ
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	a1 = Fn2184(m, j)
	a = m.M
	if a1 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = Fn4108(m, y, a5, 16927714, s)
	a = m.M
	z = a4
B:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		c = z
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		c = z
		goto d
	}
	Fn2144(m, j)
	a = m.M
	c = z
	goto d
A:
	a7 = Fn868(m, y, j, r, r)
	a = m.M
	z = a7
	goto B
s:
	A = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = a8 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	C = 0
	a9 = m.G0
	u = a9 - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == C {
		goto C
	}
	k = Fn2166(m, d, 16915345)
	a = m.M
	if k != 0 {
		goto D
	}
	e = 0
e:
	m.G0 = u + 16
	if B == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	an = J + 88
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	if l != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = B
n:
	if e == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		n = A
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		n = A
		goto f
	}
	Fn2144(m, d)
	a = m.M
	n = A
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if ak == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if ba != 0 {
		e = 0
		goto e
	}
F:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, D, bc, 16920368)
	a = m.M
	e = bb
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	bd = Fn2184(m, k)
	a = m.M
	if bd != 0 {
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = Fn4108(m, D, bh, 16927714, u)
	a = m.M
	E = bg
H:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = E
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		e = E
		goto e
	}
	Fn2144(m, k)
	a = m.M
	e = E
	goto e
G:
	bj = Fn868(m, D, k, C, C)
	a = m.M
	E = bj
	goto H
a:
	goto n
E:
	bk = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bk == 0 {
		goto I
	}
	K = J + 88
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	Fn1104(m, l, B)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	if F == ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	if aq != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(J+88))) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
}
func Fn5957(m *base.Module, l0 float64) float64 {
	b := m.M
	var ak, a, q, x, y, d, al, am, an, ao, ap, aq, i, z, c, A float64
	var B, C, D, E, e, ar, as, at, au, av, aw, j, ax, ay, az, F float64
	var G, H, aA, aB, k, r, aC, aD, aE, aF, aG, I, aH, J, f, K float64
	var L, N, O, P, Q, aI, R, S, T, U, V, aJ, aK, aL, W, X float64
	var Y, aM, aN, l, s, aO, aP, aQ, aR, aS, Z, aT, aa, g, ab, ac float64
	var aU, ad, h, p float64
	var t, u, aV, ae, v, w, aW, af int64
	var n, ag, aX, ah, o, ai, aY, aj int32
	_, _ = aX, aY
	if uint64(base.I64_reinterpret_f64(l0)<<1) < 18437736874454810624 {
		goto h
	}
	if base.F64_le(l0, float64(0)) == 0 {
		p = l0
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
c:
	return p
h:
	if base.F64_ne(l0, float64(0)) == 0 {
		*(*int32)(unsafe.Add(b, _consts[4])) = 18
		return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
	}
	if base.F64_ne(base.F64_trunc(l0), l0) != 0 {
		goto g
	}
	if base.F64_lt(l0, float64(0)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
g:
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1e-20)) == 0 {
		goto j
	}
	q = base.F64_div(float64(1), l0)
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = q
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	return q
i:
	if base.F64_le(l0, float64(23)) == 0 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(l0)<<3)+uint32(_consts[71])))
	return ak
j:
	if base.F64_gt(a, float64(200)) == 0 {
		goto k
	}
	if base.F64_lt(l0, float64(0)) == 0 {
		goto l
	}
	x = base.F64_abs(l0)
	y = base.F64_trunc(base.F64_mul(x, float64(0.5)))
	d = base.F64_sub(x, base.F64_add(y, y))
	al = Fn12595(m, base.F64_add(d, d))
	b = m.M
	switch base.I32_trunc_sat_f64_s(al) {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	}
	am = Fn12597(m, base.F64_mul(d, float64(3.141592653589793)))
	b = m.M
	i = am
d:
	return base.F64_div(float64(0), base.F64_mul(base.F64_copysign(float64(1), l0), i))
k:
	z = float64(5.52468004077673)
	c = base.F64_add(a, z)
	A = float64(-5.52468004077673)
	if base.F64_gt(a, z) != 0 {
		goto q
	}
	B = base.F64_sub(base.F64_add(c, A), a)
r:
	C = base.F64_div(base.F64_mul(B, float64(6.02468004077673)), c)
	if base.F64_lt(l0, float64(0)) == 0 {
		goto s
	}
	D = base.F64_abs(a)
	E = base.F64_trunc(base.F64_mul(D, float64(0.5)))
	e = base.F64_sub(D, base.F64_add(E, E))
	ar = Fn12595(m, base.F64_add(e, e))
	b = m.M
	switch base.I32_trunc_sat_f64_s(ar) {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	}
	as = Fn12597(m, base.F64_mul(e, float64(3.141592653589793)))
	b = m.M
	j = as
e:
	t = base.I64_reinterpret_f64(c)
	n = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	if 63 <= uint32(n+-969) {
		goto x
	}
	ag = n
y:
	aX = 0
	az = *(*float64)(unsafe.Add(b, _consts[61]))
	F = *(*float64)(unsafe.Add(b, _consts[62]))
	G = base.F64_add(base.F64_mul(c, az), F)
	H = base.F64_sub(G, F)
	aA = *(*float64)(unsafe.Add(b, _consts[63]))
	aB = *(*float64)(unsafe.Add(b, _consts[64]))
	k = base.F64_add(base.F64_mul(H, aA), base.F64_add(base.F64_mul(H, aB), c))
	r = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(b, _consts[65]))
	aD = *(*float64)(unsafe.Add(b, _consts[66]))
	aE = *(*float64)(unsafe.Add(b, _consts[67]))
	aF = *(*float64)(unsafe.Add(b, _consts[68]))
	u = base.I64_reinterpret_f64(G)
	ah = base.I32_wrap_i64(u) << 4 & 2032
	aG = *(*float64)(unsafe.Add(b, uint32(ah)+uint32(_consts[69])))
	I = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aV = *(*int64)(unsafe.Add(b, uint32(ah)+uint32(_consts[70])))
	ae = aV + u<<45
	if ag != 0 {
		goto z
	}
	aH = Fn12575(m, I, ae, u)
	b = m.M
	f = aH
a:
	if base.F64_lt(a, float64(5)) != 0 {
		goto A
	}
	K = base.F64_div(float64(0), a)
	O = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(K, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(K, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
B:
	P = base.F64_div(base.F64_mul(f, base.F64_div(base.F64_div(float64(-3.141592653589793), base.F64_mul(base.F64_copysign(float64(1), a), j)), a)), O)
	Q = base.F64_sub(P, base.F64_mul(C, P))
	if base.F64_lt(a, float64(140)) == 0 {
		goto C
	}
	aI = Fn12592(m, c, base.F64_add(a, float64(-0.5)))
	b = m.M
	h = base.F64_div(Q, aI)
f:
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = h
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	p = h
	goto c
l:
	*(*int32)(unsafe.Add(b, _consts[4])) = 68
	return math.Float64frombits(uint64(0x7ff0000000000000))
p:
	aq = Fn12597(m, base.F64_mul(base.F64_add(d, float64(-2)), float64(3.141592653589793)))
	b = m.M
	i = aq
	goto d
o:
	ap = Fn12565(m, base.F64_mul(base.F64_add(d, float64(-1.5)), float64(3.141592653589793)))
	b = m.M
	i = base.F64_neg(ap)
	goto d
n:
	ao = Fn12597(m, base.F64_mul(base.F64_sub(float64(1), d), float64(3.141592653589793)))
	b = m.M
	i = ao
	goto d
m:
	an = Fn12565(m, base.F64_mul(base.F64_add(d, float64(-0.5)), float64(3.141592653589793)))
	b = m.M
	i = an
	goto d
q:
	B = base.F64_add(base.F64_sub(c, a), A)
	goto r
s:
	if base.F64_lt(a, float64(5)) != 0 {
		goto D
	}
	S = base.F64_div(float64(0), a)
	V = base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(S, float64(2.353137688041076e+10)), a), float64(4.29198036426491e+10)), a), float64(3.571195923735567e+10)), a), float64(1.792103442603721e+10)), a), float64(6.039542586352028e+09)), a), float64(1.4397204073117216e+09)), a), float64(2.4887455786205417e+08)), a), float64(3.1426415585400194e+07)), a), float64(2.8763706289353725e+06)), a), float64(186056.26539522348)), a), float64(8071.672002365816)), a), float64(210.82427775157936)), a), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(S, a), float64(3.99168e+07)), a), float64(1.2054384e+08)), a), float64(1.50917976e+08)), a), float64(1.05258076e+08)), a), float64(4.599573e+07)), a), float64(1.3339535e+07)), a), float64(2.637558e+06)), a), float64(357423)), a), float64(32670)), a), float64(1925)), a), float64(66)), a), float64(1)))
E:
	v = base.I64_reinterpret_f64(c)
	o = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if 63 <= uint32(o+-969) {
		goto F
	}
	ai = o
G:
	aY = 0
	aL = *(*float64)(unsafe.Add(b, _consts[61]))
	W = *(*float64)(unsafe.Add(b, _consts[62]))
	X = base.F64_add(base.F64_mul(c, aL), W)
	Y = base.F64_sub(X, W)
	aM = *(*float64)(unsafe.Add(b, _consts[63]))
	aN = *(*float64)(unsafe.Add(b, _consts[64]))
	l = base.F64_add(base.F64_mul(Y, aM), base.F64_add(base.F64_mul(Y, aN), c))
	s = base.F64_mul(l, l)
	aO = *(*float64)(unsafe.Add(b, _consts[65]))
	aP = *(*float64)(unsafe.Add(b, _consts[66]))
	aQ = *(*float64)(unsafe.Add(b, _consts[67]))
	aR = *(*float64)(unsafe.Add(b, _consts[68]))
	w = base.I64_reinterpret_f64(X)
	aj = base.I32_wrap_i64(w) << 4 & 2032
	aS = *(*float64)(unsafe.Add(b, uint32(aj)+uint32(_consts[69])))
	Z = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(l, aO), aP)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(l, aQ), aR)), base.F64_add(aS, l)))
	aW = *(*int64)(unsafe.Add(b, uint32(aj)+uint32(_consts[70])))
	af = aW + w<<45
	if ai != 0 {
		goto H
	}
	aT = Fn12575(m, Z, af, w)
	b = m.M
	g = aT
b:
	ab = base.F64_div(V, g)
	ac = base.F64_add(base.F64_mul(C, ab), ab)
	if base.F64_lt(a, float64(140)) == 0 {
		goto I
	}
	aU = Fn12592(m, c, base.F64_add(a, float64(-0.5)))
	b = m.M
	h = base.F64_mul(aU, ac)
	goto f
w:
	aw = Fn12597(m, base.F64_mul(base.F64_add(e, float64(-2)), float64(3.141592653589793)))
	b = m.M
	j = aw
	goto e
v:
	av = Fn12565(m, base.F64_mul(base.F64_add(e, float64(-1.5)), float64(3.141592653589793)))
	b = m.M
	j = base.F64_neg(av)
	goto e
u:
	au = Fn12597(m, base.F64_mul(base.F64_sub(float64(1), e), float64(3.141592653589793)))
	b = m.M
	j = au
	goto e
t:
	at = Fn12565(m, base.F64_mul(base.F64_add(e, float64(-0.5)), float64(3.141592653589793)))
	b = m.M
	j = at
	goto e
x:
	if !(969 <= uint32(n)) {
		f = float64(1)
		goto a
	}
	if uint32(n) < 1033 {
		ag = 0
		goto y
	}
	if t == -4503599627370496 {
		f = float64(0)
		goto a
	}
	if n == 2047 {
		f = base.F64_add(c, float64(1))
		goto a
	}
	if !(-1 < t) {
		ax = Fn12572(m, 0)
		b = m.M
		f = ax
		goto a
	}
	ay = Fn12573(m, 0)
	b = m.M
	f = ay
	goto a
z:
	J = base.F64_reinterpret_i64(ae)
	f = base.F64_add(base.F64_mul(J, I), J)
	goto a
A:
	L = float64(0)
	N = base.F64_mul(a, L)
	O = base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(N, float64(2.5066282746310002)), a), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(N, float64(1)), a), float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), L))
	goto B
C:
	R = Fn12592(m, c, base.F64_add(base.F64_mul(a, float64(0.5)), float64(-0.25)))
	b = m.M
	h = base.F64_div(base.F64_div(Q, R), R)
	goto f
D:
	T = float64(0)
	U = base.F64_mul(a, T)
	V = base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(U, float64(2.5066282746310002)), a), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(U, float64(1)), a), float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), T))
	goto E
F:
	if !(969 <= uint32(o)) {
		g = float64(1)
		goto b
	}
	if uint32(o) < 1033 {
		ai = 0
		goto G
	}
	if v == -4503599627370496 {
		g = float64(0)
		goto b
	}
	if o == 2047 {
		g = base.F64_add(c, float64(1))
		goto b
	}
	if !(-1 < v) {
		aJ = Fn12572(m, 0)
		b = m.M
		g = aJ
		goto b
	}
	aK = Fn12573(m, 0)
	b = m.M
	g = aK
	goto b
H:
	aa = base.F64_reinterpret_i64(af)
	g = base.F64_add(base.F64_mul(aa, Z), aa)
	goto b
I:
	ad = Fn12592(m, c, base.F64_add(base.F64_mul(l0, float64(0.5)), float64(-0.25)))
	b = m.M
	h = base.F64_mul(ad, base.F64_mul(ad, ac))
	goto f
}
func Fn5995(m *base.Module, l0 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(5)) != 0 {
		b = float64(0)
		c = base.F64_mul(l0, b)
		return base.F64_div(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(2.5066282746310002)), l0), float64(210.82427775157936)), l0), float64(8071.672002365816)), l0), float64(186056.26539522348)), l0), float64(2.8763706289353725e+06)), l0), float64(3.1426415585400194e+07)), l0), float64(2.4887455786205417e+08)), l0), float64(1.4397204073117216e+09)), l0), float64(6.039542586352028e+09)), l0), float64(1.792103442603721e+10)), l0), float64(3.571195923735567e+10)), l0), float64(4.29198036426491e+10)), l0), float64(2.353137688041076e+10)), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(1)), l0), float64(66)), l0), float64(1925)), l0), float64(32670)), l0), float64(357423)), l0), float64(2.637558e+06)), l0), float64(1.3339535e+07)), l0), float64(4.599573e+07)), l0), float64(1.05258076e+08)), l0), float64(1.50917976e+08)), l0), float64(1.2054384e+08)), l0), float64(3.99168e+07)), l0), b))
	}
	a = base.F64_div(float64(0), l0)
	return base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(a, float64(2.353137688041076e+10)), l0), float64(4.29198036426491e+10)), l0), float64(3.571195923735567e+10)), l0), float64(1.792103442603721e+10)), l0), float64(6.039542586352028e+09)), l0), float64(1.4397204073117216e+09)), l0), float64(2.4887455786205417e+08)), l0), float64(3.1426415585400194e+07)), l0), float64(2.8763706289353725e+06)), l0), float64(186056.26539522348)), l0), float64(8071.672002365816)), l0), float64(210.82427775157936)), l0), float64(2.5066282746310002)), base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(base.F64_add(base.F64_div(a, l0), float64(3.99168e+07)), l0), float64(1.2054384e+08)), l0), float64(1.50917976e+08)), l0), float64(1.05258076e+08)), l0), float64(4.599573e+07)), l0), float64(1.3339535e+07)), l0), float64(2.637558e+06)), l0), float64(357423)), l0), float64(32670)), l0), float64(1925)), l0), float64(66)), l0), float64(1)))
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, c, h, aa, aU, l, ab, ac, aV, K, aW, ad, aX, ae, aY, af int32
	var ag, aZ, ah, B, ai, aj, a0, L, ak, al, C, u, D, am, N, an int32
	var ao, E, v, F, O, a1, ap, G, aq, a2, H, P, a3, a4, I, a5 int32
	var ar, n, as, at int32
	var a6, a7, Q, au, av, aw, ax, R, ay, S, az, a8, a9 int64
	var ba, bb, bc, b, d, aA, aB, aC, aD, aE, o, p, q, i, aF, aG float64
	var j, k, T, aH, aI, aJ, aK, w, U, aL, x, V, aM, J, bd, be float64
	var bf, bg, y, bh, W, f, bi, g, bj, r, bk, bl, bm, z, bn, X float64
	var e, s, t, bo, aN, bp, aO, aP, bq, A, aQ, aR, aS, br, bs, Y float64
	var Z float64
	_ = a0
	aT = m.G0
	c = aT - 32
	m.G0 = c
	h = c + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 20158236 {
		goto n
	}
	aU = Fn2627(m, aa, 20158236)
	a = m.M
	if aU == 0 {
		goto o
	}
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a7
c:
	b = *(*float64)(unsafe.Add(a, uint32(c)+24))
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	K = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if ad == K {
		ae = K
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aX
p:
	if ae != 0 {
		at = K
		goto q
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto r
	}
	if uint64(base.I64_reinterpret_f64(b)<<1) < 18437736874454810624 {
		goto s
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aY
	aA = base.F64_copysign(float64(1), d)
	if base.F64_eq(d, float64(0)) != 0 {
		goto t
	}
	if base.F64_eq(aA, float64(1)) != 0 {
		goto u
	}
	af = 1
v:
	B = af
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto w
	}
	aC = base.F64_copysign(float64(1), b)
	if base.F64_eq(b, float64(0)) != 0 {
		goto x
	}
	if base.F64_eq(aC, float64(1)) != 0 {
		goto y
	}
	ai = 1
z:
	G = ai
e:
	aq = B*112 + 17576112 + G<<4
	br = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	bs = *(*float64)(unsafe.Add(a, uint32(aq)))
	Y = br
	Z = bs
A:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(c))) = Z
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	a2 = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	if P == a2 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73]))) = a4 + -1
	n = P
h:
	Fn2197(m, n)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = a9
	as = n
C:
	at = as
q:
	m.G0 = c + 32
	return at
o:
	l = Fn974(m, l1)
	a = m.M
	if l == 0 {
		goto D
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l+16)))
	bb = *(*float64)(unsafe.Add(a, uint32(l+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ba
	*(*float64)(unsafe.Add(a, uint32(h))) = bb
	goto c
D:
	aV = Fn4117(m)
	a = m.M
	if aV != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(h))) = -4616189618054758400
		goto c
	}
	bc = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(h))) = bc
	goto c
x:
	if base.F64_eq(aC, float64(1)) != 0 {
		goto E
	}
	ap = 2
F:
	G = ap
	goto e
s:
	if base.F64_gt(base.F64_abs(d), float64(4.4942328371557893e+307)) != 0 {
		goto G
	}
	if base.F64_gt(base.F64_abs(b), float64(4.4942328371557893e+307)) == 0 {
		goto H
	}
G:
	aE = float64(0.5)
	o = base.F64_abs(base.F64_mul(d, aE))
	p = base.F64_abs(base.F64_mul(b, aE))
	a0 = base.B2i32(uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)))
	if uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)) {
		goto I
	}
	q = p
J:
	Q = base.I64_reinterpret_f64(q)
	au = int64(uint64(Q) >> 52)
	if au == 2047 {
		aM = q
		goto j
	}
	if uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)) {
		goto K
	}
	i = o
L:
	if base.B2i32(Q == 0) == 0 {
		goto M
	}
	J = i
f:
	bd = Fn12586(m, J)
	a = m.M
	if base.F64_eq(d, d)&base.F64_eq(b, b) != 0 {
		goto N
	}
	f = base.F64_add(b, d)
a:
	aR = f
	aS = base.F64_add(bd, float64(1.3862943611198906))
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = a1
	Y = aR
	Z = aS
	goto A
r:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aZ
	if base.F64_eq(d, d) != 0 {
		goto P
	}
	B = 6
	goto d
t:
	if base.F64_eq(aA, float64(1)) != 0 {
		goto Q
	}
	ag = 2
R:
	B = ag
	goto d
u:
	af = 4
	goto v
Q:
	ag = 3
	goto R
P:
	aB = float64(1)
	if base.F64_eq(base.F64_copysign(aB, d), aB) != 0 {
		goto S
	}
	ah = 0
T:
	B = ah
	goto d
S:
	ah = 5
	goto T
w:
	if base.F64_eq(b, b) != 0 {
		goto U
	}
	G = 6
	goto e
y:
	ai = 4
	goto z
U:
	aD = float64(1)
	if base.F64_eq(base.F64_copysign(aD, b), aD) != 0 {
		goto V
	}
	aj = 0
W:
	G = aj
	goto e
V:
	aj = 5
	goto W
H:
	am = c + 16
	Fn6000(m, am, base.F64_add(d, float64(-1)), b)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(c)+16))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn6000(m, am, base.F64_add(d, float64(1)), b)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	r = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(r, r)&base.F64_eq(g, g) != 0 {
		goto X
	}
	e = base.F64_add(g, r)
b:
	s = base.F64_add(base.F64_mul(bi, r), base.F64_mul(g, bj))
	t = base.F64_abs(s)
	az = base.I64_reinterpret_f64(s)
	O = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if uint32(O) < 1049 {
		goto Y
	}
	bo = Fn12586(m, t)
	a = m.M
	A = base.F64_add(bo, float64(0.6931471805599453))
g:
	if az < 0 {
		goto Z
	}
	aQ = A
aa:
	aR = base.F64_add(e, e)
	aS = aQ
	goto O
j:
	J = aM
	goto f
I:
	q = o
	goto J
K:
	i = p
	goto L
M:
	av = base.I64_reinterpret_f64(i)
	aw = int64(uint64(av) >> 52)
	if aw == 2047 {
		J = i
		goto f
	}
	if !(base.I32_wrap_i64(aw)-base.I32_wrap_i64(au) < 65) {
		J = base.F64_add(o, p)
		goto f
	}
	if uint64(av) < 6908521828386340864 {
		goto ab
	}
	aF = float64(1.90109156629516e-211)
	j = base.F64_mul(q, aF)
	k = base.F64_mul(i, aF)
	T = float64(5.260135901548374e+210)
k:
	aH = base.F64_mul(k, k)
	aI = base.F64_mul(j, j)
	aJ = float64(1.34217729e+08)
	aK = base.F64_mul(j, aJ)
	w = base.F64_add(aK, base.F64_sub(j, aK))
	U = base.F64_sub(j, w)
	aL = base.F64_mul(k, aJ)
	x = base.F64_add(aL, base.F64_sub(k, aL))
	V = base.F64_sub(k, x)
	aM = base.F64_mul(T, base.F64_sqrt(base.F64_add(aH, base.F64_add(aI, base.F64_add(base.F64_add(base.F64_mul(U, U), base.F64_add(base.F64_mul(base.F64_add(w, w), U), base.F64_sub(base.F64_mul(w, w), aI))), base.F64_add(base.F64_mul(V, V), base.F64_add(base.F64_mul(base.F64_add(x, x), V), base.F64_sub(base.F64_mul(x, x), aH))))))))
	goto j
ab:
	if 2580562586483294207 < uint64(Q) {
		j = q
		k = i
		T = float64(1)
		goto k
	}
	aG = float64(5.260135901548374e+210)
	j = base.F64_mul(q, aG)
	k = base.F64_mul(i, aG)
	T = float64(1.90109156629516e-211)
	goto k
N:
	ax = base.I64_reinterpret_f64(d)
	L = base.I32_wrap_i64(int64(uint64(ax) >> 32))
	ak = base.I32_wrap_i64(ax)
	if L+-1072693248|ak == 0 {
		be = Fn12557(m, b)
		a = m.M
		f = be
		goto a
	}
	al = int32(uint32(L)>>30) & 2
	R = base.I64_reinterpret_f64(b)
	C = al | base.I32_wrap_i64(int64(uint64(R)>>63))
	u = base.I32_wrap_i64(int64(uint64(R)>>32)) & 2147483647
	if u|base.I32_wrap_i64(R) != 0 {
		goto ac
	}
	switch C {
	default:
		W = b
	case 2:
		goto ad
	case 3:
		goto ae
	}
l:
	f = W
	goto a
af:
	bh = *(*float64)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[74])))
	W = bh
	goto l
ag:
	if u == 2146435072 {
		goto ah
	}
	if uint32(u) <= uint32(D+67108864) {
		goto ai
	}
ah:
	f = base.F64_copysign(float64(1.5707963267948966), b)
	goto a
ae:
	f = float64(-3.141592653589793)
	goto a
ad:
	f = float64(3.141592653589793)
	goto a
ac:
	D = L & 2147483647
	if D|ak == 0 {
		f = base.F64_copysign(float64(1.5707963267948966), b)
		goto a
	}
	if D != 2146435072 {
		goto ag
	}
	if u != 2146435072 {
		goto af
	}
	bf = *(*float64)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[75])))
	f = bf
	goto a
ai:
	if al == 0 {
		goto aj
	}
	if uint32(u+67108864) < uint32(D) {
		y = float64(0)
		goto ak
	}
aj:
	bg = Fn12557(m, base.F64_abs(base.F64_div(b, d)))
	a = m.M
	y = bg
ak:
	switch C {
	default:
		W = y
		goto l
	case 1:
		goto al
	case 2:
		goto am
	case 3:
	}
	f = base.F64_add(base.F64_add(y, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
am:
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(y, float64(-1.2246467991473532e-16)))
	goto a
al:
	f = base.F64_neg(y)
	goto a
X:
	ay = base.I64_reinterpret_f64(r)
	N = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	an = base.I32_wrap_i64(ay)
	if N+-1072693248|an == 0 {
		bk = Fn12557(m, g)
		a = m.M
		e = bk
		goto b
	}
	ao = int32(uint32(N)>>30) & 2
	S = base.I64_reinterpret_f64(g)
	E = ao | base.I32_wrap_i64(int64(uint64(S)>>63))
	v = base.I32_wrap_i64(int64(uint64(S)>>32)) & 2147483647
	if v|base.I32_wrap_i64(S) != 0 {
		goto an
	}
	switch E {
	default:
		X = g
	case 2:
		goto ao
	case 3:
		goto ap
	}
m:
	e = X
	goto b
aq:
	bn = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[74])))
	X = bn
	goto m
ar:
	if v == 2146435072 {
		goto as
	}
	if uint32(v) <= uint32(F+67108864) {
		goto at
	}
as:
	e = base.F64_copysign(float64(1.5707963267948966), g)
	goto b
ap:
	e = float64(-3.141592653589793)
	goto b
ao:
	e = float64(3.141592653589793)
	goto b
an:
	F = N & 2147483647
	if F|an == 0 {
		e = base.F64_copysign(float64(1.5707963267948966), g)
		goto b
	}
	if F != 2146435072 {
		goto ar
	}
	if v != 2146435072 {
		goto aq
	}
	bl = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[75])))
	e = bl
	goto b
at:
	if ao == 0 {
		goto au
	}
	if uint32(v+67108864) < uint32(F) {
		z = float64(0)
		goto av
	}
au:
	bm = Fn12557(m, base.F64_abs(base.F64_div(g, r)))
	a = m.M
	z = bm
av:
	switch E {
	default:
		X = z
		goto m
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
	}
	e = base.F64_add(base.F64_add(z, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ax:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(z, float64(-1.2246467991473532e-16)))
	goto b
aw:
	e = base.F64_neg(z)
	goto b
Y:
	if !(uint32(O) < 1024) {
		aN = float64(1)
		bp = Fn12586(m, base.F64_add(base.F64_add(t, t), base.F64_div(aN, base.F64_add(t, base.F64_sqrt(base.F64_add(base.F64_mul(s, s), aN))))))
		a = m.M
		A = bp
		goto g
	}
	if uint32(O) < 997 {
		A = t
		goto g
	}
	aO = base.F64_mul(s, s)
	aP = float64(1)
	bq = Fn12588(m, base.F64_add(t, base.F64_div(aO, base.F64_add(base.F64_sqrt(base.F64_add(aO, aP)), aP))))
	a = m.M
	A = bq
	goto g
Z:
	aQ = base.F64_neg(A)
	goto aa
E:
	ap = 3
	goto F
B:
	I = Fn2372(m, 24)
	a = m.M
	if I == 0 {
		a5 = Fn4137(m)
		a = m.M
		as = a5
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20158236
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < ar {
		n = I
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = ar + 1
	n = I
	goto h
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, as, b, at, H, au, av, I, J, aw, K, ax, L, h, w, ay int32
	var N, O, l, P, Q, n, R, S, T, e, x, c, y, z, az, aA int32
	var U, V, W, X, A, o, aB, aC, Y, p, aD, Z, aa, aE, ab, ac int32
	var B, aF, aG, C, ad, ae, af, D, q, aH, aI, ag, r, aJ, ah, ai int32
	var aK, aj, ak, al, d, E, aL, am, aM, an, aN, s, t, aO, aP, i int32
	var aQ, ao, u, ap, f, aR, aq, F, G, ar, j, g, aS int32
	var k int64
	_, _ = aQ, aR
	v = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if uint32(l2+-1) < 2 {
		goto g
	}
	at = Fn4245(m, 17001608, l2, 1, 2)
	a = m.M
	if at == 0 {
		g = v
		goto a
	}
g:
	H = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = Fn516(m, au, b+16, H)
	a = m.M
	if av != 0 {
		g = H
		goto a
	}
	if l2 < 2 {
		goto e
	}
	I = 0
	J = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = Fn1665(m, aw, b+12, J, 23)
	a = m.M
	if K < I {
		g = I
		goto a
	}
	if uint32(K) < 5 {
		goto e
	}
	ax = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	h = Fn3052(m, 16929885)
	a = m.M
	if h != 0 {
		goto h
	}
	T = -1
i:
	if T < 0 {
		g = ax
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 5121 {
		goto j
	}
	y = x ^ -1
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, z)
	a = m.M
	if c&1 == 0 {
		U = c
		V = y
		W = e
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aA = *(*int32)(unsafe.Add(a, uint32((az^y)&255<<2)+uint32(_consts[77])))
	U = c + -1
	V = aA ^ int32(uint32(y)>>8)
	W = e + 1
k:
	X = U + 2
	A = V
	o = W
l:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Y = 255
	p = 2
	aD = *(*int32)(unsafe.Add(a, uint32((aC^A)&Y<<(uint(p)%32))+uint32(_consts[77])))
	Z = 8
	aa = aD ^ int32(uint32(A)>>(uint(Z)%32))
	aE = *(*int32)(unsafe.Add(a, uint32((aB^aa)&Y<<(uint(p)%32))+uint32(_consts[77])))
	ab = aE ^ int32(uint32(aa)>>(uint(Z)%32))
	ac = X + -2
	if p < ac {
		X = ac
		A = ab
		o = o + p
		goto l
	}
	if z != 0 {
		goto m
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		goto n
	}
	Fn515(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return g
h:
	w = 0
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if L != 0 {
		goto o
	}
	N = ay
p:
	O = 0
	l = Fn3416(m, h, N, 1, O, O)
	a = m.M
	if l != 0 {
		goto q
	}
	n = -1
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	T = n
	goto i
q:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		n = w
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		n = w
		goto c
	}
	Fn2144(m, l)
	a = m.M
	n = w
	goto c
o:
	N = L
	goto p
d:
	if d != -1 {
		goto r
	}
	E = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if am == E {
		an = E
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aM
s:
	if an != 0 {
		g = E
		goto a
	}
r:
	if 1024 < uint32(d) {
		goto t
	}
	j = d<<4 + 20252432
b:
	g = j
	goto a
j:
	if c < 1 {
		d = x
		goto d
	}
	B = x ^ -1
	if c&1 != 0 {
		goto u
	}
	C = B
	ad = e
	ae = c
v:
	if c == 1 {
		al = C
		goto w
	}
	af = ae + 2
	D = C
	q = ad
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ag = 255
	r = 2
	aJ = *(*int32)(unsafe.Add(a, uint32((aI^D)&ag<<(uint(r)%32))+uint32(_consts[77])))
	ah = 8
	ai = aJ ^ int32(uint32(D)>>(uint(ah)%32))
	aK = *(*int32)(unsafe.Add(a, uint32((aH^ai)&ag<<(uint(r)%32))+uint32(_consts[77])))
	aj = aK ^ int32(uint32(ai)>>(uint(ah)%32))
	ak = af + -2
	if r < ak {
		af = ak
		D = aj
		q = q + r
		goto x
	}
	al = aj
w:
	d = al ^ -1
	goto d
y:
	d = ab ^ -1
	goto d
m:
	Fn4781(m, z)
	a = m.M
	goto y
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aG = *(*int32)(unsafe.Add(a, uint32((aF^B)&255<<2)+uint32(_consts[77])))
	C = aG ^ int32(uint32(B)>>8)
	ad = e + 1
	ae = c + -1
	goto v
t:
	if 1073741823 < uint32(d) {
		goto z
	}
	aN = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if t == aN {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = aP + -1
	Fn2197(m, t)
	a = m.M
	u = t
B:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(u+ap))) = ap
	j = u
	goto b
z:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto C
	}
	aR = Fn4137(m)
	a = m.M
	j = 0
	goto b
A:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aQ = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = ao + 1
D:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	u = i
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aq + 1
E:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	F = d
	G = f + 12
F:
	*(*int32)(unsafe.Add(a, uint32(G))) = F & 1073741823
	ar = int32(uint32(F) >> 30)
	if ar != 0 {
		F = ar
		G = G + 4
		goto F
	}
	j = f
	goto b
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ad, w, d, x, ae, y, z, A, B, g, r, af, ag, ah, h, s int32
	var C, D, ai, aj, t, i, l, E, F, G, u, n, c, ak, j, e int32
	var al, am, an, H, ao, ap, I, J, f, K, L, N, v, O, P, Q int32
	var R, S, T, U, V, k, aq, W, X, Y, o, Z, aa, ab, ac, p int32
	var q, b int32
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != l0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = w & -2
	if d != 20198636 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x&-2 | base.B2i32(ae == 20187664)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < z {
		b = y
		goto a
	}
	A = 0
	B = z + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = B
	if B != 0 {
		b = A
		goto a
	}
	p = A
	q = 20198636
c:
	Fn2144(m, q)
	a = m.M
	b = p
a:
	return b
e:
	n = -1
	c = Fn2167(m, l1, l4)
	a = m.M
	if c == 0 {
		b = n
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	if j == 0 {
		goto n
	}
	e = Fn574(m, ak, 16927446)
	a = m.M
	if e != 0 {
		goto o
	}
	f = 0
p:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	if f != 0 {
		goto q
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		b = n
		goto a
	}
	v = -1
	O = N + v
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		p = v
		q = c
		goto c
	}
	b = v
	goto a
m:
	if w&1 == 0 {
		goto e
	}
	g = 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&2 != 0 {
		goto r
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	i = -1
b:
	if !(0 <= i) {
		return -1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		b = 0
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		b = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	u = 0
	if G == u {
		p = u
		q = l
		goto c
	}
	b = u
	goto a
r:
	if d != r {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = Fn1569(m, d, 0, ah)
	a = m.M
	if h != 0 {
		goto t
	}
	i = -1
	goto b
d:
	i = t
	goto b
s:
	if r != 0 {
		goto u
	}
	ai = Fn1574(m, d, g, g, 0)
	a = m.M
	i = ai
	goto b
t:
	s = Fn1574(m, d, g, g, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		t = s
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		t = s
		goto d
	}
	Fn2144(m, h)
	a = m.M
	i = s
	goto b
u:
	aj = Fn1574(m, d, g, g, r)
	a = m.M
	t = aj
	goto d
q:
	if c == 20198636 {
		goto v
	}
	P = Fn531(m, c, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if P != 0 {
		k = P
		goto i
	}
	b = n
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&2 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	H = an
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ap = Fn3163(m, j, H, ao)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	f = ap
	goto p
w:
	H = e + 16
	goto x
i:
	aq = Fn2171(m, l1, l4, k)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	if aq < 0 {
		b = n
		goto a
	}
	Y = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == Y {
		b = Y
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		b = Z
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 0
	if ab != 0 {
		b = ac
		goto a
	}
	p = ac
	q = o
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = V
	if V != 0 {
		goto l
	}
	Fn2144(m, 20198636)
	a = m.M
l:
	k = f
	goto i
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, be, bf, b, bg, bh, bi, i, bj, aa, ab, ac, ad, bk, z, A int32
	var ae, bl, j, af, ag, bm, ah, k, ai, aj, ak, bn, al, bo, am, l int32
	var an, ao, bp, n, ap, bq, o, br, B, bs, aq, ar, C, as, at, bt int32
	var D, bu, au, bv, bw, bx, by, p, av, bz, bA, bB, aw, E, q, F int32
	var G, ax, ay, az, H, aA, bC, aB, I, J, r, aC, bD, s, bE, K int32
	var bF, aD, aE, L, aF, aG, bG, N, bH, aH, bI, bJ, bK, bL, t, aI int32
	var bM, bN, bO, aJ, bP, bQ, aK, bR, c, bS, bT, bU, aL, bV, O, aM int32
	var aN, bW, f, bX, bY, u, aO, aP, v, bZ, b0, d, b1, aQ, aR, P int32
	var aS, w, aT, aU, Q, aV, R, aW, aX, aY, x, aZ, b2, a0, b3, S int32
	var a1, b4, T, U, e, a2, a3, a4, V, g, a5, W, a6, y, b5, a7 int32
	var X, h, a8, a9, ba, bb, b6, bc, Y, b7, bd int32
	var b8, b9 int64
	_, _, _, _, _, _, _, _ = by, bA, bL, bN, bV, bY, b1, b4
	if l2 == 2 {
		goto v
	}
	Z = 2
	be = Fn4245(m, 16789772, l2, Z, Z)
	a = m.M
	if be == 0 {
		return 0
	}
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn507(m, bf)
	a = m.M
	if b == 0 {
		goto w
	}
	if b != 0 {
		goto x
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	ah = -1
y:
	k = ah
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if k != -1 {
		l = k
		goto g
	}
w:
	ak = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if al == ak {
		am = ak
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bo
z:
	if am == 0 {
		goto A
	}
	return 0
g:
	an = 4
	ao = l1 + an
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	ap = 20456968
	bq = m.G0
	o = bq - 16
	m.G0 = o
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if br&2 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if B == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if bs == ap {
		p = B
		goto i
	}
B:
	aq = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar < 2 {
		goto h
	}
	C = aq + 20
	as = ar + -1
C:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(at+85))))
	if bt&2 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(at+448)))
	if D == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if bu == ap {
		p = D
		goto i
	}
j:
	au = as + -1
	if au != 0 {
		C = C + 4
		as = au
		goto C
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = Fn4103(m, bx, 16923199, o)
	a = m.M
	p = bw
i:
	m.G0 = o + 16
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if av == 20198044 {
		goto k
	}
	bz = Fn2627(m, av, 20198044)
	a = m.M
	if bz != 0 {
		goto k
	}
	bA = Fn4136(m)
	a = m.M
	aw = 0
D:
	E = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	q = *(*int32)(unsafe.Add(a, uint32(aw+52)))
	if E == q {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto E
	}
	G = E
F:
	if G != q {
		goto G
	}
	J = 1
m:
	if J != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = 20456968
	bD = m.G0
	s = bD - 16
	m.G0 = s
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if bE&2 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if K == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if bF == aC {
		t = K
		goto o
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(r+172)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE < 2 {
		goto n
	}
	L = aD + 20
	aF = aE + -1
I:
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+85))))
	if bG&2 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(aG+448)))
	if N == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if bH == aC {
		t = N
		goto o
	}
p:
	aH = aF + -1
	if aH != 0 {
		L = L + 4
		aF = aH
		goto I
	}
n:
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn4103(m, bK, 16923199, s)
	a = m.M
	t = bJ
o:
	m.G0 = s + 16
	aI = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aI == 20198044 {
		goto q
	}
	bM = Fn2627(m, aI, 20198044)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = Fn4136(m)
	a = m.M
	aJ = 0
J:
	bP = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bR = m.G0
	c = bR - 16
	m.G0 = c
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	if aK != 20198636 {
		goto K
	}
	aL = 16920033
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(c))) = 16789772
	bV = Fn4103(m, bS, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&1 == 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bi, 16951298)
		a = m.M
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(i)) {
		bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
		k = bj * (1 - i&3)
		goto e
	}
	aa = 3
	ab = int32(uint32(i) >> (uint(aa) % 32))
	ac = i & aa
	ad = ab<<2 + b
	bk = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	z = bk
	A = ad + 4
	ae = ab + -1
M:
	if 3 < uint32(z) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	j = bl | z<<30
	af = ae + -1
	if 0 < af {
		z = j
		A = A + -4
		ae = af
		goto M
	}
	if j < 0 {
		goto N
	}
	k = j * (1 - ac)
	goto e
a:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bm, 16803312)
	a = m.M
	goto d
N:
	if uint32(ac) < 2 {
		goto a
	}
	ag = -2147483648
	if j == ag {
		ah = ag
		goto y
	}
	goto a
A:
	l = -1
	goto g
k:
	bB = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aw = bB
	goto D
l:
	O = *(*int32)(unsafe.Add(a, uint32(ao)))
	aM = l0 + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	u = bW
P:
	aO = 0
	aP = l0 + 20
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	if v == aO {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aR = bZ
	P = v
	aS = b0
R:
	w = aS + 1
	if w <= aR {
		goto r
	}
	aT = 3
	if w < 9 {
		goto S
	}
	aU = 6
T:
	Q = w>>(uint(aT)%32) + w + aU
	if 536870911 < uint32(Q) {
		goto s
	}
	aV = 1
	if uint32(aV) < uint32(Q) {
		goto U
	}
	R = aV
V:
	aW = R << 2
	aX = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if aX == P+16 {
		goto W
	}
	aY = Fn2364(m, aX, aW)
	a = m.M
	if aY != 0 {
		S = aY
		goto b
	}
s:
	b4 = Fn4137(m)
	a = m.M
	T = -1
t:
	if T < 0 {
		bd = aO
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = *(*int32)(unsafe.Add(a, uint32(U+4)))
	a2 = u + l
	a3 = 0
	if a3 < a2 {
		goto Y
	}
	a4 = a3
Z:
	if l < 0 {
		goto aa
	}
	V = l
ab:
	if V < u {
		goto ac
	}
	g = u
ad:
	if e <= g {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	W = (e - g) & 3
	if W == 0 {
		X = e
		goto ae
	}
	a6 = W
	y = e<<2 + a5 + -4
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = b5
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		y = y + -4
		goto af
	}
	X = e - W
ae:
	if 4294967292 < uint32(g-e) {
		goto u
	}
	h = X<<2 + a5 + -16
	a8 = X
ag:
	b8 = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(h+12))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h+4))) = b9
	a9 = a8 + -4
	if g < a9 {
		h = h + -16
		a8 = a9
		goto ag
	}
u:
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		bc = e
		Y = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ba + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = b6
	Y = bb
ah:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = bc + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b7+g<<2))) = O
	bd = 20198636
X:
	return bd
c:
	J = I
	goto m
E:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if az < 1 {
		I = ay
		goto c
	}
	H = F + 16
	aA = az
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if bC == q {
		goto aj
	}
	aB = aA + -1
	if aB == 0 {
		I = ay
		goto c
	}
	H = H + 4
	aA = aB
	goto ai
ak:
	I = base.B2i32(q == 20217688)
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if ax != 0 {
		G = ax
		goto F
	}
	goto ak
aj:
	J = 1
	goto m
q:
	bO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aJ = bO
	goto J
K:
	bT = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	aL = bU
	goto L
O:
	f = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = f
	if f == 0 {
		bX = *(*int32)(unsafe.Add(a, _consts[1]))
		bY = Fn1132(m, bX)
		a = m.M
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 4
	u = 0
	goto P
Q:
	d = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	if d == 0 {
		b1 = Fn4137(m)
		a = m.M
		T = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = d + 16
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aQ
	aR = aQ
	P = d
	aS = 0
	goto R
r:
	T = 0
	goto t
S:
	aU = aT
	goto T
U:
	R = Q
	goto V
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = S
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = R
	goto r
W:
	x = Fn2362(m, aW)
	a = m.M
	if x == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = b2 << 2
	if a0 == 0 {
		S = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	base.MemoryCopy(m, x, b3, a0)
	S = x
	goto b
Y:
	a4 = a2
	goto Z
aa:
	V = a4
	goto ab
ac:
	g = V
	goto ad
}
func Fn6785(m *base.Module, l0 int32) {
	a := m.M
	var ag, b, ah, n, ai, aj, ak, al, G, j, e, f, am, an, c, H int32
	var ao, ap, aq, ar, as, d, at, o, au, p, av, I, q, aw, u, h int32
	var J, K, L, N, v, O, P, Q, w, R, S, ax, k, x, T, U int32
	var ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, g, aJ, r int32
	var aK, s, aL, t, aM, A, i, V, W, X, Y, B, Z, aa, ab, C int32
	var ac, ad, aN, l, D, ae, af, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, E, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var F int64
	_, _, _, _, _, _ = aF, aX, aY, a9, ba, bd
	ag = m.G0
	b = ag - 48
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	if ah == 0 {
		goto m
	}
	n = 1
	ai = *(*int32)(unsafe.Add(a, _consts[81]))
	if ai != l0 {
		goto n
	}
	j = n
	e = 20467696
	f = l0
e:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	H = e + 4
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao == am {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if uint32(f) < 65 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
f:
	if j == 0 {
		goto p
	}
q:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aq
	ar = Fn12336(m, c, 17052848, 20)
	a = m.M
	if -1 < ar {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	if as == 27 {
		goto q
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if d&3 == 0 {
		h = d
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 0 {
		goto s
	}
	x = d - d
t:
	T = 2147483647
	if uint32(x) < uint32(T) {
		goto u
	}
	U = T
g:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = ay
	az = Fn12336(m, c, d, U)
	a = m.M
	if -1 < az {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	if aA == 27 {
		goto g
	}
h:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aB
	aC = Fn12336(m, c, 17063347, 2)
	a = m.M
	if -1 < aC {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aD == 27 {
		goto h
	}
i:
	aU = *(*int32)(unsafe.Add(a, _consts[83]))
	aV = *(*int32)(unsafe.Add(a, _consts[84]))
	aW = *(*int32)(unsafe.Add(a, _consts[85]))
	if aW != 0 {
		goto v
	}
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	switch aV + -1 {
	case 0:
		goto w
	case 1:
		goto j
	default:
	}
x:
	if E != 0 {
		Fn5146(m, c, E, 1)
		a = m.M
	}
y:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = a2
v:
	a3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a3 != 0 {
		goto z
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a5 == a4 {
		goto A
	}
B:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = a6
	a7 = Fn12336(m, c, 17063705, 1)
	a = m.M
	if -1 < a7 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a8 == 27 {
		goto B
	}
C:
	a9 = Fn5242(m, c, 17056702, 57)
	a = m.M
	ba = Fn5242(m, c, 17056267, 38)
	a = m.M
A:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bb
z:
	bc = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn4736(m, c, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = an
	bd = Fn8061(m, l0)
	a = m.M
m:
	m.G0 = b + 48
	return
n:
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	if aj == l0 {
		j = n
		e = 20467716
		f = l0
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	if ak == l0 {
		j = n
		e = 20467736
		f = l0
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	if al == l0 {
		j = n
		e = 20467756
		f = l0
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[93]))
	j = base.B2i32(G == l0)
	e = 20467776
	f = G
	goto e
o:
	switch f + -9 {
	case 0, 10:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[94]))) = ap
	goto f
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	goto f
p:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+31)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	y = 16
	aE = m.G0
	z = aE - y
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	aF = Fn12661(m, b+y, 23, 16958647, b)
	a = m.M
	m.G0 = z + y
E:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aG
	aH = Fn12336(m, c, 17052910, 43)
	a = m.M
	if -1 < aH {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aI == 27 {
		goto E
	}
F:
	g = b + 16
	if g&3 == 0 {
		i = g
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aJ != 0 {
		goto G
	}
	D = g - g
H:
	ae = 2147483647
	if uint32(D) < uint32(ae) {
		goto I
	}
	af = ae
k:
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aO
	aP = Fn12336(m, c, g, af)
	a = m.M
	if -1 < aP {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if aQ == 27 {
		goto k
	}
l:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aR
	aS = Fn12336(m, c, 17063347, 2)
	a = m.M
	if -1 < aS {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	if aT == 27 {
		goto l
	}
J:
	goto i
c:
	x = k - d
	goto t
a:
	J = h + -5
	K = h + -4
K:
	L = 4
	N = J + L
	v = K + L
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = v
		goto K
	}
	Q = N
	w = v
L:
	R = 1
	S = Q + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ax != 0 {
		Q = S
		w = w + R
		goto L
	}
	k = S
	goto c
s:
	o = d + 1
	if o&3 == 0 {
		h = o
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		k = o
		goto c
	}
	p = d + 2
	if p&3 == 0 {
		h = p
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		k = p
		goto c
	}
	I = 3
	q = d + I
	if q&I == 0 {
		h = q
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		k = q
		goto c
	}
	u = d + 4
	if u&3 != 0 {
		k = u
		goto c
	}
	h = u
	goto a
u:
	U = x
	goto g
d:
	D = l - g
	goto H
b:
	V = i + -5
	W = i + -4
M:
	X = 4
	Y = V + X
	B = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = B
		goto M
	}
	ab = Y
	C = B
N:
	ac = 1
	ad = ab + ac
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aN != 0 {
		ab = ad
		C = C + ac
		goto N
	}
	l = ad
	goto d
G:
	r = b + 17
	if r&3 == 0 {
		i = r
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK == 0 {
		l = r
		goto d
	}
	s = b + 18
	if s&3 == 0 {
		i = s
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL == 0 {
		l = s
		goto d
	}
	t = b + 19
	if t&3 == 0 {
		i = t
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		l = t
		goto d
	}
	A = b + 20
	if A&3 != 0 {
		l = A
		goto d
	}
	i = A
	goto b
I:
	af = D
	goto k
j:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aZ
	a0 = Fn12336(m, c, 17056387, 52)
	a = m.M
	if -1 < a0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a1 == 27 {
		goto j
	}
O:
	goto x
w:
	aY = Fn5147(m, c, 0, E, aU)
	a = m.M
	goto y
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ae, b, af, B, ag, ah, h, C, D, t, u, ai, aj, i, ak int32
	var E, al, F, am, an, ao, G, H, I, ap, J, aq, o, ar, as, at int32
	var au, j, av, K, L, N, aw, ax, ay, az, k, aA, l, O, p, v int32
	var P, Q, aB, aC, aD, R, aE, w, S, T, aF, aG, U, c, V, aH int32
	var aI, W, aJ, aK, x, aL, f, aM, aN, aO, aP, X, aQ, aR, aS, aT int32
	var aU, aV, y, q, aW, aX, aY, aZ, a0, d, Y, a1, Z, n, z, g int32
	var e, a2, r, aa, ab, s, ac, ad int32
	var a3, a4, a5, a6, a7, a8, a9 int64
	_, _ = ap, aI
	A = 0
	ae = m.G0
	b = ae - 4192
	m.G0 = b
	if l3 == A {
		B = A
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = af
k:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	a3 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
	if l1 == ag {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		t = l1
		goto l
	}
h:
	h = 0
	C = 1
	D = Fn4244(m, l1, l2, h, l3, 20469960, C, C, h, h, b+72)
	a = m.M
	if D == h {
		e = h
		goto a
	}
	t = D
l:
	u = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = Fn6812(m, ai, b+8)
	a = m.M
	if aj == u {
		e = u
		goto a
	}
	if B+l2 == 1 {
		l = -2
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if i == 20198636 {
		l = -2
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if E != 0 {
		goto m
	}
	F = 0
n:
	if F != 0 {
		goto o
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto p
	}
	I = G
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ap = Fn4103(m, an, 16850624, b)
	a = m.M
	e = am
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2365(m, a2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	m.G0 = b + 4192
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, v)
	a = m.M
	if l == -2 {
		goto r
	}
	P = b + 80
	Q = 4096
	if l == -2 {
		goto s
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aB != 47 {
		goto t
	}
s:
	aC = Fn12423(m, p, P, Q)
	a = m.M
	R = aC
u:
	c = R
v:
	if v != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 4
	aq = m.G0
	o = aq - 16
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(i+J)))
	if ar != 20150792 {
		goto x
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	au = Fn3418(m, at, 16860708, 1)
	a = m.M
	if au != 0 {
		k = as
		goto c
	}
x:
	j = Fn507(m, i)
	a = m.M
	if j != 0 {
		goto y
	}
	k = 0
c:
	m.G0 = o + 16
	if k == 0 {
		e = u
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = aA
	goto d
m:
	al = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(al != 0)
	goto n
p:
	I = H + 1
	goto q
y:
	av = Fn1653(m, j, o+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if !(N < 1) {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ax, 16890969)
		a = m.M
		k = aw
		goto c
	}
	if !(-1 < N) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, az, 16891150)
		a = m.M
		k = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+J))) = av
	k = 1
	goto c
r:
	aE = m.G0
	w = aE - 16
	m.G0 = w
	S = Fn12405(m, p, w+12, 20539868, 20539872, 1)
	a = m.M
	T = -1
	if S != T {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	U = T
A:
	m.G0 = w + 16
	c = U
	goto v
t:
	aD = Fn12383(m, l, p, P, Q)
	a = m.M
	R = aD
	goto u
z:
	aF = *(*int32)(unsafe.Add(a, _consts[103]))
	aG = Fn12383(m, S, aF, b+80, 4096)
	a = m.M
	U = aG
	goto A
B:
	if -1 < c {
		goto C
	}
	V = 0
	aH = *(*int32)(unsafe.Add(a, _consts[104]))
	aI = Fn4139(m, aH, O, V)
	a = m.M
	e = V
	goto a
w:
	Fn4781(m, v)
	a = m.M
	goto B
C:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+80+c))) = uint8(W)
	aJ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 == W {
		goto D
	}
	x = b + 80
	aL = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	if aM == aL {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	aP = Fn3050(m, x, c, aN, aO, 0)
	a = m.M
	y = aP
j:
	e = y
	goto a
D:
	q = b + 80
	if -1 < c {
		goto F
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16907759)
	a = m.M
	g = aW
b:
	e = g
	goto a
E:
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	if X != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
		aR = Fn3079(m, x, c, X, aQ)
		a = m.M
		y = aR
		goto j
	}
	aS = Fn4789(m, f)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS+76)))
	aU = Fn3094(m, aT)
	a = m.M
	aV = Fn3105(m, x, c, aU, 0)
	a = m.M
	y = aV
	goto j
F:
	if q == 0 {
		goto G
	}
	if c == 1 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		g = aY*24 + 20268852
		goto b
	}
G:
	if c == 0 {
		g = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, a0, 16928966)
		a = m.M
		g = aZ
		goto b
	}
	d = Fn2372(m, c+17)
	a = m.M
	if d == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = Y + 1
I:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(a1)
	n = d
J:
	if q == 0 {
		z = n
		goto g
	}
	if c == 0 {
		z = n
		goto g
	}
	base.MemoryCopy(m, n+16, q, c)
	g = n
	goto b
g:
	g = z
	goto b
H:
	Z = Fn4137(m)
	a = m.M
	if Z != 0 {
		n = Z
		goto J
	}
	z = 0
	goto g
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, r, s, k, ab, l, e, t, u, v, w, x, y, z, A int32
	var ac, n, B, f, C, ad, o, p, g, D, b, E, ae, af, F, ag int32
	var G, ah, H, ai, I, h, J, K, aj, i, ak, L, N, al, am, an int32
	var ao, O, ap, aq, c, ar, j, P, as, at, Q, au, R, av, S, T int32
	var U, V, W, X, Y, Z, aa int32
	_ = ao
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if d == 0 {
		goto j
	}
	q = 0
	if base.B2i32(l2 != q)&base.B2i32(d == 7) == q {
		goto k
	}
j:
	if l2 != 0 {
		goto l
	}
	r = l1 + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		e = s
		goto m
	}
	k = 0
	ab = Fn2661(m, l0)
	a = m.M
	l = Fn6909(m, ab, l1, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	if l == k {
		p = k
		goto c
	}
	e = l
m:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t <= 1073741823 {
		goto n
	}
	b = e
a:
	if b != 0 {
		goto o
	}
	E = 0
	ae = *(*int32)(unsafe.Add(a, _consts[109]))
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if F == E {
		G = E
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ag
p:
	ah = Fn4118(m, G, ae)
	a = m.M
	if ah != 0 {
		goto q
	}
	return -1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	return -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
k:
	if d != 7 {
		goto s
	}
	return 0
o:
	aj = m.G0
	i = aj - 16
	m.G0 = i
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ak&2 != 0 {
		goto t
	}
	N = 16917258
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = Fn4103(m, an, N, i)
	a = m.M
	O = am
v:
	m.G0 = i + 16
	ap = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	c = Fn2167(m, b, aq)
	a = m.M
	if c == 0 {
		goto b
	}
	ar = m.G0
	j = ar - 16
	m.G0 = j
	P = Fn1653(m, c, j+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, at, 16900847)
	a = m.M
w:
	m.G0 = j + 16
	if P != -1 {
		goto x
	}
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
y:
	if S != 0 {
		goto r
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	return base.B2i32(P&61440 == l3)
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
z:
	b = g
	goto a
c:
	b = p
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if u != 0 {
		g = u
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if v == 0 {
		goto A
	}
	y = base.B2i32(v == 7)
B:
	if y != 0 {
		goto C
	}
	z = l1 + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		f = A
		goto i
	}
	ac = Fn2661(m, l0)
	a = m.M
	n = Fn6909(m, ac, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	if n != 0 {
		f = n
		goto i
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = B
	b = B
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	b = e
	goto a
A:
	w = 0
	x = Fn6901(m, l0, l1, w, 40960)
	a = m.M
	if x == -1 {
		p = w
		goto c
	}
	y = x
	goto B
C:
	ad = Fn2661(m, l0)
	a = m.M
	o = Fn6909(m, ad, l1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = o
	if o != 0 {
		g = o
		goto d
	}
	p = 0
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = f
	g = f
	goto d
q:
	H = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ai + 88
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if h == H {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	return 0
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if L != 0 {
		O = L
		goto v
	}
	N = 16923433
	goto u
s:
	if l3 == 16384 {
		return base.B2i32(d == 3)
	}
	return base.B2i32(d == 4)
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, au, o, av, z, A, aw, ax, ay, az, B, aA, b, C, aB int32
	var aC, aD, D, E, aE, aF, aG, aH, aI, F, aJ, s, G, H, aK, aL int32
	var aM, aN, aO, aP, h, i, I, J, K, t, p, c, aQ, aR, aS, aT int32
	var aU, d, L, aV, N, O, P, Q, R, S, T, U, g, V, W, X int32
	var aW, q, aX, Y, Z, aY, aZ, a0, a1, aa, a2, e, ab, a3, a4, a5 int32
	var ac, ad, a6, a7, a8, a9, ba, ae, bb, u, af, ag, bc, bd, be, bf int32
	var bg, bh, j, ah, k, ai, aj, bi, r, bj, ak, al, bk, bl, bm, bn int32
	var am, bo, f, an, bp, bq, br, ao, ap, bs, bt, bu, bv, bw, aq, bx int32
	var v, ar, as, by, bz, bA, bB, bC, bD, l, w, n, at int32
	_, _, _, _, _, _ = az, aN, a1, bf, bn, bB
	if l2 != 0 {
		goto o
	}
	x = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		i = y
		goto p
	}
	au = m.G0
	o = au - 16
	m.G0 = o
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if av&2 != 0 {
		goto q
	}
	A = 16917258
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn4103(m, ay, A, o)
	a = m.M
	B = ax
s:
	m.G0 = o + 16
	aA = m.G0
	b = aA - 160
	m.G0 = b
	C = 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	aC = Fn3110(m, aB, b+C)
	a = m.M
	if aC != 0 {
		goto t
	}
	h = 0
e:
	m.G0 = b + 160
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if h == 0 {
		w = 0
		goto c
	}
	i = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I <= 1073741823 {
		goto u
	}
	return i
d:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
v:
	return n
c:
	return w
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if J != 0 {
		n = J
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if K == 0 {
		goto w
	}
	V = base.B2i32(K == 7)
x:
	if V != 0 {
		goto y
	}
	W = l0 + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		k = X
		goto f
	}
	aW = m.G0
	q = aW - 16
	m.G0 = q
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aX&2 != 0 {
		goto z
	}
	Z = 16917258
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn4103(m, a0, Z, q)
	a = m.M
	aa = aZ
B:
	m.G0 = q + 16
	a2 = m.G0
	e = a2 - 160
	m.G0 = e
	ab = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	a4 = Fn3110(m, a3, e+ab)
	a = m.M
	if a4 != 0 {
		goto C
	}
	j = 0
g:
	m.G0 = e + 160
	*(*int32)(unsafe.Add(a, uint32(W))) = j
	if j != 0 {
		k = j
		goto f
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = ah
	return ah
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if z != 0 {
		B = z
		goto s
	}
	A = 16923433
	goto r
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = aD + 16
	E = l0 + 40
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = Fn4272(m)
	a = m.M
	if aE == -2 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = Fn12399(m, aG, D, b+16, 1)
	a = m.M
	F = aH
E:
	Fn4273(m, aF)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	if F == 0 {
		goto F
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = aJ
	aL = *(*int32)(unsafe.Add(a, _consts[104]))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aN = Fn4138(m, aL, aM)
	a = m.M
	h = aK
	goto e
D:
	aI = Fn12425(m, D, b+16)
	a = m.M
	F = aI
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aP = Fn6856(m, aO, b+16)
	a = m.M
	h = aP
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	return i
w:
	t = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if p == t {
		goto G
	}
	if 0&base.B2i32(p == 7) == 0 {
		goto H
	}
G:
	c = Fn6906(m, l0, l1, t)
	a = m.M
	if c != 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[109]))
	aR = Fn4122(m, aQ)
	a = m.M
	if aR != 0 {
		goto J
	}
	g = -1
a:
	if g == -1 {
		w = t
		goto c
	}
	V = g
	goto x
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	g = -1
	goto a
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
H:
	if p != 7 {
		goto L
	}
	g = 0
	goto a
I:
	aS = Fn2661(m, l1)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	d = Fn2167(m, c, aU)
	a = m.M
	if d == 0 {
		goto b
	}
	L = Fn1654(m, d)
	a = m.M
	if L != -1 {
		goto M
	}
	aV = Fn4117(m)
	a = m.M
	if aV != 0 {
		goto K
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	g = base.B2i32(L&61440 == 40960)
	goto a
J:
	Fn4127(m)
	a = m.M
	g = 0
	goto a
L:
	g = base.B2i32(p == 4)
	goto a
y:
	aj = 16
	bi = m.G0
	r = bi - aj
	m.G0 = r
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bj&2 != 0 {
		goto N
	}
	al = 16917258
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = Fn4103(m, bm, al, r)
	a = m.M
	am = bl
P:
	m.G0 = r + 16
	bo = m.G0
	f = bo - 160
	m.G0 = f
	an = 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	bq = Fn3110(m, bp, f+an)
	a = m.M
	if bq != 0 {
		goto Q
	}
	l = 0
l:
	m.G0 = f + 160
	*(*int32)(unsafe.Add(a, uint32(l0+aj))) = l
	if l != 0 {
		n = l
		goto d
	}
	w = 0
	goto c
f:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	n = k
	goto d
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if Y != 0 {
		aa = Y
		goto B
	}
	Z = 16923433
	goto A
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = a5 + 16
	ad = l0 + 40
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = Fn4272(m)
	a = m.M
	if a6 == -2 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = Fn12399(m, a8, ac, e+16, 1)
	a = m.M
	ae = a9
T:
	Fn4273(m, a7)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto m
	}
	Fn2144(m, u)
	a = m.M
m:
	if ae == 0 {
		goto U
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = bb
	bd = *(*int32)(unsafe.Add(a, _consts[104]))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bf = Fn4138(m, bd, be)
	a = m.M
	j = bc
	goto g
S:
	ba = Fn12425(m, ac, e+16)
	a = m.M
	ae = ba
	goto T
U:
	bg = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	bh = Fn6856(m, bg, e+16)
	a = m.M
	j = bh
	goto g
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ak != 0 {
		am = ak
		goto P
	}
	al = 16923433
	goto O
Q:
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = br + 16
	ap = l0 + 40
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = Fn4272(m)
	a = m.M
	if bs == -2 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	bv = Fn12399(m, bu, ao, f+16, 0)
	a = m.M
	aq = bv
W:
	Fn4273(m, bt)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto n
	}
	Fn2144(m, v)
	a = m.M
n:
	if aq == 0 {
		goto X
	}
	by = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = bx
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = Fn4138(m, bz, bA)
	a = m.M
	l = by
	goto l
V:
	bw = Fn12424(m, ao, f+16)
	a = m.M
	aq = bw
	goto W
X:
	bC = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bD = Fn6856(m, bC, f+16)
	a = m.M
	l = bD
	goto l
}
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, g, n, o, p, q, r, s, f, j, t, u, v, w, k, h int32
	var H, I, l, J, e, x, b, K, L, y, z, N, O, P, Q, R int32
	var S, T, A, U, i, B, c, C, D, E, F, d int32
	_ = R
	G = m.G0
	g = G - 16
	m.G0 = g
	if l0 != 1 {
		goto e
	}
	if l2|l1 != 0 {
		goto f
	}
	n = 20474300
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < o {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = o + 1
	d = n
a:
	m.G0 = g + 16
	return d
e:
	E = 20198636
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < F {
		d = E
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = F + 1
	d = E
	goto a
f:
	if uint32(l2) < 1000000 {
		f = l1
		j = l2
		goto g
	}
	p = 1000000
	q = base.I32_div_s(l2, p)
	r = q*-1000000 + l2
	s = r >> 31
	f = q + l1 + s
	j = s&p + r
g:
	if 86400 <= uint32(f) {
		goto h
	}
	k = f
	h = 0
i:
	if k|j|h != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[114]))
	if H != 20474960 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	x = I
	b = 20475268
j:
	switch x + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = Fn4103(m, Q, 16980265, g)
	a = m.M
	c = P
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = c
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto a
h:
	t = 86400
	u = base.I32_div_s(f, t)
	v = u*-86400 + f
	w = v >> 31
	k = w&t + v
	h = w + u
	goto i
d:
	l = 0
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	e = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 20474960, l)
	a = m.M
	if e == l {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = j
	*(*int32)(unsafe.Add(a, uint32(e+16))) = k
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = -1
	x = h
	b = e
	goto j
c:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[111]))
	if b != T {
		goto n
	}
	c = 20474300
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < O {
		goto c
	}
	goto m
l:
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if L != 0 {
		goto c
	}
	y = 20474300
	z = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < z {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = z + 1
	c = y
	goto b
n:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[112]))
	i = m.T0[U].(func(*base.Module, int32, int32) int32)(m, 20478816, A)
	a = m.M
	if i == A {
		c = S
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	c = i
	goto b
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, aG, U, aH, aI, j, aJ, aK, aL, y, J, V, p, q, W int32
	var k, s, K, X, aM, z, aN, aO, aP, A, Y, aQ, Z, aR, aa, ab int32
	var L, l, ac, aS, B, aT, aU, aV, C, ad, aW, ae, aX, af, ag, N int32
	var r, ah, aY, D, aZ, a0, a1, E, ai, a2, aj, a3, ak, al, O, t int32
	var am, a4, F, a5, a6, a7, G, an, a8, ao, a9, ap, aq, ar, H, P int32
	var Q, ba, bb, I, bc, bd, be, R, as, bf, at, bg, au, d, e, f int32
	var g, c, h, av, bh, aw, bi, S, u, ax, v, w, bj, ay, az, aA int32
	var T, bk, n, o, aB, aC, aD, aE, x, i int32
	aF = m.G0
	b = aF - 64
	m.G0 = b
	if l3 != 0 {
		goto q
	}
	U = 0
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aH != 0 {
		goto s
	}
	j = 20198636
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if l1 == 0 {
		goto e
	}
	if 5 < uint32(l2) {
		goto e
	}
	if l3 == 0 {
		k = l1
		goto u
	}
e:
	q = 0
	W = Fn4244(m, l1, l2, q, l3, 20477104, q, 5, q, q, b+32)
	a = m.M
	if W == q {
		i = q
		goto b
	}
	k = W
u:
	s = aK<<8 | aJ<<16 | aL
	K = U + l2
	if K == 0 {
		d = s
		e = V
		f = J
		g = y
		c = p
		h = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == 0 {
		L = K
		l = V
		goto f
	}
	aM = m.G0
	z = aM - 16
	m.G0 = z
	aN = Fn1653(m, X, z+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aO == 0 {
		A = aN
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aP, 16791302)
	a = m.M
	A = -1
v:
	m.G0 = z + 16
	if A != -1 {
		goto g
	}
	Y = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if Z == Y {
		aa = Y
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aR
w:
	if aa == 0 {
		goto g
	}
	i = 0
b:
	m.G0 = b + 64
	return i
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	U = aG
	goto r
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = aI
	goto t
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if av != 20476700 {
		goto x
	}
	bh = Fn6957(m, e, f, g, d, h, c, 20476700)
	a = m.M
	i = bh
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ac == 0 {
		N = L
		r = J
		goto h
	}
	aS = m.G0
	B = aS - 16
	m.G0 = B
	aT = Fn1653(m, ac, B+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aU == 0 {
		C = aT
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aV, 16791302)
	a = m.M
	C = -1
y:
	m.G0 = B + 16
	if C != -1 {
		goto i
	}
	ad = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if ae == ad {
		af = ad
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aX
z:
	if af == 0 {
		goto i
	}
	i = 0
	goto b
g:
	ab = K + -1
	if ab == 0 {
		d = s
		e = A
		f = J
		g = y
		c = p
		h = j
		goto a
	}
	L = ab
	l = A
	goto f
h:
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ah == 0 {
		O = N
		t = y
		goto j
	}
	aY = m.G0
	D = aY - 16
	m.G0 = D
	aZ = Fn1653(m, ah, D+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a0 == 0 {
		E = aZ
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a1, 16791302)
	a = m.M
	E = -1
A:
	m.G0 = D + 16
	if E != -1 {
		goto k
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
B:
	if ak == 0 {
		goto k
	}
	i = 0
	goto b
i:
	ag = L + -1
	if ag == 0 {
		d = s
		e = l
		f = C
		g = y
		c = p
		h = j
		goto a
	}
	N = ag
	r = C
	goto h
j:
	am = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if am == 0 {
		ar = O
		H = s
		goto l
	}
	a4 = m.G0
	F = a4 - 16
	m.G0 = F
	a5 = Fn1653(m, am, F+12)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a6 == 0 {
		G = a5
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a7, 16791302)
	a = m.M
	G = -1
C:
	m.G0 = F + 16
	if G != -1 {
		goto m
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
D:
	if ap == 0 {
		goto m
	}
	i = 0
	goto b
k:
	al = N + -1
	if al == 0 {
		d = s
		e = l
		f = r
		g = E
		c = p
		h = j
		goto a
	}
	O = al
	t = E
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if P == 0 {
		Q = j
		goto n
	}
	if ar != 1 {
		Q = P
		goto n
	}
	d = H
	e = l
	f = r
	g = t
	c = p
	h = P
	goto a
m:
	aq = O + -1
	if aq == 0 {
		d = G
		e = l
		f = r
		g = t
		c = p
		h = j
		goto a
	}
	ar = aq
	H = G
	goto l
n:
	ba = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bb = m.G0
	I = bb - 16
	m.G0 = I
	bc = Fn1653(m, ba, I+12)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bd == 0 {
		R = bc
		goto E
	}
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, be, 16791302)
	a = m.M
	R = -1
E:
	m.G0 = I + 16
	if R != -1 {
		d = H
		e = l
		f = r
		g = t
		c = R
		h = Q
		goto a
	}
	as = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if at == as {
		au = as
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bg
F:
	if au == 0 {
		d = H
		e = l
		f = r
		g = t
		c = -1
		h = Q
		goto a
	}
	i = 0
	goto b
x:
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b+aw))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bi = m.G0
	S = bi - aw
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b
	u = Fn4651(m, 16984608, b)
	a = m.M
	if u != 0 {
		goto G
	}
	x = 0
c:
	m.G0 = S + 16
	i = x
	goto b
G:
	if c != 0 {
		goto H
	}
	T = 0
I:
	bk = Fn861(m, av, u, T)
	a = m.M
	n = T
	o = bk
d:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	if n == 0 {
		x = o
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		x = o
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		x = o
		goto c
	}
	Fn2144(m, n)
	a = m.M
	x = o
	goto c
H:
	ax = 0
	v = Fn1776(m)
	a = m.M
	if v == 0 {
		n = 0
		o = ax
		goto d
	}
	w = Fn1648(m, c)
	a = m.M
	if w == 0 {
		n = v
		o = ax
		goto d
	}
	bj = Fn1870(m, v, 16945246, w)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto p
	}
	Fn2144(m, w)
	a = m.M
p:
	aA = 0
	if bj < aA {
		n = v
		o = aA
		goto d
	}
	T = v
	goto I
}
func Fn7306(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, b, af, o, ag, ah, c, A, ai, aj, B, C, ak, al, am, D int32
	var d, E, F, G, H, i, I, J, an, e, K, ao, ap, L, r, N int32
	var s, aq, O, t, ar, p, u, as, v, P, at, Q, au, j, w, R int32
	var f, av, S, T, U, V, k, W, X, aw, g, Y, ax, ay, Z, az int32
	var aa, l, aA, aB, x, aC, y, q, aD, ab, aE, aF, aG, aH, n, z int32
	var ac, ad, h int32
	_, _ = aE, aH
	ae = m.G0
	b = ae - 64
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < ag {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ah = m.G0
	c = ah - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	A = c + 12
	Fn2994(m, A)
	a = m.M
	ai = Fn3065(m, A, 16998753, b)
	a = m.M
	if -1 < ai {
		goto h
	}
	Fn2998(m, c+12)
	a = m.M
	B = 0
i:
	m.G0 = c + 48
	h = B
b:
	m.G0 = b + 64
	return h
g:
	C = 0
	ak = Fn2158(m, l0, 20294932, b+60)
	a = m.M
	if ak < C {
		h = C
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	d = base.I32_extend8_s(D)
	if D&1 == 0 {
		goto k
	}
	if d&2 != 0 {
		goto l
	}
	E = 16961549
m:
	i = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if -1 < d {
		goto n
	}
	I = 16909273
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = b + 16
	an = m.G0
	e = an - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	K = e + 12
	Fn2994(m, K)
	a = m.M
	ao = Fn3065(m, K, 16997262, J)
	a = m.M
	if -1 < ao {
		goto p
	}
	Fn2998(m, e+12)
	a = m.M
	L = 0
q:
	m.G0 = e + 48
	h = L
	goto b
h:
	aj = Fn3011(m, c+12)
	a = m.M
	B = aj
	goto i
j:
	r = Fn4796(m)
	a = m.M
	if r != 0 {
		goto r
	}
	w = 0
s:
	if w != 0 {
		goto t
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	f = base.I32_extend8_s(R)
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R&1 == 0 {
		goto u
	}
	if f&2 != 0 {
		goto v
	}
	S = 16961549
w:
	k = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if -1 < f {
		goto x
	}
	W = 16909273
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = b + 32
	aw = m.G0
	g = aw - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	Y = g + 12
	Fn2994(m, Y)
	a = m.M
	ax = Fn3065(m, Y, 16997298, X)
	a = m.M
	if -1 < ax {
		goto z
	}
	Fn2998(m, g+12)
	a = m.M
	Z = 0
A:
	m.G0 = g + 48
	az = Fn4125(m)
	a = m.M
	aa = Fn4796(m)
	a = m.M
	if aa == 0 {
		goto a
	}
	l = Fn1801(m, aa, 20276392)
	a = m.M
	if l == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&2 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if x+-1 < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	y = x<<2 + aC + -4
	q = x
B:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == l0 {
		goto C
	}
	ab = q + -1
	if ab < 1 {
		goto a
	}
	y = y + -4
	q = ab
	goto B
k:
	F = d & 2
	if d&8 == 0 {
		goto D
	}
	if F != 0 {
		goto E
	}
	G = 16961889
F:
	i = G
	goto c
l:
	E = 17022564
	goto m
D:
	if F != 0 {
		goto G
	}
	i = 16961552
	goto c
E:
	G = 17022576
	goto F
G:
	if d&4 == 0 {
		i = 16961597
		goto c
	}
	if d&64 != 0 {
		goto H
	}
	H = 17022572
I:
	i = H
	goto c
H:
	H = 17022568
	goto I
n:
	I = 16915469
	goto o
p:
	ap = Fn3011(m, e+12)
	a = m.M
	L = ap
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		h = n
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	if ad != 0 {
		h = n
		goto b
	}
	Fn2144(m, z)
	a = m.M
	h = n
	goto b
t:
	if 1 <= w {
		goto J
	}
	n = 0
	goto f
r:
	N = Fn1801(m, r, 20276392)
	a = m.M
	if N != 0 {
		p = N
		goto K
	}
	s = -1
	aq = Fn4117(m)
	a = m.M
	if aq != 0 {
		j = s
		goto e
	}
	O = 0
	t = Fn1558(m, O)
	a = m.M
	if t == O {
		j = s
		goto e
	}
	ar = Fn1804(m, r, 20276392, t)
	a = m.M
	if ar < 0 {
		j = s
		goto e
	}
	p = t
K:
	u = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if u+-1 < 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+12)))
	v = u<<2 + as + -4
	P = u
M:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at == l0 {
		j = 1
		goto e
	}
	Q = P + -1
	if 1 <= Q {
		v = v + -4
		P = Q
		goto M
	}
L:
	au = Fn1567(m, p, l0)
	a = m.M
	j = au >> 31
e:
	w = j
	goto s
u:
	T = f & 2
	if f&8 == 0 {
		goto N
	}
	if T != 0 {
		goto O
	}
	U = 16961889
P:
	k = U
	goto d
v:
	S = 17022564
	goto w
N:
	if T != 0 {
		goto Q
	}
	k = 16961552
	goto d
O:
	U = 17022576
	goto P
Q:
	if f&4 == 0 {
		k = 16961597
		goto d
	}
	if f&64 != 0 {
		goto R
	}
	V = 17022572
S:
	k = V
	goto d
R:
	V = 17022568
	goto S
x:
	W = 16915469
	goto y
z:
	ay = Fn3011(m, g+12)
	a = m.M
	Z = ay
	goto A
T:
	n = Z
	goto f
a:
	Fn4105(m, az)
	a = m.M
	goto T
C:
	aE = Fn1573(m, l, q+-1, q, 0)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	aH = Fn4103(m, aG, 16965256, b+48)
	a = m.M
	n = aF
	goto f
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var be, C, bf, o, D, l, T, p, E, n, U, V, d, bg, bh, bi int32
	var q, bj, W, X, Y, Z, bk, F, G, aa, bl, r, ab, ac, bm, ad int32
	var s, ae, af, ag, bn, ah, bo, ai, H, I, bp, e, bq, br, bs, t int32
	var bt, aj, ak, al, am, bu, J, K, an, bv, u, ao, ap, bw, aq, v int32
	var ar, as, at, bx, au, by, av, j, k, bz, w, bA, aw, ax, bB, bC int32
	var bD, bE, ay, bF, f, az, L, aA, aB, bG, bH, aC, aD, b, aE, bI int32
	var x, aF, bJ, g, aG, aH, bK, aI, aJ, y, aK, aL, bL, bM, N, bN int32
	var z, aM, O, aN, P, aO, aP, bO, A, aQ, bP, Q, aR, aS, R, aT int32
	var B, bQ, aU, aV, aW, aX, aY, bR, aZ, bS, i, a0, a1, bT, h, a2 int32
	var a3, a4, a5, a6, a7, S, a8, bU, a9, bV, ba, bb, bc, bd, c int32
	_, _ = bE, bK
	be = m.G0
	C = be - 16
	m.G0 = C
	if l4 == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	D = l3 + bf + -1
f:
	l = 0
	T = Fn4244(m, l2, l3, l, l4, 20494584, 1, 3, l, l, C+4)
	a = m.M
	if T == l {
		c = l
		goto a
	}
	p = T
	E = D
s:
	n = *(*int32)(unsafe.Add(a, uint32(p)))
	U = 2147483647
	if E != 0 {
		goto t
	}
	j = 0
	k = U
b:
	bz = m.G0
	w = bz - 16
	m.G0 = w
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bA&2 != 0 {
		goto u
	}
	ax = 16917258
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn4103(m, bD, ax, w)
	a = m.M
	ay = bC
w:
	m.G0 = w + 16
	bF = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	f = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	az = 0
	L = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if L&4 == az {
		aD = aA
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+444)))
	bG = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = bG + bH
	aD = aA + aC<<2 + (aC+3)&-4 + 4
x:
	b = Fn4221(m, aD, (int32(uint32(L)>>14)&1+base.B2i32(L&24 != az))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
y:
	Fn2197(m, b)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bI&4 == 0 {
		goto g
	}
	Fn1893(m, b, f)
	a = m.M
g:
	if b == 0 {
		c = 0
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b+144))) = x
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	aF = 12
	bJ = m.G0
	g = bJ - 16
	m.G0 = g
	base.MemoryFill(m, b+aF, x, int32(132))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG&1879048192 != 0 {
		goto z
	}
	aH = Fn2362(m, aG<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aH
	if aH != 0 {
		goto A
	}
z:
	bK = Fn4137(m)
	a = m.M
c:
	aP = b + 112
	bO = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn2365(m, bO)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = A
	aQ = b + 32
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bP == A {
		Q = A
		goto h
	}
	Fn515(m, aQ)
	a = m.M
	Q = A
h:
	m.G0 = g + 16
	if Q != 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		c = x
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	R = 0
	if aS == R {
		bc = b
		bd = R
		goto i
	}
	c = R
a:
	m.G0 = C + 16
	return c
r:
	o = l3 + -1
	if l2 == 0 {
		D = o
		goto f
	}
	if uint32(o) < 3 {
		p = l2
		E = o
		goto s
	}
	D = o
	goto f
t:
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 0 {
		goto C
	}
	I = 0
D:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	e = Fn507(m, bp)
	a = m.M
	if e == 0 {
		goto E
	}
	if e != 0 {
		goto F
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	aq = -1
G:
	v = aq
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if v != -1 {
		j = I
		k = v
		goto b
	}
E:
	at = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if au == at {
		av = at
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = by
H:
	if av == 0 {
		goto I
	}
	c = 0
	goto a
C:
	d = Fn507(m, V)
	a = m.M
	if d == 0 {
		goto J
	}
	if d != 0 {
		goto K
	}
	Fn4147(m, 16960771, 714)
	a = m.M
m:
	ad = -1
L:
	s = ad
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	if s != -1 {
		H = s
		goto p
	}
J:
	ag = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if ah == ag {
		ai = ag
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bo
M:
	if ai == 0 {
		goto N
	}
	c = 0
	goto a
p:
	if E == 1 {
		j = H
		k = U
		goto b
	}
	I = H
	goto D
K:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&1 == 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bi, 16951298)
		a = m.M
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		bj = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = bj * (1 - q&3)
		goto n
	}
	W = 3
	X = int32(uint32(q) >> (uint(W) % 32))
	Y = q & W
	Z = X<<2 + d
	bk = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	F = bk
	G = Z + 4
	aa = X + -1
O:
	if 3 < uint32(F) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	r = bl | F<<30
	ab = aa + -1
	if 0 < ab {
		F = r
		G = G + -4
		aa = ab
		goto O
	}
	if r < 0 {
		goto P
	}
	s = r * (1 - Y)
	goto n
d:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bm, 16803312)
	a = m.M
	goto m
P:
	if uint32(Y) < 2 {
		goto d
	}
	ac = -2147483648
	if r == ac {
		ad = ac
		goto L
	}
	goto d
N:
	H = -1
	goto p
F:
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if br&1 == 0 {
		bs = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bs, 16951298)
		a = m.M
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(t)) {
		bt = *(*int32)(unsafe.Add(a, uint32(e+12)))
		v = bt * (1 - t&3)
		goto k
	}
	aj = 3
	ak = int32(uint32(t) >> (uint(aj) % 32))
	al = t & aj
	am = ak<<2 + e
	bu = *(*int32)(unsafe.Add(a, uint32(am+8)))
	J = bu
	K = am + 4
	an = ak + -1
Q:
	if 3 < uint32(J) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	u = bv | J<<30
	ao = an + -1
	if 0 < ao {
		J = u
		K = K + -4
		an = ao
		goto Q
	}
	if u < 0 {
		goto R
	}
	v = u * (1 - al)
	goto k
e:
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bw, 16803312)
	a = m.M
	goto j
R:
	if uint32(al) < 2 {
		goto e
	}
	ap = -2147483648
	if u == ap {
		aq = ap
		goto G
	}
	goto e
I:
	j = I
	k = -1
	goto b
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aw != 0 {
		ay = aw
		goto w
	}
	ax = 16923433
	goto v
i:
	Fn2144(m, bc)
	a = m.M
	c = bd
	goto a
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aT {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	B = b + -8
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bQ == 0 {
		goto T
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aI = b + 32
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	y = Fn7645(m, n, g+12, g+8, g+4, aI)
	a = m.M
	if y == aJ {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL == 0 {
		goto U
	}
	if aK == 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bL, 16800646)
		a = m.M
		goto c
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aL
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = N
	*(*int32)(unsafe.Add(a, uint32(b+16))) = y
	bN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bN)>>7) & 1
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k < z {
		goto W
	}
	aM = z
X:
	if k < 0 {
		goto Y
	}
	O = aM
Z:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y + N*O
	if j < z {
		goto aa
	}
	aN = z
ab:
	if j < 0 {
		goto ac
	}
	P = aN
ad:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y + N*P
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = O
	*(*int32)(unsafe.Add(a, uint32(b+76))) = P
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	Q = n
	goto h
U:
	if aK < 1 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bM, 16800697)
	a = m.M
	goto c
W:
	aM = k
	goto X
Y:
	O = 0
	goto Z
aa:
	aN = j
	goto ab
ac:
	P = 0
	goto ad
af:
	i = Fn2166(m, b, 16899724)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	if a1 != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	if i != 0 {
		goto ag
	}
	c = 0
	goto a
T:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = B
	aY = b + -4
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | bR&3
	aZ = aU + 3824
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bS + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	goto af
ag:
	bT = 20198636
	h = Fn4220(m, 20186576)
	a = m.M
	if h == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = i
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = a3 + 1
aj:
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+3836)))
	a6 = a5 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	S = h + -8
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	a8 = h + -4
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | bU&3
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bT
	a9 = a4 + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		c = h
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		c = h
		goto a
	}
	bc = i
	bd = h
	goto i
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, e, b, u, y, an, z, ao, n, ap, A, B, i, f, aq, C int32
	var ar, D, o, as, E, F, j, g, at, G, c, au, av, aw, H, I int32
	var J, ax, K, ay, L, az, aA, N, O, P, Q, R, S, aB, p, T int32
	var aC, k, aD, U, V, aE, d, aF, q, aG, W, X, v, Y, Z, w int32
	var aa, ab, r, ac, ad, aH, aI, ae, af, aJ, aK, x, ag, aL, aM, ah int32
	var ai, s, aN, aj, ak, l, h, aO, al, aP, aQ, t int32
	var aR int64
	_, _, _, _, _, _, _, _, _, _, _ = an, ap, aq, as, at, av, aA, aK, aL, aN, aO
	am = m.G0
	e = am - 16
	m.G0 = e
	b = l0 + 36
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		goto m
	}
	y = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if u != 0 {
		an = Fn4595(m, b, -1, 1)
		a = m.M
	}
	z = l0 + 32
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == 1 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ap = base.B2i32(n == 1)
	if n == 1 {
		goto p
	}
	A = n
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if n == 1 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B&1 == 0 {
		goto e
	}
	i = B
r:
	if i&2 == 0 {
		goto s
	}
	Fn4674(m, b, 1904, b)
	a = m.M
d:
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, ar, 16948554)
	a = m.M
	t = -1
a:
	m.G0 = e + 16
	return t
m:
	y = u
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	D = l0 + 36
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	as = base.B2i32(o == 1)
	if o == 1 {
		goto t
	}
	E = o
u:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	if o == 1 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F&1 == 0 {
		goto g
	}
	j = F
v:
	if j&2 == 0 {
		goto w
	}
	Fn4674(m, b, 1904, b)
	a = m.M
f:
	c = Fn2358(m, 24)
	a = m.M
	if c != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1132(m, au)
	a = m.M
b:
	ae = -1
	af = l0 + 38
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aJ == 4 {
		t = ae
		goto a
	}
	aK = Fn4604(m, af, 4153, l0)
	a = m.M
	t = ae
	goto a
p:
	A = 0
	goto q
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto e
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = base.B2i32(f == i&255)
	if f == i&255 {
		goto z
	}
	C = f
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if f == i&255 {
		goto d
	}
	if f&1 != 0 {
		i = f
		goto r
	}
	goto y
z:
	C = 0
	goto A
t:
	E = 0
	goto u
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto g
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	at = base.B2i32(g == j&255)
	if g == j&255 {
		goto C
	}
	G = g
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	if g == j&255 {
		goto f
	}
	if g&1 != 0 {
		j = g
		goto v
	}
	goto B
C:
	G = 0
	goto D
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x != 0 {
		goto F
	}
	ag = 1
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ag)
	if x != 0 {
		aL = Fn4595(m, b, -1, 1)
		a = m.M
	}
	aR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = aR
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = 12884901889
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aM
	ah = 0
	ai = l0 + 36
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aN = base.B2i32(s == 1)
	if s == 1 {
		goto H
	}
	aj = s
I:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if s == 1 {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak&1 == 0 {
		goto i
	}
	l = ak
J:
	if l&2 == 0 {
		goto K
	}
	Fn4674(m, b, 1904, b)
	a = m.M
h:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aQ)
	if uint32(aP) < 2 {
		goto L
	}
	Fn4675(m, p)
	a = m.M
L:
	t = ah
	goto a
x:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if l4 != 0 {
		goto M
	}
	H = 3
N:
	I = Fn4780(m, aw, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto O
	}
	Fn2361(m, c)
	a = m.M
	J = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if K == J {
		L = J
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ay
P:
	if L != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = Fn1132(m, az)
	a = m.M
	goto b
M:
	H = 6
	goto N
O:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	if l3 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
j:
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = l0
	R = 12
	*(*int32)(unsafe.Add(a, uint32(c+R))) = l3
	S = l0 + 40
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	p = c + 20
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	aC = m.G0
	k = aC - Q
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	aD = Fn5109(m, 4152, c, k+R)
	a = m.M
	if aD != 0 {
		V = -1
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = U
	*(*int64)(unsafe.Add(a, uint32(e+8))) = base.I64_extend_i32_u(U)
	V = 0
S:
	m.G0 = k + 16
	if V == 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn4760(m, aE)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = m.G0
	q = aF - 16
	m.G0 = q
	if d == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == aG {
		goto U
	}
	W = 0
	Fn4763(m, d, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != X+114856 {
		goto V
	}
	base.MemoryCopy(m, d, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(X+3700))) = d
W:
	m.G0 = q + 16
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto k
	}
	Fn2144(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
c:
	aH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn7729(m, aH)
	a = m.M
	Fn2361(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, aI, 16955672)
	a = m.M
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	Fn4738(m, 16913949, 16791537, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn4734(m, 16913949, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2361(m, d)
	a = m.M
	goto W
F:
	ag = x
	goto G
H:
	aj = ah
	goto I
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto i
K:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO = base.B2i32(h == l&255)
	if h == l&255 {
		goto Y
	}
	al = h
Z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	if h == l&255 {
		goto h
	}
	if h&1 != 0 {
		l = h
		goto J
	}
	goto X
Y:
	al = 0
	goto Z
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, f, ao, ap, aq, ar, j, as, k, at, au, z, av, l, aw, q int32
	var ax, A, B, r, C, D, ay, s, az, E, aA, aB, aC, aD, t, aE int32
	var aF, n, o, aG, aH, F, g, G, H, I, J, K, u, L, aI, N int32
	var aJ, e, h, d, O, P, Q, R, v, S, aK, T, aL, i, U, V int32
	var aM, c, W, X, w, Y, Z, aa, ab, ac, p, aN, x, ad, ae, y int32
	var af, ag, ah, ai, aj, ak, al, am, b int32
	_ = aD
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = 148
	ap = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	aq = *(*int32)(unsafe.Add(a, _consts[116]))
	if ap != aq {
		goto b
	}
	if l1 != 0 {
		goto m
	}
	j = 0
n:
	if l2 == 0 {
		k = j
		goto c
	}
	if j != 0 {
		k = j
		goto c
	}
	as = Fn2163(m, l2)
	a = m.M
	k = as
c:
	if k < 1 {
		goto o
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, au, 16948373)
	a = m.M
	b = at
a:
	m.G0 = f + 16
	return b
b:
	z = 20495724
	av = m.G0
	l = av - 16
	m.G0 = l
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aw&2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if q == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if ax == z {
		t = q
		goto e
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto d
	}
	r = A + 20
	C = B + -1
q:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if ay&2 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if s == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if az == z {
		t = s
		goto e
	}
f:
	E = C + -1
	if E != 0 {
		r = r + 4
		C = E
		goto q
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn4103(m, aC, 16923199, l)
	a = m.M
	t = aB
e:
	m.G0 = l + 16
	aE = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aF = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	if o == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = aH + -1
	Fn2197(m, o)
	a = m.M
	g = o
s:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = g + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	L = g + -4
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aI&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = G
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = G
	N = H + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	e = g
t:
	if e != 0 {
		goto u
	}
	b = 0
	goto a
m:
	ar = Fn2163(m, l1)
	a = m.M
	j = ar
	goto n
o:
	if k == 0 {
		goto b
	}
	b = 0
	goto a
u:
	h = 0
	d = Fn2624(m, 20213584, h)
	a = m.M
	if d == h {
		i = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	S = d + -4
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aK&3
	T = O + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	i = d
v:
	if i != 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = h
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = h
	goto a
r:
	F = Fn4220(m, 20190240)
	a = m.M
	if F != 0 {
		g = F
		goto s
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto t
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		b = w
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		b = w
		goto a
	}
	Fn2144(m, i)
	a = m.M
	b = w
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = i
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	if l1 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	if l2 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab + 1
i:
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = l2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	aN = Fn7792(m, c, aE, f+ac, f+8)
	a = m.M
	if aN < p {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	if ae != 0 {
		goto j
	}
	Fn2144(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		am = c
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag == 0 {
		ak = c
		al = y
		goto l
	}
	b = c
	goto a
k:
	b = am
	goto a
l:
	Fn2144(m, al)
	a = m.M
	am = ak
	goto k
y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		b = p
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 0
	if ai != 0 {
		b = aj
		goto a
	}
	ak = aj
	al = c
	goto l
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, au, b, B, av, k, C, aw, ax, ay, az, aA, aB, D, E, aC int32
	var aD, F, aE, aF, G, aG, l, aH, r, aI, H, I, s, J, K, aJ int32
	var t, aK, L, aL, aM, aN, aO, n, u, N, aP, O, aQ, P, Q, R int32
	var aR, o, g, S, aS, v, T, U, aT, aU, aV, aW, V, aX, aY, aZ int32
	var j, W, X, e, Y, a0, Z, a1, aa, a2, a3, a4, ab, ac, ad, ae int32
	var a5, p, q, a6, a7, af, f, ag, ah, ai, aj, ak, w, al, a8, am int32
	var a9, h, ba, c, an, ao, bb, x, ap, aq, y, ar, z, as, A, at int32
	var d int32
	_, _, _ = aO, aZ, a4
	i = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	av = m.G0
	k = av - B
	m.G0 = k
	if l1 == i {
		goto c
	}
	C = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&C == 0 {
		goto c
	}
	if l2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4235(m, l1+16, aA, l2, 0, 16928684, 20499952, k+12)
	a = m.M
	D = aB
j:
	m.G0 = k + 16
	if D == 0 {
		d = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		goto k
	}
	F = 0
l:
	if F != 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aF, 16927788)
	a = m.M
	d = aE
a:
	m.G0 = b + 32
	return d
c:
	Fn4147(m, 16961155, 1435)
	a = m.M
	D = 0
	goto j
m:
	G = 20498752
	aG = m.G0
	l = aG - 16
	m.G0 = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aH&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if r == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if aI == G {
		n = r
		goto f
	}
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if I < 2 {
		goto e
	}
	s = H + 20
	J = I + -1
o:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	if aJ&2 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(K+448)))
	if t == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if aK == G {
		n = t
		goto f
	}
g:
	L = J + -1
	if L != 0 {
		s = s + 4
		J = L
		goto o
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn4103(m, aN, 16923199, l)
	a = m.M
	n = aM
f:
	m.G0 = l + 16
	if n == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if u == 0 {
		d = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 20198636 {
		goto p
	}
	ad = 4264
	ae = -1
q:
	a5 = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	if q == a5 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40]))) = a7 + -1
	Fn2197(m, q)
	a = m.M
	f = q
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	al = f + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a8&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ag
	am = ah + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	h = f
t:
	if h == 0 {
		d = i
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if an <= 1073741823 {
		goto v
	}
	d = 0
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+64)))
	F = base.B2i32(aD != 0)
	goto l
p:
	aP = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aP+48)))
	if O != 0 {
		goto w
	}
	P = 0
x:
	if P == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = m.G0
	o = aR - 16
	m.G0 = o
	g = Fn507(m, Q)
	a = m.M
	if g != 0 {
		goto z
	}
	e = -1
d:
	m.G0 = o + 16
	if e != -1 {
		goto A
	}
	Y = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Z == Y {
		aa = Y
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = a1
B:
	if aa != 0 {
		d = 0
		goto a
	}
A:
	a4 = base.B2i32(e < 1)
	if e < 1 {
		goto C
	}
	ab = 4266
D:
	if e < 1 {
		goto E
	}
	ac = e
F:
	ad = ab
	ae = ac
	goto q
y:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a3, 16919318)
	a = m.M
	d = a2
	goto a
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(O+132)))
	P = base.B2i32(aQ != 0)
	goto x
z:
	S = Fn1656(m, g)
	a = m.M
	if S != -1 {
		j = S
		goto h
	}
	aS = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if T == aS {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U == 0 {
		goto b
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = Fn4118(m, U, aU)
	a = m.M
	if aV == aT {
		goto b
	}
	Fn4109(m, v)
	a = m.M
	if R != 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW&3 == 2 {
		goto H
	}
	V = 2147483647
I:
	j = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		e = j
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		e = j
		goto d
	}
	Fn2144(m, g)
	a = m.M
	e = j
	goto d
b:
	j = -1
	goto h
G:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	aZ = Fn4108(m, v, R, 16871016, o)
	a = m.M
	goto b
H:
	V = -2147483648
	goto I
C:
	ab = 4265
	goto D
E:
	ac = 0
	goto F
r:
	af = Fn4220(m, 20190240)
	a = m.M
	if af != 0 {
		f = af
		goto s
	}
	Fn1777(m, 20193444)
	a = m.M
	h = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = h
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = c
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bb
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
J:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+44))) = x
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ae
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = y
	z = *(*int32)(unsafe.Add(a, uint32(u+20)))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
M:
	*(*int64)(unsafe.Add(a, uint32(c+68))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+64))) = A
	d = c
	goto a
v:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		d = 0
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = 0
	goto a
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, I, e, q, r, s, J, t, u, v, f, w, x, j, K, b int32
	var y, k, z, l, L, N, g, O, P, Q, R, S, T, U, V, W int32
	var X, A, B, Y, Z, n, o, aa, ab, ac, ad, ae, af, C, c, ag int32
	var D, ah, p, E, F, G, ai, h, aj, ak, al, am, d int32
	var H int64
	_ = ae
	i = -6
	if l6 == 0 {
		d = i
		goto a
	}
	if l7 != 56 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if I&255 != 49 {
		d = i
		goto a
	}
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		s = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	r = 4447
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	s = r
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4448
d:
	if -1 < l3 {
		goto e
	}
	if uint32(l3) < 4294967281 {
		d = e
		goto a
	}
	t = 0
	u = t - l3
	v = t
f:
	f = u
	w = 1
	x = v
g:
	if 4 < uint32(l5) {
		d = e
		goto a
	}
	if l1 == -1 {
		goto h
	}
	j = l1
i:
	if 9 < uint32(j) {
		d = e
		goto a
	}
	if l2 != 8 {
		d = e
		goto a
	}
	if uint32(l4+-10) < 4294967287 {
		d = e
		goto a
	}
	if uint32(f+-16) < 4294967288 {
		d = e
		goto a
	}
	if base.B2i32(f == 8)&w != 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, K, 1, 5828)
	a = m.M
	if b == 0 {
		d = -4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4 + 7
	y = int32(128) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if f == 8 {
		goto j
	}
	k = f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	z = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = int32(int64(y) + int64(z))
	l = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	L = base.I32_div_u_s((l4+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = int32(int64(l) + int64(z))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, l, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, R, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, V, g)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	B = int32(64) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, Y, B, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o << (uint(g) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == A {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto b
	}
	if n != 0 {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	ad = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = Fn8079(m, l0)
	a = m.M
	return -4
a:
	return d
e:
	if !(16 <= uint32(l3)) {
		f = l3
		w = 0
		x = 1
		goto g
	}
	u = l3 + -16
	v = 2
	goto f
h:
	j = 6
	goto i
j:
	k = 9
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	af = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = n + o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = o*3 + -3
	C = Fn8081(m, l0)
	a = m.M
	if C != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag << (uint(D) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = ah<<(uint(D)%32) + -2
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(p+E))) = uint16(F)
	if p == F {
		goto n
	}
	base.MemoryFill(m, E, int32(0), p)
n:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = G
	H = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	ai = *(*int32)(unsafe.Add(a, uint32(c)+132))
	h = ai * 12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aj
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ak
	al = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = al
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[124]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = am
m:
	d = C
	goto a
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, G, s, t, H, I, u, ay, az, aA, J, K, aB, aC, aD int32
	var L, N, aE, aF, aG, O, P, aH, aI, aJ, Q, v, w, R, S, x int32
	var aK, aL, aM, T, U, aN, aO, aP, V, W, aQ, aR, aS, X, Y, aT int32
	var aU, aV, Z, k, y, aW, c, aX, aY, aZ, g, l, z, a0, a1, aa int32
	var ab, ac, ad, ae, A, af, ag, ah, B, a2, d, ai, a3, a4, a5, h int32
	var n, C, a6, a7, aj, ak, al, am, an, a8, o, D, a9, e, ba, bb int32
	var bc, i, p, E, bd, be, ao, ap, aq, ar, q, bf, f, as, bg, bh int32
	var bi, j, r, F, bj, bk, at, au, av, aw, bl int32
	var bm, bn, bo, bp, bq, br int64
	_, _, _, _ = a1, a7, be, bk
	ax = m.G0
	b = ax - 640
	m.G0 = b
	G = 144
	base.MemoryFill(m, b+496, int32(0), G)
	if uint32(G) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+496, l1, l2)
e:
	base.MemoryFill(m, b+352, int32(54), int32(144))
	s = -144
w:
	t = b + 352 + s
	H = 144
	I = t + H
	u = b + 496 + s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+H))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = ay ^ az
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aA)
	J = 145
	K = t + J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+J))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aD)
	L = 146
	N = t + L
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+L))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aG)
	O = 147
	P = t + O
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+O))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aJ)
	Q = s + 4
	if Q != 0 {
		s = Q
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(144))
	v = -144
x:
	w = b + 208 + v
	R = 144
	S = w + R
	x = b + 496 + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+R))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aM)
	T = 145
	U = w + T
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+T))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aP)
	V = 146
	W = w + V
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+V))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aS)
	X = 147
	Y = w + X
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+X))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aV)
	Z = v + 4
	if Z != 0 {
		v = Z
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8171(m, 9, b, b+352, 144)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	D = 1
	a9 = m.G0
	e = a9 - 288
	m.G0 = e
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	bc = base.I32_div_u_s(D*ba, bb)
	i = 0
	p = o
	E = o
A:
	if uint32(bc) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch D {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961452
	bd = *(*int32)(unsafe.Add(a, _consts[126]))
	be = Fn12634(m, bd, 17055801, e)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8184(m, b+496, l1, l2)
	a = m.M
	goto e
y:
	k = b + 352
	y = 1
	aW = m.G0
	c = aW - 288
	m.G0 = c
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	aZ = base.I32_div_u_s(y*aX, aY)
	g = 0
	l = k
	z = k
H:
	if uint32(aZ) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch y {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961452
	a0 = *(*int32)(unsafe.Add(a, _consts[126]))
	a1 = Fn12634(m, a0, 17055801, c)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 144
	A = base.I32_div_u_s(l4, ae)
	af = A + -1
	ag = l4 - A*ae
	ah = base.B2i32(143 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	B = A
Q:
	a2 = m.G0
	d = a2 - 288
	m.G0 = d
	ai = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	a5 = base.I32_div_u_s(B*a3, a4)
	h = 0
	n = l3
	C = l3
R:
	if uint32(a5) <= uint32(h) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16961452
	a6 = *(*int32)(unsafe.Add(a, _consts[126]))
	a7 = Fn12634(m, a6, 17055801, d)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8170(m, c+32, b)
	a = m.M
	g = g + 1
	l = l + 136
	z = z + 144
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
	aa = z
	goto i
J:
	switch y {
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
	B = af
	goto Q
ab:
	if ah != 0 {
		goto ac
	}
	an = ag
ad:
	Fn8171(m, 9, b, l3+B*144, an)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8170(m, d+32, b)
	a = m.M
	h = h + 1
	n = n + 136
	C = C + 144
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
	aj = C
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
	an = af*-144 + l4
	goto ad
ah:
	q = b + 352
	bf = m.G0
	f = bf - 288
	m.G0 = f
	as = 1
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	bi = base.I32_div_u_s(0*bg, bh)
	j = 0
	r = q
	F = q
ai:
	if uint32(bi) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch as {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	bj = *(*int32)(unsafe.Add(a, _consts[126]))
	bk = Fn12634(m, bj, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8170(m, e+32, b)
	a = m.M
	i = i + 1
	p = p + 136
	E = E + 144
	goto A
ap:
	base.MemoryCopy(m, e+32, p, int32(136))
	goto c
n:
	base.MemoryCopy(m, e+32, ar, int32(168))
	goto c
G:
	ar = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, aq, int32(72))
	goto c
F:
	aq = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, ap, int32(104))
	goto c
E:
	ap = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ao, int32(144))
	goto c
D:
	ao = E
	goto q
C:
	switch D {
	default:
		goto ap
	case 1:
		ao = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	ar = p
	goto n
ar:
	aq = p
	goto o
aq:
	ap = p
	goto p
as:
	Fn8171(m, 9, b, b+352, 28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bl
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 640
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8170(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	F = F + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, aw, int32(168))
	goto d
ao:
	aw = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, av, int32(72))
	goto d
an:
	av = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, au, int32(104))
	goto d
am:
	au = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, at, int32(144))
	goto d
al:
	at = F
	goto u
ak:
	switch as {
	default:
		goto at
	case 1:
		at = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	aw = r
	goto r
av:
	av = r
	goto s
au:
	au = r
	goto t
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, F, s, t, G, H, u, ay, az, aA, I, J, aB, aC, aD int32
	var K, L, aE, aF, aG, N, O, aH, aI, aJ, P, v, w, Q, R, x int32
	var aK, aL, aM, S, T, aN, aO, aP, U, V, aQ, aR, aS, W, X, aT int32
	var aU, aV, Y, k, Z, aW, c, aX, aY, aZ, g, l, y, a0, a1, aa int32
	var ab, ac, ad, ae, z, af, ag, ah, A, ai, a2, d, a3, a4, a5, h int32
	var n, B, a6, a7, aj, ak, al, am, an, o, ao, a8, e, a9, ba, bb int32
	var i, p, C, bc, bd, ap, aq, ar, as, q, D, be, f, bf, bg, bh int32
	var j, r, E, bi, bj, at, au, av, aw int32
	var bk, bl, bm, bn, bo, bp, bq, br int64
	_, _, _, _ = a1, a7, bd, bj
	ax = m.G0
	b = ax - 640
	m.G0 = b
	F = 136
	base.MemoryFill(m, b+496, int32(0), F)
	if uint32(F) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+496, l1, l2)
e:
	base.MemoryFill(m, b+352, int32(54), int32(136))
	s = -136
w:
	t = b + 352 + s
	G = 136
	H = t + G
	u = b + 496 + s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+G))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aA = ay ^ az
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aA)
	I = 137
	J = t + I
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+I))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aD)
	K = 138
	L = t + K
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+K))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aG)
	N = 139
	O = t + N
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+N))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aJ)
	P = s + 4
	if P != 0 {
		s = P
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(136))
	v = -136
x:
	w = b + 208 + v
	Q = 136
	R = w + Q
	x = b + 496 + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+Q))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aM)
	S = 137
	T = w + S
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+S))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aP)
	U = 138
	V = w + U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+U))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aS)
	W = 139
	X = w + W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+W))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aV)
	Y = v + 4
	if Y != 0 {
		v = Y
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8171(m, 8, b, b+352, 136)
	a = m.M
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	ao = 0
	a8 = m.G0
	e = a8 - 288
	m.G0 = e
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	bb = base.I32_div_u_s(1*a9, ba)
	i = 0
	p = o
	C = o
A:
	if uint32(bb) <= uint32(i) {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961452
	bc = *(*int32)(unsafe.Add(a, _consts[126]))
	bd = Fn12634(m, bc, 17055801, e)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8185(m, b+496, l1, l2)
	a = m.M
	goto e
y:
	k = b + 352
	Z = 0
	aW = m.G0
	c = aW - 288
	m.G0 = c
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	aZ = base.I32_div_u_s(1*aX, aY)
	g = 0
	l = k
	y = k
H:
	if uint32(aZ) <= uint32(g) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961452
	a0 = *(*int32)(unsafe.Add(a, _consts[126]))
	a1 = Fn12634(m, a0, 17055801, c)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 136
	z = base.I32_div_u_s(l4, ae)
	af = z + -1
	ag = l4 - z*ae
	ah = base.B2i32(135 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	A = z
Q:
	ai = 0
	a2 = m.G0
	d = a2 - 288
	m.G0 = d
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	a5 = base.I32_div_u_s(A*a3, a4)
	h = 0
	n = l3
	B = l3
R:
	if uint32(a5) <= uint32(h) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16961452
	a6 = *(*int32)(unsafe.Add(a, _consts[126]))
	a7 = Fn12634(m, a6, 17055801, d)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8170(m, c+32, b)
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
	Fn8171(m, 8, b, l3+A*136, an)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8170(m, d+32, b)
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
	an = af*-136 + l4
	goto ad
ah:
	q = b + 352
	D = 0
	be = m.G0
	f = be - 288
	m.G0 = f
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	bh = base.I32_div_u_s(D*bf, bg)
	j = 0
	r = q
	E = q
ai:
	if uint32(bh) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch D {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	bi = *(*int32)(unsafe.Add(a, _consts[126]))
	bj = Fn12634(m, bi, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8170(m, e+32, b)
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
	Fn8171(m, 8, b, b+352, 32)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 640
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8170(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	E = E + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, aw, int32(168))
	goto d
ao:
	aw = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, av, int32(72))
	goto d
an:
	av = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, au, int32(104))
	goto d
am:
	au = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, at, int32(144))
	goto d
al:
	at = E
	goto u
ak:
	switch D {
	default:
		goto at
	case 1:
		at = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	aw = r
	goto r
av:
	av = r
	goto s
au:
	au = r
	goto t
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, s, S, e, T, t, u, c, v, w, U, x, y, z, A int32
	var B, C, V, W, d, f, D, X, Y, Z, g, E, F, aa, k, ab int32
	var ac, l, ad, G, H, ae, af, n, o, ag, ah, ai, I, aj, h int32
	var J, K, L, p, N, ak, q, i, r, j int64
	var O, al, P, Q float32
	_, _, _ = U, Z, ad
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	e = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, b+44)
	a = m.M
	if 0 < e {
		goto d
	}
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if T&255 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	h = 0
a:
	m.G0 = b + 48
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4456
	ag = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	I = 0
	aj = Fn8326(m, l0, ag, n, l2, o, ah, l3, base.B2i32(ai == I), 1, I)
	a = m.M
	h = aj
	goto a
d:
	if e != 14 {
		n = l1
		o = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = -1
	c = l0
e:
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if w != 0 {
		u = v
		c = w
		goto e
	}
	U = base.B2i32(l0 == c)
	if l0 == c {
		goto f
	}
	x = 568
g:
	J = *(*int64)(unsafe.Add(a, uint32(c+x)))
	y = t - l1
	K = base.I64_extend_i32_s(y)
	if uint64(K^-1) < uint64(J) {
		goto h
	}
	z = c + 560
	A = c + 568
	if l0 == c {
		goto i
	}
	B = A
j:
	*(*int64)(unsafe.Add(a, uint32(B))) = J + K
	L = *(*int64)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(z)))
	N = L + p
	if p == 0 {
		goto k
	}
	O = base.F32_div(base.F32_convert_i64_u(N), base.F32_convert_i64_u(p))
l:
	ak = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(N) < uint64(ak) {
		C = 0
		goto m
	}
	al = *(*float32)(unsafe.Add(a, uint32(c+580)))
	C = base.F32_le(O, al) ^ 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(V) < 2 {
		goto n
	}
	W = m.G0
	d = W - 48
	m.G0 = d
	f = c
o:
	D = *(*int32)(unsafe.Add(a, uint32(f+516)))
	if D != 0 {
		f = D
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+576)))
	if X == 0 {
		goto p
	}
	q = *(*int64)(unsafe.Add(a, uint32(f+568)))
	i = *(*int64)(unsafe.Add(a, uint32(f+560)))
	if i == 0 {
		goto q
	}
	P = base.F32_div(base.F32_convert_i64_u(q+i), base.F32_convert_i64_u(i))
r:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(d+24))) = base.F64_promote_f32(P)
	*(*int64)(unsafe.Add(a, uint32(d+16))) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Y = *(*int32)(unsafe.Add(a, _consts[126]))
	Z = Fn12634(m, Y, 16856936, d)
	a = m.M
p:
	m.G0 = d + 48
	Fn8346(m, c, v, l1, t, y, 5410, 0)
	a = m.M
n:
	if C == 0 {
		goto s
	}
h:
	g = l0
t:
	E = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if E != 0 {
		g = E
		goto t
	}
	F = 43
	aa = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if aa == 0 {
		h = F
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(g+568)))
	j = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if j == 0 {
		goto u
	}
	Q = base.F32_div(base.F32_convert_i64_u(r+j), base.F32_convert_i64_u(j))
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(Q)
	k = 16
	*(*int64)(unsafe.Add(a, uint32(b+k))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ab = *(*int32)(unsafe.Add(a, _consts[126]))
	ac = m.G0
	l = ac - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ad = Fn12717(m, ab, 16856936, b)
	a = m.M
	m.G0 = l + k
	h = F
	goto a
c:
	if 3 <= uint32(e+2) {
		n = l1
		o = e
		goto b
	}
	h = 4 - e
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, H, l2, b+44)
	a = m.M
	n = H
	o = af
	goto b
f:
	x = 560
	goto g
i:
	B = z
	goto j
k:
	O = base.F32_div(base.F32_convert_i64_u(L+22), float32(22))
	goto l
q:
	P = base.F32_div(base.F32_convert_i64_u(q+22), float32(22))
	goto r
u:
	Q = base.F32_div(base.F32_convert_i64_u(r+22), float32(22))
	goto v
}
func Fn8346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, c, f, b, H, g, d, I, J, K, h, L, N, O, i, P int32
	var Q, j, R, k, S, T, U, l, V, W, X, n, Y, Z, aa, o int32
	var ab, ac, ad, p, ae, af, ag, q, ah, ai, aj, r, ak, al, am, s int32
	var an, ao, ap, t, aq, u, ar, as, at, v, au, av, aw, w, ax, ay int32
	var az, x, aA, aB, aC, y, aD, aE, aF, z, aG, aH, aI, A, aJ, aK int32
	var aL, B, aM, aN, aO, C, aP, aQ, aR, D, aS, aT, e, aU, E, aV int32
	var aW, F, aX int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, N, Q, T, W, Z, ac, af, ai, al, ao, ap, as, av, ay, aB
	_, _, _, _, _, _, _, _ = aE, aH, aK, aN, aQ, aT, aW, aX
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 17063712
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l6 != 0 {
		goto c
	}
	f = 16979330
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	b = *(*int32)(unsafe.Add(a, _consts[126]))
	H = m.G0
	g = 16
	d = H - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	I = Fn12717(m, b, 17051608, c)
	a = m.M
	m.G0 = d + g
	if l3-l2 < 25 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+576)))
	if 2 < uint32(J) {
		goto b
	}
	if uint32(l2+10) <= uint32(l2) {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	h = *(*int32)(unsafe.Add(a, uint32((K^128)<<2)+uint32(_consts[128])))
	L = Fn12685(m, h)
	a = m.M
	N = Fn12646(m, h, 1, L, b)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	i = *(*int32)(unsafe.Add(a, uint32((O^128)<<2)+uint32(_consts[128])))
	P = Fn12685(m, i)
	a = m.M
	Q = Fn12646(m, i, 1, P, b)
	a = m.M
	j = 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2+j))))
	k = *(*int32)(unsafe.Add(a, uint32((R^128)<<(uint(j)%32))+uint32(_consts[128])))
	S = Fn12685(m, k)
	a = m.M
	T = Fn12646(m, k, 1, S, b)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
	l = *(*int32)(unsafe.Add(a, uint32((U^128)<<2)+uint32(_consts[128])))
	V = Fn12685(m, l)
	a = m.M
	W = Fn12646(m, l, 1, V, b)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2+4))))
	n = *(*int32)(unsafe.Add(a, uint32((X^128)<<2)+uint32(_consts[128])))
	Y = Fn12685(m, n)
	a = m.M
	Z = Fn12646(m, n, 1, Y, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
	o = *(*int32)(unsafe.Add(a, uint32((aa^128)<<2)+uint32(_consts[128])))
	ab = Fn12685(m, o)
	a = m.M
	ac = Fn12646(m, o, 1, ab, b)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
	p = *(*int32)(unsafe.Add(a, uint32((ad^128)<<2)+uint32(_consts[128])))
	ae = Fn12685(m, p)
	a = m.M
	af = Fn12646(m, p, 1, ae, b)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
	q = *(*int32)(unsafe.Add(a, uint32((ag^128)<<2)+uint32(_consts[128])))
	ah = Fn12685(m, q)
	a = m.M
	ai = Fn12646(m, q, 1, ah, b)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
	r = *(*int32)(unsafe.Add(a, uint32((aj^128)<<2)+uint32(_consts[128])))
	ak = Fn12685(m, r)
	a = m.M
	al = Fn12646(m, r, 1, ak, b)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
	s = *(*int32)(unsafe.Add(a, uint32((am^128)<<2)+uint32(_consts[128])))
	an = Fn12685(m, s)
	a = m.M
	ao = Fn12646(m, s, 1, an, b)
	a = m.M
e:
	ap = Fn12646(m, 16967789, 4, 1, b)
	a = m.M
	t = l3 + -10
	if uint32(l3) <= uint32(t) {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = *(*int32)(unsafe.Add(a, uint32((aq^128)<<2)+uint32(_consts[128])))
	ar = Fn12685(m, u)
	a = m.M
	as = Fn12646(m, u, 1, ar, b)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-9))))
	v = *(*int32)(unsafe.Add(a, uint32((at^128)<<2)+uint32(_consts[128])))
	au = Fn12685(m, v)
	a = m.M
	av = Fn12646(m, v, 1, au, b)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-8))))
	w = *(*int32)(unsafe.Add(a, uint32((aw^128)<<2)+uint32(_consts[128])))
	ax = Fn12685(m, w)
	a = m.M
	ay = Fn12646(m, w, 1, ax, b)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-7))))
	x = *(*int32)(unsafe.Add(a, uint32((az^128)<<2)+uint32(_consts[128])))
	aA = Fn12685(m, x)
	a = m.M
	aB = Fn12646(m, x, 1, aA, b)
	a = m.M
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-6))))
	y = *(*int32)(unsafe.Add(a, uint32((aC^128)<<2)+uint32(_consts[128])))
	aD = Fn12685(m, y)
	a = m.M
	aE = Fn12646(m, y, 1, aD, b)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-5))))
	z = *(*int32)(unsafe.Add(a, uint32((aF^128)<<2)+uint32(_consts[128])))
	aG = Fn12685(m, z)
	a = m.M
	aH = Fn12646(m, z, 1, aG, b)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-4))))
	A = *(*int32)(unsafe.Add(a, uint32((aI^128)<<2)+uint32(_consts[128])))
	aJ = Fn12685(m, A)
	a = m.M
	aK = Fn12646(m, A, 1, aJ, b)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-3))))
	B = *(*int32)(unsafe.Add(a, uint32((aL^128)<<2)+uint32(_consts[128])))
	aM = Fn12685(m, B)
	a = m.M
	aN = Fn12646(m, B, 1, aM, b)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-2))))
	C = *(*int32)(unsafe.Add(a, uint32((aO^128)<<2)+uint32(_consts[128])))
	aP = Fn12685(m, C)
	a = m.M
	aQ = Fn12646(m, C, 1, aP, b)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-1))))
	D = *(*int32)(unsafe.Add(a, uint32((aR^128)<<2)+uint32(_consts[128])))
	aS = Fn12685(m, D)
	a = m.M
	aT = Fn12646(m, D, 1, aS, b)
	a = m.M
a:
	aX = Fn12646(m, 17059262, 2, 1, b)
	a = m.M
	m.G0 = c + 32
	return
c:
	f = 16984013
	goto d
b:
	if uint32(l3) <= uint32(l2) {
		goto a
	}
	e = l2
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = *(*int32)(unsafe.Add(a, uint32((aU^128)<<2)+uint32(_consts[128])))
	aV = Fn12685(m, E)
	a = m.M
	aW = Fn12646(m, E, 1, aV, b)
	a = m.M
	F = e + 1
	if F != l3 {
		e = F
		goto f
	}
	goto a
	goto a
}
func Fn8447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, f, k, t, u, l, v, w, x, y, n, z, A, B, C, o int32
	var D, E, F, G, g, p, q, e, b, h, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, i, r, s, c, d int32
	j = 1
	f = l2 - l1
	if !(j <= f) {
		return -1
	}
	k = l0 + 72
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+t))))
	switch u + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4, 5, 16, 25:
		c = l1
		d = 22
		goto a
	case 17, 19:
		g = j
		goto b
	}
	c = l1
	d = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 28
b:
	p = l1 + g
	q = l2 - p
	if 1 <= q {
		goto h
	}
	return -1
f:
	if 4 <= uint32(f) {
		goto i
	}
	return -2
e:
	if 3 <= uint32(f) {
		goto j
	}
	return -2
d:
	if f == 1 {
		return -2
	}
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if w != 0 {
		c = l1
		d = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if y == 0 {
		c = l1
		d = l
		goto a
	}
	g = 2
	goto b
j:
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A != 0 {
		c = l1
		d = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C == 0 {
		c = l1
		d = n
		goto a
	}
	g = 3
	goto b
i:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if E != 0 {
		c = l1
		d = o
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if G == 0 {
		c = l1
		d = o
		goto a
	}
	g = 4
	goto b
h:
	e = 0
	b = p
	h = q
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k+H))))
	switch I + -5 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		c = b
		d = e
		goto a
	case 13:
		goto g
	case 17, 19, 20, 21, 22:
		i = 1
		goto c
	}
o:
	return -1
c:
	r = b + i
	s = l2 - r
	if 0 < s {
		b = r
		h = s
		goto k
	}
	goto o
n:
	if 4 <= uint32(h) {
		goto p
	}
	return -2
m:
	if 3 <= uint32(h) {
		goto q
	}
	return -2
l:
	if h == 1 {
		return -2
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if K != 0 {
		c = b
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if N == 0 {
		c = b
		d = e
		goto a
	}
	i = 2
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if P != 0 {
		c = b
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if R == 0 {
		c = b
		d = e
		goto a
	}
	i = 3
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if T != 0 {
		c = b
		d = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if V == 0 {
		c = b
		d = e
		goto a
	}
	i = 4
	goto c
}
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, l, c, g, h, i, u, z, A, n, B, o, v, w, C, j int32
	var p, x, D, q, E, r, F, s, e, k, G, y, f int32
	var d, a int64
	if l2 == 0 {
		goto f
	}
	t = l2 + -7
	if uint32(l2) < uint32(t) {
		goto h
	}
	l = t
i:
	c = 0
j:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	h = base.I32_extend8_s(g)
	if h < 0 {
		goto k
	}
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto l
	}
	if uint32(l) <= uint32(c) {
		e = c
		goto g
	}
	i = c
m:
	u = l1 + i
	z = *(*int32)(unsafe.Add(b, uint32(u+4)))
	A = *(*int32)(unsafe.Add(b, uint32(u)))
	if (z|A)&-2139062144 != 0 {
		e = i
		goto g
	}
	n = i + 8
	if uint32(n) < uint32(l) {
		i = n
		goto m
	}
	e = n
g:
	if uint32(l2) <= uint32(e) {
		f = e
		goto b
	}
	k = e
n:
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1+k))))
	if G < 0 {
		f = k
		goto b
	}
	y = k + 1
	if l2 != y {
		k = y
		goto n
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
h:
	l = 0
	goto i
b:
	if uint32(f) < uint32(l2) {
		c = f
		goto j
	}
	goto f
l:
	f = c + 1
	goto b
k:
	d = 1103806595072
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[129]))))
	switch B + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		a = d
	}
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = a | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 1
	return
d:
	f = s + 1
	goto b
c:
	r = c + 2
	if uint32(l2) <= uint32(r) {
		a = 0
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(l1+r))))
	if F <= -65 {
		s = r
		goto d
	}
	a = 2203318222848
	goto a
r:
	p = int32(*(*int8)(unsafe.Add(b, uint32(l1+w))))
	switch g + -240 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
	if 2 < uint32((h+15)&255) {
		a = d
		goto a
	}
	if p < -64 {
		goto e
	}
	a = d
	goto a
u:
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+v))))
	switch g + -224 {
	case 0:
		goto v
	default:
	case 13:
		goto w
	}
	if uint32((h+31)&255) < 12 {
		goto x
	}
	if h&-2 != -18 {
		a = d
		goto a
	}
	if j < -64 {
		goto c
	}
	a = d
	goto a
y:
	C = int32(*(*int8)(unsafe.Add(b, uint32(l1+o))))
	if -65 < C {
		a = d
		goto a
	}
	s = o
	goto d
q:
	w = c + 1
	if uint32(w) < uint32(l2) {
		goto r
	}
	a = 0
	goto a
p:
	v = c + 1
	if uint32(v) < uint32(l2) {
		goto u
	}
	a = 0
	goto a
o:
	o = c + 1
	if uint32(o) < uint32(l2) {
		goto y
	}
	a = 0
	goto a
w:
	if -97 < j {
		a = d
		goto a
	}
	goto c
v:
	if j&-32 == -96 {
		goto c
	}
	a = d
	goto a
x:
	if j < -64 {
		goto c
	}
	a = d
	goto a
e:
	x = c + 2
	if uint32(x) < uint32(l2) {
		goto z
	}
	a = 0
	goto a
t:
	if -113 < p {
		a = d
		goto a
	}
	goto e
s:
	if uint32((p+112)&255) < 48 {
		goto e
	}
	a = d
	goto a
z:
	D = int32(*(*int8)(unsafe.Add(b, uint32(l1+x))))
	if !(D <= -65) {
		a = 2203318222848
		goto a
	}
	q = c + 3
	if uint32(l2) <= uint32(q) {
		a = 0
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(l1+q))))
	if E < -64 {
		s = q
		goto d
	}
	a = 3302829850624
	goto a
}
func Fn8904(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var s, A, t, v, q, w, B, x, r int32
	var n, o, a, b, c, d, e, f, g, j, h, i, k, y, u, z int64
	var p int64
	s = 0
	if l0 == s {
		r = s
		goto a
	}
	A = *(*int32)(unsafe.Add(l, uint32(l0)+12))
	if A == 0 {
		r = s
		goto a
	}
	t = *(*int32)(unsafe.Add(l, uint32(l0)+4))
	n = *(*int64)(unsafe.Add(l, uint32(l0)+24))
	o = n ^ base.I64_extend_i32_u(l1)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	j = (o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))) * -6364136223846793006
	h = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64)))) ^ o*3278503208170049880
	i = *(*int64)(unsafe.Add(l, uint32(l0)+16))
	k = (h<<(uint(a)%64) | h&b<<(uint(c)%64) | (h&d<<(uint(e)%64) | h&f<<(uint(g)%64)) | (int64(uint64(h)>>(uint(g)%64))&f | int64(uint64(h)>>(uint(e)%64))&d | (int64(uint64(h)>>(uint(c)%64))&b | int64(uint64(h)>>(uint(a)%64))))) * (i ^ -1)
	y = base.I64_rotl(k<<(uint(a)%64)|k&b<<(uint(c)%64)|(k&d<<(uint(e)%64)|k&f<<(uint(g)%64))|(int64(uint64(k)>>(uint(g)%64))&f|int64(uint64(k)>>(uint(e)%64))&d|(int64(uint64(k)>>(uint(c)%64))&b|int64(uint64(k)>>(uint(a)%64))))^h*(i<<(uint(a)%64)|i&b<<(uint(c)%64)|(i&d<<(uint(e)%64)|i&f<<(uint(g)%64))|(int64(uint64(i)>>(uint(g)%64))&f|int64(uint64(i)>>(uint(e)%64))&d|(int64(uint64(i)>>(uint(c)%64))&b|int64(uint64(i)>>(uint(a)%64))))), h)
	v = *(*int32)(unsafe.Add(l, uint32(l0)))
	q = t & base.I32_wrap_i64(y)
	w = 0
b:
	u = *(*int64)(unsafe.Add(l, uint32(v+q)))
	z = u ^ int64(uint64(y)>>25)&127*72340172838076673
	p = (z ^ -1) & (z + -72340172838076673) & -9187201950435737472
c:
	if p == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(l, uint32(v-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(p)))>>3)+q)&t<<2+-4)))
	if l1 != B {
		p = (p + -1) & p
		goto c
	}
	r = 1
a:
	return r
d:
	if u&(u<<1)&-9187201950435737472 != 0 {
		r = 0
		goto a
	}
	x = w + 8
	q = (q + x) & t
	w = x
	goto b
}
func Fn9014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, aX, b, K, aY, ac, l, aZ, o, ad, a0, ae, a1, af, ag, a2 int32
	var ah, B, a3, a4, a5, C, L, a6, a7, a8, ai, n, aj, a9, p, ak int32
	var ba, al, bb, am, an, bc, ao, D, bd, be, bf, E, N, bg, bh, F int32
	var s, bi, bj, bk, ap, aq, bl, O, bm, bn, ar, bo, P, t, bp, bq int32
	var as, c, g, br, d, at, bs, bt, bu, u, bv, q, bw, Q, au, bx int32
	var R, by, av, aw, ax, v, bz, G, ay, bA, H, bB, S, bC, T, az int32
	var bD, U, bE, aA, bF, bG, bH, V, w, bI, bJ, aB, e, h, bK, f int32
	var aC, bL, bM, bN, x, bO, r, bP, W, aD, bQ, X, bR, aE, aF, aG int32
	var y, bS, I, aH, bT, J, bU, Y, bV, Z, aI, bW, aa, bX, aJ, bY int32
	var bZ, b0, b1, i, b2, j, b3, k int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aK, aL, aM int64
	var z, aN, aO, aP, aQ, A, aR, ch, ci, cj, ck, aS, cl, cm, cn, co int64
	var aT, aU int64
	var aV, aW float64
	_, _, _, _, _, _ = a1, bb, bv, bF, bO, bY
	ab = 0
	aX = m.G0
	b = aX - 128
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = 48
	l = b + ac
	aZ = m.G0
	o = aZ - ac
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	if ad == ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	L = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	m.G0 = o + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == 1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aY == a8 {
		goto r
	}
	ai = 48
	n = b + ai
	aj = 0
	a9 = m.G0
	p = a9 - ai
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	if ak == aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	N = aj
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	m.G0 = p + 48
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg == 1 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s + 1
	if s == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	Fn8852(m, b+8, l2)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bi != 1 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	Fn8999(m, b+88, b+48)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
c:
	m.G0 = b + 128
	return
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[130]))
	if a0 != 0 {
		goto h
	}
	ae = Fn882(m, 16987679, 1)
	a = m.M
	if ae == 0 {
		goto h
	}
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	if af != 0 {
		goto u
	}
	ag = ae
v:
	*(*int32)(unsafe.Add(a, _consts[130])) = ag
h:
	a2 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	if ah == a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	L = 0
	goto e
u:
	ag = af
	goto v
w:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a4 == 2 {
		goto y
	}
	Fn8564(m, o+47)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a3 == a5 {
		goto z
	}
	Fn8565(m, o+8, B)
	a = m.M
A:
	C = o + 8
	b4 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b7
	L = 1
	goto e
z:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, o+8)
	a = m.M
	goto A
B:
	b3 = m.G0
	k = b3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aU)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aU)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aT)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aT)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	b1 = m.G0
	i = b1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	switch l1 & 255 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	bm = Fn8849(m, b+88, b+48)
	a = m.M
	if bm != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9023(m, l0, l3, ar, bo)
	a = m.M
	if bn == 0 {
		goto c
	}
	Fn12726(m, ar)
	a = m.M
	goto c
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bk)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K)+13)))
	aq = 8
	bl = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bl)
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	if ba != 0 {
		goto i
	}
	al = Fn882(m, 16987679, 1)
	a = m.M
	if al == 0 {
		goto i
	}
	bb = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	if am != 0 {
		goto E
	}
	an = al
F:
	*(*int32)(unsafe.Add(a, _consts[130])) = an
i:
	bc = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	if ao == bc {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	N = 0
	goto f
E:
	an = am
	goto F
G:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, _consts[133]))
	if be == 2 {
		goto I
	}
	Fn8564(m, p+47)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if bd == bf {
		goto J
	}
	Fn8565(m, p+8, D)
	a = m.M
K:
	E = p + 8
	b8 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cb
	N = 1
	goto f
J:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8566(m, p+8)
	a = m.M
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	V = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bI = base.I32_rem_u_s(w, int32(100))
	if bI == 0 {
		goto L
	}
	aB = w & 3
M:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	h = base.B2i32(aB == 0)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch bK + -1 {
	case 0:
		f = e
		goto a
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
	f = h + e + 334
a:
	aO = base.I64_extend_i32_u(w)
	if w != 0 {
		goto X
	}
	aQ = 0
Y:
	aW = base.F64_convert_i64_s(((aO*365+base.I64_extend_i32_u(f+-1)&65535+aQ)*86400 + -62167219200) * 1000)
	bN = m.G0
	x = bN - 32
	m.G0 = x
	A = base.I64_reinterpret_f64(aW)
	aR = A & 9218868437227405312
	if A&4503599627370495 != 0 {
		goto Z
	}
	if aR != 9218868437227405312 {
		goto j
	}
	bO = base.B2i32(-1 < A)
	if -1 < A {
		goto aa
	}
	r = 9
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bP-W) {
		X = W
		goto ac
	}
	aD = 1
	Fn8631(m, l3, W, r, aD, aD)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bQ
ac:
	if r == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < A {
		goto ae
	}
	aE = 19580168
af:
	base.MemoryCopy(m, bR+X, aE, r)
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + r
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = x + 32
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bp = base.I32_rem_u_s(t, int32(100))
	if bp == 0 {
		goto ag
	}
	as = t & 3
ah:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	g = base.B2i32(as == 0)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	switch br + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	default:
	}
	d = g + c + 334
b:
	aK = base.I64_extend_i32_u(t)
	if t != 0 {
		goto as
	}
	aM = 0
at:
	aV = base.F64_convert_i64_s((aK*365+base.I64_extend_i32_u(d+-1)&65535+aM)*86400 + -62167219200)
	bu = m.G0
	u = bu - 32
	m.G0 = u
	z = base.I64_reinterpret_f64(aV)
	aN = z & 9218868437227405312
	if z&4503599627370495 != 0 {
		goto au
	}
	if aN != 9218868437227405312 {
		goto l
	}
	bv = base.B2i32(-1 < z)
	if -1 < z {
		goto av
	}
	q = 9
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(q) <= uint32(bw-Q) {
		R = Q
		goto ax
	}
	au = 1
	Fn8631(m, l3, Q, q, au, au)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bx
ax:
	if q == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < z {
		goto az
	}
	av = 19580168
aA:
	base.MemoryCopy(m, by+R, av, q)
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + q
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = u + 32
	goto c
ag:
	bq = base.I32_rem_u_s(t, int32(400))
	as = bq
	goto ah
ar:
	d = g + c + 304
	goto b
aq:
	d = g + c + 273
	goto b
ap:
	d = g + c + 243
	goto b
ao:
	d = g + c + 212
	goto b
an:
	d = g + c + 181
	goto b
am:
	d = g + c + 151
	goto b
al:
	d = g + c + 120
	goto b
ak:
	d = g + c + 90
	goto b
aj:
	d = g + c + 59
	goto b
ai:
	d = c + 31
	goto b
as:
	aL = aK + -1
	at = base.I32_wrap_i64(aL) & 65535
	bs = base.I32_div_u_s(at, int32(100))
	bt = base.I32_div_u_s(at, int32(400))
	aM = int64(uint64(aL)>>2) - base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(bt) + 1
	goto at
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bC-T) {
		U = T
		goto aC
	}
	az = 1
	Fn8631(m, l3, T, 3, az, az)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = bD
aC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U + 3
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bE + U
	bF = 0
	bG = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(bH)
	goto m
l:
	aw = u + 8
	ax = Fn9199(m, aV, aw)
	a = m.M
	v = ax - aw
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(v) <= uint32(bz-G) {
		goto aD
	}
	ay = 1
	Fn8631(m, l3, G, v, ay, ay)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bA
aE:
	if v == 0 {
		S = H
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bB+H, u+8, v)
	S = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + v
	goto m
au:
	if aN == 9218868437227405312 {
		goto aB
	}
	goto l
av:
	q = 8
	goto aw
az:
	av = 19580177
	goto aA
aD:
	if ax == u+8 {
		S = G
		goto n
	}
	H = G
	goto aE
L:
	bJ = base.I32_rem_u_s(w, int32(400))
	aB = bJ
	goto M
W:
	f = h + e + 304
	goto a
V:
	f = h + e + 273
	goto a
U:
	f = h + e + 243
	goto a
T:
	f = h + e + 212
	goto a
S:
	f = h + e + 181
	goto a
R:
	f = h + e + 151
	goto a
Q:
	f = h + e + 120
	goto a
P:
	f = h + e + 90
	goto a
O:
	f = h + e + 59
	goto a
N:
	f = e + 31
	goto a
X:
	aP = aO + -1
	aC = base.I32_wrap_i64(aP) & 65535
	bL = base.I32_div_u_s(aC, int32(100))
	bM = base.I32_div_u_s(aC, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(bM) + 1
	goto Y
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bV-Z) {
		aa = Z
		goto aG
	}
	aI = 1
	Fn8631(m, l3, Z, 3, aI, aI)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bW
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = bX + aa
	bY = 0
	bZ = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(b0)
	goto k
j:
	aF = x + 8
	aG = Fn9199(m, aW, aF)
	a = m.M
	y = aG - aF
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(y) <= uint32(bS-I) {
		goto aH
	}
	aH = 1
	Fn8631(m, l3, I, y, aH, aH)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bT
aI:
	if y == 0 {
		Y = J
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bU+J, x+8, y)
	Y = J
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + y
	goto k
Z:
	if aR == 9218868437227405312 {
		goto aF
	}
	goto j
aa:
	r = 8
	goto ab
ae:
	aE = 19580177
	goto af
aH:
	if aG == x+8 {
		Y = I
		goto o
	}
	J = I
	goto aI
}
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, aX, b, K, aY, ac, l, aZ, o, ad, a0, ae, a1, af, ag, a2 int32
	var ah, B, a3, a4, a5, C, L, a6, a7, a8, ai, n, aj, a9, p, ak int32
	var ba, al, bb, am, an, bc, ao, D, bd, be, bf, E, N, bg, bh, F int32
	var s, bi, bj, bk, ap, aq, bl, O, bm, bn, ar, bo, P, t, bp, bq int32
	var as, c, g, br, d, at, bs, bt, bu, u, bv, q, bw, Q, au, bx int32
	var R, by, av, aw, ax, v, bz, G, ay, bA, H, bB, S, bC, T, az int32
	var bD, U, bE, aA, bF, bG, bH, V, w, bI, bJ, aB, e, h, bK, f int32
	var aC, bL, bM, bN, x, bO, r, bP, W, aD, bQ, X, bR, aE, aF, aG int32
	var y, bS, I, aH, bT, J, bU, Y, bV, Z, aI, bW, aa, bX, aJ, bY int32
	var bZ, b0, b1, i, b2, j, b3, k int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aK, aL, aM int64
	var z, aN, aO, aP, aQ, A, aR, ch, ci, cj, ck, aS, cl, cm, cn, co int64
	var aT, aU int64
	var aV, aW float64
	_, _, _, _, _, _ = a1, bb, bv, bF, bO, bY
	ab = 0
	aX = m.G0
	b = aX - 128
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = 48
	l = b + ac
	aZ = m.G0
	o = aZ - ac
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	if ad == ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	L = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	m.G0 = o + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == 1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aY == a8 {
		goto r
	}
	ai = 48
	n = b + ai
	aj = 0
	a9 = m.G0
	p = a9 - ai
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	if ak == aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	N = aj
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	m.G0 = p + 48
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg == 1 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s + 1
	if s == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	Fn8852(m, b+8, l2)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bi != 1 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	Fn8999(m, b+88, b+48)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
c:
	m.G0 = b + 128
	return
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[130]))
	if a0 != 0 {
		goto h
	}
	ae = Fn882(m, 16987679, 1)
	a = m.M
	if ae == 0 {
		goto h
	}
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	if af != 0 {
		goto u
	}
	ag = ae
v:
	*(*int32)(unsafe.Add(a, _consts[130])) = ag
h:
	a2 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	if ah == a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	L = 0
	goto e
u:
	ag = af
	goto v
w:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a4 == 2 {
		goto y
	}
	Fn8564(m, o+47)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a3 == a5 {
		goto z
	}
	Fn8565(m, o+8, B)
	a = m.M
A:
	C = o + 8
	b4 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b7
	L = 1
	goto e
z:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, o+8)
	a = m.M
	goto A
B:
	b3 = m.G0
	k = b3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aU)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aU)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aT)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aT)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	b1 = m.G0
	i = b1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	switch l1 & 255 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	bm = Fn8849(m, b+88, b+48)
	a = m.M
	if bm != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9052(m, l0, l3, ar, bo)
	a = m.M
	if bn == 0 {
		goto c
	}
	Fn12726(m, ar)
	a = m.M
	goto c
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bk)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K)+13)))
	aq = 8
	bl = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bl)
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	if ba != 0 {
		goto i
	}
	al = Fn882(m, 16987679, 1)
	a = m.M
	if al == 0 {
		goto i
	}
	bb = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	if am != 0 {
		goto E
	}
	an = al
F:
	*(*int32)(unsafe.Add(a, _consts[130])) = an
i:
	bc = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	if ao == bc {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	N = 0
	goto f
E:
	an = am
	goto F
G:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, _consts[133]))
	if be == 2 {
		goto I
	}
	Fn8564(m, p+47)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if bd == bf {
		goto J
	}
	Fn8565(m, p+8, D)
	a = m.M
K:
	E = p + 8
	b8 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cb
	N = 1
	goto f
J:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8566(m, p+8)
	a = m.M
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	V = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bI = base.I32_rem_u_s(w, int32(100))
	if bI == 0 {
		goto L
	}
	aB = w & 3
M:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	h = base.B2i32(aB == 0)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch bK + -1 {
	case 0:
		f = e
		goto a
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
	f = h + e + 334
a:
	aO = base.I64_extend_i32_u(w)
	if w != 0 {
		goto X
	}
	aQ = 0
Y:
	aW = base.F64_convert_i64_s(((aO*365+base.I64_extend_i32_u(f+-1)&65535+aQ)*86400 + -62167219200) * 1000)
	bN = m.G0
	x = bN - 32
	m.G0 = x
	A = base.I64_reinterpret_f64(aW)
	aR = A & 9218868437227405312
	if A&4503599627370495 != 0 {
		goto Z
	}
	if aR != 9218868437227405312 {
		goto j
	}
	bO = base.B2i32(-1 < A)
	if -1 < A {
		goto aa
	}
	r = 9
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bP-W) {
		X = W
		goto ac
	}
	aD = 1
	Fn8631(m, l3, W, r, aD, aD)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bQ
ac:
	if r == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < A {
		goto ae
	}
	aE = 19580168
af:
	base.MemoryCopy(m, bR+X, aE, r)
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + r
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = x + 32
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bp = base.I32_rem_u_s(t, int32(100))
	if bp == 0 {
		goto ag
	}
	as = t & 3
ah:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	g = base.B2i32(as == 0)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	switch br + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	default:
	}
	d = g + c + 334
b:
	aK = base.I64_extend_i32_u(t)
	if t != 0 {
		goto as
	}
	aM = 0
at:
	aV = base.F64_convert_i64_s((aK*365+base.I64_extend_i32_u(d+-1)&65535+aM)*86400 + -62167219200)
	bu = m.G0
	u = bu - 32
	m.G0 = u
	z = base.I64_reinterpret_f64(aV)
	aN = z & 9218868437227405312
	if z&4503599627370495 != 0 {
		goto au
	}
	if aN != 9218868437227405312 {
		goto l
	}
	bv = base.B2i32(-1 < z)
	if -1 < z {
		goto av
	}
	q = 9
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(q) <= uint32(bw-Q) {
		R = Q
		goto ax
	}
	au = 1
	Fn8631(m, l3, Q, q, au, au)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bx
ax:
	if q == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < z {
		goto az
	}
	av = 19580168
aA:
	base.MemoryCopy(m, by+R, av, q)
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + q
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = u + 32
	goto c
ag:
	bq = base.I32_rem_u_s(t, int32(400))
	as = bq
	goto ah
ar:
	d = g + c + 304
	goto b
aq:
	d = g + c + 273
	goto b
ap:
	d = g + c + 243
	goto b
ao:
	d = g + c + 212
	goto b
an:
	d = g + c + 181
	goto b
am:
	d = g + c + 151
	goto b
al:
	d = g + c + 120
	goto b
ak:
	d = g + c + 90
	goto b
aj:
	d = g + c + 59
	goto b
ai:
	d = c + 31
	goto b
as:
	aL = aK + -1
	at = base.I32_wrap_i64(aL) & 65535
	bs = base.I32_div_u_s(at, int32(100))
	bt = base.I32_div_u_s(at, int32(400))
	aM = int64(uint64(aL)>>2) - base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(bt) + 1
	goto at
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bC-T) {
		U = T
		goto aC
	}
	az = 1
	Fn8631(m, l3, T, 3, az, az)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = bD
aC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U + 3
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bE + U
	bF = 0
	bG = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(bH)
	goto m
l:
	aw = u + 8
	ax = Fn9199(m, aV, aw)
	a = m.M
	v = ax - aw
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(v) <= uint32(bz-G) {
		goto aD
	}
	ay = 1
	Fn8631(m, l3, G, v, ay, ay)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bA
aE:
	if v == 0 {
		S = H
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bB+H, u+8, v)
	S = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + v
	goto m
au:
	if aN == 9218868437227405312 {
		goto aB
	}
	goto l
av:
	q = 8
	goto aw
az:
	av = 19580177
	goto aA
aD:
	if ax == u+8 {
		S = G
		goto n
	}
	H = G
	goto aE
L:
	bJ = base.I32_rem_u_s(w, int32(400))
	aB = bJ
	goto M
W:
	f = h + e + 304
	goto a
V:
	f = h + e + 273
	goto a
U:
	f = h + e + 243
	goto a
T:
	f = h + e + 212
	goto a
S:
	f = h + e + 181
	goto a
R:
	f = h + e + 151
	goto a
Q:
	f = h + e + 120
	goto a
P:
	f = h + e + 90
	goto a
O:
	f = h + e + 59
	goto a
N:
	f = e + 31
	goto a
X:
	aP = aO + -1
	aC = base.I32_wrap_i64(aP) & 65535
	bL = base.I32_div_u_s(aC, int32(100))
	bM = base.I32_div_u_s(aC, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(bM) + 1
	goto Y
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bV-Z) {
		aa = Z
		goto aG
	}
	aI = 1
	Fn8631(m, l3, Z, 3, aI, aI)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bW
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = bX + aa
	bY = 0
	bZ = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(b0)
	goto k
j:
	aF = x + 8
	aG = Fn9199(m, aW, aF)
	a = m.M
	y = aG - aF
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(y) <= uint32(bS-I) {
		goto aH
	}
	aH = 1
	Fn8631(m, l3, I, y, aH, aH)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bT
aI:
	if y == 0 {
		Y = J
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bU+J, x+8, y)
	Y = J
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + y
	goto k
Z:
	if aR == 9218868437227405312 {
		goto aF
	}
	goto j
aa:
	r = 8
	goto ab
ae:
	aE = 19580177
	goto af
aH:
	if aG == x+8 {
		Y = I
		goto o
	}
	J = I
	goto aI
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, aX, b, K, aY, ac, l, aZ, o, ad, a0, ae, a1, af, ag, a2 int32
	var ah, B, a3, a4, a5, C, L, a6, a7, a8, ai, n, aj, a9, p, ak int32
	var ba, al, bb, am, an, bc, ao, D, bd, be, bf, E, N, bg, bh, F int32
	var s, bi, bj, bk, ap, aq, bl, O, bm, bn, ar, bo, P, t, bp, bq int32
	var as, c, g, br, d, at, bs, bt, bu, u, bv, q, bw, Q, au, bx int32
	var R, by, av, aw, ax, v, bz, G, ay, bA, H, bB, S, bC, T, az int32
	var bD, U, bE, aA, bF, bG, bH, V, w, bI, bJ, aB, e, h, bK, f int32
	var aC, bL, bM, bN, x, bO, r, bP, W, aD, bQ, X, bR, aE, aF, aG int32
	var y, bS, I, aH, bT, J, bU, Y, bV, Z, aI, bW, aa, bX, aJ, bY int32
	var bZ, b0, b1, i, b2, j, b3, k int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aK, aL, aM int64
	var z, aN, aO, aP, aQ, A, aR, ch, ci, cj, ck, aS, cl, cm, cn, co int64
	var aT, aU int64
	var aV, aW float64
	_, _, _, _, _, _ = a1, bb, bv, bF, bO, bY
	ab = 0
	aX = m.G0
	b = aX - 128
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = 48
	l = b + ac
	aZ = m.G0
	o = aZ - ac
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	if ad == ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	L = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	m.G0 = o + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == 1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aY == a8 {
		goto r
	}
	ai = 48
	n = b + ai
	aj = 0
	a9 = m.G0
	p = a9 - ai
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	if ak == aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	N = aj
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	m.G0 = p + 48
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg == 1 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s + 1
	if s == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	Fn8852(m, b+8, l2)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bi != 1 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	Fn8999(m, b+88, b+48)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
c:
	m.G0 = b + 128
	return
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[130]))
	if a0 != 0 {
		goto h
	}
	ae = Fn882(m, 16987679, 1)
	a = m.M
	if ae == 0 {
		goto h
	}
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	if af != 0 {
		goto u
	}
	ag = ae
v:
	*(*int32)(unsafe.Add(a, _consts[130])) = ag
h:
	a2 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	if ah == a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	L = 0
	goto e
u:
	ag = af
	goto v
w:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a4 == 2 {
		goto y
	}
	Fn8564(m, o+47)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a3 == a5 {
		goto z
	}
	Fn8565(m, o+8, B)
	a = m.M
A:
	C = o + 8
	b4 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b7
	L = 1
	goto e
z:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, o+8)
	a = m.M
	goto A
B:
	b3 = m.G0
	k = b3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aU)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aU)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aT)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aT)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	b1 = m.G0
	i = b1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	switch l1 & 255 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	bm = Fn8849(m, b+88, b+48)
	a = m.M
	if bm != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9094(m, l0, l3, ar, bo)
	a = m.M
	if bn == 0 {
		goto c
	}
	Fn12726(m, ar)
	a = m.M
	goto c
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bk)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K)+13)))
	aq = 8
	bl = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bl)
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	if ba != 0 {
		goto i
	}
	al = Fn882(m, 16987679, 1)
	a = m.M
	if al == 0 {
		goto i
	}
	bb = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	if am != 0 {
		goto E
	}
	an = al
F:
	*(*int32)(unsafe.Add(a, _consts[130])) = an
i:
	bc = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	if ao == bc {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	N = 0
	goto f
E:
	an = am
	goto F
G:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, _consts[133]))
	if be == 2 {
		goto I
	}
	Fn8564(m, p+47)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if bd == bf {
		goto J
	}
	Fn8565(m, p+8, D)
	a = m.M
K:
	E = p + 8
	b8 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cb
	N = 1
	goto f
J:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8566(m, p+8)
	a = m.M
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	V = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bI = base.I32_rem_u_s(w, int32(100))
	if bI == 0 {
		goto L
	}
	aB = w & 3
M:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	h = base.B2i32(aB == 0)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch bK + -1 {
	case 0:
		f = e
		goto a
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
	f = h + e + 334
a:
	aO = base.I64_extend_i32_u(w)
	if w != 0 {
		goto X
	}
	aQ = 0
Y:
	aW = base.F64_convert_i64_s(((aO*365+base.I64_extend_i32_u(f+-1)&65535+aQ)*86400 + -62167219200) * 1000)
	bN = m.G0
	x = bN - 32
	m.G0 = x
	A = base.I64_reinterpret_f64(aW)
	aR = A & 9218868437227405312
	if A&4503599627370495 != 0 {
		goto Z
	}
	if aR != 9218868437227405312 {
		goto j
	}
	bO = base.B2i32(-1 < A)
	if -1 < A {
		goto aa
	}
	r = 9
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bP-W) {
		X = W
		goto ac
	}
	aD = 1
	Fn8631(m, l3, W, r, aD, aD)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bQ
ac:
	if r == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < A {
		goto ae
	}
	aE = 19580168
af:
	base.MemoryCopy(m, bR+X, aE, r)
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + r
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = x + 32
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bp = base.I32_rem_u_s(t, int32(100))
	if bp == 0 {
		goto ag
	}
	as = t & 3
ah:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	g = base.B2i32(as == 0)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	switch br + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	default:
	}
	d = g + c + 334
b:
	aK = base.I64_extend_i32_u(t)
	if t != 0 {
		goto as
	}
	aM = 0
at:
	aV = base.F64_convert_i64_s((aK*365+base.I64_extend_i32_u(d+-1)&65535+aM)*86400 + -62167219200)
	bu = m.G0
	u = bu - 32
	m.G0 = u
	z = base.I64_reinterpret_f64(aV)
	aN = z & 9218868437227405312
	if z&4503599627370495 != 0 {
		goto au
	}
	if aN != 9218868437227405312 {
		goto l
	}
	bv = base.B2i32(-1 < z)
	if -1 < z {
		goto av
	}
	q = 9
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(q) <= uint32(bw-Q) {
		R = Q
		goto ax
	}
	au = 1
	Fn8631(m, l3, Q, q, au, au)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bx
ax:
	if q == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < z {
		goto az
	}
	av = 19580168
aA:
	base.MemoryCopy(m, by+R, av, q)
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + q
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = u + 32
	goto c
ag:
	bq = base.I32_rem_u_s(t, int32(400))
	as = bq
	goto ah
ar:
	d = g + c + 304
	goto b
aq:
	d = g + c + 273
	goto b
ap:
	d = g + c + 243
	goto b
ao:
	d = g + c + 212
	goto b
an:
	d = g + c + 181
	goto b
am:
	d = g + c + 151
	goto b
al:
	d = g + c + 120
	goto b
ak:
	d = g + c + 90
	goto b
aj:
	d = g + c + 59
	goto b
ai:
	d = c + 31
	goto b
as:
	aL = aK + -1
	at = base.I32_wrap_i64(aL) & 65535
	bs = base.I32_div_u_s(at, int32(100))
	bt = base.I32_div_u_s(at, int32(400))
	aM = int64(uint64(aL)>>2) - base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(bt) + 1
	goto at
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bC-T) {
		U = T
		goto aC
	}
	az = 1
	Fn8631(m, l3, T, 3, az, az)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = bD
aC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U + 3
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bE + U
	bF = 0
	bG = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(bH)
	goto m
l:
	aw = u + 8
	ax = Fn9199(m, aV, aw)
	a = m.M
	v = ax - aw
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(v) <= uint32(bz-G) {
		goto aD
	}
	ay = 1
	Fn8631(m, l3, G, v, ay, ay)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bA
aE:
	if v == 0 {
		S = H
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bB+H, u+8, v)
	S = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + v
	goto m
au:
	if aN == 9218868437227405312 {
		goto aB
	}
	goto l
av:
	q = 8
	goto aw
az:
	av = 19580177
	goto aA
aD:
	if ax == u+8 {
		S = G
		goto n
	}
	H = G
	goto aE
L:
	bJ = base.I32_rem_u_s(w, int32(400))
	aB = bJ
	goto M
W:
	f = h + e + 304
	goto a
V:
	f = h + e + 273
	goto a
U:
	f = h + e + 243
	goto a
T:
	f = h + e + 212
	goto a
S:
	f = h + e + 181
	goto a
R:
	f = h + e + 151
	goto a
Q:
	f = h + e + 120
	goto a
P:
	f = h + e + 90
	goto a
O:
	f = h + e + 59
	goto a
N:
	f = e + 31
	goto a
X:
	aP = aO + -1
	aC = base.I32_wrap_i64(aP) & 65535
	bL = base.I32_div_u_s(aC, int32(100))
	bM = base.I32_div_u_s(aC, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(bM) + 1
	goto Y
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bV-Z) {
		aa = Z
		goto aG
	}
	aI = 1
	Fn8631(m, l3, Z, 3, aI, aI)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bW
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = bX + aa
	bY = 0
	bZ = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(b0)
	goto k
j:
	aF = x + 8
	aG = Fn9199(m, aW, aF)
	a = m.M
	y = aG - aF
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(y) <= uint32(bS-I) {
		goto aH
	}
	aH = 1
	Fn8631(m, l3, I, y, aH, aH)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bT
aI:
	if y == 0 {
		Y = J
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bU+J, x+8, y)
	Y = J
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + y
	goto k
Z:
	if aR == 9218868437227405312 {
		goto aF
	}
	goto j
aa:
	r = 8
	goto ab
ae:
	aE = 19580177
	goto af
aH:
	if aG == x+8 {
		Y = I
		goto o
	}
	J = I
	goto aI
}
func Fn9104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, aX, b, K, aY, ac, l, aZ, o, ad, a0, ae, a1, af, ag, a2 int32
	var ah, B, a3, a4, a5, C, L, a6, a7, a8, ai, n, aj, a9, p, ak int32
	var ba, al, bb, am, an, bc, ao, D, bd, be, bf, E, N, bg, bh, F int32
	var s, bi, bj, bk, ap, aq, bl, O, bm, bn, ar, bo, P, t, bp, bq int32
	var as, c, g, br, d, at, bs, bt, bu, u, bv, q, bw, Q, au, bx int32
	var R, by, av, aw, ax, v, bz, G, ay, bA, H, bB, S, bC, T, az int32
	var bD, U, bE, aA, bF, bG, bH, V, w, bI, bJ, aB, e, h, bK, f int32
	var aC, bL, bM, bN, x, bO, r, bP, W, aD, bQ, X, bR, aE, aF, aG int32
	var y, bS, I, aH, bT, J, bU, Y, bV, Z, aI, bW, aa, bX, aJ, bY int32
	var bZ, b0, b1, i, b2, j, b3, k int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aK, aL, aM int64
	var z, aN, aO, aP, aQ, A, aR, ch, ci, cj, ck, aS, cl, cm, cn, co int64
	var aT, aU int64
	var aV, aW float64
	_, _, _, _, _, _ = a1, bb, bv, bF, bO, bY
	ab = 0
	aX = m.G0
	b = aX - 128
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = 48
	l = b + ac
	aZ = m.G0
	o = aZ - ac
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	if ad == ab {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	L = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	m.G0 = o + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == 1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aY == a8 {
		goto r
	}
	ai = 48
	n = b + ai
	aj = 0
	a9 = m.G0
	p = a9 - ai
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	if ak == aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	N = aj
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	m.G0 = p + 48
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg == 1 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s + 1
	if s == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, F)
	a = m.M
d:
	Fn8852(m, b+8, l2)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bi != 1 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	Fn8999(m, b+88, b+48)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
c:
	m.G0 = b + 128
	return
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[130]))
	if a0 != 0 {
		goto h
	}
	ae = Fn882(m, 16987679, 1)
	a = m.M
	if ae == 0 {
		goto h
	}
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	if af != 0 {
		goto u
	}
	ag = ae
v:
	*(*int32)(unsafe.Add(a, _consts[130])) = ag
h:
	a2 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	if ah == a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	L = 0
	goto e
u:
	ag = af
	goto v
w:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a4 == 2 {
		goto y
	}
	Fn8564(m, o+47)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a3 == a5 {
		goto z
	}
	Fn8565(m, o+8, B)
	a = m.M
A:
	C = o + 8
	b4 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b7
	L = 1
	goto e
z:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, o+8)
	a = m.M
	goto A
B:
	b3 = m.G0
	k = b3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aU)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aU)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aT)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aT)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	b1 = m.G0
	i = b1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	switch l1 & 255 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	bm = Fn8849(m, b+88, b+48)
	a = m.M
	if bm != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9121(m, l0, l3, ar, bo)
	a = m.M
	if bn == 0 {
		goto c
	}
	Fn12726(m, ar)
	a = m.M
	goto c
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bk)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K)+13)))
	aq = 8
	bl = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bl)
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	if ba != 0 {
		goto i
	}
	al = Fn882(m, 16987679, 1)
	a = m.M
	if al == 0 {
		goto i
	}
	bb = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	if am != 0 {
		goto E
	}
	an = al
F:
	*(*int32)(unsafe.Add(a, _consts[130])) = an
i:
	bc = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	if ao == bc {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	N = 0
	goto f
E:
	an = am
	goto F
G:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, _consts[133]))
	if be == 2 {
		goto I
	}
	Fn8564(m, p+47)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if bd == bf {
		goto J
	}
	Fn8565(m, p+8, D)
	a = m.M
K:
	E = p + 8
	b8 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cb
	N = 1
	goto f
J:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8566(m, p+8)
	a = m.M
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	V = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bI = base.I32_rem_u_s(w, int32(100))
	if bI == 0 {
		goto L
	}
	aB = w & 3
M:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	h = base.B2i32(aB == 0)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch bK + -1 {
	case 0:
		f = e
		goto a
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
	f = h + e + 334
a:
	aO = base.I64_extend_i32_u(w)
	if w != 0 {
		goto X
	}
	aQ = 0
Y:
	aW = base.F64_convert_i64_s(((aO*365+base.I64_extend_i32_u(f+-1)&65535+aQ)*86400 + -62167219200) * 1000)
	bN = m.G0
	x = bN - 32
	m.G0 = x
	A = base.I64_reinterpret_f64(aW)
	aR = A & 9218868437227405312
	if A&4503599627370495 != 0 {
		goto Z
	}
	if aR != 9218868437227405312 {
		goto j
	}
	bO = base.B2i32(-1 < A)
	if -1 < A {
		goto aa
	}
	r = 9
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(r) <= uint32(bP-W) {
		X = W
		goto ac
	}
	aD = 1
	Fn8631(m, l3, W, r, aD, aD)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bQ
ac:
	if r == 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < A {
		goto ae
	}
	aE = 19580168
af:
	base.MemoryCopy(m, bR+X, aE, r)
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + r
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = x + 32
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bp = base.I32_rem_u_s(t, int32(100))
	if bp == 0 {
		goto ag
	}
	as = t & 3
ah:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	g = base.B2i32(as == 0)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	switch br + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	default:
	}
	d = g + c + 334
b:
	aK = base.I64_extend_i32_u(t)
	if t != 0 {
		goto as
	}
	aM = 0
at:
	aV = base.F64_convert_i64_s((aK*365+base.I64_extend_i32_u(d+-1)&65535+aM)*86400 + -62167219200)
	bu = m.G0
	u = bu - 32
	m.G0 = u
	z = base.I64_reinterpret_f64(aV)
	aN = z & 9218868437227405312
	if z&4503599627370495 != 0 {
		goto au
	}
	if aN != 9218868437227405312 {
		goto l
	}
	bv = base.B2i32(-1 < z)
	if -1 < z {
		goto av
	}
	q = 9
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(q) <= uint32(bw-Q) {
		R = Q
		goto ax
	}
	au = 1
	Fn8631(m, l3, Q, q, au, au)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = bx
ax:
	if q == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < z {
		goto az
	}
	av = 19580168
aA:
	base.MemoryCopy(m, by+R, av, q)
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R + q
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = u + 32
	goto c
ag:
	bq = base.I32_rem_u_s(t, int32(400))
	as = bq
	goto ah
ar:
	d = g + c + 304
	goto b
aq:
	d = g + c + 273
	goto b
ap:
	d = g + c + 243
	goto b
ao:
	d = g + c + 212
	goto b
an:
	d = g + c + 181
	goto b
am:
	d = g + c + 151
	goto b
al:
	d = g + c + 120
	goto b
ak:
	d = g + c + 90
	goto b
aj:
	d = g + c + 59
	goto b
ai:
	d = c + 31
	goto b
as:
	aL = aK + -1
	at = base.I32_wrap_i64(aL) & 65535
	bs = base.I32_div_u_s(at, int32(100))
	bt = base.I32_div_u_s(at, int32(400))
	aM = int64(uint64(aL)>>2) - base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(bt) + 1
	goto at
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bC-T) {
		U = T
		goto aC
	}
	az = 1
	Fn8631(m, l3, T, 3, az, az)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = bD
aC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U + 3
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aA = bE + U
	bF = 0
	bG = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(bH)
	goto m
l:
	aw = u + 8
	ax = Fn9199(m, aV, aw)
	a = m.M
	v = ax - aw
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(v) <= uint32(bz-G) {
		goto aD
	}
	ay = 1
	Fn8631(m, l3, G, v, ay, ay)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bA
aE:
	if v == 0 {
		S = H
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bB+H, u+8, v)
	S = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + v
	goto m
au:
	if aN == 9218868437227405312 {
		goto aB
	}
	goto l
av:
	q = 8
	goto aw
az:
	av = 19580177
	goto aA
aD:
	if ax == u+8 {
		S = G
		goto n
	}
	H = G
	goto aE
L:
	bJ = base.I32_rem_u_s(w, int32(400))
	aB = bJ
	goto M
W:
	f = h + e + 304
	goto a
V:
	f = h + e + 273
	goto a
U:
	f = h + e + 243
	goto a
T:
	f = h + e + 212
	goto a
S:
	f = h + e + 181
	goto a
R:
	f = h + e + 151
	goto a
Q:
	f = h + e + 120
	goto a
P:
	f = h + e + 90
	goto a
O:
	f = h + e + 59
	goto a
N:
	f = e + 31
	goto a
X:
	aP = aO + -1
	aC = base.I32_wrap_i64(aP) & 65535
	bL = base.I32_div_u_s(aC, int32(100))
	bM = base.I32_div_u_s(aC, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(bM) + 1
	goto Y
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bV-Z) {
		aa = Z
		goto aG
	}
	aI = 1
	Fn8631(m, l3, Z, 3, aI, aI)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bW
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = bX + aa
	bY = 0
	bZ = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(b0)
	goto k
j:
	aF = x + 8
	aG = Fn9199(m, aW, aF)
	a = m.M
	y = aG - aF
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(y) <= uint32(bS-I) {
		goto aH
	}
	aH = 1
	Fn8631(m, l3, I, y, aH, aH)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bT
aI:
	if y == 0 {
		Y = J
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bU+J, x+8, y)
	Y = J
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + y
	goto k
Z:
	if aR == 9218868437227405312 {
		goto aF
	}
	goto j
aa:
	r = 8
	goto ab
ae:
	aE = 19580177
	goto af
aH:
	if aG == x+8 {
		Y = I
		goto o
	}
	J = I
	goto aI
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, c, d, I, J, K, L, N, ah, v, w, x, b, O, P, ai int32
	var j, Q, n, y, o, R, aj, i, z, S, T, ak, U, V, A, B int32
	var al, am, an, ao, ap, aq, p, q, C, D, W, r, X, E, F, s int32
	var k, ar, as, Y, Z, aa, ab, G, H, t, l, at, au, ac, ad, ae int32
	var af, av, e, aw, ax, f, ay, az, g, aA, aB, h, aC, u int32
	var aD int64
	ag = m.G0
	c = ag - 16
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = 3
	J = l2 << (uint(I) % 32)
	K = J + -8
	L = d + int32(uint32(K)>>(uint(I)%32))*l4
	if uint32(L) < uint32(d) {
		goto f
	}
	N = l1 + J
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = l1 + 8
	w = v
	x = K
	b = L
g:
	if x == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	P = O + b
	if uint32(O) <= uint32(P) {
		w = w + 8
		x = x + -8
		b = P
		goto g
	}
f:
	ai = m.G0
	j = ai - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(j))) = 19778660
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19778716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
a:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - u
	goto c
i:
	aB = m.G0
	h = aB - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19778828
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G0
	g = az - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19778828
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
h:
	if b <= -1 {
		goto l
	}
	if b != 0 {
		goto m
	}
	n = 1
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto o
	}
	o = c + 4
	R = 1
	aj = m.G0
	i = aj - 16
	m.G0 = i
	z = d + 0
	if uint32(d) <= uint32(z) {
		goto p
	}
	S = 0
	Fn8633(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Q = Fn12723(m, b)
	a = m.M
	if Q == 0 {
		goto k
	}
	n = Q
	goto n
b:
	W = D + d
	r = b - W
	X = C + W
	if l4 == 2 {
		goto q
	}
	if l2 == 1 {
		u = r
		goto a
	}
	E = X
	F = r
	s = v
r:
	if F == 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(as)
	Y = F + -1
	if uint32(Y) < uint32(k) {
		goto t
	}
	Z = E + 1
	if k == 0 {
		goto u
	}
	base.MemoryCopy(m, Z, ar, k)
u:
	aa = Y - k
	ab = s + 8
	if ab != N {
		E = Z + k
		F = aa
		s = ab
		goto r
	}
	u = aa
	goto a
d:
	if d == 0 {
		C = p
		D = q
		goto b
	}
	base.MemoryCopy(m, p+q, ah, d)
	C = p
	D = q
	goto b
o:
	if d == 0 {
		C = n
		D = y
		goto b
	}
	p = n
	q = y
	goto d
v:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ap
	q = aq
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = 8
	V = T << 1
	if uint32(z) < uint32(V) {
		goto w
	}
	A = z
x:
	if uint32(A) < uint32(U) {
		goto y
	}
	B = A
z:
	Fn8635(m, i+4, T, ak, B, R, R)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al != 1 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	A = V
	goto x
y:
	B = U
	goto z
A:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	m.G0 = i + 16
	goto v
t:
	ax = m.G0
	f = ax - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19778828
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	av = m.G0
	e = av - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l2 == 1 {
		u = r
		goto a
	}
	G = X
	H = r
	t = v
B:
	if uint32(H) <= 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(t+4)))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(au)
	ac = H + -2
	if uint32(ac) < uint32(l) {
		goto i
	}
	ad = G + 2
	if l == 0 {
		goto C
	}
	base.MemoryCopy(m, ad, at, l)
C:
	ae = ac - l
	af = t + 8
	if af == N {
		u = ae
		goto a
	}
	G = ad + l
	H = ae
	t = af
	goto B
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, c, g, y, z, A, h, B, C, d, i, j int32
	var D, E, F, G, k, H, I, e, J, l, n, K, f, L, o, p int32
	var N, O, q, r, P, Q, s, t int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	_ = y
	u = m.G0
	b = u - 64
	m.G0 = b
	Fn9488(m, b+8, l1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 1 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = T
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
a:
	m.G0 = b + 64
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 0
	U = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if z == 2 {
		k = 20511172
		goto e
	}
	A = 20511168
	h = b + 48
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = B
	j = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	E = *(*int32)(unsafe.Add(a, _consts[136]))
	if E != 2 {
		goto f
	}
	Fn4273(m, j)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = i
	G = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if G == F {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	k = 20511172
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+8, H, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	switch g & 255 {
	case 0:
		goto a
	case 1:
		goto h
	default:
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	if N < O {
		goto i
	}
	Fn8601(m, c)
	a = m.M
	goto a
f:
	Fn8670(m, A, d+8)
	a = m.M
	goto c
j:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[137]))
	if P < Q {
		goto k
	}
	Fn8601(m, c)
	a = m.M
	goto a
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	L = 35
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	Fn9226(m, b+8, b+4, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 1 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, e, c, E, n, f, F, G, o, p, h, q, r, k int32
	var s, H, t, I, J, d, l, u, K, L, N, O, v, w, i, x int32
	var y, g, P, Q, R, z, S, T, U, j, A, B, V, W int32
	var X, Y int64
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 20150792 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[139]))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = e + 1
	if e == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = e
	if e != 0 {
		goto c
	}
	Fn2144(m, 20150792)
	a = m.M
c:
	c = b + 8
	E = m.G0
	n = 16
	f = E - n
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = o + 1
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
h:
	h = Fn12722(m, 8)
	a = m.M
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = r
j:
	m.G0 = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto m
	}
	m.T0[u].(func(*base.Module, int32))(m, l)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 0 {
		Fn12726(m, l)
		a = m.M
	}
a:
	i = Fn12723(m, 8)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 81
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760939
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19760836
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
b:
	m.G0 = b + 48
	return
o:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch P + -2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 14:
		goto r
	}
d:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 81
	*(*int32)(unsafe.Add(a, uint32(j))) = 19760939
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19760016
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto b
l:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	if N < O {
		goto s
	}
	Fn8601(m, d)
	a = m.M
	goto a
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == 20150616))
	goto b
i:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	s = Fn3114(m, l1, f+12)
	a = m.M
	if s == k {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = k
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto j
t:
	Fn8616(m, b+16)
	a = m.M
	t = 1
	goto u
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
v:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(V)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
	goto b
r:
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	Y = *(*int64)(unsafe.Add(a, uint32(g+8)))
	if X^7453010347690127988|(Y^8315736636133765933) == 0 {
		goto v
	}
	goto d
p:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if S != 28271 {
		goto d
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(T)
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	goto b
q:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if (Q^26223|(R^102))&65535 != 0 {
		goto d
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	goto b
}
func Fn10332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, h, k, j, K, l, L, e, o, p, N, O, P, g, Q int32
	var q, R, S, d, r, s, T, t, U, u, V, v, W, w, X, Y int32
	var x, i, y, Z, c, aa, ab, n, ac, z, A, B, C, ad, f int32
	var ae, D, E, F, G, H, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, I int64
	_ = N
	J = m.G0
	b = J - 112
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k == 20190240 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if 1073741823 < j {
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = j + 1
	if j == 1073741823 {
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = j
	if j != 0 {
		l = k
		goto a
	}
	Fn2144(m, 20190240)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = K
a:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if L&32 != 0 {
		goto f
	}
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	p = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	N = 0
	D = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	F = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = F
	G = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = G
	H = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 112
	return
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ad = m.G0
	f = ad - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 56
	I = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(I)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(I)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = Fn8824(m, h)
	a = m.M
	if O != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19759534
	P = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 111
	if P != 2 {
		goto k
	}
	x = 20539704
l:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
m:
	Z = m.G0
	c = Z - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	aa = Fn9156(m, c+16, c+44)
	a = m.M
	if aa != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	n = Fn12722(m, 12)
	a = m.M
	if n == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = am
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	m.G0 = c + 64
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto b
k:
	g = b + 8
	Q = 20539700
	q = b + 56
	R = 0
	S = m.G0
	d = S - 64
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = R
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	af = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	t = 20539704
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if U != 2 {
		goto p
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	Fn4273(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[137])) = r
	V = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if V == u {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 64
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Y
	goto l
p:
	Fn9145(m, d+24, Q, d)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if ag == 1 {
		ah = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ak
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	W = *(*int32)(unsafe.Add(a, _consts[147]))
	if W != 0 {
		goto q
	}
	w = v
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	goto c
q:
	w = t
	goto r
o:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, i, G, r, H, k, d, c, s, t, l, I, J, u, h int32
	var e, v, w, n, K, f, o, x, L, y, p, N, O, P, Q, z int32
	var R, q, j, A, S, T, B, C, U, V, D, E int32
	var F, W, X, Y, Z, aa int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = base.I64_extend_i32_u(d) << 32
	c = r + 56
	s = k * 72
	t = 0
h:
	switch i {
	default:
	case 1:
		goto i
	case 2:
		h = g
		e = t
		goto b
	}
	if d != 0 {
		goto j
	}
	h = 1
	e = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == -1 {
		goto k
	}
	w = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n != v {
		goto d
	}
	K = m.G0
	f = K - 16
	m.G0 = f
	o = 4
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = x << 1
	if uint32(o) < uint32(y) {
		goto l
	}
	p = o
m:
	Fn8635(m, f+o, x, L, p, 8, 16)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N != 1 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return
e:
	Fn8601(m, b)
	a = m.M
	goto a
g:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	switch i {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
r:
	if b == 0 {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	return
s:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	if T <= S {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return
t:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch i {
	case 0:
		goto r
	case 1:
		goto s
	default:
		goto a
	}
w:
	goto c
i:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	if J <= I {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		h = g
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	h = g
	e = b
	goto b
j:
	l = Fn12723(m, d)
	a = m.M
	if l == 0 {
		goto v
	}
	if d == 0 {
		goto x
	}
	base.MemoryCopy(m, l, g, d)
x:
	h = l
	e = d
	goto b
f:
	A = s + -72
	if A != 0 {
		c = c + 72
		s = A
		t = e
		goto h
	}
	goto w
k:
	j = Fn12723(m, 48)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = F | base.I64_extend_i32_u(h)
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = n + 1
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(c+z)))
	q = R + n<<(uint(z)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = F | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	goto f
l:
	p = y
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.G0 = f + 16
	goto d
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[137]))
	if U < V {
		goto o
	}
	goto e
p:
	if b == 0 {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	return
}
func Fn11153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, au, H, d, c, I, J, K, u, k, l, i, v, L, N, O int32
	var P, n, w, o, Q, R, S, x, T, U, V, av, e, W, y, p int32
	var X, j, z, q, Y, Z, aa, ab, ac, A, r, s, ad, ae, B, af int32
	var ag, ah, aw, f, ai, aj, ak, C, D, ax, b, ay, g, az, h int32
	var al, aA, aB, am, E, an, ao, aC, aD, ap, F, aq, t, ar, as, at int64
	G = 0
	au = m.G0
	H = 160
	d = au - H
	m.G0 = d
	base.MemoryFill(m, d, G, H)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(c) < uint32(l2) {
		goto b
	}
	if 41 <= uint32(c) {
		goto c
	}
	I = 2
	J = 0
	K = l1
	u = J
	k = J
d:
	l = K
	i = u
	v = d + u<<2
e:
	if l == l1+l2<<(uint(I)%32) {
		ai = k
		goto a
	}
	L = 4
	N = i + 1
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = l + L
	if O == 0 {
		l = P
		i = N
		v = v + L
		goto e
	}
	n = i
	w = l0
	o = v
	Q = c << (uint(I) % 32)
	al = 0
f:
	if 40 <= uint32(n) {
		goto g
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	am = al + aA + aB*base.I64_extend_i32_u(O)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(am)
	E = int64(uint64(am) >> 32)
	R = 4
	S = Q + -4
	if S != 0 {
		n = n + 1
		w = w + R
		o = o + R
		Q = S
		al = E
		goto f
	}
	if E == 0 {
		T = c
		goto h
	}
	x = i + c
	if 40 <= uint32(x) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+x<<2))) = base.I32_wrap_i64(E)
	T = c + 1
h:
	U = T + i
	if uint32(U) < uint32(k) {
		goto j
	}
	V = U
k:
	K = P
	u = N
	k = V
	goto d
l:
	az = m.G0
	h = az - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	at = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = at | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = at | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = m.G0
	g = ay - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	as = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = as | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = as | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 0
	C = 40
	D = 19630536
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if uint32(C) < uint32(c) {
		goto m
	}
	t = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ak) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aj = 160
	base.MemoryCopy(m, l0, d, aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ai
	m.G0 = d + aj
	return l0
b:
	W = 2
	y = G
	p = 0
	X = l0
o:
	j = y
	z = d + y<<2
	q = X
p:
	if q == l0+c<<(uint(W)%32) {
		ai = p
		goto a
	}
	Y = 4
	Z = j + 1
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = q + Y
	if aa == 0 {
		j = Z
		z = z + Y
		q = ab
		goto p
	}
	ac = l2 << (uint(W) % 32)
	A = l1
	r = j
	s = z
	ao = 0
q:
	if 40 <= uint32(r) {
		goto l
	}
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	ap = ao + aC + aD*base.I64_extend_i32_u(aa)
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(ap)
	F = int64(uint64(ap) >> 32)
	ad = 4
	ae = ac + -4
	if ae != 0 {
		ac = ae
		A = A + ad
		r = r + 1
		s = s + ad
		ao = F
		goto q
	}
	if F == 0 {
		af = l2
		goto r
	}
	B = j + l2
	if 40 <= uint32(B) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+B<<2))) = base.I32_wrap_i64(F)
	af = l2 + 1
r:
	ag = af + j
	if uint32(ag) < uint32(p) {
		goto t
	}
	ah = ag
u:
	y = Z
	p = ah
	X = ab
	goto o
v:
	av = m.G0
	e = av - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	an = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto v
j:
	V = k
	goto k
w:
	aw = m.G0
	f = aw - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	aq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aq | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19630536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto w
t:
	ah = p
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ar = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, T, U, aS, aT, c, V, j, W, aU, k, X, aV, l, Y int32
	var Z, aW, n, aa, aX, o, ab, aY, p, ac, aZ, ad, ae, af, q, r int32
	var a0, s, a1, ag, ah, a2, ai, t, aj, g, a3, ak, u, v, a4, a5 int32
	var a6, a7, a8, a9, al, w, am, ba, x, an, bb, y, ao, bc, z, ap int32
	var bd, aq, ar, as, A, B, be, C, bf, at, au, bg, av, D, aw, h int32
	var bh, ax, E, F, ay, G, az, bi, H, aA, bj, I, aB, bk, J, aC int32
	var bl, aD, aE, aF, K, L, bm, N, bn, aG, aH, bo, aI, O, aJ, i int32
	var bp, aK, P, Q, e, d, bq, aL, aM, br, f, bs, bt, bu, bv, aN int32
	var aO, aP, bw, bx, aQ, by, bz, bA, bB, bC, R, S int32
	var bD int64
	aR = m.G0
	b = aR - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 13:
		goto p
	case 34:
		goto q
	case 39:
		goto r
	default:
	}
	if l1 == 92 {
		goto s
	}
m:
	if uint32(l1+-32) < 95 {
		goto c
	}
	if l1&2097150 == 65438 {
		goto c
	}
	if uint32(l1) < 32 {
		goto a
	}
	if uint32(l1+-127) < 33 {
		goto a
	}
	if uint32(l1+-57344) < 6400 {
		goto a
	}
	if uint32(l1+-983040) < 65534 {
		goto a
	}
	if l1 == 32 {
		goto a
	}
	if uint32(l1+-1048576) < 65534 {
		goto a
	}
	if uint32(l1) < 133 {
		goto f
	}
	T = 0
	U = int32(uint32(l1) >> 8)
	switch U + -22 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		c = T
		goto d
	case 10:
		goto u
	case 26:
		goto v
	default:
	}
	if U != 0 {
		c = T
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1&255)+uint32(_consts[148]))))
	c = aS
d:
	if c&1 != 0 {
		goto a
	}
	if uint32(l1) < 768 {
		goto w
	}
	V = 0
	if uint32(l1) < 69291 {
		goto x
	}
	j = 16
y:
	W = j | 8
	aU = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[149])))
	if uint32(l1) < uint32(aU&2097151) {
		goto z
	}
	k = W
A:
	X = k | 4
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[149])))
	if uint32(l1) < uint32(aV&2097151) {
		goto B
	}
	l = X
C:
	Y = 2
	Z = l | Y
	aW = *(*int32)(unsafe.Add(a, uint32(Z<<(uint(Y)%32))+uint32(_consts[149])))
	if uint32(l1) < uint32(aW&2097151) {
		goto D
	}
	n = Z
E:
	aa = n + 1
	aX = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[149])))
	if uint32(l1) < uint32(aX&2097151) {
		goto F
	}
	o = aa
G:
	ab = o + 1
	aY = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[149])))
	if uint32(l1) < uint32(aY&2097151) {
		goto H
	}
	p = ab
I:
	ac = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(p<<(uint(ac)%32))+uint32(_consts[149])))
	ad = 11
	ae = aZ << (uint(ad) % 32)
	af = l1 << (uint(ad) % 32)
	q = base.B2i32(ae == af) + base.B2i32(uint32(ae) < uint32(af)) + p
	r = q << (uint(ac) % 32)
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	s = int32(uint32(a0) >> 21)
	if 31 < uint32(q) {
		ah = 779
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	ag = int32(uint32(a1) >> 21)
	if q == 0 {
		ai = V
		t = ag
		goto K
	}
	ah = ag
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	ai = a2 & 2097151
	t = ah
K:
	if t+(s^-1) == 0 {
		v = s
		goto g
	}
	aj = 0
	g = s
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
	ak = aj + a3
	if uint32(l1-ai) < uint32(ak) {
		v = g
		goto g
	}
	u = g + 1
	if t+-1 != u {
		aj = ak
		g = u
		goto L
	}
	v = u
g:
	if v&1 == 0 {
		goto h
	}
a:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aM)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aM)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>20))+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(br)
	f = 15
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&f)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8)&f)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>12)&f)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>16)&f)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bv)
	aN = b + 6
	aO = int32(uint32(base.I32_clz(l1|1)) >> 2)
	aP = aN + aO
	bw = 123
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bw)
	bx = 117
	*(*uint8)(unsafe.Add(a, uint32(aP+-1))) = uint8(bx)
	aQ = aO + -2
	by = 92
	*(*uint8)(unsafe.Add(a, uint32(aN+aQ))) = uint8(by)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+6))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	bz = 125
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1&f)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bA)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bB)
	R = 10
	S = aQ
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	m.G0 = b + 16
	return
b:
	R = 2
	S = 0
	goto i
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bC = 8796
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bC)
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = 129
	S = 128
	goto i
f:
	e = 1
	if uint32(l1) < 888 {
		d = e
		goto e
	}
	if uint32(l1) < 262142 {
		goto N
	}
	if l1 == 917505 {
		d = e
		goto e
	}
	if uint32(l1+-917536) < 96 {
		d = e
		goto e
	}
	if uint32(l1+-917760) < 240 {
		d = e
		goto e
	}
	if uint32(l1+-983040) < 65534 {
		d = e
		goto e
	}
	d = base.B2i32(uint32(l1+-1048576) < 65534)
e:
	aL = d
O:
	if aL != 0 {
		goto c
	}
	goto a
h:
	al = 0
	if uint32(l1) < 65024 {
		goto P
	}
	w = 6
Q:
	am = w + 3
	ba = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[154])))
	if uint32(l1) < uint32(ba&2097151) {
		goto R
	}
	x = am
S:
	an = x + 1
	bb = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[154])))
	if uint32(l1) < uint32(bb&2097151) {
		goto T
	}
	y = an
U:
	ao = y + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[154])))
	if uint32(l1) < uint32(bc&2097151) {
		goto V
	}
	z = ao
W:
	ap = 2
	bd = *(*int32)(unsafe.Add(a, uint32(z<<(uint(ap)%32))+uint32(_consts[154])))
	aq = 11
	ar = bd << (uint(aq) % 32)
	as = l1 << (uint(aq) % 32)
	A = base.B2i32(ar == as) + base.B2i32(uint32(ar) < uint32(as)) + z
	B = A << (uint(ap) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	C = int32(uint32(be) >> 21)
	if 10 < uint32(A) {
		au = 35
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	at = int32(uint32(bf) >> 21)
	if A == 0 {
		av = al
		D = at
		goto Y
	}
	au = at
X:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	av = bg & 2097151
	D = au
Y:
	if D+(C^-1) == 0 {
		F = C
		goto j
	}
	aw = 0
	h = C
Z:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	ax = aw + bh
	if uint32(l1-av) < uint32(ax) {
		F = h
		goto j
	}
	E = h + 1
	if D+-1 != E {
		aw = ax
		h = E
		goto Z
	}
	F = E
j:
	if F&1 != 0 {
		goto a
	}
	ay = 0
	if uint32(l1) < 69821 {
		goto aa
	}
	G = 5
ab:
	az = G + 3
	bi = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[158])))
	if uint32(l1) < uint32(bi&2097151) {
		goto ac
	}
	H = az
ad:
	aA = H + 1
	bj = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[158])))
	if uint32(l1) < uint32(bj&2097151) {
		goto ae
	}
	I = aA
af:
	aB = I + 1
	bk = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[158])))
	if uint32(l1) < uint32(bk&2097151) {
		goto ag
	}
	J = aB
ah:
	aC = 2
	bl = *(*int32)(unsafe.Add(a, uint32(J<<(uint(aC)%32))+uint32(_consts[158])))
	aD = 11
	aE = bl << (uint(aD) % 32)
	aF = l1 << (uint(aD) % 32)
	K = base.B2i32(aE == aF) + base.B2i32(uint32(aE) < uint32(aF)) + J
	L = K << (uint(aC) % 32)
	bm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	N = int32(uint32(bm) >> 21)
	if 9 < uint32(K) {
		aH = 43
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	aG = int32(uint32(bn) >> 21)
	if K == 0 {
		aI = ay
		O = aG
		goto aj
	}
	aH = aG
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	aI = bo & 2097151
	O = aH
aj:
	if O+(N^-1) == 0 {
		Q = N
		goto k
	}
	aJ = 0
	i = N
ak:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))))
	aK = aJ + bp
	if uint32(l1-aI) < uint32(aK) {
		Q = i
		goto k
	}
	P = i + 1
	if O+-1 != P {
		aJ = aK
		i = P
		goto ak
	}
	Q = P
k:
	if Q&1 != 0 {
		goto a
	}
	goto f
w:
	if uint32(l1) < 173 {
		goto f
	}
	goto h
q:
	if l3 != 0 {
		goto M
	}
	goto c
r:
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a9 = 10076
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a9)
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a8 = 12380
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a8)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a7 = 29276
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a7)
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a6 = 29788
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a6)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a5 = 28252
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a4 = 23644
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a4)
	goto b
u:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1&255)+uint32(_consts[148]))))
	c = int32(uint32(aT&2) >> 1)
	goto d
v:
	c = base.B2i32(l1 == 12288)
	goto d
t:
	c = base.B2i32(l1 == 5760)
	goto d
x:
	j = V
	goto y
z:
	k = j
	goto A
B:
	l = k
	goto C
D:
	n = l
	goto E
F:
	o = n
	goto G
H:
	p = o
	goto I
P:
	w = al
	goto Q
R:
	x = w
	goto S
T:
	y = x
	goto U
V:
	z = y
	goto W
aa:
	G = ay
	goto ab
ac:
	H = G
	goto ad
ae:
	I = H
	goto af
ag:
	J = I
	goto ah
N:
	bq = Fn11166(m, l1)
	a = m.M
	aL = bq ^ 1
	goto O
}
func Fn11230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, h, n, o, p, B, u, ah, ai, C, D, aj, ak, E, f int32
	var j, i, w, F, G, al, am, x, H, I, v, J, K, g, b, an int32
	var e, ao, L, ap, N, aq, ar, O, as, at, au, av, aw, q, ax, ay int32
	var P, Q, az, aA, R, aB, aC, S, T, c, aD, U, V, aE, aF, aG int32
	var aH, aI, aJ, aK, W, X, r, aL, s, aM, Y, aN, y, Z, aa, ab int32
	var ac, aO, aP, z, aQ, ad, ae, aR, A, aS, aT, af, k, aU, t, aV int32
	var aW, aX, ag, aY, aZ int32
	d = l1 + 88
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if uint32(l) < 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = n & 255
	if -1 < n {
		goto l
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 29 < uint32((n+62)&255) {
		goto m
	}
	B = base.I32_extend8_s(p)
	if -64 <= B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -2
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 2
	b = n&31<<6 | B&63
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if uint32(b) < uint32(an) {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if e == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	L = b + -65438
	if 1 < uint32(L) {
		goto o
	}
	if ao&1 != 0 {
		goto p
	}
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if ap != 0 {
		goto q
	}
	N = 65535
r:
	if uint32(b) <= uint32(N) {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(aq) <= uint32(b) {
		goto t
	}
	ar = Fn11209(m, e, b)
	a = m.M
	q = ar
e:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(q) < uint32(ay) {
		goto u
	}
	P = e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB == -1 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC != -1 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+145)))
	if S == 1 {
		goto k
	}
	switch S {
	default:
	case 1:
		goto x
	case 2:
		goto y
	}
i:
	return
y:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
x:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aD != 0 {
		goto z
	}
	U = 65535
A:
	if uint32(U) < uint32(b) {
		goto B
	}
	V = int32(uint32(b) >> 6)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(V) < uint32(aE) {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = aF + -1
f:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(aX) {
		goto D
	}
	ag = c
E:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	return
n:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto i
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		goto G
	}
	g = -1
a:
	if g == -1 {
		goto F
	}
	b = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 1
	b = o
	goto d
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 4294967279 < uint32(n) {
		goto H
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[163]))))
	if ah&ai|int32(uint32(u&192)>>6) != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -3
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 3
	b = p<<6&4032 | o<<12&61440 | u&63
	goto d
H:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	D = 192
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[163]))))
	if C&D<<2|(aj&ak|int32(uint32(u&D)>>6)) != 514 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l + -4
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h + 4
	E = 63
	b = u&E<<6 | C&E | (p<<12&258048 | o<<18&1835008)
	goto d
G:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if -1 < i {
		goto I
	}
	if f == 1 {
		goto J
	}
	if 204 < uint32((i+11)&255) {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	g = 65533
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	g = 65533
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	g = i & 255
	goto a
K:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	F = i + 32
	if uint32(F&255) <= 20 {
		goto M
	}
	x = 128
	H = 191
N:
	I = 255
	if uint32((H-x)&I) < uint32((w-x)&I) {
		goto L
	}
	v = j + 2
	if uint32(i) < 4294967264 {
		goto O
	}
	if f != 2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	g = 65533
	goto a
M:
	G = F & 255
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[164]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[165]))))
	x = al
	H = am
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -2
	g = i&31<<6 | w&63
	goto a
P:
	J = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -3
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 3
	if !(4294967280 <= uint32(i)) {
		K = 63
		g = w&K<<6 | i&15<<12 | J&K
		goto a
	}
R:
	g = 65533
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + -2
	goto R
p:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if L != 0 {
		goto S
	}
	R = 12441
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto h
t:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = aw + -2
	goto e
s:
	O = int32(uint32(b) >> 6)
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(O) < uint32(as) {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = at + -1
	goto e
q:
	N = 4095
	goto r
U:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+O<<1))))
	q = b&63 + av
	goto e
w:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto h
u:
	P = ax + q<<2
	goto v
S:
	R = 12442
	goto T
B:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aI) <= uint32(b) {
		goto V
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aJ != 0 {
		goto W
	}
	W = 1020
X:
	X = int32(uint32(b)>>14) + W
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(X) < uint32(r) {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aL + -1
b:
	t = k
	goto f
z:
	U = 4095
	goto A
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG+V<<1))))
	t = b&63 + aH
	goto f
V:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = aU + -2
	goto f
j:
	k = af + b&15
	goto b
Z:
	A = 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+z<<(uint(A)%32)))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+ae<<(uint(A)%32)))))
	af = aS<<(uint(ad<<(uint(A)%32)+2)%32)&196608 | aT
	goto j
aa:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aK) <= uint32(b) {
		goto aa
	}
	W = 64
	goto X
Y:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s+X<<1))))
	Y = int32(uint32(b)>>9)&31 + aM
	if !(uint32(Y) < uint32(r)) {
		aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
		k = aN + -1
		goto b
	}
	y = int32(uint32(b) >> 4)
	Z = y & 31
	aa = int32(*(*int16)(unsafe.Add(a, uint32(s+Y<<1))))
	ab = aa & 65535
	if aa < 0 {
		goto ab
	}
	ac = Z + ab
	if uint32(ac) < uint32(r) {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aO + -1
	goto b
ab:
	z = int32(uint32(Z)>>3) | y&24 + ab&32767
	if uint32(z) < uint32(r) {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aQ + -1
	goto b
ac:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(s+ac<<1))))
	af = aP
	goto j
ad:
	ad = y & 7
	ae = ad + z + 1
	if uint32(ae) < uint32(r) {
		goto Z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aR + -1
	goto b
D:
	ag = aW + t<<2
	goto E
}
func Fn12081(m *base.Module, l0 int32) {
	a := m.M
	var ay, n, b, az, aA, f, w, N, aB, O, x, P, aC, aD, aE, aF int32
	var Q, aG, aH, y, R, aI, aJ, aK, g, z, S, aL, T, A, U, aM int32
	var aN, aO, aP, aQ, B, V, W, X, aR, C, o, Y, D, p, r, k int32
	var aS, c, Z, aa, q, ab, ac, s, t, ad, ae, aT, aU, h, E, af int32
	var aV, ag, F, ah, aW, aX, aY, aZ, a0, u, ai, aj, a1, d, v, i int32
	var G, ak, al, a2, a3, a4, j, H, am, a5, an, I, ao, a6, a7, a8 int32
	var a9, ba, J, ap, aq, bb, bc, e, K, l, ar, as, L, at, au, bd int32
	var be int32
	var av, aw, ax int64
	ay = m.G0
	n = ay - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto b
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	w = 4
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = N << 1
	if uint32(w) < uint32(O) {
		goto i
	}
	x = w
j:
	P = 1
	Fn12063(m, f+w, N, aB, x, P, 2)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != P {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = n + 16
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != 0 {
		goto l
	}
	C = y
	o = b
m:
	if b == 1 {
		v = C
		i = o
		goto c
	}
	Y = 0
	D = C
	p = Y
	r = Y
n:
	k = o + p
	if uint32(p) < uint32(k) {
		goto o
	}
	aS = m.G0
	c = aS - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	av = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19779172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 65280
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aH)
	goto a
i:
	x = O
	goto j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	m.G0 = f + 16
	goto b
l:
	aI = R + -1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != aJ {
		B = y
		goto d
	}
	aK = m.G0
	g = aK - 16
	m.G0 = g
	z = 4
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = S << 1
	if uint32(z) < uint32(T) {
		goto p
	}
	A = z
q:
	U = 1
	Fn12063(m, g+z, S, aL, A, U, 2)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != U {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	W = b + V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	X = B + b<<(uint(V)%32)
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(aI)
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aR)
	C = B
	o = W
	goto m
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = aQ
	goto d
p:
	A = T
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	m.G0 = g + 16
	goto s
c:
	G = b + -1
	if uint32(i) <= uint32(G) {
		goto t
	}
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v+G<<(uint(ak)%32)+ak))))
	if al == 255 {
		K = v
		l = i
		goto e
	}
	a2 = al + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != a3 {
		J = v
		goto f
	}
	a4 = m.G0
	j = a4 - 16
	m.G0 = j
	H = 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = am << 1
	if uint32(H) < uint32(an) {
		goto u
	}
	I = H
v:
	ao = 1
	Fn12063(m, j+H, am, a5, I, ao, 2)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6 != ao {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v = u
	i = o + q
	goto c
y:
	a1 = m.G0
	d = a1 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19779188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8672(m, 19631636, 43, 20089196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8672(m, 19631636, 43, 20089212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Z = D + r
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	if aa == 255 {
		goto B
	}
	q = p + 1
	if uint32(k) <= uint32(q) {
		goto y
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	if ab == 0 {
		goto z
	}
	ac = 255
	s = (aa + 1) & ac
	t = (ab + -1) & ac
	if uint32(t) < uint32(s) {
		goto C
	}
	ad = t
D:
	if uint32(s) < uint32(t) {
		goto E
	}
	ae = t
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != aT {
		u = D
		goto g
	}
	aU = m.G0
	h = aU - 16
	m.G0 = h
	E = 4
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = af << 1
	if uint32(E) < uint32(ag) {
		goto G
	}
	F = E
H:
	ah = 1
	Fn12063(m, h+E, af, aV, F, ah, 2)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aW != ah {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto A
C:
	ad = s
	goto D
E:
	ae = s
	goto F
g:
	ai = u + o<<1 + r
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ae)
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + aj
	*(*uint8)(unsafe.Add(a, uint32(ai+aj))) = uint8(ad)
	if b+-1 == q {
		goto x
	}
	D = u
	p = q
	r = r + 2
	goto n
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = a0
	goto g
G:
	F = ag
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	m.G0 = h + 16
	goto J
e:
	if uint32(l) < uint32(b) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l == b {
		goto a
	}
	ar = l - b
	as = ar << 1
	if as == 0 {
		goto L
	}
	base.MemoryCopy(m, K, K+b<<1, as)
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto a
t:
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	ax = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ax | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	aq = J + i<<(uint(ap)%32)
	bb = 255
	*(*uint8)(unsafe.Add(a, uint32(aq)+1)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a2)
	K = J
	l = i + ap
	goto e
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = ba
	goto f
u:
	I = an
	goto v
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	m.G0 = j + 16
	goto M
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	L = n + 4
	at = 19778612
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd != 1 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+8))
	Fn8618(m, au, be, l, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8618(m, 0, au, l, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, j, f, I, V, J, av, aw, ax, W, ay, X, s, x, Y, Z int32
	var d, t, k, K, aa, y, az, n, aA, o, aB, L, ab, N, ac, aC int32
	var aD, aE, aF, ad, aG, p, q, ae, aH, r, z, A, aI, b, af, ag int32
	var e, B, g, u, ah, O, h, C, D, E, ai, aJ, aK, P, aL, Q int32
	var aj, ak, aM, F, R, al, aN, S, aO, T, aP, U, v, G, aQ, am int32
	var w, aR, aS, l int32
	var an, ao, ap, aq, H, ar, as, i, c, aT, at int64
	au = m.G0
	j = au - 32
	m.G0 = j
	if l2 != 0 {
		goto m
	}
	af = 0
	ag = 1
n:
	e = 0
	B = af
	g = ag
g:
	u = j + 12
	if e == 0 {
		goto h
	}
	ah = e + -7
	if uint32(e) < uint32(ah) {
		goto o
	}
	O = ah
p:
	h = 0
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	D = base.I32_extend8_s(C)
	if D < 0 {
		goto r
	}
	if ((g+3)&-4-g-h)&3 != 0 {
		goto s
	}
	if uint32(O) <= uint32(h) {
		v = h
		goto i
	}
	E = h
t:
	ai = g + E
	aJ = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if (aJ|aK)&-2139062144 != 0 {
		v = E
		goto i
	}
	P = E + 8
	if uint32(P) < uint32(O) {
		E = P
		goto t
	}
	v = P
i:
	if uint32(e) <= uint32(v) {
		w = v
		goto b
	}
	G = v
u:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+G))))
	if aQ < 0 {
		w = G
		goto b
	}
	am = G + 1
	if e != am {
		G = am
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
v:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aR == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = j + 32
	return
m:
	f = Fn12723(m, l2)
	a = m.M
	if f == 0 {
		goto x
	}
	if l2 == 0 {
		goto y
	}
	base.MemoryCopy(m, f, l1, l2)
y:
	I = 0
	V = 1
	if l2 == V {
		Y = I
		Z = I
		d = V
		goto z
	}
	J = 1
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if av != 29545 {
		goto A
	}
	s = 2
	x = J
d:
	if uint32(l2) <= uint32(s) {
		af = 2
		ag = f
		goto n
	}
	Y = s
	Z = x
	d = l2
z:
	t = Y
	k = I
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	switch K + -32 {
	case 0, 13:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto k
	default:
	}
	if K != 95 {
		goto k
	}
B:
	aa = t + 1
	if uint32(aa) < uint32(d) {
		t = aa
		goto j
	}
	N = k
C:
	ac = 1
	if Z&base.B2i32(N == ac) == 0 {
		q = N
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aC == 99 {
		goto D
	}
	e = ac
	B = d
	g = f
	goto g
x:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aw == 21321 {
		s = 2
		x = J
		goto d
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ax == 21353 {
		s = 2
		x = J
		goto d
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ay = base.B2i32(W == 29513)
	if W == 29513 {
		goto E
	}
	X = 0
F:
	s = X
	x = ay
	goto d
E:
	X = 2
	goto F
G:
	N = L
	goto C
k:
	y = base.I32_extend8_s(K)
	if uint32((y+-65)&255) < 26 {
		goto H
	}
	if y <= -1 {
		L = k
		goto I
	}
	if uint32(d) <= uint32(k) {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(y)
K:
	L = k + 1
I:
	ab = t + 1
	if uint32(ab) < uint32(d) {
		t = ab
		k = L
		goto j
	}
	goto G
L:
	aB = y | 32
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(aB)
	goto K
J:
	aA = m.G0
	o = aA - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	ao = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ao | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ao | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19831000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if uint32(k) < uint32(d) {
		goto L
	}
	az = m.G0
	n = az - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	an = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = an | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = an | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19831016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	z = 0
	A = 19830984
	aI = m.G0
	b = aI - 32
	m.G0 = b
	if uint32(d) < uint32(z) {
		goto N
	}
	if uint32(d) < uint32(q) {
		goto O
	}
	H = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(z) <= uint32(q) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ae = 1
	aH = m.G0
	r = aH - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ae
	aq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aq | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aq | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19830952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(d) < uint32(q) {
		goto M
	}
	e = q
	B = d
	g = f
	goto g
D:
	aD = 105
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aD)
	if d == 1 {
		goto Q
	}
	aE = 115
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aE)
	if !(uint32(d) <= 2) {
		aF = 99
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aF)
		q = 3
		goto l
	}
	ad = 2
	aG = m.G0
	p = aG - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ad
	ap = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ap | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ap | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19830968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	as = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ar = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 0
	goto p
b:
	if uint32(w) < uint32(e) {
		h = w
		goto q
	}
	goto h
s:
	w = h + 1
	goto b
r:
	i = 1103806595072
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))))
	switch aL + -2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		c = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto v
e:
	w = U + 1
	goto b
c:
	T = h + 2
	if uint32(e) <= uint32(T) {
		c = 0
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(g+T))))
	if aP <= -65 {
		U = T
		goto e
	}
	c = 2203318222848
	goto a
U:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	switch C + -240 {
	case 0:
		goto V
	default:
	case 4:
		goto W
	}
	if 2 < uint32((D+15)&255) {
		c = i
		goto a
	}
	if R < -64 {
		goto f
	}
	c = i
	goto a
X:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g+aj))))
	switch C + -224 {
	case 0:
		goto Y
	default:
	case 13:
		goto Z
	}
	if uint32((D+31)&255) < 12 {
		goto aa
	}
	if D&-2 != -18 {
		c = i
		goto a
	}
	if F < -64 {
		goto c
	}
	c = i
	goto a
ab:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	if -65 < aM {
		c = i
		goto a
	}
	U = Q
	goto e
T:
	ak = h + 1
	if uint32(ak) < uint32(e) {
		goto U
	}
	c = 0
	goto a
S:
	aj = h + 1
	if uint32(aj) < uint32(e) {
		goto X
	}
	c = 0
	goto a
R:
	Q = h + 1
	if uint32(Q) < uint32(e) {
		goto ab
	}
	c = 0
	goto a
Z:
	if -97 < F {
		c = i
		goto a
	}
	goto c
Y:
	if F&-32 == -96 {
		goto c
	}
	c = i
	goto a
aa:
	if F < -64 {
		goto c
	}
	c = i
	goto a
f:
	al = h + 2
	if uint32(al) < uint32(e) {
		goto ac
	}
	c = 0
	goto a
W:
	if -113 < R {
		c = i
		goto a
	}
	goto f
V:
	if uint32((R+112)&255) < 48 {
		goto f
	}
	c = i
	goto a
ac:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(g+al))))
	if !(aN <= -65) {
		c = 2203318222848
		goto a
	}
	S = h + 3
	if uint32(e) <= uint32(S) {
		c = 0
		goto a
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g+S))))
	if aO < -64 {
		U = S
		goto e
	}
	c = 3302829850624
	goto a
w:
	aT = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	aS = m.G0
	l = aS - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(l))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19830920
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j + 12
	at = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(at)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(at)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 19830936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, Y, u, v, w, x, Z, aa, ab, ac, ad, c, ae, y, af int32
	var ag, aZ, z, A, B, C, D, ah, ai, aj, ak, al, d, am, E, an int32
	var ao, a0, F, G, H, I, J, ap, aq, ar, as, at, e, au, K, av int32
	var aw, a1, L, N, O, P, Q, ax, ay, az, aA, aB, f, aC, g, h int32
	var a2, R, S, T, U, V, aD, aE, aF, aG, aH, W, aI, i, aJ, j int32
	var aK, k, aL, l, aM, n, o, p, aN, aO, aP, q, r, aQ, aR, X int32
	var aS, aT, aU, aV, s, t, aW, aX, a3, a4 int32
	var a5, a6 int64
	aY = m.G0
	b = aY - 16
	m.G0 = b
	Y = 3
	if uint32(l2) < uint32(Y) {
		goto g
	}
	u = Y
h:
	v = 0
	if u == v {
		c = v
		goto a
	}
	w = 19940313
	x = l1
	Z = u
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aa != ab {
		goto j
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		w = w + ac
		x = x + ac
		Z = ad
		goto i
	}
	c = v
a:
	if c != 0 {
		goto k
	}
	ae = 3 - l2
l:
	if 0 < ae {
		goto m
	}
	y = 6
n:
	af = y + 3
	ag = af << 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167])))
	if uint32(z) < uint32(l2) {
		goto o
	}
	A = l2
p:
	B = 0
	if A == B {
		d = B
		goto b
	}
	C = aZ
	D = l1
	ah = A
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ai != aj {
		goto r
	}
	ak = 1
	al = ah + -1
	if al != 0 {
		C = C + ak
		D = D + ak
		ah = al
		goto q
	}
	d = B
b:
	if d != 0 {
		goto s
	}
	am = z - l2
t:
	if 0 < am {
		goto u
	}
	E = af
v:
	an = E + 2
	ao = an << 4
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[167])))
	if uint32(F) < uint32(l2) {
		goto w
	}
	G = l2
x:
	H = 0
	if G == H {
		e = H
		goto c
	}
	I = a0
	J = l1
	ap = G
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aq != ar {
		goto z
	}
	as = 1
	at = ap + -1
	if at != 0 {
		I = I + as
		J = J + as
		ap = at
		goto y
	}
	e = H
c:
	if e != 0 {
		goto A
	}
	au = F - l2
B:
	if 0 < au {
		goto C
	}
	K = an
D:
	av = K + 1
	aw = av << 4
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[166])))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[167])))
	if uint32(L) < uint32(l2) {
		goto E
	}
	N = l2
F:
	O = 0
	if N == O {
		f = O
		goto d
	}
	P = a1
	Q = l1
	ax = N
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ay != az {
		goto H
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		P = P + aA
		Q = Q + aA
		ax = aB
		goto G
	}
	f = O
d:
	if f != 0 {
		goto I
	}
	aC = L - l2
J:
	if 0 < aC {
		goto K
	}
	g = av
L:
	h = g << 4
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	if uint32(R) < uint32(l2) {
		goto M
	}
	S = l2
N:
	T = 0
	if S == T {
		W = T
		goto e
	}
	U = a2
	V = l1
	aD = S
O:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE != aF {
		goto P
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		U = U + aG
		V = V + aG
		aD = aH
		goto O
	}
	W = T
e:
	if R != l2 {
		goto f
	}
	if W != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	aJ = i << 3
	j = Fn12723(m, aJ)
	a = m.M
	if j == 0 {
		goto Q
	}
	if int32(1)<<(uint(g)%32)&4369 != 0 {
		aS = 0
		goto R
	}
	aK = 0
	k = aK
	aL = aK
S:
	l = j + k
	aM = 4
	n = aI + k
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(n+aM)))
	if uint32(p) < uint32(o) {
		goto T
	}
	aN = p
U:
	*(*int32)(unsafe.Add(a, uint32(l+aM))) = aN
	if uint32(o) < uint32(p) {
		goto V
	}
	aO = p
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	aP = 12
	q = *(*int32)(unsafe.Add(a, uint32(n+8)))
	r = *(*int32)(unsafe.Add(a, uint32(n+aP)))
	if uint32(r) < uint32(q) {
		goto X
	}
	aQ = r
Y:
	*(*int32)(unsafe.Add(a, uint32(l+aP))) = aQ
	if uint32(q) < uint32(r) {
		goto Z
	}
	aR = r
aa:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aR
	X = aL + 2
	if i&-2 != X {
		k = k + 16
		aL = X
		goto S
	}
	if int32(1)<<(uint(g)%32)&3212 != 0 {
		goto ab
	}
	aS = X
R:
	aT = aS << 3
	aU = j + aT
	aV = aI + aT
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(t) < uint32(s) {
		goto ac
	}
	aW = t
ad:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aW
	if uint32(s) < uint32(t) {
		goto ae
	}
	aX = t
af:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aX
ab:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11583(m, b)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
ag:
	m.G0 = b + 16
	return
g:
	u = l2
	goto h
j:
	c = aa - ab
	goto a
k:
	ae = c
	goto l
m:
	y = 0
	goto n
o:
	A = z
	goto p
r:
	d = ai - aj
	goto b
s:
	am = d
	goto t
u:
	E = y
	goto v
w:
	G = F
	goto x
z:
	e = aq - ar
	goto c
A:
	au = e
	goto B
C:
	K = E
	goto D
E:
	N = L
	goto F
H:
	f = ay - az
	goto d
I:
	aC = f
	goto J
K:
	g = K
	goto L
M:
	S = R
	goto N
P:
	W = aE - aF
	goto e
Q:
	Fn8571(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a4)
	goto ag
T:
	aN = o
	goto U
V:
	aO = o
	goto W
X:
	aQ = q
	goto Y
Z:
	aR = q
	goto aa
ac:
	aW = s
	goto ad
ae:
	aX = s
	goto af
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, u, v, w, x, y, Z, aa, ab, ac, ad, c, ae, z, af int32
	var ag, aZ, A, B, C, D, E, ah, ai, aj, ak, al, d, am, F, an int32
	var ao, a0, G, H, I, J, K, ap, aq, ar, as, at, e, au, L, av int32
	var aw, a1, N, O, P, Q, R, ax, ay, az, aA, aB, f, aC, g, h int32
	var a2, S, T, U, V, W, aD, aE, aF, aG, aH, X, aI, i, aJ, j int32
	var aK, k, aL, l, aM, n, o, p, aN, aO, aP, q, r, aQ, aR, Y int32
	var aS, aT, aU, aV, s, t, aW, aX, a3, a4 int32
	var a5, a6 int64
	aY = m.G0
	b = aY - 16
	m.G0 = b
	u = 7
	if uint32(l2) < uint32(u) {
		goto g
	}
	v = u
h:
	w = 0
	if v == w {
		c = w
		goto a
	}
	x = 19949806
	y = l1
	Z = v
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aa != ab {
		goto j
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		x = x + ac
		y = y + ac
		Z = ad
		goto i
	}
	c = w
a:
	if c != 0 {
		goto k
	}
	ae = 7 - l2
l:
	if 0 < ae {
		goto m
	}
	z = u
n:
	af = z + 3
	ag = af << 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[171])))
	if uint32(A) < uint32(l2) {
		goto o
	}
	B = l2
p:
	C = 0
	if B == C {
		d = C
		goto b
	}
	D = aZ
	E = l1
	ah = B
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ai != aj {
		goto r
	}
	ak = 1
	al = ah + -1
	if al != 0 {
		D = D + ak
		E = E + ak
		ah = al
		goto q
	}
	d = C
b:
	if d != 0 {
		goto s
	}
	am = A - l2
t:
	if 0 < am {
		goto u
	}
	F = af
v:
	an = F + 2
	ao = an << 4
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[170])))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[171])))
	if uint32(G) < uint32(l2) {
		goto w
	}
	H = l2
x:
	I = 0
	if H == I {
		e = I
		goto c
	}
	J = a0
	K = l1
	ap = H
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aq != ar {
		goto z
	}
	as = 1
	at = ap + -1
	if at != 0 {
		J = J + as
		K = K + as
		ap = at
		goto y
	}
	e = I
c:
	if e != 0 {
		goto A
	}
	au = G - l2
B:
	if 0 < au {
		goto C
	}
	L = an
D:
	av = L + 1
	aw = av << 4
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[171])))
	if uint32(N) < uint32(l2) {
		goto E
	}
	O = l2
F:
	P = 0
	if O == P {
		f = P
		goto d
	}
	Q = a1
	R = l1
	ax = O
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ay != az {
		goto H
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		Q = Q + aA
		R = R + aA
		ax = aB
		goto G
	}
	f = P
d:
	if f != 0 {
		goto I
	}
	aC = N - l2
J:
	if 0 < aC {
		goto K
	}
	g = av
L:
	h = g << 4
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	if uint32(S) < uint32(l2) {
		goto M
	}
	T = l2
N:
	U = 0
	if T == U {
		X = U
		goto e
	}
	V = a2
	W = l1
	aD = T
O:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aE != aF {
		goto P
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		V = V + aG
		W = W + aG
		aD = aH
		goto O
	}
	X = U
e:
	if S != l2 {
		goto f
	}
	if X != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aJ = i << 3
	j = Fn12723(m, aJ)
	a = m.M
	if j == 0 {
		goto Q
	}
	if g&-5 == 1 {
		aS = 0
		goto R
	}
	aK = 0
	k = aK
	aL = aK
S:
	l = j + k
	aM = 4
	n = aI + k
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(n+aM)))
	if uint32(p) < uint32(o) {
		goto T
	}
	aN = p
U:
	*(*int32)(unsafe.Add(a, uint32(l+aM))) = aN
	if uint32(o) < uint32(p) {
		goto V
	}
	aO = p
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	aP = 12
	q = *(*int32)(unsafe.Add(a, uint32(n+8)))
	r = *(*int32)(unsafe.Add(a, uint32(n+aP)))
	if uint32(r) < uint32(q) {
		goto X
	}
	aQ = r
Y:
	*(*int32)(unsafe.Add(a, uint32(l+aP))) = aQ
	if uint32(q) < uint32(r) {
		goto Z
	}
	aR = r
aa:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aR
	Y = aL + 2
	if i&-2 != Y {
		k = k + 16
		aL = Y
		goto S
	}
	if int32(1)<<(uint(g)%32)&3721 != 0 {
		goto ab
	}
	aS = Y
R:
	aT = aS << 3
	aU = j + aT
	aV = aI + aT
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(t) < uint32(s) {
		goto ac
	}
	aW = t
ad:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aW
	if uint32(s) < uint32(t) {
		goto ae
	}
	aX = t
af:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aX
ab:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11583(m, b)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
ag:
	m.G0 = b + 16
	return
g:
	v = l2
	goto h
j:
	c = aa - ab
	goto a
k:
	ae = c
	goto l
m:
	z = 0
	goto n
o:
	B = A
	goto p
r:
	d = ai - aj
	goto b
s:
	am = d
	goto t
u:
	F = z
	goto v
w:
	H = G
	goto x
z:
	e = aq - ar
	goto c
A:
	au = e
	goto B
C:
	L = F
	goto D
E:
	O = N
	goto F
H:
	f = ay - az
	goto d
I:
	aC = f
	goto J
K:
	g = L
	goto L
M:
	T = S
	goto N
P:
	X = aE - aF
	goto e
Q:
	Fn8571(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a4)
	goto ag
T:
	aN = o
	goto U
V:
	aO = o
	goto W
X:
	aQ = q
	goto Y
Z:
	aR = q
	goto aa
ac:
	aW = s
	goto ad
ae:
	aX = s
	goto af
}
func Fn12132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, O, c, k, l, P, Q, R, S, T, U, V, W, n, X int32
	var Y, Z, aa, o, p, ab, ac, ad, ae, af, ag, ah, f, g, q, h int32
	var i, ai, aj, ak, d, al, aM, r, am, an, aN, ao, ap, s, aO, aq int32
	var aP, t, ar, as, at, au, av, aw, ax, u, v, ay, aQ, aR, aS, aT int32
	var aU, az, aA, aB, aC, aD, aE, w, x, aF, aG, aH, aI, aJ, aK, y int32
	var aL, z, A, B, C, D, E, F, G, H, I, J, K, L, N, b int32
	var aV int32
	j = 0
	if l1 != 0 {
		goto b
	}
	e = 0
	O = 1
	z = e
	A = O
	B = O
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = j
	L = j
	N = j
a:
	b = Fn12723(m, 52)
	a = m.M
	if b != 0 {
		goto c
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == 1 {
		z = Q
		A = P
		B = R
		C = S
		D = T
		E = U
		F = V
		G = W
		H = X
		I = k
		J = l
		K = n
		L = Y
		N = Z
		goto a
	}
	aa = 1
	o = l0 + 52
	p = Q
	ab = P
	ac = R
	ad = S
	ae = T
	af = U
	ag = V
	ah = W
	f = k
	g = l
	q = X
	h = Y
	i = Z
	ai = l1*28 + -28
	aj = l ^ aa
	ak = k ^ aa
d:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	al = 0
	if ac&1 == al {
		r = al
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	r = aM
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 1 {
		ao = am
		goto f
	}
	an = 0
	if am == an {
		s = an
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = base.B2i32(n != aN)
f:
	if ao != 0 {
		goto h
	}
	ap = q
i:
	s = ap
g:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aq = 0
	if ab&1 == aq {
		t = aq
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	t = aP
j:
	ar = p + aO
	if aj&1 == 0 {
		goto k
	}
	u = g
	v = i
	ay = 1
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ak&1 == 0 {
		goto m
	}
	w = f
	x = h
	aF = 1
n:
	aG = aQ | ad
	aH = aR | ae
	aI = aS & af
	aJ = aT & ag
	aK = aU | ah
	if uint32(ar) < uint32(p) {
		goto o
	}
	y = ar
p:
	aL = ai + -28
	if aL != 0 {
		o = o + 28
		p = y
		ab = t
		ac = r
		ad = aG
		ae = aH
		af = aI
		ag = aJ
		ah = aK
		f = w
		g = u
		q = s
		h = x
		i = v
		ai = aL
		aj = ay
		ak = aF
		goto d
	}
	z = y
	A = t
	B = r
	C = aG
	D = aH
	E = aI
	F = aJ
	G = aK
	H = s
	I = w
	J = u
	K = n
	L = x
	N = v
	goto a
h:
	ap = 0
	goto i
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = g & base.B2i32(uint32(i) <= uint32(as))
	if at != 0 {
		goto q
	}
	au = as
r:
	if at != 0 {
		goto s
	}
	av = 1
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		goto u
	}
	ax = 0
v:
	u = ax
	v = au
	ay = aw ^ 1
	goto l
q:
	au = i
	goto r
s:
	av = g
	goto t
u:
	ax = av
	goto v
m:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = f & base.B2i32(uint32(az) <= uint32(h))
	if aA != 0 {
		goto w
	}
	aB = az
x:
	if aA != 0 {
		goto y
	}
	aC = 1
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD != 0 {
		goto A
	}
	aE = 0
B:
	w = aE
	x = aB
	aF = aD ^ 1
	goto n
w:
	aB = h
	goto x
y:
	aC = f
	goto z
A:
	aE = aC
	goto B
o:
	y = -1
	goto p
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(A)
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	return b
}
func Fn12553(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if uint32(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(d) != 0 {
		goto c
	}
	if -1 < d {
		goto d
	}
	h = float64(3.141592653589793)
e:
	return h
b:
	if 1071644671 < uint32(e) {
		goto f
	}
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
d:
	h = float64(0)
	goto e
a:
	return o
f:
	if !(-1 < d) {
		i = float64(1)
		b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
		j = base.F64_sqrt(b)
		k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
		return base.F64_add(k, k)
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
	goto a
}
func Fn12569(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.M
	var f, c, a, u, v, k, l, N, O, P, w, x, y, Q, R, g float64
	var o, S, T, U, V, W, z, X, A, d, n, Y, Z, aa, B, C float64
	var D, ab, ac, h, p, ad, ae, af, ag, ah, E, ai, F, e float64
	var q, r, aj, G, s, t, ak, H int64
	var i, I, al, J, j, K, am, L int32
	_, _ = al, am
	f = base.F64_abs(l1)
	if !(1072955391 < uint32(l0)) {
		c = base.F64_add(f, float64(-1))
		return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if 1074191212 < uint32(l0) {
		goto c
	}
	u = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
d:
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & 9223372032559808512)
	l = base.F64_add(base.F64_mul(base.F64_sub(k, f), base.F64_add(f, k)), base.F64_div(v, base.F64_add(base.F64_mul(a, u), float64(1))))
	q = base.I64_reinterpret_f64(l)
	i = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if 63 <= uint32(i+-969) {
		goto e
	}
	I = i
f:
	al = 0
	P = *(*float64)(unsafe.Add(b, _consts[61]))
	w = *(*float64)(unsafe.Add(b, _consts[62]))
	x = base.F64_add(base.F64_mul(l, P), w)
	y = base.F64_sub(x, w)
	Q = *(*float64)(unsafe.Add(b, _consts[63]))
	R = *(*float64)(unsafe.Add(b, _consts[64]))
	g = base.F64_add(base.F64_mul(y, Q), base.F64_add(base.F64_mul(y, R), l))
	o = base.F64_mul(g, g)
	S = *(*float64)(unsafe.Add(b, _consts[65]))
	T = *(*float64)(unsafe.Add(b, _consts[66]))
	U = *(*float64)(unsafe.Add(b, _consts[67]))
	V = *(*float64)(unsafe.Add(b, _consts[68]))
	r = base.I64_reinterpret_f64(x)
	J = base.I32_wrap_i64(r) << 4 & 2032
	W = *(*float64)(unsafe.Add(b, uint32(J)+uint32(_consts[69])))
	z = base.F64_add(base.F64_mul(base.F64_mul(o, o), base.F64_add(base.F64_mul(g, S), T)), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(g, U), V)), base.F64_add(W, g)))
	aj = *(*int64)(unsafe.Add(b, uint32(J)+uint32(_consts[70])))
	G = aj + r<<45
	if I != 0 {
		goto g
	}
	X = Fn12575(m, z, G, r)
	b = m.M
	d = X
a:
	n = base.F64_sub(float64(-0.5625), base.F64_mul(k, k))
	s = base.I64_reinterpret_f64(n)
	j = base.I32_wrap_i64(int64(uint64(s)>>52)) & 2047
	if 63 <= uint32(j+-969) {
		goto h
	}
	K = j
i:
	am = 0
	aa = *(*float64)(unsafe.Add(b, _consts[61]))
	B = *(*float64)(unsafe.Add(b, _consts[62]))
	C = base.F64_add(base.F64_mul(n, aa), B)
	D = base.F64_sub(C, B)
	ab = *(*float64)(unsafe.Add(b, _consts[63]))
	ac = *(*float64)(unsafe.Add(b, _consts[64]))
	h = base.F64_add(base.F64_mul(D, ab), base.F64_add(base.F64_mul(D, ac), n))
	p = base.F64_mul(h, h)
	ad = *(*float64)(unsafe.Add(b, _consts[65]))
	ae = *(*float64)(unsafe.Add(b, _consts[66]))
	af = *(*float64)(unsafe.Add(b, _consts[67]))
	ag = *(*float64)(unsafe.Add(b, _consts[68]))
	t = base.I64_reinterpret_f64(C)
	L = base.I32_wrap_i64(t) << 4 & 2032
	ah = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[69])))
	E = base.F64_add(base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(h, ad), ae)), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(h, af), ag)), base.F64_add(ah, h)))
	ak = *(*int64)(unsafe.Add(b, uint32(L)+uint32(_consts[70])))
	H = ak + t<<45
	if K != 0 {
		goto j
	}
	ai = Fn12575(m, E, H, t)
	b = m.M
	e = ai
b:
	return base.F64_div(base.F64_mul(d, e), f)
c:
	u = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	goto d
e:
	if !(969 <= uint32(i)) {
		d = float64(1)
		goto a
	}
	if uint32(i) < 1033 {
		I = 0
		goto f
	}
	if q == -4503599627370496 {
		d = float64(0)
		goto a
	}
	if i == 2047 {
		d = base.F64_add(l, float64(1))
		goto a
	}
	if !(-1 < q) {
		N = Fn12572(m, 0)
		b = m.M
		d = N
		goto a
	}
	O = Fn12573(m, 0)
	b = m.M
	d = O
	goto a
g:
	A = base.F64_reinterpret_i64(G)
	d = base.F64_add(base.F64_mul(A, z), A)
	goto a
h:
	if !(969 <= uint32(j)) {
		e = float64(1)
		goto b
	}
	if uint32(j) < 1033 {
		K = 0
		goto i
	}
	if s == -4503599627370496 {
		e = float64(0)
		goto b
	}
	if j == 2047 {
		e = base.F64_add(n, float64(1))
		goto b
	}
	if !(-1 < s) {
		Y = Fn12572(m, 0)
		b = m.M
		e = Y
		goto b
	}
	Z = Fn12573(m, 0)
	b = m.M
	e = Z
	goto b
j:
	F = base.F64_reinterpret_i64(H)
	e = base.F64_add(base.F64_mul(F, E), F)
	goto b
}
