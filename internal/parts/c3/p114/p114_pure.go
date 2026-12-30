//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p113"
	"unsafe"
)

func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, h, aU, R, i, A, S, aV, aW, B, T, C, D, E, U int32
	var V, F, G, W, aX, X, Y, aY, aZ, H, Z, I, aa, a0, ab, a1 int32
	var a2, ac, a3, ad, a4, ae, j, a5, a6, af, a7, a8, a9, J, ag, ba int32
	var bb, ah, bc, bd, be, bf, ai, bg, bh, aj, ak, K, L, bi, al, am int32
	var N, c, d, bj, bk, bl, bm, an, O, ao, bn, k, bo, ap, bp, bq int32
	var P, aq, br, l, bs, ar, bt, as, e, bu, at, bv, n, au, av, aw int32
	var ax, o, ay, az, p, aA, aB, q, aC, aD, bw, r, aE, bx, aF, by int32
	var bz, s, bA, bB, bC, f, t, bD, bE, bF, u, aG, aH, v, aI, aJ int32
	var w, aK, aL, x, aM, aN, y, aO, aP, z, aQ, aR, aS, g int32
	var Q, bG, bH, bI int64
	_, _ = bC, bF
	aT = m.G0
	b = aT - 128
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	h = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	bG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, s+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aS = m.G1
	Fn359(m, aS+42880, 945, aS+2146)
	a = m.M
	g = 0
d:
	m.G0 = b + 128
	return g
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, t+102398, b+32)
	a = m.M
	goto b
w:
	f = c + 2
	goto a
x:
	f = c + 3
	goto a
e:
	bu = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < at {
		goto y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = at + 1
y:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bw = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		g = bw
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = m.G5
	if 1073741823 < aE {
		g = bx
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	by = m.G5
	if aF != 0 {
		g = by
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bz = m.G5
	g = bz
	goto d
o:
	if l2 != 1 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bn = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	if k < 1073741824 {
		goto A
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
r:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	P = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	br = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	if l < 1073741824 {
		goto C
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
s:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	e = as
	goto e
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if aW&4 == 0 {
		goto D
	}
	B = l2 << 2
	T = l1 + B
	C = b + 64 + B
	D = 0
E:
	E = D << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+E)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V == 0 {
		goto F
	}
	F = b + 96 + B
	G = C + 4
	W = V
G:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if aX == U {
		goto H
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if Y != 0 {
		F = F + X
		G = G + X
		W = Y
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aY = m.G1
	aZ = Fn492(m, U, b+64, C, b+124, aY+42897)
	a = m.M
	switch aZ + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto I
	}
t:
	ab = D + 1
	if ab != i {
		D = ab
		goto E
	}
J:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		j = ac
		goto K
	}
	a3 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ad {
		goto L
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad + 1
L:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	j = ae
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 != 0 {
		goto M
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
N:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
O:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba != 0 {
		goto Q
	}
	bb = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ah {
		goto R
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ah + 1
R:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
Q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be != 0 {
		goto S
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto T
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
T:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
S:
	if 0 < l2 {
		e = j
		goto e
	}
	aj = (1 - l2) & 3
	if aj == 0 {
		N = l2
		goto U
	}
	ak = aj
	K = l2
	L = b + 96 + l2<<2
V:
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if bi == 0 {
		f = K
		goto a
	}
	al = K + 1
	am = ak + -1
	if am != 0 {
		ak = am
		K = al
		L = L + 4
		goto V
	}
	N = al
U:
	if uint32(l2+2) < 3 {
		e = j
		goto e
	}
	c = N
	d = b + 96 + N<<2
W:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		f = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bk != 0 {
		goto X
	}
	f = c + 1
	goto a
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto p
D:
	a1 = m.G1
	a2 = Fn494(m, l3, b+64, b+96, l2, i, a1+42897, 1)
	a = m.M
	if a2 < 0 {
		goto b
	}
	goto J
I:
	I = *(*int32)(unsafe.Add(a, uint32(T+E)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a0<<2))) = I
	goto t
H:
	H = *(*int32)(unsafe.Add(a, uint32(T+E)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	goto t
X:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bm == 0 {
		goto x
	}
	an = c + 4
	if an != 1 {
		c = an
		d = d + 16
		goto W
	}
	e = j
	goto e
A:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if k == 1073741823 {
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = k + 2
	goto r
C:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if l == 1073741823 {
		goto s
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = l + 2
	goto s
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 66111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+102398, b)
	a = m.M
a:
	be = m.G1
	Fn1309(m, be+66075, 1013, be+1774)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn1309(m, a9+66075, B, a9+1774)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 1016
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn1309(m, aU+66075, 1015, aU+1774)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 1015
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 1016
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G25
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn1651(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn1520(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+66111)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 66111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 102944
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+102398, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[7])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 1016
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G25
	if X != bx {
		goto W
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 1016
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G22
	if X == bB {
		bC = m.G22
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[8])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn1518(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn1652(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G11
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn1633(m, b+64, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G25
	if ac != bW {
		goto ac
	}
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G22
	if ac == b0 {
		b1 = m.G22
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[8])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn1309(m, aT+66075, 1015, aT+1774)
	a = m.M
	goto s
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bw, b, c, bx, by, ag, bz, bA, bB, j, ah, bC, bD, bE, F, bF int32
	var bG, ai, aj, G, bH, ak, al, H, am, an, ao, bI, k, R, h, bJ int32
	var ap, bK, S, aq, T, ar, as, U, V, at, q, W, au, av, bL, bM int32
	var bN, r, aw, ax, ay, az, aA, aB, d, aC, aD, I, aE, aF, bO, bP int32
	var bQ, bR, e, aG, bS, bT, bU, aH, aI, bV, X, bW, w, aJ, aK, bX int32
	var bY, bZ, aL, l, J, aM, aN, aO, aP, aQ, aR, b0, Y, b1, x, aS int32
	var aT, b2, b3, b4, aU, f, b5, b6, Z, aa, aV, aW, aX, aY, aZ, y int32
	var s, a0, b7, a1, a2, a3, a4, a5, a6, b8, ab, b9, z, a7, a8, ca int32
	var cb, cc, a9, g, cd, ce, ac, ad, ba, bb, bc, bd, be, bf, A, t int32
	var cf, bg, bh, bi, bj, bk, bl, K, bm, bn, u, v, bo, B, C, D int32
	var E, L, N, O, P, bp, bq, n, o, p, br, bs, bt, bu, i, ae int32
	var cg, bv, Q, af int32
	_, _ = bE, bU
	bw = m.G0
	b = bw - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto G
	case 1:
		goto H
	default:
		af = 0
	}
n:
	m.G0 = b + 32
	return af
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1730(m, l0)
	a = m.M
	af = Q
	goto n
a:
	ae = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == ae {
		Q = ae
		goto c
	}
	bv = m.G1
	Fn1835(m)
	a = m.M
	Fn1708(m, bv+26275, i, bv+2326)
	a = m.M
	Q = ae
	goto c
d:
	if p == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if n == 0 {
		i = o
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		i = o
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
o:
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bp {
		n = L
		o = N
		p = P
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	if bq != 0 {
		n = L
		o = N
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = L
	o = N
	p = P
	goto d
e:
	if D == 0 {
		n = B
		o = C
		p = E
		goto d
	}
	L = B
	N = C
	O = D
	P = E
	goto o
p:
	B = 0
	C = 240
	D = d
	E = e
	goto e
b:
	bo = 0
	B = bo
	C = u
	D = v
	E = bo
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	if I == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&16 == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if e != 0 {
		goto I
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG + 33918
	bS = m.G18
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aG+55644, b+16)
	a = m.M
	u = 240
	v = d
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		Q = ay
		goto c
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	Q = aA
	goto c
t:
	au = m.T0[W].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if au != 0 {
		aB = at
		d = q
		aC = au
		aD = W
		goto q
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		r = q
		goto f
	}
	bL = m.G30
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = Fn1741(m, av, bM)
	a = m.M
	if bN != 0 {
		goto J
	}
	u = 241
	v = q
	goto b
i:
	bJ = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R != bJ {
		goto K
	}
	if ap <= k {
		r = h
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bK+k<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if aq < 1073741824 {
		as = aq
		U = S
		goto u
	}
	V = S
v:
	aB = k + 1
	d = h
	aC = V
	aD = 0
	goto q
H:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	if l2 != 0 {
		goto L
	}
	B = am
	C = 240
	D = H
	E = 0
	goto e
G:
	by = m.G5
	if l2 == by {
		goto M
	}
	ag = 240
	if l2 == 0 {
		i = ag
		goto a
	}
	bz = m.G1
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+26685)
	a = m.M
	i = ag
	goto a
M:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ah + 95682
		bC = m.G43
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, ah+7274, b)
		a = m.M
		i = 241
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = m.G12
	if F == bF {
		goto N
	}
	bG = m.G29
	if F != bG {
		goto O
	}
N:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		k = ai
		R = F
		h = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	k = ai
	R = F
	h = j
	goto i
O:
	G = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if G == 0 {
		i = 241
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if ak != 0 {
		at = -1
		q = G
		W = ak
		goto t
	}
	al = 0
	L = al
	N = 241
	O = G
	P = al
	goto o
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ao != 0 {
		at = an
		q = H
		W = ao
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = an
	R = bI
	h = H
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
	V = U
	goto v
K:
	if ap <= k {
		r = h
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		V = T
		goto v
	}
	as = ar
	U = T
	goto u
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	r = q
	goto f
j:
	u = 240
	v = d
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = bl
	goto n
r:
	a6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ab, b9)
	a = m.M
	if z == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		g = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	g = z
x:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ce = m.G28
	if cd == ce {
		goto Q
	}
	be = b + 28
	bf = -2147483647
	A = g
	t = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cf
	bg = Fn1714(m, A, be, bf)
	a = m.M
	if t == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if bg == 0 {
		goto j
	}
	bl = bg
	goto w
I:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
S:
	aI = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[9])))
	X = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[11])))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bV, X, bW)
	a = m.M
	if w == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		l = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	l = w
z:
	J = 240
	aM = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if aM == -1 {
		B = l
		C = J
		D = d
		E = e
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aM == 0 {
		goto r
	}
	aR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Y, b1)
	a = m.M
	if x == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		f = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	f = x
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G28
	if b5 == b6 {
		goto V
	}
	aZ = b + 28
	y = f
	s = 0
	a0 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	a1 = Fn1714(m, y, aZ, a0)
	a = m.M
	if s == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if a1 == 0 {
		u = J
		v = d
		goto b
	}
	bl = a1
	goto w
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto X
	}
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aK, bY)
	a = m.M
	if bZ == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aL = Fn1720(m, X)
	a = m.M
	if aL == 0 {
		goto p
	}
	l = aL
	goto z
U:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto Y
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aT, b3)
	a = m.M
	if b4 == 0 {
		u = J
		v = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aU = Fn1720(m, Y)
	a = m.M
	if aU == 0 {
		u = J
		v = d
		goto b
	}
	f = aU
	goto C
V:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aV + 1
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aZ = b + 24
	y = Z
	s = aa
	a0 = 2
	goto W
P:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto ab
	}
	ca = m.G17
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, a8, cb)
	a = m.M
	if cc == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	a9 = Fn1720(m, ab)
	a = m.M
	if a9 == 0 {
		goto j
	}
	g = a9
	goto x
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	be = b + 24
	bf = 2
	A = ac
	t = ad
	goto R
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78636, 60, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78636, 61, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78421, 67, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78421, 68, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78368, 74, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78368, 75, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78689, 81, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78689, 82, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78582, 88, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78582, 89, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78528, 95, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78528, 96, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aZ, b, N, O, i, P, a0, A, B, Q, C, R, S, T, a1 int32
	var a2, U, D, E, V, a3, W, X, F, l, n, a4, a5, a6, a7, Y int32
	var G, Z, H, aa, s, a8, a9, ba, j, bb, bc, bd, I, ab, J, ac int32
	var ad, t, K, be, bf, bg, ae, af, bh, bi, g, ag, ah, bj, ai, bk int32
	var aj, bl, bm, e, ak, al, k, am, d, an, ao, c, ap, bn, bo, bp int32
	var aq, bq, br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, at, u, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, f, h, aF, aG, v, aH int32
	var aI, aJ, aK, aL, bA, o, p, aM, aN, w, aO, aP, aQ, aR, q, x int32
	var bB, bC, bD, y, aS, aT, z, aU, aV, aW, aX, aY, r int32
	var bE int64
	_, _ = ba, bD
	L = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = 2
	if N < l2 {
		goto y
	}
	O = N
z:
	i = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if i == 0 {
		r = L
		goto c
	}
	P = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
A:
	S = 2
	if l2 < S {
		goto E
	}
	T = S
F:
	a1 = m.G1
	a2 = Fn2680(m, l3, l1+l2<<2, b+64, b+56, T, A, a1+78734)
	a = m.M
	if a2 < 0 {
		goto l
	}
	if 1 < l2 {
		goto d
	}
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto G
	}
	D = b + 56 + l2<<2
	E = l2
	V = U
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a3 == 0 {
		q = E
		goto e
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		D = D + 4
		E = W
		V = X
		goto H
	}
	F = W
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	l = b + 56 + F<<2
	n = F
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		q = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto J
	}
	q = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aY = m.G1
	Fn2639(m, aY+78474, 102, aY+1655)
	a = m.M
	r = L
c:
	m.G0 = b + 80
	return r
y:
	O = l2
	goto z
K:
	q = n + 2
	goto e
L:
	q = n + 3
	goto e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto M
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+42410)
	a = m.M
b:
	aL = m.G1
	Fn2639(m, aL+78474, 103, aL+1655)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bA
	p = 0
n:
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aQ {
		r = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = p
	goto c
k:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto d
E:
	T = l2
	goto F
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto L
	}
	Y = n + 4
	if Y != 2 {
		l = l + 16
		n = Y
		goto I
	}
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+102398, b)
	a = m.M
	goto f
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	if K != be {
		goto R
	}
	ae = 24
S:
	af = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	if af == 0 {
		goto o
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ac, -2147483646, 0)
	a = m.M
	g = bh
T:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if g == 0 {
		goto b
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto U
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	e = bl
V:
	if e != 0 {
		goto W
	}
	f = g
	h = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto j
	}
	v = h
X:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if e == 0 {
		goto b
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
o:
	bi = m.Env.PyObject_VectorcallDict(m, t, ac, int32(-2147483646), int32(0))
	a = m.M
	g = bi
	goto T
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ae = bg
	goto S
U:
	bm = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	e = bm
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto Y
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		f = k
		h = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = d
		goto X
	}
	ap = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27])))
	bp = m.Env.PyDict_SetItem(m, c, bn, bo)
	a = m.M
	if bp < 0 {
		f = c
		h = d
		goto a
	}
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	bs = m.Env.PyDict_SetItem(m, c, bq, br)
	a = m.M
	if bs < 0 {
		f = c
		h = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ar == 0 {
		goto aa
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		f = c
		h = d
		goto a
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		u = as
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		f = c
		h = d
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	f = c
	h = d
	goto a
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		o = I
		p = aC
		goto n
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	o = I
	p = aE
	goto n
aa:
	at = m.Env.PyObject_Call(m, e, d, c)
	a = m.M
	if at == 0 {
		f = c
		h = d
		goto a
	}
	u = at
	goto t
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, b, V, k, B, W, C, X, a2, a3, D, Y, E, F, G int32
	var H, Z, I, aa, J, a4, ab, ac, ad, K, ae, a5, L, af, ag, a6 int32
	var ah, a7, l, ai, n, aj, N, O, ak, a8, al, am, P, e, f, a9 int32
	var ba, bb, bc, an, Q, ao, R, ap, bd, o, aq, h, d, be, bf, bg int32
	var p, bh, bi, bj, q, ar, bk, as, at, r, S, bl, bm, bn, au, av int32
	var bo, bp, c, aw, ax, ay, az, bq, br, s, aA, T, aB, aC, aD, aE int32
	var aF, bs, aG, bt, aH, bu, bv, aI, aJ, aK, aL, t, aM, g, u, aN int32
	var aO, v, aP, aQ, w, aR, aS, i, x, bw, bx, by, aT, bz, bA, bB int32
	var y, aU, aV, z, aW, aX, A, aY, aZ, a0, j int32
	var bC, bD int64
	_, _, _ = bj, by, bB
	U = 0
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	V = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == U {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, p+102398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a0 = m.G1
	Fn3083(m, a0+74331, 10, a0+1343)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT + 78734
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, aT+102900, b+64)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, x+102398, b+32)
	a = m.M
	goto a
v:
	i = e + 2
	goto b
w:
	i = e + 3
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		j = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		j = g
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = g
	goto d
e:
	aM = m.G1
	Fn3083(m, aM+74331, t, aM+1343)
	a = m.M
	g = 0
	goto i
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	as = b + 84
	at = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	if S != bl {
		goto z
	}
	au = 24
A:
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == 0 {
		goto p
	}
	bo = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, as, -2147483646, 0)
	a = m.M
	c = bo
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ay = 11
	if c == 0 {
		t = ay
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	T = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aC = T
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB
D:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if s == 0 {
		t = ay
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bs = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if aH == 0 {
		goto E
	}
	bu = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, q, aG, h)
	a = m.M
	aI = bu
F:
	if 0 <= aI {
		goto G
	}
	t = 12
	goto e
H:
	if ad != -1 {
		goto u
	}
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+42410)
	a = m.M
	t = 11
	goto e
m:
	if l2 != 2 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bd = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	h = o
	goto f
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&4 == 0 {
		goto L
	}
	D = l2 << 2
	Y = l1 + D
	E = b + 80 + D
	F = 0
M:
	G = F << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+G)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		goto N
	}
	I = E + 4
	aa = Z
	J = b + 96 + D
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a4 == H {
		goto P
	}
	ab = 4
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if ac != 0 {
		I = I + ab
		aa = ac
		J = J + ab
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ad = Fn3123(m, H, b+80, E, b+108)
	a = m.M
	if ad != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(Y+G)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+a5<<2))) = K
R:
	ag = F + 1
	if ag != k {
		F = ag
		goto M
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		n = ah
		goto T
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	n = l
T:
	if 1 < l2 {
		h = n
		goto f
	}
	aj = (2 - l2) & 3
	if aj == 0 {
		P = l2
		goto V
	}
	N = l2
	O = b + 96 + l2<<2
	ak = aj
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a8 == 0 {
		i = N
		goto b
	}
	al = N + 1
	am = ak + -1
	if am != 0 {
		N = al
		O = O + 4
		ak = am
		goto W
	}
	P = al
V:
	if uint32(l2+1) < 3 {
		h = n
		goto f
	}
	e = P
	f = b + 96 + P<<2
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 == 0 {
		i = e
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ba != 0 {
		goto Y
	}
	i = e + 1
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto o
L:
	a6 = Fn3124(m, l3, b+80, b+96, l2, k)
	a = m.M
	if a6 < 0 {
		goto a
	}
	goto S
P:
	L = *(*int32)(unsafe.Add(a, uint32(Y+G)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	goto R
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bb == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bc == 0 {
		goto w
	}
	an = e + 4
	if an != 2 {
		e = an
		f = f + 16
		goto X
	}
	h = n
	goto f
p:
	bp = m.Env.PyObject_VectorcallDict(m, r, as, int32(-2147483646), int32(0))
	a = m.M
	c = bp
	goto B
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)+28))
	au = bn
	goto A
E:
	bv = m.Env.PyObject_SetAttr(m, q, aG, h)
	a = m.M
	aI = bv
	goto F
G:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		g = aJ
		goto i
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	g = aL
	goto i
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, y, a0, z, A, L, B, N, C, O, D, P, a1, a2, Q int32
	var a3, R, a4, S, l, a5, a6, T, a7, a8, a9, E, ba, U, F, V int32
	var W, n, X, Y, G, H, Z, I, aa, bb, ab, bc, ac, J, bd, ad int32
	var be, bf, j, bg, ae, af, bh, bi, bj, g, bk, ag, e, f, bl, ah int32
	var bm, bn, c, o, bo, bp, ai, p, aj, bq, br, bs, ak, q, al, am int32
	var bt, an, ao, ap, aq, bu, ar, bv, as, bw, bx, d, at, au, av, by int32
	var bz, r, aw, K, ax, ay, az, aA, aB, aC, aD, aE, h, aF, i, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO, t, bA, bB, bC, u, aP, aQ int32
	var v, aR, aS, w, aT, aU, x, aV, aW, aX, k int32
	var aY, bD, bE int64
	_, _, _ = bg, bj, bC
	aZ = m.G0
	b = aZ - 112
	m.G0 = b
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4884
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ae = j + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto E
	}
	af = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, j+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aX = m.G1
	Fn3449(m, aX+4847, 329, aX+2393)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, t+102398, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[38])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	o = 335
	if c == 0 {
		h = o
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G12
	if bo != bp {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai <= p {
		goto r
	}
	if p <= ai>>1 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bq+p<<2))) = e
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto K
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = bw
L:
	at = 336
	if d == 0 {
		h = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
M:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto j
	}
	K = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ay = K
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax
N:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if r == 0 {
		h = at
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		i = aC
		goto u
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	i = aE
u:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = i
	goto d
l:
	U = 1
	switch l2 + -2 {
	case 0:
		Y = U
		G = 0
		goto x
	case 1:
		W = U
		goto y
	case 2:
		goto O
	default:
		goto B
	}
m:
	a1 = m.G1
	a2 = Fn3504(m, l3, l1+l2<<2, b+64, b+96, l2, z, a1+4884)
	a = m.M
	if a2 < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		l = Q
		goto P
	}
	a3 = m.G23
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < R {
		goto Q
	}
	a4 = m.G23
	*(*int32)(unsafe.Add(a, uint32(a4))) = R + 1
Q:
	S = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	l = S
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 != 0 {
		goto R
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto S
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
S:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
R:
	if 1 < uint32(l2) {
		g = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aO = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		g = l
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if ba == 0 {
		aO = E
		goto q
	}
	g = l
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto n
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto o
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto p
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto Z
	}
	bb = m.G23
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto aa
	}
	bc = m.G23
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
aa:
	ac = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	J = ac
Z:
	if Y == 0 {
		g = J
		goto b
	}
	bd = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ad {
		goto ab
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ad + 1
ab:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	g = J
	goto b
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	Y = W
	G = n
	goto x
O:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	W = 0
	goto y
C:
	ae = j + 5666
	goto D
E:
	af = 2
	goto F
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
a:
	aF = m.G1
	Fn3449(m, aF+4847, h, aF+2393)
	a = m.M
	i = 0
	goto u
z:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		h = o
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = o
	goto a
r:
	bt = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= bt {
		goto e
	}
	goto z
I:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), ak)
	a = m.M
	if q == ak {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
K:
	bx = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = bx
	goto L
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aW, b, aX, E, F, S, aY, aZ, j, x, a0, a1, a2, y, T int32
	var c, a3, g, a4, z, a5, a6, a7, U, V, W, a8, G, a9, X, h int32
	var ba, bb, bc, bd, be, A, Y, Z, bf, o, H, aa, I, ab, ac, ad int32
	var ae, p, af, J, K, L, bg, bh, N, ag, bi, bj, q, bk, bl, r int32
	var ah, B, ai, aj, bm, O, bn, s, ak, al, bo, bp, bq, am, e, br int32
	var an, bs, ao, bt, bu, i, C, ap, bv, bw, P, Q, aq, ar, as, at int32
	var k, t, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bx, by, aF int32
	var bz, bA, f, aG, aH, bB, aI, u, l, aJ, aK, aL, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, aM, aN, aO, aP, aQ, aR, aS, d, aT, v, D, aU int32
	var aV, w int32
	var bK int64
	var n float64
	_, _, _ = a2, a7, bG
	R = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aX = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	if l3 == R {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 3907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 102944
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, z+102398, b+16)
	a = m.M
c:
	aD = m.G1
	Fn4061(m, aD+3899, 25, aD+1025)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		w = v
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		w = v
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		w = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = v
	goto f
a:
	aT = m.G1
	Fn4061(m, aT+3899, d, aT+1025)
	a = m.M
	v = 0
	goto n
o:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aR
	goto a
b:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	aF = 28
	bz = m.G35
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = Fn4059(m, bA, b+76, -2147483647)
	a = m.M
	if f == aE {
		d = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH&1073741824 == 0 {
		goto B
	}
	m.Env.PyErr_SetObject(m, aG, f)
	a = m.M
d:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		d = aF
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = 28
	if aP != 0 {
		d = aQ
		goto a
	}
	aR = aQ
	aS = f
	goto o
e:
	aj = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bm, O, bn)
	a = m.M
	if s == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	e = s
p:
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ao == 0 {
		goto D
	}
	bt = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	i = bt
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto F
	}
	if 1073741823 < C {
		goto q
	}
	ap = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = m.G28
	if bv == bw {
		goto G
	}
	k = 0
	t = i
	au = b + 76
	av = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aw = Fn4059(m, t, au, av)
	a = m.M
	if k == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aw != 0 {
		v = aw
		goto n
	}
	d = 29
	goto a
s:
	if ai != 0 {
		goto b
	}
	goto e
g:
	ai = base.B2i32(B < 1)
	goto s
j:
	if r == 0 {
		goto b
	}
	if o&2 != 0 {
		goto I
	}
	ah = r
J:
	B = ah
	goto g
K:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = bk - bl
	goto j
h:
	if 0 <= q {
		ai = q
		goto s
	}
	d = 27
	goto a
t:
	bi = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	bj = Fn4102(m, bi)
	a = m.M
	q = bj
	goto h
L:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G22
	if W != a8 {
		goto M
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_le(n, base.F64_convert_i32_s(a9*(1-G&3))) != 0 {
		goto b
	}
	goto e
O:
	if j == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
k:
	a3 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	a4 = m.G5
	if g == a4 {
		goto t
	}
	if c != g {
		goto L
	}
	goto b
l:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	c = y
	goto k
m:
	aY = m.G1
	aZ = Fn4101(m, l3, l1+l2<<2, b+72, b+68, l2, E, aY+3907)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ < 0 {
		goto O
	}
	if l2 != 0 {
		c = j
		goto k
	}
	if j != 0 {
		c = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 3907
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 102944
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+102398, b+48)
	a = m.M
	goto c
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto m
M:
	bf = m.G25
	if W != bf {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto R
	}
	p = int32(uint32(o) >> 3)
S:
	if p == 0 {
		goto b
	}
	if p == 1 {
		goto K
	}
	af = p<<2 + 8
	J = g + af
	K = c + af
	L = p
T:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	N = bg - bh
	if uint32(L) < 2 {
		r = N
		goto j
	}
	ag = -4
	if N == 0 {
		J = J + ag
		K = K + ag
		L = L + -1
		goto T
	}
	r = N
	goto j
N:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto U
	}
	if base.F64_le(n, float64(0)) != 0 {
		goto b
	}
	goto e
U:
	X = G & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(X) {
		goto e
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
W:
	h = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	if h != 0 {
		goto X
	}
	d = 27
	goto a
V:
	if X == 0 {
		goto b
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto W
X:
	ba = m.G23
	if h == ba {
		goto u
	}
	bb = m.G24
	if h == bb {
		goto u
	}
	bc = m.G5
	if h != bc {
		goto Y
	}
u:
	bd = m.G23
	A = base.B2i32(h == bd)
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		q = A
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = A
	goto h
Y:
	be = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	A = be
	goto Z
R:
	aa = 3
	I = o & aa
	ab = H & aa
	if !(uint32(I) <= uint32(ab)) {
		B = -1
		goto g
	}
	if !(uint32(ab) <= uint32(I)) {
		B = 1
		goto g
	}
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(H)>>(uint(ac)%32))) * (1 - I)
	if ae != 0 {
		B = ae
		goto g
	}
	p = ad
	goto S
I:
	ah = 0 - r
	goto J
C:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, al, bp)
	a = m.M
	if bq != 0 {
		goto aa
	}
	d = 29
	goto a
v:
	am = Fn4063(m, O)
	a = m.M
	if am != 0 {
		e = am
		goto p
	}
	d = 29
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
D:
	bu = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	i = bu
	goto E
F:
	if C <= 1073741823 {
		goto ab
	}
	d = 29
	goto a
G:
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	k = Q
	t = P
	au = b + 72
	av = 2
	goto H
ab:
	aB = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	aC = 29
	if aB != 0 {
		d = aC
		goto a
	}
	aR = aC
	aS = e
	goto o
B:
	if -1 < aH {
		goto x
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bB&64 == 0 {
		goto x
	}
	aI = 0
	u = m.Env.PyTuple_New(m, aI)
	a = m.M
	if u == aI {
		goto d
	}
	l = m.Env.PyObject_Call(m, f, u, int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if l == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if bC&64 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, bD+94311, b)
	a = m.M
af:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
ae:
	m.Env.PyErr_SetObject(m, f, l)
	a = m.M
	goto af
x:
	bH = m.G1
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+37251)
	a = m.M
	goto d
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, aY, b, aZ, J, K, aa, a0, a1, p, v, a2, a3, a4, w, ab int32
	var g, a5, ac, a6, ad, a7, x, a8, a9, ba, ae, af, bb, r, i, ag int32
	var ah, bc, bd, y, be, z, bf, bg, L, N, bh, bi, e, O, P, bj int32
	var ai, aj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, A, ak, bv int32
	var Q, B, al, c, bw, am, bx, an, by, bz, f, R, bA, ao, ap, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, C, bM, D, S, aq, d int32
	var ar, as, at, s, bN, bO, au, av, aw, ax, ay, az, aA, T, bP, h int32
	var q, aB, aC, bQ, E, F, U, n, V, aD, bR, aE, aF, W, bS, t int32
	var X, aG, bT, aH, aI, bU, aJ, G, H, Y, aK, bV, aL, aM, bW, aN int32
	var bX, bY, bZ, aO, aP, j, k, l, aQ, aR, aS, aT, aU, o, I, aV int32
	var aW, aX, u int32
	var b0 int64
	_, _ = a4, ba
	Z = 0
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	aZ = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == Z {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 102944
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, x+102398, b)
	a = m.M
b:
	aX = m.G1
	Fn5247(m, aX+127, 41, aX+1550)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
o:
	i = 0
	if r == i {
		j = i
		k = i
		l = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bc = m.G5
	bd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[50])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if r != bc {
		goto y
	}
	if z == 0 {
		goto z
	}
	bf = m.T0[z].(func(*base.Module, int32, int32) int32)(m, g, y)
	a = m.M
	L = bf
A:
	N = 0
	if L == N {
		j = N
		k = N
		l = i
		goto a
	}
	o = L
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		u = o
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		u = o
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		u = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = o
	goto c
B:
	bb = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	r = bb
	goto o
C:
	if p == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
g:
	a5 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ad == 0 {
		goto B
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	r = a7
	goto o
m:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	g = w
	goto g
n:
	a0 = m.G1
	a1 = Fn5387(m, l3, l1+l2<<2, b+64, b+76, l2, J, a0+155)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 < 0 {
		goto C
	}
	if l2 != 0 {
		g = p
		goto g
	}
	if p != 0 {
		g = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 102944
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+102398, b+32)
	a = m.M
	goto b
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto n
e:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		o = h
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = h
	goto d
a:
	Fn5225(m, l)
	a = m.M
	Fn5225(m, k)
	a = m.M
	Fn5225(m, j)
	a = m.M
	aQ = m.G1
	Fn5247(m, aQ+127, 43, aQ+1550)
	a = m.M
	o = 0
	goto d
y:
	if z == 0 {
		goto F
	}
	bh = m.T0[z].(func(*base.Module, int32, int32) int32)(m, g, y)
	a = m.M
	e = bh
G:
	O = 0
	if e == O {
		j = O
		k = O
		l = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = m.G11
	if P != bj {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto I
	}
	c = e
h:
	bw = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[49])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if an == 0 {
		goto J
	}
	by = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	f = by
K:
	if f != 0 {
		goto L
	}
	j = 0
	k = c
	l = i
	goto a
z:
	bg = m.Env.PyObject_GetAttr(m, g, y)
	a = m.M
	L = bg
	goto A
F:
	bi = m.Env.PyObject_GetAttr(m, g, y)
	a = m.M
	e = bi
	goto G
r:
	if 1073741823 < Q {
		c = B
		goto h
	}
	al = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		c = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = B
	goto h
H:
	bk = m.G25
	if P != bk {
		goto M
	}
	bl = m.G25
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = bn
s:
	if A != 0 {
		goto N
	}
	ak = 0
	j = ak
	k = ak
	l = e
	goto a
I:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	Q = aj
	B = e
	goto r
M:
	bo = m.G22
	if P == bo {
		bp = m.G22
		bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
		br = m.T0[bq].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		A = br
		goto s
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	bu = m.Env.PyObject_Format(m, e, bt)
	a = m.M
	A = bu
	goto s
N:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bv
	B = A
	goto r
J:
	bz = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	f = bz
	goto K
L:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G11
	if R != bA {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao <= 1073741823 {
		goto P
	}
	d = f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = bN + bO
	av = 25
	aw = 31
	ax = 2
	ay = 7
	az = as<<(uint(av)%32)>>(uint(aw)%32) + int32(uint32(as)>>(uint(ax)%32))&ay | (ar<<(uint(av)%32)>>(uint(aw)%32) + int32(uint32(ar)>>(uint(ax)%32))&ay)
	aA = 4
	if az < aA {
		goto Q
	}
	T = aA
R:
	bP = *(*int32)(unsafe.Add(a, uint32(at+420832+T<<2)))
	h = m.Env.PyUnicode_New(m, au+1, bP)
	a = m.M
	if h == 0 {
		j = d
		k = c
		l = i
		goto a
	}
	q = T >> 1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aB&32 == 0 {
		goto S
	}
	if aB&64 != 0 {
		goto T
	}
	aC = 28
U:
	E = h + aC
V:
	F = int32(base.Ui32(int32(2147483647)) >> (uint(q) % 32))
	if F <= au {
		goto f
	}
	U = int32(1) << (uint(q) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto j
	}
	if F < n {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V&32 == 0 {
		goto W
	}
	if V&64 != 0 {
		goto X
	}
	aD = 28
Y:
	aE = c + aD
Z:
	if int32(uint32(V)>>2)&7 != U {
		goto aa
	}
	aF = n << (uint(q) % 32)
	if aF == 0 {
		goto j
	}
	base.MemoryCopy(m, E, aE, aF)
j:
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 0 {
		G = n
		goto t
	}
	if F-t < n {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if X&32 == 0 {
		goto ab
	}
	if X&64 != 0 {
		goto ac
	}
	aG = 28
ad:
	aH = s + aG
ae:
	if int32(uint32(X)>>2)&7 == U {
		goto af
	}
	aI = 0
	bU = m.Env.PyUnicode_CopyCharacters(m, h, n, s, aI, t)
	a = m.M
	if aI <= bU {
		goto k
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		j = d
		k = c
		l = i
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		j = d
		k = c
		l = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	k = c
	l = i
	goto a
u:
	if 1073741823 < S {
		d = D
		goto i
	}
	aq = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		d = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = D
	goto i
O:
	bB = m.G25
	if R != bB {
		goto ag
	}
	bC = m.G25
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	C = bE
v:
	if C != 0 {
		goto ah
	}
	j = 0
	k = c
	l = f
	goto a
P:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	D = f
	S = ap
	goto u
ag:
	bF = m.G22
	if R == bF {
		bG = m.G22
		bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
		bI = m.T0[bH].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		C = bI
		goto v
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	bL = m.Env.PyObject_Format(m, f, bK)
	a = m.M
	C = bL
	goto v
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	D = C
	S = bM
	goto u
Q:
	T = az
	goto R
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	E = bQ
	goto V
T:
	aC = 20
	goto U
f:
	bX = m.G1
	bY = m.G32
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+45944)
	a = m.M
	goto l
W:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = bR
	goto Z
X:
	aD = 20
	goto Y
aa:
	W = 0
	bS = m.Env.PyUnicode_CopyCharacters(m, h, W, c, W, n)
	a = m.M
	if bS < W {
		goto l
	}
	goto j
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto e
	}
	if F-H < G {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y&32 == 0 {
		goto ai
	}
	if Y&64 != 0 {
		goto aj
	}
	aK = 28
ak:
	aL = d + aK
al:
	if int32(uint32(Y)>>2)&7 == U {
		goto am
	}
	aM = 0
	bW = m.Env.PyUnicode_CopyCharacters(m, h, G, d, aM, H)
	a = m.M
	if bW < aM {
		goto l
	}
	goto e
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aH = bT
	goto ae
ac:
	aG = 20
	goto ad
k:
	G = t + n
	goto t
af:
	aJ = t << (uint(q) % 32)
	if aJ == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(E)+int64(n<<(uint(q)%32))), aH, aJ)
	goto k
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = bV
	goto al
aj:
	aK = 20
	goto ak
am:
	aN = H << (uint(q) % 32)
	if aN == 0 {
		goto e
	}
	base.MemoryCopy(m, int32(int64(E)+int64(G<<(uint(q)%32))), aL, aN)
	goto e
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, E, a7, n, Y, F, Z, G, aa, H, ab, I, ac, J, a8 int32
	var a9, K, ad, L, ae, N, af, O, ag, o, ba, bb, bc, P, bd, be int32
	var ah, ai, Q, aj, R, bf, ak, al, S, f, g, bg, bh, bi, bj, am int32
	var an, ao, p, T, U, V, W, ap, bk, aq, ar, h, bl, bm, as, at int32
	var au, av, d, aw, ax, ay, az, i, q, r, s, t, bn, c, bo, aA int32
	var u, aB, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, aM, e, v int32
	var aN, aO, w, aP, aQ, x, aR, aS, y, aT, aU, k, z, bp, bq, br int32
	var A, aV, aW, B, aX, aY, C, aZ, a0, D, a1, a2, a3, l int32
	var a4, bs, bt, X, a5 int64
	_, _, _ = bc, bl, br
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	E = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, o+102398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a3 = m.G1
	Fn5439(m, a3+91419, 92, a3+1454)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+102398, b+32)
	a = m.M
	goto b
B:
	k = g + 2
	goto a
C:
	k = g + 3
	goto a
e:
	ao = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[56])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
	if ap < 1 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bk != 24 {
		goto r
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57]))) = ar
	h = *(*int32)(unsafe.Add(a, uint32(aq+911060+ar<<2)+800))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	bl = m.Env.PyObject_Init(m, h, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
H:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	c = m.Env.X_PyObject_GC_New(m, bn)
	a = m.M
	if c == 0 {
		j = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bo = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo + 2901
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
I:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		e = c
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG == 0 {
		aL = c
		aM = d
		goto w
	}
	e = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		l = e
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = e
	goto d
x:
	ah = 0
	ai = (ah - l2) & 3
	if ai == ah {
		S = l2
		goto J
	}
	Q = b + 96 + l2<<2
	aj = ai
	R = l2
K:
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bf == 0 {
		k = R
		goto a
	}
	ak = R + 1
	al = aj + -1
	if al != 0 {
		Q = Q + 4
		aj = al
		R = ak
		goto K
	}
	S = ak
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + S<<2
	g = S
L:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg == 0 {
		k = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bh != 0 {
		goto M
	}
	k = g + 1
	goto a
y:
	P = 0
	bd = m.G1
	be = Fn5526(m, l3, Y, b+64, P, b+96, l2, n, bd+92072, P)
	a = m.M
	if be < P {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = 0
	a8 = m.G1
	a9 = Fn5526(m, l3, Y, b+64, J, b+96, l2, n, a8+92072, J)
	a = m.M
	if a9 < J {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
M:
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bi == 0 {
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bj == 0 {
		goto C
	}
	am = 4
	an = g + am
	if an != am {
		f = f + 16
		g = an
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	e = aL
	goto f
j:
	aH = m.G1
	Fn5439(m, aH+91419, 92, aH+1454)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		e = 0
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	aK = 0
	if aJ != 0 {
		e = aK
		goto f
	}
	aL = aK
	aM = j
	goto w
r:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+152))
	as = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if as != 0 {
		d = as
		goto D
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto j
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto j
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a0, b, a1, D, E, R, a2, a3, h, q, a4, a5, a6, r, S int32
	var c, T, l, a7, F, i, a8, U, G, s, a9, ba, bb, V, W, X int32
	var H, Y, bc, t, d, e, Z, aa, bd, be, j, ab, ac, bf, ad, u int32
	var ae, af, ag, ah, ai, aj, ak, al, bg, am, bh, v, w, k, g, bi int32
	var an, bj, bk, bl, bm, bn, I, bo, ao, J, ap, bp, aq, K, ar, bq int32
	var br, L, bs, as, at, bt, bu, n, au, av, bv, N, aw, ax, O, ay int32
	var az, P, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, o, p, aK int32
	var y, aL, aM, aN, aO, aP, aQ, z, aR, aS, A, aT, aU, B, aV, aW int32
	var bw, f, aX, aY, aZ, C int32
	var bx int64
	_, _ = a6, bb
	Q = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a1 = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == Q {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 61643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+102398, b)
	a = m.M
b:
	aZ = m.G1
	Fn6151(m, aZ+61621, 60, aZ+1275)
	a = m.M
	C = 0
f:
	m.G0 = b + 80
	return C
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
D:
	aa = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bf = m.G1
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+92))
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	if u == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		f = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		f = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj == 0 {
		aJ = j
		goto v
	}
	f = j
a:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		C = f
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		C = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = f
	goto f
F:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
G:
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
H:
	bc = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	t = i
	d = H
	e = bc
	goto t
I:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = a7
J:
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
		goto K
	}
	a8 = m.G5
	if i != a8 {
		goto F
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if U != 0 {
		F = U
		goto J
	}
	G = 0
	t = G
	d = G
	e = G
	goto t
r:
	if l2 != 1 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
s:
	a2 = m.G1
	a3 = Fn6255(m, l3, l1+l2<<2, b+56, b+52, l2, D, a2+61643)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto i
	}
	if h != 0 {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 61643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+102398, b+32)
	a = m.M
	goto b
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto s
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if y == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bw = m.G1
	Fn6151(m, bw+61621, o, p)
	a = m.M
	f = 0
	goto a
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aJ
	goto a
E:
	ak = 62
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bg = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+88))
	bh = m.G46
	if am == 0 {
		o = ak
		p = bg + 1275
		goto c
	}
	if j != 0 {
		goto N
	}
	v = 62
O:
	if j != 0 {
		goto P
	}
	w = bf + 1275
Q:
	k = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	if k == g {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if an&67108864 == 0 {
		goto R
	}
	bj = Fn6163(m, k, g)
	a = m.M
	L = bj
w:
	if L != 0 {
		goto d
	}
	o = v
	p = w
	goto c
N:
	v = 0
	goto O
P:
	w = 0
	goto Q
d:
	bs = m.G1
	Fn6151(m, bs+61621, v, w)
	a = m.M
	Fn6152(m, l, b+76, b+72, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
S:
	at = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bv = m.G1
	if n != 0 {
		goto T
	}
	o = 64
	p = bv + 1275
	goto c
R:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	if -1 < bl {
		goto e
	}
	if -1 < an {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if bm&1073741824 == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bn&64 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if I == 0 {
		goto U
	}
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= ao {
		goto V
	}
	o = ak
	p = bo + 1275
	goto c
e:
	br = m.Env.PyErr_GivenExceptionMatches(m, k, g)
	a = m.M
	L = br
	goto w
U:
	K = k
W:
	if K == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if ar == g {
		goto d
	}
	K = ar
	goto W
V:
	J = I + 16
	ap = ao
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bp == g {
		goto d
	}
	aq = ap + -1
	if aq != 0 {
		J = J + 4
		ap = aq
		goto Y
	}
	o = v
	p = w
	goto c
X:
	bq = m.G20
	L = base.B2i32(g == bq)
	goto w
T:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	if x == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		f = n
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		f = n
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		f = n
		goto a
	}
	aJ = n
	goto v
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, g, h, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, i, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, j, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, k, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, l int32
	var a2, bq, br, n, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+102398, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn7208(m, a1+91765, 10, a1+924)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21592
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+102398, b+32)
	a = m.M
	goto b
B:
	k = h + 2
	goto a
C:
	k = h + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[70])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[71])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 40 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[71]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+923268+ap<<2)+424))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	i = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		j = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 3917
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = c
		aK = d
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		l = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		l = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		k = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + R<<2
	h = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be == 0 {
		k = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bf != 0 {
		goto M
	}
	k = h + 1
	goto a
y:
	bb = m.G1
	bc = Fn7296(m, l3, W, b+64, b+96, l2, o, bb+92072)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn7296(m, l3, W, b+64, b+96, l2, o, a6+92072)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = h + ak
	if al != ak {
		g = g + 16
		h = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f = aJ
	goto f
j:
	aF = m.G1
	Fn7208(m, aF+91765, 10, aF+924)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = aI
	aK = j
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
}
func Fn7419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+102398, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn7323(m, a1+91633, 32, a1+768)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21592
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+102398, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[81])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+923780+ap<<2)+508))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 3981
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn7412(m, l3, W, b+64, b+96, l2, o, bb+92072)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn7412(m, l3, W, b+64, b+96, l2, o, a6+92072)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn7323(m, aF+91633, 32, aF+768)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn7863(m *base.Module, l0 int32) {
	a := m.M
	var a7, a8, a9, ba, bb, bc, bd, b, N, O, c, P, Q, d, R, S int32
	var e, T, U, f, V, W, g, X, Y, h, Z, aa, i, ab, ac, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, u, ax, ay int32
	var v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, A int32
	var aJ, aK, B, aL, aM, C, aN, aO, D, aP, aQ, E, aR, aS, F, aT int32
	var aU, G, aV, aW, H, aX, aY, I, aZ, a0, J, a1, a2, K, a3, a4 int32
	var be, a5, L, bf, a6, bg int32
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+196))
	if a8 == 0 {
		goto a
	}
	a9 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a9 != 0 {
		goto a
	}
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc != ba+4235 {
		goto a
	}
	bd = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bd != 0 {
		goto K
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	be = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	if 7 < L {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if bf != 148 {
		goto L
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[87]))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(a6+927092+L<<2+2548))) = l0
	return
K:
	return
L:
	bg = *(*int32)(unsafe.Add(a, uint32(a5)+160))
	m.T0[bg].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto K
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bL, b, bM, f, u, al, bN, bO, bP, am, bQ, bR, an, ao, L, bS int32
	var ap, c, T, aq, o, bT, bU, ar, bV, U, as, V, at, au, W, X int32
	var av, aw, bW, bX, bY, ax, ay, az, aA, aB, d, aC, aD, bZ, b0, aE int32
	var aF, N, aG, b1, aH, Y, aI, aJ, v, b2, b3, b4, b5, Z, aK, aL int32
	var b6, b7, b8, O, aM, aa, aN, ab, aO, aP, w, x, aQ, aR, e, aS int32
	var aT, b9, ac, g, y, aU, ca, cb, aV, aW, aX, aY, aZ, z, A, P int32
	var a0, a1, Q, a2, a3, cc, p, cd, q, a4, ce, B, ad, a5, ae, a6 int32
	var a7, a8, a9, C, ba, bb, af, ag, ah, cf, cg, ai, bc, ch, ci, cj int32
	var ck, aj, bd, cl, cm, D, be, bf, R, cn, bg, bh, co, cp, cq, bi int32
	var bj, cr, bk, cs, bl, ct, bm, cu, bn, cv, cw, bo, bp, bq, br, cx int32
	var bs, bt, cy, cz, cA, ak, bu, bv, h, i, j, bw, E, F, G, H int32
	var I, S, J, K, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, k, r int32
	var l, cB, bH, bI, n, s, t, bJ, bK int32
	_, _, _, _, _ = bP, b5, b8, cq, cA
	bL = m.G0
	b = bL - 80
	m.G0 = b
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bM != 0 {
		bJ = b
		bK = 0
		goto D
	}
	if l2 == 0 {
		k = l0
		r = l1
		l = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != 0 {
		goto E
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 95682
	bN = m.G43
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, al+7274, b)
	a = m.M
	k = l0
	r = l1
	l = b
b:
	cB = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cB != 0 {
		goto F
	}
	n = k
	s = l
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = -1
	Fn7754(m, n)
	a = m.M
	bJ = s
	bK = t
D:
	m.G0 = bJ + 80
	return bK
E:
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bQ = m.G12
	if am == bQ {
		goto G
	}
	bR = m.G29
	if am != bR {
		goto H
	}
G:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		ao = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	ao = 0
I:
	c = u
	T = ao
	aq = 0
J:
	o = aq
K:
	if T != 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT != bU {
		goto M
	}
	if ar <= o {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bV+o<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		au = as
		W = U
		goto n
	}
	X = U
o:
	d = X
	aC = o + 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G29
	if aD == bZ {
		goto O
	}
	b0 = m.G12
	if aD != b0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE != 2 {
		v = aE
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		aH = aF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = b1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI <= 1073741823 {
		ab = Y
		aO = N
		aP = aI
		goto q
	}
	w = Y
	x = N
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		z = w
		A = x
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR == 0 {
		aX = w
		aY = d
		aZ = x
		goto s
	}
	z = w
	A = x
e:
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	if P == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	if Q == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	cc = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[88])))
	cd = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p == cd {
		goto t
	}
	if p == q {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = m.G25
	if a4 != ce {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if B != ad {
		goto S
	}
	C = int32(uint32(B) >> 3)
T:
	if C == 0 {
		goto h
	}
	if C == 1 {
		goto U
	}
	ba = C << 2
	bb = 8
	af = p + ba + bb
	ag = C
	ah = q + ba + bb
V:
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = cf - cg
	if uint32(ag) < 2 {
		D = ai
		goto u
	}
	bc = -4
	if ai == 0 {
		af = af + bc
		ag = ag + -1
		ah = ah + bc
		goto V
	}
	D = ai
u:
	if D == 0 {
		goto h
	}
	if B&2 != 0 {
		goto W
	}
	be = D
X:
	bf = be
Y:
	R = base.B2i32(bf < 1)
i:
	if R == 0 {
		goto v
	}
h:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if bg != 0 {
		goto Z
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 47055
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, bh+55644, b+16)
	a = m.M
	bi = 0
	h = bi
	i = c
	j = bi
a:
	bw = 0
	E = l0
	F = l1
	G = bw
	H = b
	I = h
	S = i
	J = j
	K = bw
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if I == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if K == 0 {
		k = E
		r = F
		l = H
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		k = E
		r = F
		l = H
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		k = E
		r = F
		l = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = E
	r = F
	l = H
	goto b
x:
	bv = 0
	h = bv
	i = bu
	j = bv
	goto a
H:
	L = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if L == 0 {
		k = l0
		r = l1
		l = b
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	if ap == 0 {
		bu = L
		goto x
	}
	c = L
	T = ap
	aq = -1
	goto J
m:
	h = ak
	i = c
	j = 0
	goto a
y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	br = 0
	cx = Fn7958(m)
	a = m.M
	if cx != 0 {
		h = br
		i = c
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bs = m.G1
	if g != 0 {
		goto ab
	}
	bt = 21592
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs + bt
	cy = m.G35
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, bs+44210, b+64)
	a = m.M
	h = br
	i = c
	j = g
	goto a
ad:
	cs = m.G23
	bl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < bl {
		goto ae
	}
	ct = m.G23
	*(*int32)(unsafe.Add(a, uint32(ct))) = bl + 1
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = m.G23
	if 1073741823 < bm {
		n = l0
		s = b
		t = cu
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	cv = m.G23
	if bn != 0 {
		n = l0
		s = b
		t = cv
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cw = m.G23
	n = l0
	s = b
	t = cw
	goto c
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	az = m.G24
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		n = l0
		s = b
		t = az
		goto c
	}
	aB = m.G24
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	n = l0
	s = b
	t = aB
	goto c
L:
	av = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if av != 0 {
		d = av
		aC = o
		goto N
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto d
	}
	bW = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn7778(m, aw, bX)
	a = m.M
	if bY == 0 {
		bu = c
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto o
M:
	if ar <= o {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto o
	}
	au = at
	W = V
	goto n
s:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	z = aX
	A = aZ
	goto e
P:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		ak = d
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(b9)+112))
	g = m.T0[ac].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g != 0 {
		goto af
	}
	bo = 0
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
	w = ab
	x = aO
	goto r
ag:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aN {
		w = aa
		x = O
		goto r
	}
	ab = aa
	aO = O
	aP = aN
	goto q
p:
	if v < 3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	b2 = m.G1
	b3 = m.G35
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+102482, b+32)
	a = m.M
	h = d
	i = c
	j = 0
	goto a
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aJ == 2 {
		goto ag
	}
	v = aJ
	goto p
ai:
	Z = 0
	if v < Z {
		h = d
		i = c
		j = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	aK = m.G1
	if v == 1 {
		goto aj
	}
	aL = 21592
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + aL
	b6 = m.G35
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aK+44210, b+48)
	a = m.M
	h = d
	i = c
	j = Z
	goto a
aj:
	aL = 102944
	goto ak
af:
	y = m.T0[ac].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y == 0 {
		bo = 1
		goto y
	}
	aU = 0
	ca = m.T0[ac].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cb = Fn7969(m, ca)
	a = m.M
	if cb < aU {
		E = l0
		F = l1
		G = y
		H = b
		I = aU
		S = c
		J = g
		K = e
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		z = y
		A = g
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		z = y
		A = g
		goto e
	}
	aX = y
	aY = e
	aZ = g
	goto s
v:
	goto ad
U:
	cl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = cl - cm
	goto u
C:
	bd = 0
	if aj < bd {
		ak = bd
		goto m
	}
	R = aj
	goto i
t:
	cj = m.Env.PyObject_RichCompare(m, p, q, int32(1))
	a = m.M
	ck = Fn7963(m, cj)
	a = m.M
	aj = ck
	goto C
R:
	ch = m.G22
	if a4 != ch {
		goto t
	}
	ci = Fn8055(m, p, q)
	a = m.M
	aj = ci
	goto C
S:
	a5 = 3
	ae = B & a5
	a6 = ad & a5
	if !(uint32(ae) <= uint32(a6)) {
		R = 1
		goto i
	}
	if !(uint32(a6) <= uint32(ae)) {
		R = 0
		goto i
	}
	a7 = 3
	a8 = int32(uint32(B) >> (uint(a7) % 32))
	a9 = (a8 - int32(uint32(ad)>>(uint(a7)%32))) * (1 - ae)
	if a9 != 0 {
		bf = a9
		goto Y
	}
	C = a8
	goto T
W:
	be = 0 - D
	goto X
Z:
	bj = 0
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = Fn8031(m, cr, bg)
	a = m.M
	if bk < bj {
		ak = bj
		goto m
	}
	if bk != 0 {
		o = aC
		goto K
	}
	goto v
ab:
	bt = 102944
	goto ac
F:
	bH = 0
	Fn7981(m, bH)
	a = m.M
	bI = m.G1
	Fn7741(m, bI+26275, 562, bI+1683)
	a = m.M
	n = k
	s = l
	t = bH
	goto c
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, w, H, x, I, au, av, y, J, z, K int32
	var n, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, o, D, E, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, v int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63749
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn8718(m, ar+63575, 65, ar+1043)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 32 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+936436+U<<2)+1084))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	p = Fn8922(m, aK, aJ+4839, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn8909(m, l3, G, b+56, b+72, l2, l, az+63749)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn8909(m, l3, G, b+56, b+72, l2, l, au+63749)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn8718(m, ad+63575, 65, ad+1043)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, W, a0, w, X, H, Y, I, Z, a1, a2, J, aa, K, ab int32
	var x, a3, a4, a5, a6, a7, ac, L, N, ad, a8, ae, af, O, i, j int32
	var a9, ba, bb, bc, ag, d, ah, bd, be, ai, bf, bg, bh, c, P, aj int32
	var bi, l, bj, bk, Q, bl, bm, bn, f, ak, bo, bp, bq, br, bs, R int32
	var al, am, an, bt, n, ao, ap, g, bu, bv, e, aq, bw, bx, ar, by int32
	var bz, bA, h, as, at, bB, bC, au, o, av, aw, bD, bE, S, T, ax int32
	var ay, az, aA, aB, p, U, aC, q, aD, aE, aF, aG, aH, aI, V, r int32
	var aJ, aK, aL, aM, aN, s, t, aO, y, z, A, B, aP, k, C, aQ int32
	var aR, D, aS, aT, u, E, bF, bG, bH, F, aU, aV, G, aW, aX, aY int32
	var v int32
	var bI int64
	_, _ = a5, bH
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto l
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+102398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aY = m.G1
	Fn8718(m, aY+10267, 118, aY+1043)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 10298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+102398, b+32)
	a = m.M
	goto b
B:
	u = i + 2
	goto a
C:
	u = i + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G9
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	if ah == bd {
		goto D
	}
	bf = m.G33
	if ah != bf {
		goto E
	}
D:
	bg = Fn8918(m, d, ai)
	a = m.M
	c = bg
F:
	P = 119
	aj = 0
	if c == aj {
		V = P
		goto n
	}
	bi = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	bj = m.G5
	if l != bj {
		goto G
	}
	bk = m.G5
	if c != bk {
		goto f
	}
	n = 1
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto H
	}
	g = 120
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[100])))
	e = Fn8710(m, bv)
	a = m.M
	if e == 0 {
		V = g
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G9
	bx = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[101])))
	if aq == bw {
		goto I
	}
	by = m.G33
	if aq != by {
		goto J
	}
I:
	bz = Fn8918(m, d, ar)
	a = m.M
	h = bz
K:
	if h == 0 {
		s = e
		t = g
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
L:
	at = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	au = 0
	o = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483646), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if o == 0 {
		y = h
		z = au
		A = e
		B = g
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G28
	if bD == bE {
		goto M
	}
	aB = b + 68
	p = e
	U = 0
	aC = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	q = Fn8722(m, p, aB, aC)
	a = m.M
	Fn8686(m, U)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto O
	}
	V = g
n:
	s = 0
	t = V
h:
	aO = 0
	y = aO
	z = aO
	A = s
	B = t
j:
	Fn8686(m, z)
	a = m.M
	Fn8686(m, A)
	a = m.M
	Fn8686(m, y)
	a = m.M
	aP = m.G1
	Fn8718(m, aP+10267, B, aP+1043)
	a = m.M
	k = aj
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		v = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = k
	goto d
u:
	ac = (2 - l2) & 3
	if ac == 0 {
		O = l2
		goto P
	}
	L = l2
	N = b + 56 + l2<<2
	ad = ac
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 == 0 {
		u = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		L = ae
		N = N + 4
		ad = af
		goto Q
	}
	O = ae
P:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = O
	j = b + 56 + O<<2
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		u = i
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto S
	}
	u = i + 1
	goto a
y:
	a6 = m.G1
	a7 = Fn8909(m, l3, X, b+64, b+56, l2, w, a6+10298)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto u
l:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	a1 = m.G1
	a2 = Fn8909(m, l3, X, b+64, b+56, l2, w, a1+10298)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto m
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto C
	}
	ag = i + 4
	if ag != 2 {
		i = ag
		j = j + 16
		goto R
	}
	goto e
E:
	bh = m.Env.PyObject_GetItem(m, d, ai)
	a = m.M
	c = bh
	goto F
H:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		k = aL
		goto t
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	k = aN
	goto t
O:
	r = 0
	Fn8755(m, q, r, r)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		s = r
		t = g
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		s = r
		t = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	t = g
	goto h
X:
	bt = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bt != 0)
	goto g
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f != 0 {
		goto Y
	}
	ak = 0
	y = ak
	z = c
	A = ak
	B = P
	goto j
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G22
	if Q == bl {
		goto f
	}
	bm = m.G25
	if Q != bm {
		goto Z
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
Z:
	bn = m.G11
	if Q != bn {
		goto f
	}
	if c != l {
		goto X
	}
	n = 1
	goto g
Y:
	bo = m.G23
	if f == bo {
		goto v
	}
	bp = m.G24
	if f == bp {
		goto v
	}
	bq = m.G5
	if f != bq {
		goto aa
	}
v:
	br = m.G23
	R = base.B2i32(f == br)
ab:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = 0
	if an <= R {
		n = R
		goto g
	}
	y = 0
	z = c
	A = an
	B = P
	goto j
aa:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	R = bs
	goto ab
J:
	bA = m.Env.PyObject_GetItem(m, d, ar)
	a = m.M
	h = bA
	goto K
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aB = b + 64
	p = S
	U = T
	aC = 3
	goto N
}
func Fn9204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, c, bl, d, J, z, l, f, K, L, bm, bn, N, bo, bp, bq int32
	var br, y, O, P, Q, bs, A, bt, s, R, S, bu, bv, bw, T, j int32
	var bx, U, by, V, bz, bA, b, n, W, X, Y, Z, aa, bB, B, bC int32
	var t, ab, ac, bD, bE, bF, ad, k, bG, ae, bH, af, bI, bJ, e, C int32
	var ag, ah, ai, aj, bK, D, bL, u, ak, al, bM, bN, bO, am, o, an int32
	var bP, bQ, v, ao, ap, aq, ar, as, at, bR, bS, g, au, av, aw, ax int32
	var ay, az, bT, bU, bV, bW, aA, aB, aC, aD, aE, aF, bX, aG, bY, aH int32
	var bZ, aI, b0, b1, aJ, aK, aL, aM, aN, w, aO, aP, aQ, E, F, G int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, h, H, i, I, p, q, r int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, x, bi, bj int32
	_ = br
	bk = m.G0
	c = bk - 32
	m.G0 = c
	bl = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[104])))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
J:
	z = 16
	l = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+z)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
L:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G11
	if L == bm {
		goto m
	}
	bn = m.G5
	if f == bn {
		goto m
	}
	N = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 21735
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, N+21363, c)
	a = m.M
	y = 0
	h = y
	H = l
	i = y
	I = 223
	p = f
	q = y
	r = y
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b:
	if h == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	if q == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	if h == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	bg = m.G1
	Fn9135(m, bg+64467, I, bg+2760)
	a = m.M
	bh = 0
	x = H
M:
	if x == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	m.G0 = c + 32
	return bh
p:
	h = aV
	H = f
	i = aW
	I = aX
	p = aY
	q = aZ
	r = 0
	goto n
q:
	aV = aR
	aW = 0
	aX = aS
	aY = aT
	aZ = aU
	goto p
j:
	aR = E
	aS = F
	aT = G
	aU = 0
	goto q
r:
	aQ = 0
	E = aQ
	F = aP
	G = aQ
	goto j
s:
	aP = 224
	goto r
k:
	E = b
	F = n
	G = 0
	goto j
t:
	aO = 0
	aV = b
	aW = e
	aX = n
	aY = aO
	aZ = aO
	goto p
a:
	bh = w
	x = f
	goto M
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		w = aL
		goto a
	}
	aN = m.G24
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	w = aN
	goto a
v:
	bX = m.G23
	aG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aG {
		goto O
	}
	bY = m.G23
	*(*int32)(unsafe.Add(a, uint32(bY))) = aG + 1
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = m.G23
	if 1073741823 < aH {
		w = bZ
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	b0 = m.G23
	if aI != 0 {
		w = b0
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b1 = m.G23
	w = b1
	goto a
m:
	if l == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	Q = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	bt = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bs, A, bt)
	a = m.M
	if s == 0 {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		j = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	j = s
w:
	bx = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[107])))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if V == 0 {
		goto Q
	}
	bz = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	b = bz
R:
	n = 224
	if b != 0 {
		goto S
	}
	W = 0
	aR = W
	aS = n
	aT = W
	aU = j
	goto q
P:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto T
	}
	bu = m.G17
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, S, bv)
	a = m.M
	if bw == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	T = Fn9137(m, A)
	a = m.M
	if T == 0 {
		goto s
	}
	j = T
	goto w
Q:
	bA = m.Env.PyObject_GetAttr(m, j, U)
	a = m.M
	b = bA
	goto R
S:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto x
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
U:
	aa = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, B, bC)
	a = m.M
	if t == 0 {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		k = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
	k = t
y:
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if af == 0 {
		goto W
	}
	bI = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	e = bI
X:
	if e != 0 {
		goto Y
	}
	C = 0
	h = b
	H = f
	i = C
	I = n
	p = C
	q = C
	r = k
	goto n
V:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Z
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ac, bE)
	a = m.M
	if bF == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ad = Fn9137(m, B)
	a = m.M
	if ad == 0 {
		goto k
	}
	k = ad
	goto y
W:
	bJ = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	e = bJ
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto z
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
aa:
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[108])))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bK, D, bL)
	a = m.M
	if u == 0 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		o = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
	o = u
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	an = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	v = m.Env.PyObject_VectorcallMethod(m, bQ, c+16, int32(-2147483644), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto C
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto D
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	g = m.Env.PyObject_VectorcallMethod(m, bS, c+16, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto E
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
E:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto F
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto G
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	if g == 0 {
		aP = n
		goto r
	}
	bT = m.G23
	if g == bT {
		goto H
	}
	bU = m.G24
	if g == bU {
		goto H
	}
	bV = m.G5
	if g != bV {
		goto ac
	}
H:
	bW = m.G23
	aC = base.B2i32(g == bW)
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if aC != 0 {
		goto v
	}
	aF = z + 4
	if aF == 24 {
		goto N
	}
	z = aF
	l = f
	goto K
ab:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto ae
	}
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, al, bN)
	a = m.M
	if bO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	am = Fn9137(m, D)
	a = m.M
	if am == 0 {
		goto t
	}
	o = am
	goto A
ac:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aB < aA {
		E = aA
		F = n
		G = g
		goto j
	}
	aC = aB
	goto ad
	goto v
}
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, F, bf, Z, G, H, aa, I, ab, J, ac, K, ad, bg, bh int32
	var ae, n, af, L, ag, bi, ah, bj, ai, N, aj, bk, ak, bl, al, O int32
	var bm, o, bn, bo, bp, p, am, an, f, q, ao, ap, r, aq, ar, as int32
	var s, at, P, Q, R, S, au, t, av, T, bq, aw, br, ax, U, bs int32
	var ay, bt, az, u, v, w, aA, V, bu, W, bv, j, aB, g, bw, aC int32
	var aD, aE, bx, by, bz, x, aF, aG, y, aH, aI, z, aJ, aK, aL, aM int32
	var bA, bB, bC, aN, d, bD, bE, X, Y, aO, aP, aQ, aR, k, h, aS int32
	var aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, bF, bG, bH, bI, i, A int32
	var a2, a3, a4, e, B, a5, a6, C, a7, a8, D, a9, ba, E, bb, bc int32
	var l int32
	var bd, bJ, bK int64
	_, _, _ = bp, bw, bz
	be = m.G0
	b = be - 112
	m.G0 = b
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	F = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44925
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	aC = g + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto E
	}
	aD = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto G
	}
	aE = g + 21592
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, g+102398, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aL = m.G1
	Fn9135(m, aL+44915, 500, aL+2760)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		l = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		l = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = e
	goto c
a:
	a4 = m.G1
	Fn9135(m, a4+44915, 505, a4+2760)
	a = m.M
	e = 0
	goto d
m:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G28
	if bD == bE {
		goto I
	}
	k = d
	h = 0
	aS = -2147483645
	aT = b + 64 | 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn9127(m, k, aT, aS)
	a = m.M
	if h == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	if a0 == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto u
	}
	bF = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	i = bF
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto K
	}
	if 1073741823 < A {
		e = i
		goto d
	}
	a2 = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		e = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto d
L:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto M
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aM, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aN = Fn9137(m, W)
	a = m.M
	if aN == 0 {
		goto a
	}
	d = aN
	goto m
e:
	aA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bu, W, bv)
	a = m.M
	if j == 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	d = j
	goto m
o:
	f = 0
	switch l2 + -1 {
	case 0:
		P = f
		Q = f
		R = f
		goto w
	case 1:
		ar = f
		as = f
		goto x
	case 2:
		ap = f
		goto y
	case 3:
		goto N
	default:
		goto B
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
p:
	bg = m.G1
	bh = Fn9191(m, l3, l1+l2<<2, b+64, b+96, l2, G, bg+44925)
	a = m.M
	if bh < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		L = ae
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	L = n
O:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		N = ag
		goto Q
	}
	bi = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ah {
		goto R
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah + 1
R:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	N = ai
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		O = aj
		goto S
	}
	bk = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ak {
		goto T
	}
	bl = m.G23
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak + 1
T:
	al = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	O = al
S:
	if l2 != 0 {
		u = O
		v = N
		w = L
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm != 0 {
		u = O
		v = N
		w = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, o+102398, b+32)
	a = m.M
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto r
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto s
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if R != 0 {
		T = R
		goto Z
	}
	t = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	T = t
Z:
	if Q != 0 {
		U = Q
		goto ab
	}
	bq = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aw {
		goto ac
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	U = ax
ab:
	if P != 0 {
		u = P
		v = U
		w = T
		goto e
	}
	bs = m.G23
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ay {
		goto ad
	}
	bt = m.G23
	*(*int32)(unsafe.Add(a, uint32(bt))) = ay + 1
ad:
	az = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	u = az
	v = U
	w = T
	goto e
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	P = ar
	Q = as
	R = s
	goto w
y:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	ar = ap
	as = r
	goto x
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ap = q
	goto y
C:
	aC = g + 5666
	goto D
E:
	aD = 1
	goto F
G:
	aE = g + 102944
	goto H
I:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	k = X
	h = Y
	aS = 4
	aT = b + 64
	goto J
u:
	if aZ == 0 {
		goto aj
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if bG != 0 {
		bH = Fn9145(m, c, V)
		a = m.M
		i = bH
		goto v
	}
aj:
	bI = Fn9146(m, c, V)
	a = m.M
	i = bI
	goto v
K:
	if 1073741823 < A {
		goto a
	}
	a3 = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aL, c, aM, z, A, P, B, aN, aO, g, u, aP, aQ, aR, v int32
	var Q, k, aS, R, aT, S, aU, w, aV, aW, aX, T, U, aY, d, V int32
	var aZ, C, a0, l, W, X, a1, a2, a3, Y, f, a4, a5, D, E, Z int32
	var aa, ab, ac, ad, n, i, ae, af, b, ag, ah, ai, aj, o, a6, ak int32
	var a7, a8, a9, F, ba, bb, al, bc, bd, am, be, x, G, an, ao, ap int32
	var aq, p, bf, ar, H, I, J, bg, bh, K, as, bi, L, bj, bk, at int32
	var bl, bm, bn, bo, bp, bq, br, bs, au, bt, bu, av, bv, bw, bx, by int32
	var bz, bA, aw, bB, bC, bD, bE, bF, bG, ax, N, bH, bI, j, ay, e int32
	var az, aA, aB, aC, q, aD, aE, aF, aG, aH, h, y, aI, aJ, aK, r int32
	var bJ int64
	var bK, bL, s, t float64
	_, _ = aR, aX
	O = 0
	aL = m.G0
	c = aL - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	aM = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bJ
	if l3 == O {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 65977
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 102944
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, w+102398, c)
	a = m.M
d:
	aK = m.G1
	Fn9710(m, aK+65960, 259, aK+2355)
	a = m.M
	r = 0
f:
	m.G0 = c + 64
	return r
p:
	if d == 0 {
		goto e
	}
	V = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[117])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[118])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, C, a0)
	a = m.M
	if l == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		f = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	f = l
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G28
	if a4 == a5 {
		goto z
	}
	ad = c + 60
	n = f
	i = 0
	ae = -2147483648
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	b = Fn9722(m, n, ad, ae)
	a = m.M
	if i == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G22
	if o != a6 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G22
	if ak != a7 {
		goto C
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a8 = m.G23
	if base.F64_ne(bL, bK) != 0 {
		goto b
	}
	e = a8
a:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		h = e
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		h = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if y == 0 {
		r = h
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		r = h
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		r = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto f
D:
	aY = m.Env.PyObject_GetAttr(m, k, R)
	a = m.M
	d = aY
	goto p
E:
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
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
j:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[119])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto D
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, k, R)
	a = m.M
	d = aU
	goto p
n:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	k = v
	goto j
o:
	B = 0
	aN = m.G1
	aO = Fn9802(m, l3, l1+l2<<2, c+56, B, c+52, l2, z, aN+65977, B)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aO < B {
		goto E
	}
	if l2 != 0 {
		k = g
		goto j
	}
	if g != 0 {
		k = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 65977
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 102944
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+102398, c+32)
	a = m.M
	goto d
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	goto o
e:
	aH = m.G1
	Fn9710(m, aH+65960, 260, aH+2355)
	a = m.M
	h = 0
	goto i
t:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if q == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
h:
	q = 0
	goto t
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto H
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Y = Fn9729(m, C)
	a = m.M
	if Y == 0 {
		goto h
	}
	f = Y
	goto q
z:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
J:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ad = c + 56
	n = D
	i = E
	ae = 1
	goto A
k:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ay + 1
	e = j
	goto a
l:
	bI = m.G24
	j = bI
	goto k
m:
	bH = m.G23
	if N == 0 {
		j = bH
		goto k
	}
	goto l
c:
	ax = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if ax == 0 {
		q = b
		goto t
	}
	e = ax
	goto a
K:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bF - bG
	goto m
L:
	bm = m.G11
	if o != bm {
		goto M
	}
	bn = m.G23
	if d == b {
		e = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = m.G11
	if bo != bp {
		goto c
	}
	bq = m.G24
	br = m.G23
	bs = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	if bs != 0 {
		goto N
	}
	au = bq
O:
	e = au
	goto a
b:
	bl = m.G24
	e = bl
	goto a
B:
	bc = m.G25
	if o != bc {
		goto L
	}
	bd = m.G23
	if d == b {
		e = bd
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G25
	if am != be {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != G {
		goto Q
	}
	p = int32(uint32(x) >> 3)
R:
	bf = m.G23
	if p == 0 {
		j = bf
		goto k
	}
	if p == 1 {
		goto K
	}
	ar = p<<2 + 8
	H = d + ar
	I = p
	J = b + ar
S:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bg - bh
	if uint32(I) < 2 {
		N = K
		goto m
	}
	as = -4
	if K == 0 {
		H = H + as
		I = I + -1
		J = J + as
		goto S
	}
	N = K
	goto m
C:
	a9 = m.G25
	if ak != a9 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(F) {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = m.G23
	if base.F64_ne(s, base.F64_convert_i32_s(ba*(1-F&3))) != 0 {
		goto b
	}
	e = bb
	goto a
T:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(s)<<1) {
		goto b
	}
	al = F & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(al) {
		goto b
	}
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
U:
	if al == 0 {
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
P:
	bi = m.G22
	if am != bi {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto V
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = m.G23
	if base.F64_ne(t, base.F64_convert_i32_s(bj*(1-L&3))) != 0 {
		goto b
	}
	e = bk
	goto a
Q:
	an = 3
	ao = x & an
	if ao != G&an {
		goto l
	}
	ap = 3
	aq = int32(uint32(x) >> (uint(ap) % 32))
	if base.B2i32(aq-int32(uint32(G)>>(uint(ap)%32)) != 0)&base.B2i32(ao != 1) != 0 {
		goto l
	}
	p = aq
	goto R
V:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	at = L & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto W
	}
	if 1 < uint32(at) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
W:
	if at == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
M:
	bt = m.G10
	if o != bt {
		goto X
	}
	bu = m.G23
	if d == b {
		e = bu
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G10
	if av != bv {
		goto Y
	}
	bw = Fn9849(m, d, b)
	a = m.M
	e = bw
	goto a
N:
	au = br
	goto O
X:
	bz = m.G26
	if o != bz {
		goto c
	}
	bA = m.G23
	if d == b {
		e = bA
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G26
	if aw != bB {
		goto Z
	}
	bC = Fn9851(m, d, b)
	a = m.M
	e = bC
	goto a
Y:
	bx = m.G26
	if av != bx {
		goto c
	}
	by = Fn9850(m, d, b)
	a = m.M
	e = by
	goto a
Z:
	bD = m.G10
	if aw != bD {
		goto c
	}
	bE = Fn9852(m, d, b)
	a = m.M
	e = bE
	goto a
}
func Fn10867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, b, bh, S, bi, T, bj, E, bk, q, U, V, bl, bm, bn, bo int32
	var bp, W, f, bq, X, br, Y, bs, bt, g, bu, Z, aa, ab, bv, bw int32
	var F, G, ac, ad, ae, af, o, r, ag, ah, bx, by, s, ai, aj, ak int32
	var al, bz, bA, bB, am, c, an, bC, ao, bD, ap, aq, ar, as, bE, H int32
	var bF, t, at, au, bG, bH, bI, av, j, k, B, aw, ax, ay, az, bJ int32
	var I, bK, u, aA, aB, bL, bM, bN, aC, l, n, C, aD, aE, aF, aG int32
	var bO, J, bP, v, aH, aI, bQ, bR, bS, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, h, bT, aR, bU, aS, bV, bW, i, aT, aU, bX, bY, K, L, aV int32
	var aW, aX, aY, aZ, w, p, a0, a1, a2, a3, a4, a5, d, e, a6, a7 int32
	var N, O, P, x, Q, D, a8, a9, ba, bb, bc, bd, R, y, z, be int32
	var bf, A int32
	bg = m.G0
	b = bg - 16
	m.G0 = b
	bh = m.G25
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < S {
		goto D
	}
	bi = m.G25
	*(*int32)(unsafe.Add(a, uint32(bi))) = S + 1
D:
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, E, bk)
	a = m.M
	if q == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	f = q
g:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if Y == 0 {
		goto F
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	g = bs
G:
	bu = m.G25
	Z = 777
	if g == 0 {
		N = f
		O = bu
		P = Z
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G28
	if bv == bw {
		goto H
	}
	o = 0
	r = g
	ag = -2147483647
	ah = b + 12
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	s = Fn10635(m, r, ah, ag)
	a = m.M
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bz = m.G25
	if s != 0 {
		goto J
	}
	N = 0
	O = bz
	P = Z
h:
	x = N
	Q = 0
	D = O
	a8 = P
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if x == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	bd = m.G1
	Fn10645(m, bd+94663, a8, bd+2510)
	a = m.M
	R = 0
	if Q == R {
		A = R
		goto b
	}
	y = R
	z = Q
l:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		A = y
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		A = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = y
b:
	m.G0 = b + 16
	return A
m:
	N = 0
	O = a7
	P = 777
	goto h
E:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	bl = m.G17
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.G25
	bo = m.Env.PyErr_GivenExceptionMatches(m, V, bm)
	a = m.M
	if bo == 0 {
		a7 = bn
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	bp = m.G25
	W = Fn10651(m, E)
	a = m.M
	if W == 0 {
		a7 = bp
		goto m
	}
	f = W
	goto g
F:
	bt = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	g = bt
	goto G
H:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	o = G
	r = F
	ag = 2
	ah = b + 8
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[124])))
	am = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	c = m.Env.PyObject_VectorcallMethod(m, bB, b+8, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		goto o
	}
	bC = m.G25
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	if ao != 0 {
		goto o
	}
	bD = m.G25
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if c == 0 {
		ar = m.G1
		Fn10645(m, ar+94663, 777, ar+2510)
		a = m.M
		A = 0
		goto b
	}
	as = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[120])))
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[125])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bE, H, bF)
	a = m.M
	if t == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		j = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	j = t
q:
	k = Fn10762(m, c, j, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto P
	}
	if 1073741823 < B {
		goto r
	}
	aw = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	az = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	I = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[126])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, I, bK)
	a = m.M
	if u == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		l = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	l = u
t:
	n = Fn10759(m, k, l, 1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto R
	}
	if 1073741823 < C {
		goto u
	}
	aD = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aG = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[127])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if v == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		h = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	h = v
w:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[128])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto T
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	i = bV
U:
	if i != 0 {
		goto V
	}
	x = 0
	Q = n
	D = h
	a8 = 780
	goto K
a:
	a6 = m.G1
	Fn10645(m, a6+94663, e, a6+2510)
	a = m.M
	y = 0
	z = d
	goto l
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	bG = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, au, bH)
	a = m.M
	if bI != 0 {
		goto W
	}
	d = c
	e = 778
	goto a
x:
	av = Fn10651(m, H)
	a = m.M
	if av != 0 {
		j = av
		goto q
	}
	d = c
	e = 778
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
e:
	d = k
	e = 779
	goto a
y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = aP
	e = aQ
	goto a
X:
	aM = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = 778
	if aM != 0 {
		d = c
		e = aN
		goto a
	}
	aO = j
	aP = c
	aQ = aN
	goto y
R:
	if 1073741823 < C {
		goto e
	}
	aK = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	aL = 779
	if aK == 0 {
		aO = l
		aP = k
		aQ = aL
		goto y
	}
	d = k
	e = aL
	goto a
P:
	if B <= 1073741823 {
		goto X
	}
	d = c
	e = 778
	goto a
Q:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto Y
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aB, bM)
	a = m.M
	if bN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aC = Fn10651(m, I)
	a = m.M
	if aC == 0 {
		goto e
	}
	l = aC
	goto t
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto z
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aI, bR)
	a = m.M
	if bS != 0 {
		goto Z
	}
	d = n
	e = 780
	goto a
z:
	aJ = Fn10651(m, J)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto w
	}
	d = n
	e = 780
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	bW = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	i = bW
	goto U
V:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G28
	if bX == bY {
		goto aa
	}
	aZ = b + 12
	w = i
	p = 0
	a0 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	a1 = Fn10635(m, w, aZ, a0)
	a = m.M
	if p == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if a1 != 0 {
		y = a1
		z = n
		goto l
	}
	d = n
	e = 780
	goto a
aa:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aW + 1
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aZ = b + 8
	w = K
	p = L
	a0 = 2
	goto ab
}
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aL, b, aM, D, E, O, F, aN, aO, l, y, aP, aQ, aR, z int32
	var P, p, aS, Q, aT, R, aU, A, aV, aW, aX, S, T, aY, e, U int32
	var aZ, a0, c, V, G, W, X, Y, a1, a2, a3, a4, Z, aa, ab, B int32
	var H, a5, a6, q, ac, ad, v, f, a7, a8, ae, a9, af, ba, bb, r int32
	var bc, ag, bd, ah, be, bf, n, I, bg, ai, bh, aj, bi, bj, d, bk int32
	var bl, bm, bn, ak, al, J, am, K, an, ao, ap, o, aq, i, w, L int32
	var j, s, ar, t, u, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, h, aE, aF, aG, aH, k, C, aI, aJ, aK, x int32
	var bo int64
	_, _ = aR, aX
	N = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aM = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == N {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 43907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, A+102398, b)
	a = m.M
a:
	aK = m.G1
	Fn10991(m, aK+43866, 502, aK+2375)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
p:
	if e == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto f
	}
	G = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		X = G
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	X = W
D:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto q
	}
	a1 = m.G23
	if c == a1 {
		goto r
	}
	a2 = m.G24
	if c == a2 {
		goto r
	}
	a3 = m.G5
	if c != a3 {
		goto E
	}
r:
	a4 = m.G23
	ab = base.B2i32(c == a4)
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto G
	}
	if 1073741823 < B {
		f = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	f = c
s:
	a7 = m.G5
	if f == a7 {
		goto H
	}
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto I
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	r = ba
J:
	if r != 0 {
		goto K
	}
	aB = f
	aC = 508
L:
	aD = m.G1
	Fn10991(m, aD+43866, aC, aD+2375)
	a = m.M
	g = aB
	h = 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if g == 0 {
		k = h
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		k = h
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = k
	goto d
M:
	aY = m.Env.PyObject_GetAttr(m, p, Q)
	a = m.M
	e = aY
	goto p
N:
	if l == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if R == 0 {
		goto M
	}
	aU = m.T0[R].(func(*base.Module, int32, int32) int32)(m, p, Q)
	a = m.M
	e = aU
	goto p
n:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	p = z
	goto g
o:
	F = 0
	aN = m.G1
	aO = Fn11118(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aN+43907, F)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < F {
		goto N
	}
	if l2 != 0 {
		p = l
		goto g
	}
	if l != 0 {
		p = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, y+102398, b+32)
	a = m.M
	goto a
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto o
h:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aA = m.G1
	Fn10991(m, aA+43866, 508, aA+2375)
	a = m.M
	g = f
	h = 0
	goto c
l:
	t = 0
	u = I
	goto h
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap != 0 {
		goto Q
	}
	if 1073741823 < o {
		goto w
	}
	aq = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w == 0 {
		L = i
		goto x
	}
	j = i
b:
	s = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if s != 0 {
		goto R
	}
	t = j
	u = I
	goto h
S:
	ao = m.G1
	Fn10991(m, ao+43866, 506, ao+2375)
	a = m.M
	g = 0
	h = Z
	goto c
q:
	an = m.G1
	Fn10991(m, an+43866, 505, an+2375)
	a = m.M
	k = 0
	goto e
E:
	Z = 0
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < Z {
		goto S
	}
	ab = aa
	goto F
G:
	if 1073741823 < B {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
T:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483647), H)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto y
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if q == 0 {
		aB = H
		aC = 506
		goto L
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
	if v == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	if v != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	f = q
	goto s
H:
	J = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		g = J
		h = J
		goto c
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
	g = K
	h = K
	goto c
I:
	bb = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	r = bb
	goto J
K:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[134])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ah == 0 {
		goto U
	}
	be = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	n = be
V:
	I = 0
	if n == I {
		goto l
	}
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[135])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aj == 0 {
		goto W
	}
	bi = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bi
X:
	if d == 0 {
		goto l
	}
	bk = m.G23
	if d == bk {
		goto z
	}
	bl = m.G24
	if d == bl {
		goto z
	}
	bm = m.G5
	if d != bm {
		goto Y
	}
z:
	bn = m.G23
	ap = base.B2i32(d == bn)
	goto v
U:
	bf = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	n = bf
	goto V
W:
	bj = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bj
	goto X
Y:
	ak = 0
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ak <= al {
		ap = al
		goto v
	}
	t = ak
	u = d
	goto h
x:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = L
	goto b
Q:
	if 1073741823 < o {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		j = d
		goto b
	}
	L = d
	goto x
R:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = f
	g = f
	h = s
	goto c
}
func Fn11805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, Q, R, j, bb, I, J, S, T, U, bc, V, bd, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, C, ag, D, be, bf, bg int32
	var c, ah, bh, K, bi, u, ai, aj, bj, bk, bl, ak, h, bm, al, bn int32
	var am, bo, bp, d, an, ao, ap, bq, aq, br, ar, bs, bt, E, as, o int32
	var f, at, au, bu, av, L, bv, bw, N, aw, bx, by, bz, bA, ax, ay int32
	var v, az, aA, aB, aC, aD, bB, aE, bC, aF, bD, bE, e, aG, bF, bG int32
	var aH, w, aI, O, aJ, aK, aL, aM, bH, bI, aN, aO, aP, aQ, aR, aS int32
	var aT, i, k, l, n, aU, aV, x, q, r, s, aW, aX, aY, aZ, y int32
	var t, a0, P, z, A, a1, a2, p, F, a3, a4, a5, a6, G, bJ, bK int32
	var bL, a7, a8, a9, B int32
	var bM int64
	_, _ = bg, bL
	H = 0
	ba = m.G0
	b = ba - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	Q = 1
	if Q < l2 {
		goto y
	}
	R = Q
z:
	j = m.Env.PyTuple_FromArray(m, l1+4, R+-1)
	a = m.M
	if j == 0 {
		B = H
		goto c
	}
	bb = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	if l2 == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
A:
	T = 1
	if l2 < T {
		goto C
	}
	U = T
D:
	bc = m.G1
	V = 0
	bd = Fn11740(m, l3, l1+l2<<2, b+56, 0, b+52, U, I, bc+44838, V)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd < V {
		goto E
	}
	if 0 < l2 {
		c = g
		goto f
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto F
	}
	X = l2
	Y = W
G:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto G
	}
	ab = Z
F:
	if uint32(l2+6) < 7 {
		c = g
		goto f
	}
	ac = ab + -1
H:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto H
	}
	c = g
f:
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[137])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bh, K, bi)
	a = m.M
	if u == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		h = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	h = u
k:
	bm = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto J
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	d = bo
K:
	if d != 0 {
		goto L
	}
	an = 0
	i = h
	k = an
	l = 444
	n = an
b:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if k == 0 {
		y = l
		t = n
		goto d
	}
	x = k
	q = l
	r = 0
	s = n
m:
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if r == 0 {
		y = q
		t = s
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		y = q
		t = s
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		y = q
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = q
	t = s
d:
	a0 = m.G1
	Fn11657(m, a0+44819, y, a0+2701)
	a = m.M
	P = 0
	if t == P {
		p = P
		goto e
	}
	z = P
	A = t
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		p = z
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		p = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = z
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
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
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		B = p
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		B = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	B = p
c:
	m.G0 = b + 64
	return B
y:
	R = l2
	goto z
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a9 = m.G1
	Fn11657(m, a9+44819, 443, a9+2701)
	a = m.M
	B = H
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 44838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, G+102398, b+32)
	a = m.M
	goto a
i:
	if l2 < 1 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto f
C:
	U = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 44838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, D+102398, b)
	a = m.M
	goto a
q:
	aT = m.G1
	Fn11657(m, aT+44819, 444, aT+2701)
	a = m.M
	p = 0
	goto e
I:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto O
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aj, bk)
	a = m.M
	if bl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ak = Fn11664(m, K)
	a = m.M
	if ak == 0 {
		goto q
	}
	h = ak
	goto k
J:
	bp = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	d = bp
	goto K
L:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[140])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ar == 0 {
		goto P
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	E = bs
Q:
	if E != 0 {
		goto R
	}
	as = 0
	x = d
	q = 444
	r = as
	s = as
	goto m
P:
	bt = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	E = bt
	goto Q
R:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		i = E
		k = d
		l = 444
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	f = m.Env.PyNumber_Add(m, o, j)
	a = m.M
	if f == 0 {
		x = d
		q = 444
		r = o
		s = 0
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	if av == 0 {
		goto S
	}
	L = 444
	bv = m.G1
	bw = m.Env.Py_EnterRecursiveCall(m, bv+10679)
	a = m.M
	if bw == 0 {
		goto T
	}
	i = f
	k = d
	l = L
	n = 0
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
U:
	bB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[141])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aF == 0 {
		goto V
	}
	bD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	e = bD
W:
	if e != 0 {
		goto X
	}
	aM = 0
Y:
	i = c
	k = aM
	l = 445
	n = v
	goto b
S:
	ax = 0
	ay = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if ay != 0 {
		v = ay
		goto t
	}
	i = f
	k = d
	l = 444
	n = ax
	goto b
T:
	N = 0
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, d, f, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		v = aw
		goto t
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx != 0 {
		i = f
		k = d
		l = L
		n = N
		goto b
	}
	by = m.G1
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+42561)
	a = m.M
	i = f
	k = d
	l = L
	n = N
	goto b
V:
	bE = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	e = bE
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if aN != 0 {
		z = aN
		A = v
		goto o
	}
	aS = m.G1
	Fn11657(m, aS+44819, 445, aS+2701)
	a = m.M
	z = 0
	A = v
	goto o
X:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aH = 0
	w = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto h
	}
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		aK = O
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ
ab:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if w != 0 {
		goto Z
	}
	aM = aH
	goto Y
}
func Fn12051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, B, J, Z, a9, ba, K, aa, L, N, O, P, ab int32
	var Q, ac, R, bb, ad, ae, af, S, ag, T, ah, ai, bc, t, aj, ak int32
	var al, am, an, ao, ap, aq, C, ar, D, bd, be, bf, c, bg, u, bh int32
	var bi, U, bj, bk, bl, bm, as, f, bn, bo, bp, bq, br, V, at, au int32
	var E, av, aw, bs, W, bt, v, ax, ay, bu, bv, bw, az, g, bx, aA int32
	var by, aB, bz, bA, w, aC, aD, d, q, bB, bC, n, aE, aF, aG, bD int32
	var F, bE, bF, bG, aH, e, aI, aJ, bH, G, bI, bJ, bK, aK, h, aL int32
	var bL, bM, aM, bN, bO, X, aN, aO, aP, aQ, x, aR, aS, aT, aU, y int32
	var bP, bQ, z, aV, aW, aX, aY, r, s, aZ, i, j, k, l, a0, bR int32
	var o, p, a1, a2, H, bS, bT, bU, a3, bV, bW, bX, I, a4, a5, a6 int32
	var A int32
	var bY int64
	_, _, _ = bf, bU, bX
	Y = 0
	a7 = m.G0
	b = a7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == Y {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+102398, b)
	a = m.M
d:
	a6 = m.G1
	Fn12006(m, a6+83316, 26, a6+2673)
	a = m.M
	A = 0
e:
	m.G0 = b + 112
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3 + 83425
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, a3+102900, b+64)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 102944
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+102398, b+32)
	a = m.M
	goto c
f:
	bg = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[145])))
	bh = m.G5
	if u != bh {
		goto A
	}
	bi = m.G5
	if c != bi {
		goto g
	}
h:
	aw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	W = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[147])))
	bt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, W, bt)
	a = m.M
	if v == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		g = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
	g = v
m:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[145])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto C
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	w = bz
D:
	if w != 0 {
		goto E
	}
	aE = g
	aF = 28
F:
	aG = 0
	i = aE
	j = aG
	k = aG
	l = aF
a:
	Fn11996(m, i)
	a = m.M
	Fn11996(m, j)
	a = m.M
	Fn11996(m, k)
	a = m.M
	a0 = m.G1
	Fn12006(m, a0+83316, l, a0+2673)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = bR
	p = 0
i:
	if o == 0 {
		A = p
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		A = p
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = p
	goto e
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	c = C
	goto f
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba&4 == 0 {
		goto H
	}
	K = l2 << 2
	aa = l1 + K
	L = b + 96 + K
	N = 0
I:
	O = N << 2
	P = *(*int32)(unsafe.Add(a, uint32(l3+16+O)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if ab == 0 {
		goto J
	}
	Q = L + 4
	ac = ab
	R = b + 84 + K
K:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bb == P {
		goto L
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ae != 0 {
		Q = Q + ad
		ac = ae
		R = R + ad
		goto K
	}
J:
	af = Fn12052(m, P, b+96, L, b+88)
	a = m.M
	if af != 1 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(aa+O)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
O:
	ai = N + 1
	if ai != B {
		N = ai
		goto I
	}
P:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 < l2 {
		c = t
		goto f
	}
	aj = (1 - l2) & 7
	if aj == 0 {
		ao = l2
		goto Q
	}
	ak = l2
	al = aj
R:
	if t == 0 {
		goto l
	}
	am = ak + 1
	an = al + -1
	if an != 0 {
		ak = am
		al = an
		goto R
	}
	ao = am
Q:
	if uint32(l2+6) < 7 {
		c = t
		goto f
	}
	ap = ao + -1
S:
	if t == 0 {
		goto l
	}
	aq = ap + 8
	if aq != 0 {
		ap = aq
		goto S
	}
	c = t
	goto f
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto k
M:
	if af != -1 {
		goto z
	}
	goto c
H:
	bc = Fn12053(m, l3, b+96, b+84, l2, B)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto P
L:
	T = *(*int32)(unsafe.Add(a, uint32(aa+O)))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto O
b:
	aZ = 0
	i = aZ
	j = aZ
	k = r
	l = s
	goto a
n:
	r = 0
	s = 28
	goto b
V:
	bD = m.G1
	F = m.Env.PyObject_Repr(m, n)
	a = m.M
	if F != 0 {
		goto W
	}
	i = q
	j = n
	k = 0
	l = d
	goto a
X:
	d = 30
	q = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[148])))
	n = Fn12009(m, bC)
	a = m.M
	if n != 0 {
		goto V
	}
	aE = q
	aF = d
	goto F
o:
	if av == 0 {
		goto X
	}
	goto h
g:
	as = 27
	f = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if f != 0 {
		goto Y
	}
	r = 0
	s = as
	goto b
A:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G22
	if U == bj {
		goto g
	}
	bk = m.G25
	if U != bk {
		goto Z
	}
	if c == u {
		goto h
	}
	goto g
Z:
	bl = m.G11
	if U != bl {
		goto g
	}
	if c == u {
		goto h
	}
	bm = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	av = base.B2i32(bm != 0)
	goto o
Y:
	bn = m.G23
	if f == bn {
		goto p
	}
	bo = m.G24
	if f == bo {
		goto p
	}
	bp = m.G5
	if f != bp {
		goto aa
	}
p:
	bq = m.G23
	V = base.B2i32(f == bq)
ab:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	E = 0
	if V < E {
		i = E
		j = E
		k = E
		l = as
		goto a
	}
	av = V
	goto o
aa:
	br = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	V = br
	goto ab
B:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ac
	}
	bu = m.G17
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ay, bv)
	a = m.M
	if bw == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	az = Fn12013(m, W)
	a = m.M
	if az == 0 {
		goto n
	}
	g = az
	goto m
C:
	bA = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	w = bA
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		o = c
		p = w
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		o = c
		p = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = c
	p = w
	goto i
W:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[149])))
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bG = m.G11
	if bF == bG {
		e = F
		goto r
	}
	aH = Fn12054(m, F, bE)
	a = m.M
	if aH != 0 {
		e = aH
		goto r
	}
	i = q
	j = n
	k = 0
	l = d
	goto a
r:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bH = m.G1
	G = m.Env.PyObject_Repr(m, c)
	a = m.M
	if G == 0 {
		i = q
		j = 0
		k = e
		l = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[149])))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bK = m.G11
	if bJ == bK {
		h = G
		goto t
	}
	aK = Fn12054(m, G, bI)
	a = m.M
	if aK != 0 {
		h = aK
		goto t
	}
	i = q
	j = 0
	k = e
	l = d
	goto a
t:
	aL = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = 25
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = 31
	aP = 2
	aQ = 7
	x = Fn12055(m, b+96, bN+bO+X, aN<<(uint(X)%32)>>(uint(aO)%32)+int32(uint32(aN)>>(uint(aP)%32))&aQ|(aM<<(uint(X)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ))
	a = m.M
	if x == 0 {
		i = q
		j = h
		k = e
		l = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bP = m.G4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	z = Fn12032(m, bQ, b+92)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if z == 0 {
		r = y
		s = d
		goto b
	}
	Fn12056(m, z)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		r = y
		s = d
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		r = y
		s = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = y
	s = d
	goto b
}
