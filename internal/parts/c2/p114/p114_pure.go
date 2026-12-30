//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p113"
	"unsafe"
)

func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a6, b, D, E, F, X, G, Y, H, Z, I, aa, J, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, h, bb, K, bc, L, bd, N, be, l, af int32
	var O, P, ag, Q, ah, R, ai, S, aj, bf, ak, bg, al, i, bh, am int32
	var an, bi, bj, bk, e, ao, n, T, U, V, W, ap, bl, aq, ar, d int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, o, bp, bq int32
	var aB, br, p, aC, aD, j, aE, aF, aG, aH, aI, aJ, f, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, v, w, bs, bt int32
	var bu, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, B, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, g int64
	_, _, _, _ = bh, bk, bm, bu
	C = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	D = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == C {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 15815
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = i + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+122245, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a4 = m.G1
	Fn256(m, a4+15781, 79, a4+3800)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 15815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+122245, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bl != 56 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = ar
	d = *(*int32)(unsafe.Add(a, uint32(aq+899572+ar<<2)+908))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bm = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
J:
	bo = m.G2
	o = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	p = Fn365(m, bp, bo+20, bq, c, aB, aB, br)
	a = m.M
	if p == 0 {
		j = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		f = p
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto w
	}
	f = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = f
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto c
p:
	switch l2 + -4 {
	case 0:
		O = C
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn354(m, l3, l1+l2<<2, b+64, b+96, l2, E, a7+15815)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		h = ac
		goto L
	}
	a9 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	h = ae
L:
	if 3 < uint32(l2) {
		e = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	v = l2
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto s
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto t
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto u
N:
	K = l2 + 1
	if K == 4 {
		e = h
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bc == 0 {
		v = K
		goto d
	}
	L = l2 + 2
	if L == 4 {
		e = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bd == 0 {
		v = L
		goto d
	}
	N = l2 + 3
	if N == 4 {
		e = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if be == 0 {
		v = N
		goto d
	}
	e = h
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if O != 0 {
		e = O
		goto a
	}
	bf = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	e = al
	goto a
K:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	O = l
	goto x
A:
	am = i + 6849
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	f = aJ
	goto e
k:
	aE = m.G1
	Fn256(m, aE+15781, 79, aE+3800)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		f = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 0
	if aG != 0 {
		f = aH
		goto e
	}
	aI = j
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto k
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, C, a3, n, D, U, a4, a5, E, V, F, G, H, W, X int32
	var I, Y, J, a6, Z, aa, a7, a8, K, ab, L, ac, a9, ad, ba, bb int32
	var ae, bc, af, bd, ag, o, ah, be, ai, bf, aj, p, ak, bg, al, bh int32
	var am, q, an, ao, N, O, bi, ap, aq, P, f, g, bj, bk, bl, bm int32
	var ar, Q, as, bn, h, bo, at, bp, au, bq, r, d, s, t, br, av int32
	var i, bs, aw, bt, u, bu, bv, bw, bx, c, R, ax, S, by, e, ay int32
	var bz, bA, az, aA, aB, aC, aD, aE, aF, T, aG, aH, aI, aJ, j, aK int32
	var aL, aM, aN, v, aO, aP, w, aQ, aR, k, x, bB, bC, bD, y, aS int32
	var aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, l int32
	var a1, bE, bF int64
	_, _ = bw, bD
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	C = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122704
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+122245, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a0 = m.G1
	Fn646(m, a0+70360, 359, a0+3939)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+122245, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
m:
	if c == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		S = R
		goto y
	}
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	S = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[12])))
	if e == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
A:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[13])))
	az = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if az == 0 {
		goto a
	}
	j = az
B:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		l = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		l = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto e
C:
	bx = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	c = bx
	goto m
f:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto C
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	c = bt
	goto m
k:
	if l2 != 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h < 1073741824 {
		goto E
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
F:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
s:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	d = r
	s = r
	t = r
	goto f
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&4 == 0 {
		goto G
	}
	E = l2 << 2
	V = l1 + E
	F = b + 64 + E
	G = 0
H:
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto I
	}
	I = b + 96 + E
	Y = X
	J = F + 4
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 == W {
		goto K
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa != 0 {
		I = I + Z
		Y = aa
		J = J + Z
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a7 = m.G1
	a8 = Fn693(m, W, b+64, F, b+124, a7+70493)
	a = m.M
	switch a8 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto L
	}
t:
	ad = G + 1
	if ad != n {
		G = ad
		goto H
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		o = ae
		goto N
	}
	bc = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < af {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	o = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		p = ah
		goto P
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	p = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		q = ak
		goto R
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto S
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	q = am
R:
	if 0 < l2 {
		d = o
		s = q
		t = p
		goto f
	}
	an = (1 - l2) & 3
	if an == 0 {
		P = l2
		goto T
	}
	ao = an
	N = b + 96 + l2<<2
	O = l2
U:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if bi == 0 {
		k = O
		goto b
	}
	ap = O + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		N = N + 4
		O = ap
		goto U
	}
	P = ap
T:
	if uint32(l2+2) < 3 {
		d = o
		s = q
		t = p
		goto f
	}
	f = b + 96 + P<<2
	g = P
V:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		k = g
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bk != 0 {
		goto W
	}
	k = g + 1
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
G:
	ba = m.G1
	bb = Fn694(m, l3, b+64, b+96, l2, n, ba+70493, 1)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto M
L:
	L = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a9<<2))) = L
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	goto t
W:
	bl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bm == 0 {
		goto x
	}
	ar = g + 4
	if ar != 1 {
		f = f + 16
		g = ar
		goto V
	}
	d = o
	s = q
	t = p
	goto f
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if 1073741821 < h {
		goto s
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = h + 3
	goto s
E:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if h != 1073741823 {
		goto aa
	}
	goto F
a:
	aJ = m.G1
	Fn646(m, aJ+70360, 367, aJ+3939)
	a = m.M
	j = 0
	goto B
z:
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aH = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ab:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 40009
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27185
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 6388
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+122245, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn750(m, a0+39971, 293, a0+3987)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 40009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+122245, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn797(m, ab, b+64, F, b+124, a6+40009)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[18])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn798(m, l3, b+64, b+96, l2, i, a9+40009, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[18])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 6849
	goto y
z:
	aP = 2
	goto A
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27185
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 6388
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+122245, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn750(m, a0+39568, 312, a0+3987)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+122245, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn797(m, ab, b+64, F, b+124, a6+39606)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[18])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn798(m, l3, b+64, b+96, l2, i, a9+39606, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[18])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 6849
	goto y
z:
	aP = 2
	goto A
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, bI, b, bJ, am, an, aF, bK, bL, p, O, bM, bN, bO, P, aG int32
	var z, aH, j, aI, Q, bP, bQ, bR, aJ, aK, bS, aL, bT, aM, bU, bV int32
	var f, aN, aO, bW, bX, aP, aQ, aR, R, bY, aS, aT, aU, bZ, ao, S int32
	var T, U, aV, V, c, A, aW, h, i, k, b0, b1, aX, b2, ap, aY int32
	var aq, aZ, a0, ar, as, a1, a2, b3, b4, b5, a3, a4, a5, a6, W, g int32
	var a7, a8, b6, a9, b7, ba, b8, b9, d, bb, ca, cb, bc, bd, be, bf int32
	var X, cc, bg, cd, Y, Z, at, aa, bh, e, ab, B, l, q, ce, cf int32
	var bi, cg, au, bj, av, bk, aw, bl, ax, bm, bn, ch, ci, cj, bo, bp int32
	var ac, bq, br, bs, ck, ay, C, az, aA, aB, aC, bt, bu, ad, ae, af int32
	var ag, ah, D, E, F, G, H, bv, bw, r, s, t, u, bx, by, I int32
	var J, K, bz, cl, aD, ai, aj, ak, bA, v, w, x, y, bB, bC, bD int32
	var bE, n, o, al, bF, bG, bH, L, N int32
	var cm int64
	_, _ = bO, bR
	aE = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	bJ = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == aE {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 122704
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, Q+122245, b)
	a = m.M
a:
	bH = m.G1
	Fn1178(m, bH+26393, 58, bH+3178)
	a = m.M
	L = b
	N = 0
c:
	m.G0 = L + 80
	return N
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if al == 0 {
		L = n
		N = o
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		L = n
		N = o
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		L = n
		N = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	L = n
	N = o
	goto c
E:
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[20])))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto F
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, z, aL)
	a = m.M
	f = bU
G:
	if f != 0 {
		goto H
	}
	aN = 0
	I = aN
	J = aN
	K = 67
d:
	bz = m.G1
	Fn1178(m, bz+26393, K, bz+3178)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = cl
	ai = I
	aj = J
	ak = 0
I:
	if 1073741823 < aD {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	bA = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = ai
	w = b
	x = aj
	y = ak
g:
	if v == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if x == 0 {
		n = w
		o = y
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		n = w
		o = y
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		n = w
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	goto b
J:
	if p == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	aH = 0
	j = m.Env.PySet_New(m, aH)
	a = m.M
	if j != 0 {
		goto E
	}
	aI = m.G1
	Fn1178(m, aI+26393, 65, aI+3178)
	a = m.M
	n = b
	o = aH
	goto b
r:
	if l2 != 1 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	z = P
	goto i
s:
	bK = m.G1
	bL = Fn1224(m, l3, l1+l2<<2, b+64, b+76, l2, am, bK+26556)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto J
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 122704
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, O+122245, b+32)
	a = m.M
	goto a
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto s
F:
	bV = m.Env.PyObject_GetAttr(m, z, aL)
	a = m.M
	f = bV
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G28
	if aO == bW {
		goto M
	}
	bX = m.G29
	if aO != bX {
		goto N
	}
M:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto O
	}
	V = 0
	c = f
	A = 0
j:
	aW = 0
	h = aW
	i = aW
	k = V
k:
	if A != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G28
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 != b1 {
		goto Q
	}
	if aX <= k {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b2+k<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aY < 1073741824 {
		a0 = aY
		ar = ap
		goto t
	}
	as = ap
u:
	W = k + 1
	g = as
R:
	if h == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	b6 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[21])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ba == 0 {
		goto S
	}
	b8 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, g, a9)
	a = m.M
	d = b8
T:
	if d != 0 {
		goto U
	}
	D = 0
	E = g
	F = i
	G = 68
	H = c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = D
	s = E
	t = F
	u = G
m:
	if r == 0 {
		I = s
		J = t
		K = u
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		I = s
		J = t
		K = u
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		I = s
		J = t
		K = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	goto d
n:
	if ah == 0 {
		r = ad
		s = ae
		t = af
		u = ag
		goto m
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto v
o:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ad = ay
	ae = aC
	af = az
	ag = aA
	ah = aB
	goto n
x:
	if 1073741823 < ao {
		V = S
		c = T
		A = U
		goto j
	}
	aV = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		V = S
		c = T
		A = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	c = T
	A = U
	goto j
N:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto V
	}
	aT = 0
W:
	aU = 0
	ay = 0
	C = f
	az = aU
	aA = 67
	aB = aT
	aC = aU
	goto o
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 0
	ao = aQ
	S = aR
	T = f
	U = aR
	goto x
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = bZ
	S = -1
	T = R
	U = aS
	goto x
V:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aS != 0 {
		goto X
	}
	aT = R
	goto W
Y:
	ad = e
	ae = g
	af = ac
	ag = 69
	ah = c
	goto n
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 <= 1073741823 {
		goto Z
	}
	v = h
	w = b
	x = i
	y = j
	goto g
P:
	a1 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a1 != 0 {
		W = k
		g = a1
		goto R
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	b3 = m.G18
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1230(m, a2, b4)
	a = m.M
	if b5 != 0 {
		goto aa
	}
	D = 0
	E = h
	F = i
	G = 67
	H = c
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	as = ar
	goto u
Q:
	if aX <= k {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		as = aq
		goto u
	}
	a0 = aZ
	ar = aq
	goto t
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
Z:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	aD = a6
	ai = h
	aj = i
	ak = j
	goto I
S:
	b9 = m.Env.PyObject_GetAttr(m, g, a9)
	a = m.M
	d = b9
	goto T
U:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G28
	if bb == ca {
		goto ab
	}
	cb = m.G29
	if bb != cb {
		goto ac
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto ad
	}
	e = d
	ab = 0
	B = 0
p:
	l = i
	q = ab
ae:
	if B != 0 {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G28
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ce != cf {
		goto ag
	}
	if bi <= q {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cg+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	if bj < 1073741824 {
		aw = au
		bl = bj
		goto z
	}
	ax = au
A:
	ac = ax
	bq = q + 1
ah:
	if l == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ck = m.Env.PySet_Add(m, j, ac)
	a = m.M
	if ck != -1 {
		l = ac
		q = bq
		goto ae
	}
	goto Y
B:
	if 1073741823 < at {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	bh = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = Y
	ab = Z
	B = aa
	goto p
ac:
	bf = 68
	X = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if X != 0 {
		goto ai
	}
	ay = 0
	C = d
	az = i
	aA = bf
	aB = c
	aC = g
	goto o
ad:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = 0
	Y = d
	Z = be
	at = bd
	aa = be
	goto B
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if bg == 0 {
		ay = X
		C = d
		az = i
		aA = bf
		aB = c
		aC = g
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = X
	Z = -1
	at = cd
	aa = bg
	goto B
f:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		h = g
		i = l
		k = W
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		h = g
		i = l
		k = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	i = l
	k = W
	goto k
af:
	bm = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bm != 0 {
		ac = bm
		bq = q
		goto ah
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto f
	}
	ch = m.G18
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn1230(m, bn, ci)
	a = m.M
	if cj != 0 {
		goto aj
	}
	ad = e
	ae = g
	af = l
	ag = 68
	ah = c
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	ax = aw
	goto A
ag:
	if bi <= q {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		ax = av
		goto A
	}
	aw = av
	bl = bk
	goto z
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, l, B, a1, a2, a3, C, S int32
	var s, T, D, U, a4, V, W, t, a5, E, a6, a7, a8, X, Y, a9 int32
	var Z, aa, ab, ac, ad, ae, c, af, ag, ba, J, bb, u, ah, ai, bc int32
	var bd, be, aj, h, bf, ak, bg, al, bh, bi, i, F, am, bj, bk, K int32
	var L, an, ao, ap, aq, o, v, ar, as, bl, g, at, au, av, aw, p int32
	var d, ax, bm, bn, bo, ay, bp, bq, br, az, bs, bt, bu, w, aA, bv int32
	var bw, bx, by, q, x, bz, bA, N, O, aB, aC, aD, aE, aF, y, r int32
	var aG, j, aH, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, P, aR, e int32
	var f, aS, k, n, aT, aU, G, aV, aW, A int32
	var bB int64
	_, _, _ = a3, a5, a8
	Q = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aY = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == Q {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 42816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122704
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, E+122245, b)
	a = m.M
b:
	ae = m.G1
	Fn2115(m, ae+42786, 60, ae+2373)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		A = k
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto e
a:
	aS = m.G1
	Fn2115(m, aS+42786, e, aS+2373)
	a = m.M
	k = 0
	n = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
z:
	ag = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if u == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	h = u
n:
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[27])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto B
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	i = bh
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	am = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G27
	if bj == bk {
		goto E
	}
	o = 0
	v = i
	ar = b + 60
	as = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	g = Fn2107(m, v, ar, as)
	a = m.M
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 63
	if g == 0 {
		e = p
		f = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ax = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[28])))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto d
	}
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[31])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto d
	}
	az = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	bt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	bu = m.Env.PyDict_SetItem(m, d, bs, bt)
	a = m.M
	if bu < 0 {
		goto d
	}
	w = m.G1
	aA = 0
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	q = Fn2112(m, w+762576, aA, bv, c, bw, bx, by)
	a = m.M
	if q == aA {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G27
	if bz == bA {
		goto G
	}
	aF = b + 60
	y = g
	r = 0
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn2107(m, y, aF, aG)
	a = m.M
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		e = p
		f = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	Z = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = 60
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		e = aa
		f = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	e = aa
	f = ad
	goto a
I:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	T = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	if U < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a4 != 12 {
		goto s
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[24]))) = W
	t = *(*int32)(unsafe.Add(a, uint32(V+914132+W<<2)+548))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a5 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	aZ = m.G1
	a0 = Fn2223(m, l3, l1+l2<<2, b+56, b+52, l2, H, aZ+42816)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 42816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, B+122245, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ai, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	e = 63
	f = c
	goto a
t:
	aj = Fn2118(m, J)
	a = m.M
	if aj != 0 {
		h = aj
		goto n
	}
	e = 63
	f = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bi = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	i = bi
	goto C
D:
	P = 63
	if 1073741823 < F {
		e = P
		f = c
		goto a
	}
	aR = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = c
	goto a
E:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = L
	v = K
	ar = b + 56
	as = 2
	goto F
d:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		e = p
		f = c
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = p
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = p
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
	f = c
	goto a
G:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
O:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
P:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aF = b + 56
	y = N
	r = O
	aG = 2
	goto H
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, a8, ah, K, ai, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+122245, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn2452(m, aI+9651, 27, aI+2445)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+122245, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G25
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G25
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G22
	if base.F64_lt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn2566(m, l3, U, b+56, E, b+72, l2, r, aQ+9660, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn2566(m, l3, U, b+56, B, b+72, l2, r, aL+9660, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G21
	h = bF
	goto k
q:
	bE = m.G22
	if ay < 0 {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn2452(m, aw+9651, 29, aw+2445)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G21
	e = bD
	goto a
y:
	a6 = m.G24
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G24
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G24
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G22
	if base.F64_lt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G22
	if base.F64_lt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G22
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = a4
	goto a
S:
	a5 = m.G22
	if af == 0 {
		e = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G26
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G26
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G21
	bm = m.G22
	if ap < 0 {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G25
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G22
	if base.F64_gt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	a8 = m.G22
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		h = a8
		goto k
	}
	if uint32(K) < uint32(ai) {
		goto i
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G22
	if base.F64_gt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	bf = m.G22
	if 1 < uint32(ao) {
		e = bf
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
Z:
	if ao == 0 {
		goto b
	}
	bg = m.G22
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bg
	goto a
T:
	bn = m.G30
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G30
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G22
	if t != 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G31
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G31
	if au != bx {
		goto af
	}
	by = Fn2568(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G31
	if ar != bu {
		goto c
	}
	bv = Fn2567(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G22
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 0 {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G30
	if au != bz {
		goto c
	}
	bA = Fn2569(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, a9, ah, K, ai int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+122245, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn2452(m, aI+64838, 31, aI+2445)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+122245, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G25
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G25
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G22
	if base.F64_le(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn2566(m, l3, U, b+56, E, b+72, l2, r, aQ+64847, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn2566(m, l3, U, b+56, B, b+72, l2, r, aL+64847, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G21
	f = bL
	goto e
q:
	bK = m.G22
	if ay < 1 {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G22
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn2452(m, aw+64838, 33, aw+2445)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(1))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G31
	if k != bB {
		goto c
	}
	bC = m.G22
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G31
	if au != bD {
		goto M
	}
	bE = Fn2577(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G31
	if ar != bz {
		goto c
	}
	bA = Fn2576(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G21
	d = by
	goto a
y:
	a6 = m.G24
	if k != a6 {
		goto O
	}
	a7 = m.G22
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G24
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G22
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G24
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G22
	if base.F64_le(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G22
	if base.F64_le(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G22
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	d = a4
	goto a
V:
	a5 = m.G22
	if af == 0 {
		d = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bj = m.G26
	if k != bj {
		goto W
	}
	bk = m.G22
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G26
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G21
	bp = m.G22
	if ap < 1 {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G25
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G22
	if base.F64_ge(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	a9 = m.G22
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		f = a9
		goto e
	}
	if uint32(K) < uint32(ai) {
		goto p
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G22
	if base.F64_ge(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	bh = m.G22
	if 1 < uint32(ao) {
		d = bh
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ac:
	if ao == 0 {
		goto b
	}
	bi = m.G22
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = bi
	goto a
W:
	bq = m.G30
	if k != bq {
		goto L
	}
	br = m.G22
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G30
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G22
	if t != 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G22
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 1 {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G30
	if au != bF {
		goto c
	}
	bG = Fn2578(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, ah, K, ai, a9 int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+122245, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn2452(m, aI+65617, 43, aI+2445)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+122245, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G25
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G25
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G22
	if base.F64_ge(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn2566(m, l3, U, b+56, E, b+72, l2, r, aQ+65626, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn2566(m, l3, U, b+56, B, b+72, l2, r, aL+65626, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G21
	f = bL
	goto e
q:
	bK = m.G22
	if -1 < ay {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G22
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn2452(m, aw+65617, 45, aw+2445)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G31
	if k != bB {
		goto c
	}
	bC = m.G22
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G31
	if au != bD {
		goto M
	}
	bE = Fn2589(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G31
	if ar != bz {
		goto c
	}
	bA = Fn2588(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G21
	d = by
	goto a
y:
	a6 = m.G24
	if k != a6 {
		goto O
	}
	a7 = m.G22
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G24
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G22
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G24
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G22
	if base.F64_ge(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G22
	if base.F64_ge(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	a4 = m.G22
	if 1 < uint32(af) {
		d = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
V:
	if af == 0 {
		goto b
	}
	a5 = m.G22
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = a5
	goto a
O:
	bj = m.G26
	if k != bj {
		goto W
	}
	bk = m.G22
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G26
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G21
	bp = m.G22
	if -1 < ap {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G25
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G22
	if base.F64_le(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto p
	}
	a9 = m.G22
	if uint32(K) < uint32(ai) {
		f = a9
		goto e
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G22
	if base.F64_le(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ao) {
		goto b
	}
	bh = m.G22
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		d = bh
		goto a
	}
	goto c
ac:
	bi = m.G22
	if ao == 0 {
		d = bi
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bq = m.G30
	if k != bq {
		goto L
	}
	br = m.G22
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G30
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G22
	if t == 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G22
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if -1 < at {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G30
	if au != bF {
		goto c
	}
	bG = Fn2590(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn2591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, ah, K, ai, a8, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+122245, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn2452(m, aI+10426, 47, aI+2445)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+122245, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G25
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G25
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G22
	if base.F64_gt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn2566(m, l3, U, b+56, E, b+72, l2, r, aQ+10435, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn2566(m, l3, U, b+56, B, b+72, l2, r, aL+10435, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G21
	h = bF
	goto k
q:
	bE = m.G22
	if 0 < ay {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn2452(m, aw+10426, 49, aw+2445)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G21
	e = bD
	goto a
y:
	a6 = m.G24
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G24
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G24
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G22
	if base.F64_gt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G22
	if base.F64_gt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	a4 = m.G22
	if 1 < uint32(af) {
		e = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
S:
	if af == 0 {
		goto b
	}
	a5 = m.G22
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a5
	goto a
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G26
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G26
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G21
	bm = m.G22
	if 0 < ap {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G25
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G22
	if base.F64_lt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto i
	}
	a8 = m.G22
	if uint32(K) < uint32(ai) {
		h = a8
		goto k
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G22
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(ao) {
		goto b
	}
	bf = m.G22
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		e = bf
		goto a
	}
	goto c
Z:
	bg = m.G22
	if ao == 0 {
		e = bg
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bn = m.G30
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G30
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G22
	if t == 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G31
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G31
	if au != bx {
		goto af
	}
	by = Fn2593(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G31
	if ar != bu {
		goto c
	}
	bv = Fn2592(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G22
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if 0 < at {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G30
	if au != bz {
		goto c
	}
	bA = Fn2594(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+122245, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn2452(m, a7+96628, 271, a7+2445)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 272
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn2427(m, j)
	a = m.M
	Fn2427(m, k)
	a = m.M
	Fn2427(m, l)
	a = m.M
	Fn2427(m, n)
	a = m.M
	Fn2427(m, i)
	a = m.M
	a3 = m.G1
	Fn2452(m, a3+96628, o, a3+2445)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[40])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn2566(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+97689, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+122245, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G26
	if bs == bt {
		c = z
		goto H
	}
	an = Fn2656(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 273
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G26
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn2656(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 274
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+70190, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[46])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 274
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12537)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+50997)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn2657(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 272
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+122245, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn2452(m, a7+96657, 302, a7+2445)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 303
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn2427(m, j)
	a = m.M
	Fn2427(m, k)
	a = m.M
	Fn2427(m, l)
	a = m.M
	Fn2427(m, n)
	a = m.M
	Fn2427(m, i)
	a = m.M
	a3 = m.G1
	Fn2452(m, a3+96657, o, a3+2445)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[40])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn2566(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+97689, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+122245, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G26
	if bs == bt {
		c = z
		goto H
	}
	an = Fn2656(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 304
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G26
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn2656(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 305
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+70190, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 305
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12537)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+50997)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn2657(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 303
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, n, bn, bo, o, K int32
	var an, ao, w, bp, bq, p, ap, aq, k, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var l, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn2709(m, aQ+50137, 420, aQ+4148)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+122245, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 422
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn2709(m, aE+50137, g, aE+4148)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	l = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = l
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn2835(m, l3, P, b+64, G, b+80, l2, t, aY+50192, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn2835(m, l3, P, b+64, D, b+80, l2, t, aT+50192, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn2709(m, aF+50137, 427, aF+4148)
	a = m.M
	l = 0
	goto k
F:
	a9 = m.G22
	if d == a9 {
		goto r
	}
	ba = m.G21
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G22
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		l = ah
		goto k
	}
	e = ag
	g = 424
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 423
	goto l
Q:
	bf = m.G22
	if f == bf {
		goto t
	}
	bg = m.G21
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G22
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 425
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 429
	q = Fn2899(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G26
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	n = 427
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	o = Fn2919(m, b+92, bo)
	a = m.M
	if o == 0 {
		e = ac
		g = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	p = Fn2720(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		e = w
		g = n
		goto a
	}
	k = 0
	Fn2757(m, p, k, k, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		e = k
		g = n
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		e = k
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = k
	g = n
	goto a
Y:
	am = Fn2859(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		l = av
		goto k
	}
	L = au
	goto l
}
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, l, bn, bo, n, K int32
	var an, ao, w, bp, bq, o, ap, aq, p, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var k, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn3186(m, aQ+50164, 161, aQ+2222)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+122245, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[62])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 163
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn3186(m, aE+50164, g, aE+2222)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	k = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = k
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = k
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn3269(m, l3, P, b+64, G, b+80, l2, t, aY+50192, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn3269(m, l3, P, b+64, D, b+80, l2, t, aT+50192, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn3186(m, aF+50164, 168, aF+2222)
	a = m.M
	k = 0
	goto k
F:
	a9 = m.G22
	if d == a9 {
		goto r
	}
	ba = m.G21
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G22
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		k = ah
		goto k
	}
	e = ag
	g = 165
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 164
	goto l
Q:
	bf = m.G22
	if f == bf {
		goto t
	}
	bg = m.G21
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G22
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 166
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 170
	q = Fn3296(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[64])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G26
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	l = 168
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[65])))
	n = Fn3315(m, b+92, bo)
	a = m.M
	if n == 0 {
		e = ac
		g = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = Fn3185(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		e = w
		g = l
		goto a
	}
	p = 0
	Fn3219(m, o, p, p)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		e = p
		g = l
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		e = p
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = p
	g = l
	goto a
Y:
	am = Fn3313(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		k = av
		goto k
	}
	L = au
	goto l
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, O, aY, u, P, D, Q, E, R, aZ, a0, F, S, G, T int32
	var v, a1, a2, a3, a4, a5, U, H, I, V, a6, W, X, J, i, j int32
	var a7, a8, a9, ba, Y, bb, Z, aa, d, bc, ab, bd, be, ac, K, f int32
	var bf, bg, bh, ad, ae, af, w, L, bi, bj, bk, ag, ah, bl, bm, c int32
	var ai, aj, k, ak, bn, al, bo, am, bp, bq, g, an, br, x, bs, bt int32
	var bu, ao, l, ap, aq, bv, bw, p, ar, as, bx, by, y, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, n, o, aE, N, aF, aG, aH, aI int32
	var aJ, aK, aL, e, aM, aN, q, r, aO, aP, h, z, aQ, aR, s, A int32
	var bz, bA, bB, B, aS, aT, C, aU, aV, aW, t int32
	var bC int64
	_, _ = a3, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+122245, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aW = m.G1
	Fn4444(m, aW+91175, 23, aW+2932)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+122245, b+32)
	a = m.M
	goto c
B:
	s = i + 2
	goto b
C:
	s = i + 3
	goto b
f:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[68])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ab == 0 {
		goto D
	}
	bd = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, aa)
	a = m.M
	ac = bd
E:
	K = 0
	if K <= ac {
		goto F
	}
	e = 24
a:
	aM = m.G1
	Fn4444(m, aM+91175, e, aM+2932)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		h = K
		goto h
	}
	q = K
	r = aN
m:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = q
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		t = h
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = h
	goto e
n:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 == 0 {
		s = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		s = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto J
	}
	s = i + 1
	goto b
y:
	a4 = m.G1
	a5 = Fn4485(m, l3, P, b+64, b+56, l2, u, a4+92332)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aZ = m.G1
	a0 = Fn4485(m, l3, P, b+64, b+56, l2, u, aZ+92332)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	be = m.Env.PyObject_SetAttr(m, d, Z, aa)
	a = m.M
	ac = be
	goto E
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		bf = m.G1
		bg = m.G6
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		m.Env.PyErr_SetString(m, bh, bf+50908)
		a = m.M
		e = 25
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[69])))
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
	if L != bi {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(w+ag)))
	if ah == 0 {
		goto o
	}
	bl = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ae, -2147483646, 0)
	a = m.M
	c = bl
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	k = 25
	if c == 0 {
		e = k
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
S:
	bn = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if am == 0 {
		goto T
	}
	bp = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bp
U:
	an = 0
	if g != 0 {
		goto V
	}
	n = 0
	o = an
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	N = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aG = N
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		e = k
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, w, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto R
P:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ag = bk
	goto Q
T:
	bq = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bq
	goto U
V:
	br = m.G1
	x = m.Env.PyObject_Repr(m, g)
	a = m.M
	if x == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[71])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = m.G26
	if bt == bu {
		l = x
		goto X
	}
	ao = Fn4486(m, x, bs)
	a = m.M
	if ao == 0 {
		goto r
	}
	l = ao
X:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[72])))
	p = m.Env.PyUnicode_Concat(m, bw, l)
	a = m.M
	if p == 0 {
		n = l
		o = an
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if y == 0 {
		e = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		q = aB
		r = d
		goto m
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	q = aD
	r = d
	goto m
r:
	n = 0
	o = g
	goto q
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a3, b, a4, C, D, N, a5, a6, k, x, a7, a8, a9, y, O int32
	var c, ba, P, bb, Q, bc, bd, z, be, bf, bg, R, S, bh, bi, T int32
	var U, bj, V, bk, W, bl, bm, d, X, bn, bo, bp, bq, Y, Z, aa int32
	var ab, ac, ad, E, br, bs, p, ae, af, bt, ag, bu, bv, r, bw, g int32
	var bx, ah, by, ai, bz, bA, h, F, bB, aj, bC, ak, bD, bE, i, bF int32
	var bG, A, l, al, am, an, ao, bH, ap, G, bI, aq, ar, n, s, as int32
	var at, au, t, av, aw, ax, ay, az, aA, aB, aC, bJ, aD, bK, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, H, aN, aO, o, q, aP, aQ, aR, aS int32
	var bL, aT, bM, aU, aV, aW, I, J, K, e, f, aX, u, v, aY, aZ int32
	var j, B, a0, a1, a2, w int32
	var bN int64
	_, _ = a9, bg
	L = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == L {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 122704
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+122245, b)
	a = m.M
b:
	a2 = m.G1
	Fn5641(m, a2+68332, 65, a2+2561)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
k:
	U = 0
	if U <= T {
		goto y
	}
	e = 0
	f = 66
a:
	aX = m.G1
	Fn5641(m, aX+68332, f, aX+2561)
	a = m.M
	u = U
	v = e
z:
	if v == 0 {
		j = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		j = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = j
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		w = j
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = j
	goto d
A:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, P, bh)
	a = m.M
	T = bi
	goto k
B:
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	ba = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if Q == 0 {
		goto A
	}
	bc = m.G5
	bd = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, bc)
	a = m.M
	T = bd
	goto k
i:
	if l2 != 1 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto f
j:
	a5 = m.G1
	a6 = Fn5725(m, l3, l1+l2<<2, b+64, b+60, l2, C, a5+68380)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 < 0 {
		goto B
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122704
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+122245, b+32)
	a = m.M
	goto b
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto j
l:
	u = p
	v = p
	goto z
y:
	bj = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if W == 0 {
		goto E
	}
	bl = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = bl
F:
	X = 67
	if d != 0 {
		goto G
	}
	e = 0
	f = X
	goto a
E:
	bm = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = bm
	goto F
G:
	bn = m.G22
	if d == bn {
		goto m
	}
	bo = m.G21
	if d == bo {
		goto m
	}
	bp = m.G5
	if d != bp {
		goto H
	}
m:
	bq = m.G22
	aa = base.B2i32(d == bq)
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if aa == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
K:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), E)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p != 0 {
		goto L
	}
	e = E
	f = 68
	goto a
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = J
	f = K
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bL = m.G5
	if o == 0 {
		e = bL
		f = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = m.G5
	if 1073741823 < aT {
		e = bM
		f = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 72
	aW = m.G5
	if aU != 0 {
		e = aW
		f = aV
		goto a
	}
	I = o
	J = aW
	K = aV
	goto g
M:
	o = i
	q = g
	goto e
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	o = i
	q = A
	goto e
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = Y
		f = X
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 67
	H = 0
	if aL == H {
		I = d
		J = H
		K = aM
		goto g
	}
	e = H
	f = aM
	goto a
H:
	Y = 0
	Z = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Z < Y {
		goto O
	}
	aa = Z
	goto I
J:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		j = aH
		goto c
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	j = aJ
	goto c
L:
	bt = m.G5
	if p == bt {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto l
P:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[77])))
	r = 72
	bw = m.G5
	g = Fn5632(m, bv)
	a = m.M
	if g == 0 {
		e = bw
		f = r
		goto a
	}
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	h = bz
R:
	F = 0
	if h == F {
		o = F
		q = g
		goto e
	}
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto S
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	i = bD
T:
	if i == 0 {
		o = F
		q = g
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G27
	if bF != bG {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bH = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[80])))
	if ap == 0 {
		goto N
	}
	ar = b + 64
	n = ap
	s = A
	as = l
	at = 2
X:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
Y:
	t = m.Env.PyObject_Vectorcall(m, s, ar, at, n)
	a = m.M
	Fn5618(m, as)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bJ = m.G5
	if t == 0 {
		e = bJ
		f = r
		goto a
	}
	Fn5735(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = m.G5
	if 1073741823 < aD {
		e = bK
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	aF = 72
	aG = m.G5
	if aE == 0 {
		I = t
		J = aG
		K = aF
		goto g
	}
	e = aG
	f = aF
	goto a
Q:
	bA = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	h = bA
	goto R
S:
	bE = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	i = bE
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80])))
	if aq == G {
		goto M
	}
	ar = b + 68
	n = aq
	s = g
	as = G
	at = -2147483647
	goto X
}
func Fn5970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, H, P, bg, bh, bi, p, af, Q, bj, bk, c, v, ag, ah, ai int32
	var bl, R, bm, w, aj, ak, bn, bo, bp, al, k, am, bq, S, br, x int32
	var an, ao, bs, bt, bu, ap, q, aq, bv, T, bw, y, ar, as, bx, by int32
	var bz, at, I, b, au, bA, U, av, bB, V, bC, W, aw, bD, X, bE int32
	var Y, ax, bF, J, ay, bG, Z, az, bH, aa, bI, z, aA, aB, bJ, bK int32
	var bL, aC, e, bM, aD, bN, aE, bO, bP, j, aF, aG, aH, bQ, bR, f int32
	var bS, bT, bU, bV, bW, ab, aI, aJ, aK, aL, aM, bX, ac, bY, A, aN int32
	var aO, bZ, b0, b1, aP, g, b2, aQ, b3, aR, b4, b5, d, aS, aT, aU int32
	var K, aV, b6, b7, L, N, aW, aX, aY, aZ, a0, h, i, a1, a2, a3 int32
	var r, B, C, l, a4, a5, a6, a7, ad, s, t, u, a8, a9, O, D int32
	var ba, ae, E, F, bb, bc, n, o, bd, be, G int32
	bf = m.G0
	H = bf - 16
	m.G0 = H
	P = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	p = Fn5776(m, bh, H+12, 1, bi, 2)
	a = m.M
	if p != 0 {
		goto D
	}
	af = m.G1
	Fn5788(m, af+24451, 818, af+2753)
	a = m.M
	G = 0
b:
	m.G0 = H + 16
	return G
D:
	Q = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[81])))
	c = Fn5777(m, p, bk)
	a = m.M
	if c != 0 {
		goto E
	}
	a2 = p
	a3 = 818
F:
	r = a2
	B = Q
	C = a3
	l = 0
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if l == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ad = 0
	if B == ad {
		O = C
		D = ad
		goto f
	}
	s = B
	t = C
	u = ad
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		O = t
		D = u
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		O = t
		D = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = t
	D = u
f:
	ba = m.G1
	Fn5788(m, ba+24451, O, ba+2753)
	a = m.M
	ae = 0
	if c == ae {
		n = ae
		o = D
		goto h
	}
	E = ae
	F = D
k:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		n = E
		o = F
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		n = E
		o = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	o = F
h:
	if o == 0 {
		G = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		G = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		G = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = n
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ai = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	bm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bl, R, bm)
	a = m.M
	if w == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	k = w
m:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if x == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		q = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	q = x
n:
	aq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[84])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[87])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if y == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		I = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	I = y
o:
	b = m.Env.PyList_New(m, int32(7))
	a = m.M
	if b != 0 {
		goto J
	}
	r = k
	B = I
	C = 820
	l = q
	goto d
a:
	a1 = m.G1
	Fn5788(m, a1+24451, h, a1+2753)
	a = m.M
	E = 0
	F = i
	goto k
p:
	h = 821
	i = 0
	goto a
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto K
	}
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ak, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	al = Fn5791(m, R)
	a = m.M
	if al == 0 {
		goto p
	}
	k = al
	goto m
q:
	a2 = k
	a3 = 825
	goto F
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto L
	}
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ap = Fn5791(m, S)
	a = m.M
	if ap == 0 {
		goto q
	}
	q = ap
	goto n
I:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, as, by)
	a = m.M
	if bz != 0 {
		goto M
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
r:
	at = Fn5791(m, T)
	a = m.M
	if at != 0 {
		I = at
		goto o
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	bA = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[88])))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		V = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = bB
N:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	bC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[89])))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		X = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = bD
O:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	bE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[90])))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		J = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bF
P:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		Z = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = c
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bH, aa, bI)
	a = m.M
	if z == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		e = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	e = z
s:
	bM = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[92])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aE == 0 {
		goto S
	}
	bO = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	j = bO
T:
	if j != 0 {
		goto U
	}
	L = e
	N = 830
V:
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		h = N
		i = b
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		h = N
		i = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	i = b
	goto a
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto t
	}
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aB, bK)
	a = m.M
	if bL != 0 {
		goto W
	}
	h = 830
	i = b
	goto a
t:
	aC = Fn5791(m, aa)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	h = 830
	i = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
S:
	bP = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	j = bP
	goto T
c:
	a0 = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if a0 != 0 {
		E = a0
		F = b
		goto k
	}
	h = 833
	i = b
	goto a
u:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
U:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aH = 830
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	f = m.Env.PyObject_RichCompare(m, j, bR, int32(5))
	a = m.M
	if f == 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	bS = m.G22
	if f == bS {
		goto w
	}
	bT = m.G21
	if f == bT {
		goto w
	}
	bU = m.G5
	if f != bU {
		goto X
	}
w:
	bV = m.G22
	ab = base.B2i32(f == bV)
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if ab < 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if ab == 0 {
		goto c
	}
	aM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if A == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	g = A
z:
	b2 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[87])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aR == 0 {
		goto aa
	}
	b4 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	d = b4
ab:
	if d != 0 {
		goto ac
	}
	s = g
	t = 831
	u = b
	goto g
X:
	bW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ab = bW
	goto Y
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aO, b0)
	a = m.M
	if b1 != 0 {
		goto ad
	}
	h = 831
	i = b
	goto a
A:
	aP = Fn5791(m, ac)
	a = m.M
	if aP != 0 {
		g = aP
		goto z
	}
	h = 831
	i = b
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	b5 = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	d = b5
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU <= K {
		goto C
	}
	if K <= aU>>1 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+K<<2))) = d
	goto u
C:
	b7 = m.Env.PyList_Append(m, b, d)
	a = m.M
	if b7 != -1 {
		goto u
	}
	L = d
	N = 831
	goto V
}
func Fn6248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, O, aK, n, w, P, x, Q, aL, aM, y, R, z, A, B int32
	var S, T, C, U, D, aN, V, W, aO, aP, E, X, F, Y, aQ, Z int32
	var aR, aS, aa, G, H, ab, aT, ac, ad, I, f, g, aU, aV, aW, aX int32
	var ae, J, af, K, ag, o, aY, aZ, a0, ah, p, L, N, ai, a1, aj int32
	var ak, d, a2, a3, al, am, an, ao, c, ap, aq, ar, a4, h, a5, a6 int32
	var a7, a8, a9, q, as, at, i, au, av, aw, ax, ay, az, e, r, aA int32
	var aB, s, aC, aD, j, t, ba, bb, bc, u, aE, aF, v, aG, aH, aI int32
	var k int32
	var bd, l int64
	_, _, _ = a0, a2, bc
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+122245, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aI = m.G1
	Fn6125(m, aI+84829, 62, aI+2338)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 84869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+122245, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	if ai < 1 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a1 != 40 {
		goto m
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[98]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+954660+ak<<2)+864))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a2 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
v:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	a4 = m.G2
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	q = Fn6237(m, a5, a4+3337, a6, c, a7, a8, a9)
	a = m.M
	if q == ar {
		i = c
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = q
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = q
		az = c
		goto n
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		k = e
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = e
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
j:
	if l2 != 2 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&4 == 0 {
		goto y
	}
	y = l2 << 2
	R = l1 + y
	z = b + 64 + y
	A = 0
z:
	B = A << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T == 0 {
		goto A
	}
	C = z + 4
	U = T
	D = b + 80 + y
B:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN == S {
		goto C
	}
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W != 0 {
		C = C + V
		U = W
		D = D + V
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = m.G1
	aP = Fn6231(m, S, b+64, z, b+92, aO+84869)
	a = m.M
	switch aP + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto D
	}
o:
	Z = A + 1
	if Z != n {
		A = Z
		goto z
	}
E:
	if 1 < l2 {
		goto e
	}
	aa = (2 - l2) & 3
	if aa == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 80 + l2<<2
	ab = aa
G:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if aT == 0 {
		j = G
		goto a
	}
	ac = G + 1
	ad = ab + -1
	if ad != 0 {
		G = ac
		H = H + 4
		ab = ad
		goto G
	}
	I = ac
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = I
	g = b + 80 + I<<2
H:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		j = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto I
	}
	j = f + 1
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
y:
	aR = m.G1
	aS = Fn6232(m, l3, b+64, b+80, l2, n, aR+84869, 1)
	a = m.M
	if aS < 0 {
		goto b
	}
	goto E
D:
	F = *(*int32)(unsafe.Add(a, uint32(R+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aQ<<2))) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(R+B)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
I:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto s
	}
	ae = f + 4
	if ae != 2 {
		f = ae
		g = g + 16
		goto H
	}
	goto e
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = ay
	goto f
h:
	au = m.G1
	Fn6125(m, au+84829, 62, au+2338)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		e = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto f
	}
	ay = ax
	az = i
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto t
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto h
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto h
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, Z, t, aa, I, ab, J, ac, K, ad, L, a7, a8, N int32
	var ae, O, af, P, ag, u, a9, ba, bb, Q, bc, bd, ah, ai, R, S int32
	var be, T, U, j, k, bf, bg, bh, bi, aj, bj, l, bk, v, bl, bm int32
	var ak, bn, bo, V, W, bp, al, bq, br, h, e, bs, w, bt, bu, bv int32
	var am, c, an, ao, bw, ap, bx, aq, by, bz, f, bA, x, bB, bC, bD int32
	var ar, g, as, at, au, bE, bF, av, bG, bH, aw, ax, ay, az, aA, n int32
	var aB, aC, aD, aE, bI, bJ, o, aF, aG, aH, aI, y, p, aJ, aK, aL int32
	var q, z, aM, aN, aO, aP, aQ, d, aR, X, aS, A, B, aT, aU, i int32
	var C, aV, aW, D, aX, aY, r, E, bK, bL, bM, F, aZ, a0, G, a1 int32
	var a2, H, a3, a4, a5, s int32
	var bN, bO int64
	_, _ = bb, bM
	Y = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	if l3 == Y {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+122245, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	a5 = m.G1
	Fn6592(m, a5+92713, 325, a5+1845)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+122245, b+32)
	a = m.M
	goto c
C:
	r = k + 2
	goto b
D:
	r = k + 3
	goto b
E:
	r = l2 + S
	goto b
f:
	bj = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj != bl {
		goto F
	}
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[106])))
	if v == 0 {
		goto G
	}
	bn = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, ak)
	a = m.M
	V = bn
H:
	if V != 0 {
		A = l
		B = V
		goto I
	}
	d = 327
a:
	aR = m.G1
	Fn6592(m, aR+92713, d, aR+1845)
	a = m.M
	X = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == X {
		i = X
		goto i
	}
	A = aS
	B = X
I:
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		i = B
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		i = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto e
o:
	ah = 3
	ai = l2 & ah
	if ai == ah {
		U = l2
		goto J
	}
	R = b + 56 + l2<<2
	S = 0
K:
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if be == 0 {
		goto E
	}
	T = S + 1
	if ai^T != 3 {
		R = R + 4
		S = T
		goto K
	}
	U = l2 + T
J:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + U<<2
	k = U
L:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		r = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto M
	}
	r = k + 1
	goto b
z:
	Q = 0
	bc = m.G1
	bd = Fn6643(m, l3, aa, b+80, Q, b+56, l2, t, bc+92794, Q)
	a = m.M
	if bd < Q {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	a7 = m.G1
	a8 = Fn6643(m, l3, aa, b+80, L, b+56, l2, t, a7+92794, L)
	a = m.M
	if a8 < L {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
M:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto D
	}
	aj = k + 4
	if aj != 3 {
		j = j + 16
		k = aj
		goto L
	}
	goto f
F:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[107])))
	if v == 0 {
		goto T
	}
	bq = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	h = bq
U:
	e = 328
	if h == 0 {
		d = e
		goto a
	}
	bs = m.G1
	w = m.Env.PyObject_Repr(m, h)
	a = m.M
	if w == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[108])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bv = m.G26
	if bu == bv {
		c = w
		goto V
	}
	am = Fn6696(m, w, bt)
	a = m.M
	if am == 0 {
		goto p
	}
	c = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
	bx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aq == 0 {
		goto W
	}
	by = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, W, ap)
	a = m.M
	f = by
X:
	if f == 0 {
		aL = c
		goto r
	}
	bA = m.G1
	x = m.Env.PyObject_Repr(m, f)
	a = m.M
	if x == 0 {
		y = c
		p = f
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bD = m.G26
	if bC == bD {
		g = x
		goto Y
	}
	ar = Fn6696(m, x, bB)
	a = m.M
	if ar == 0 {
		y = c
		p = f
		goto k
	}
	g = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	au = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = 25
	ay = 31
	az = 2
	aA = 7
	n = Fn6685(m, b+80, 4, bG+bH+28, aw<<(uint(ax)%32)>>(uint(ay)%32)+int32(uint32(aw)>>(uint(az)%32))&aA|(av<<(uint(ax)%32)>>(uint(ay)%32)+int32(uint32(av)>>(uint(az)%32))&aA))
	a = m.M
	if n == 0 {
		q = g
		z = c
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bI = m.G4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	o = Fn6585(m, bJ, b+76, -2147483647)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		d = e
		goto a
	}
	Fn6684(m, o)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = e
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		d = e
		goto a
	}
	aQ = o
Z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = e
	goto a
G:
	bo = m.Env.PyObject_GetAttr(m, l, ak)
	a = m.M
	V = bo
	goto H
T:
	br = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	h = br
	goto U
t:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if q == 0 {
		d = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		d = e
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		d = e
		goto a
	}
	aQ = q
	goto Z
r:
	q = 0
	z = aL
	goto t
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if y == 0 {
		d = e
		goto a
	}
	aL = y
	goto r
p:
	y = 0
	p = h
	goto k
W:
	bz = m.Env.PyObject_GetAttr(m, W, ap)
	a = m.M
	f = bz
	goto X
}
func Fn7048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, S, T, ae, be, bf, l, B, bg, bh, bi, C, af int32
	var u, ag, d, ah, D, bj, bk, bl, ai, aj, bm, ak, bn, al, bo, bp int32
	var f, am, bq, br, an, ao, ap, aq, ar, E, bs, as, bt, F, U, G int32
	var H, at, I, e, v, h, g, bu, bv, au, bw, V, av, W, aw, X int32
	var ax, Y, ay, az, bx, by, bz, aA, aB, aC, aD, t, c, aE, aF, aG int32
	var bA, Z, bB, w, aH, aI, bC, bD, bE, aJ, n, aK, aL, aM, aN, aO int32
	var bF, bG, j, aP, aQ, aR, J, aS, bH, bI, i, aT, bJ, aU, K, aV int32
	var bK, bL, aW, aX, aY, aZ, a0, aa, ab, L, x, N, O, a1, a2, o int32
	var p, q, a3, a4, y, z, a5, bM, ac, P, Q, a6, r, s, a7, a8 int32
	var k, R, a9, ba, bb, A int32
	var bN int64
	_, _ = bi, bl
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == ad {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 23908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122704
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+122245, b)
	a = m.M
a:
	bb = m.G1
	Fn6988(m, bb+23832, 72, bb+2097)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = k
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		A = k
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = k
	goto d
E:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[113])))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if al == 0 {
		goto F
	}
	bo = m.T0[al].(func(*base.Module, int32, int32) int32)(m, u, ak)
	a = m.M
	f = bo
G:
	if f != 0 {
		goto H
	}
	y = 79
	z = 0
e:
	a5 = m.G1
	Fn6988(m, a5+23832, y, a5+2097)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bM
	P = z
	Q = 0
I:
	if 1073741823 < ac {
		r = P
		s = Q
		goto h
	}
	a6 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		r = P
		s = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = P
	s = Q
h:
	if r == 0 {
		k = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		k = s
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto b
J:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	ag = 0
	d = m.Env.PyList_New(m, ag)
	a = m.M
	if d != 0 {
		goto E
	}
	ah = m.G1
	Fn6988(m, ah+23832, 78, ah+2097)
	a = m.M
	k = ag
	goto b
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	u = C
	goto i
m:
	be = m.G1
	bf = Fn7028(m, l3, l1+l2<<2, b+56, b+52, l2, S, be+23908)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto J
	}
	if l2 != 0 {
		u = l
		goto i
	}
	if l != 0 {
		u = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 23908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122704
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+122245, b+32)
	a = m.M
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
F:
	bp = m.Env.PyObject_GetAttr(m, u, ak)
	a = m.M
	f = bp
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G28
	if am == bq {
		goto M
	}
	br = m.G29
	if am != br {
		goto N
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an <= 1073741823 {
		goto O
	}
	I = 0
	e = f
	v = 0
j:
	h = I
	g = 0
c:
	if v != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G28
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != bv {
		goto Q
	}
	if au <= h {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bw+h<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av < 1073741824 {
		X = V
		ax = av
		goto n
	}
	Y = V
o:
	t = h + 1
	c = Y
R:
	if g == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aG = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[115])))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Z, bB)
	a = m.M
	if w == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	n = w
p:
	aK = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aK != -1 {
		goto T
	}
	aa = 80
	ab = n
q:
	L = aa
	x = ab
	N = c
	O = e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if O == 0 {
		y = L
		z = N
		goto e
	}
	o = L
	p = N
	q = O
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		y = o
		z = p
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		y = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = o
	z = p
	goto e
t:
	o = 80
	p = c
	q = e
	goto g
u:
	if 1073741823 < U {
		I = F
		e = G
		v = H
		goto j
	}
	at = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		I = F
		e = G
		v = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = F
	e = G
	v = H
	goto j
N:
	aq = 0
	ar = 79
	E = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if E != 0 {
		goto U
	}
	L = ar
	x = f
	N = aq
	O = 0
	goto r
O:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	ap = 0
	F = ap
	U = ao
	G = f
	H = ap
	goto u
U:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if as == 0 {
		L = ar
		x = f
		N = aq
		O = E
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	F = -1
	U = bt
	G = E
	H = as
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto V
	}
	r = g
	s = d
	goto h
P:
	ay = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ay != 0 {
		t = h
		c = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bx = m.G18
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn7035(m, az, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	o = 79
	p = g
	q = e
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	Y = X
	goto o
Q:
	if au <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		Y = W
		goto o
	}
	X = W
	ax = aw
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
V:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	ac = aD
	P = g
	Q = d
	goto I
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto X
	}
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aI, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aJ = Fn6994(m, Z)
	a = m.M
	if aJ == 0 {
		goto t
	}
	n = aJ
	goto p
T:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aK == 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
Z:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto aa
	}
	o = 81
	p = c
	q = e
	goto g
y:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	h = t
	g = c
	goto c
z:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = t
		g = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = t
		g = c
		goto c
	}
	a0 = j
	goto y
Y:
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto ab
	}
	o = 83
	p = c
	q = e
	goto g
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR <= J {
		goto A
	}
	if J <= aR>>1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = j
	goto z
A:
	bI = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bI != -1 {
		goto z
	}
	aa = 81
	ab = j
	goto q
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU <= K {
		goto B
	}
	if K <= aU>>1 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+K<<2))) = i
af:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		h = t
		g = c
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		h = t
		g = c
		goto c
	}
	a0 = i
	goto y
B:
	bL = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bL != -1 {
		goto af
	}
	aa = 83
	ab = i
	goto q
}
func Fn7629(m *base.Module, l0 int32) {
	a := m.M
	var a7, a8, a9, ba, bb, bc, bd, b, N, O, c, P, Q, d, R, S int32
	var e, T, U, f, V, W, g, X, Y, h, Z, aa, i, ab, ac, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, u, ax, ay int32
	var v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, A int32
	var aJ, aK, B, aL, aM, C, aN, aO, D, aP, aQ, E, aR, aS, F, aT int32
	var aU, G, aV, aW, H, aX, aY, I, aZ, a0, J, a1, a2, K, a3, a4 int32
	var L, a5, a6, be, bf int32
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
	if bc != ba+4081 {
		goto a
	}
	bd = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bd != 0 {
		goto L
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
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+160))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
L:
	return
}
func Fn8347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bc, b, bd, K, L, ab, be, bf, n, A, bg, bh, bi, B, ac int32
	var i, c, ad, bj, bk, ae, C, bl, bm, bn, af, ag, ah, ai, D, bo int32
	var aj, N, d, E, e, g, bp, bq, ak, br, O, al, P, am, an, Q int32
	var R, ao, ap, bs, bt, bu, aq, ar, as, at, bv, q, bw, S, bx, au int32
	var by, T, bz, bA, bB, bC, bD, bE, bF, U, bG, t, av, aw, bH, bI int32
	var ax, bJ, ay, V, bK, u, az, aA, bL, bM, aB, bN, aC, f, aD, W int32
	var aE, aF, F, aG, aH, j, G, aI, aJ, aK, bO, X, bP, v, aL, aM int32
	var bQ, bR, bS, aN, h, bT, bU, Y, Z, aO, aP, aQ, aR, aS, w, r int32
	var aT, s, aU, aV, aW, aX, bV, aY, aZ, x, y, a0, a1, k, l, a2 int32
	var a3, H, I, a4, a5, o, a6, a7, a8, p, J, a9, ba, bb, z int32
	var bW int64
	_, _ = bi, bn
	aa = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bd = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == aa {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 26841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122704
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+122245, b)
	a = m.M
b:
	bb = m.G1
	Fn8000(m, bb+26820, 2976, bb+3548)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		z = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		z = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto e
d:
	a8 = m.G1
	Fn8000(m, a8+26820, 2977, a8+3548)
	a = m.M
	p = 0
	goto f
g:
	if o == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		o = H
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		o = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = H
	goto g
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		o = k
		goto g
	}
	H = k
	I = l
	goto r
i:
	e = 0
	g = N
j:
	if E != 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G28
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != bq {
		goto E
	}
	if ak <= g {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(br+g<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al < 1073741824 {
		an = al
		Q = O
		goto t
	}
	R = O
u:
	j = R
	G = g + 1
F:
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
	aK = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[118])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[119])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if v == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		h = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	h = v
v:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bU = m.G27
	if bT == bU {
		goto H
	}
	aS = -2147483647
	w = h
	r = 0
	aT = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = Fn7993(m, w, aT, aS)
	a = m.M
	if r == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if s == 0 {
		goto m
	}
	bV = m.Env.PyDict_SetItem(m, c, s, j)
	a = m.M
	if bV == 0 {
		goto J
	}
	x = s
	y = j
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		k = x
		l = d
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		k = x
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	l = d
	goto a
K:
	ai = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto L
	}
	k = ai
	l = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	ah = 0
	N = ah
	d = i
	E = ah
	goto i
N:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G28
	if ad == bj {
		goto O
	}
	bk = m.G29
	if ad != bk {
		goto K
	}
O:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto M
	}
	N = 0
	d = i
	E = 0
	goto i
p:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	i = B
	goto n
q:
	be = m.G1
	bf = Fn8137(m, l3, l1+l2<<2, b+56, b+52, l2, K, be+26841)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto N
	}
	if l2 != 0 {
		i = n
		goto n
	}
	if n != 0 {
		i = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 26841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122704
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+122245, b+32)
	a = m.M
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
L:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if aj == 0 {
		k = ai
		l = D
		goto a
	}
	N = -1
	d = D
	E = aj
	goto i
R:
	x = 0
	y = j
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	F = m.Env.PySequence_List(m, f)
	a = m.M
	if F != 0 {
		goto T
	}
	H = 0
	I = f
	goto r
U:
	W = 0
	if e == W {
		k = W
		l = d
		goto a
	}
	x = W
	y = e
	goto x
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	if q == 0 {
		goto V
	}
	bw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[121])))
	if S == 4 {
		goto W
	}
	switch S + -128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	switch S + -1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
Y:
	U = m.G1
	bG = m.G0
	t = bG - 16
	m.G0 = t
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	if av != 0 {
		ax = av
		goto ac
	}
	aw = 0
	bH = Fn8261(m, U+973544)
	a = m.M
	if bH < aw {
		ay = aw
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	ax = bI
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	bJ = Fn7993(m, ax, t+12, -2147483647)
	a = m.M
	ay = bJ
ad:
	m.G0 = t + 16
	f = ay
c:
	if f != 0 {
		goto S
	}
	aD = 0
	k = aD
	l = aD
	goto a
D:
	ao = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		j = ao
		G = g
		goto F
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto h
	}
	bs = m.G18
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn8024(m, ap, bt)
	a = m.M
	if bu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	R = Q
	goto u
E:
	if ak <= g {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		R = P
		goto u
	}
	an = am
	Q = P
	goto t
V:
	V = m.G1
	bK = m.G0
	u = bK - 16
	m.G0 = u
	az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	if az != 0 {
		aB = az
		goto ae
	}
	aA = 0
	bL = Fn8261(m, V+973544)
	a = m.M
	if bL < aA {
		aC = aA
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	aB = bM
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	bN = Fn7993(m, aB, u+12, -2147483647)
	a = m.M
	aC = bN
af:
	m.G0 = u + 16
	f = aC
	goto c
aa:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[123])))
	bF = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	f = bF
	goto c
ab:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	bC = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, 0)
	a = m.M
	f = bC
	goto c
Z:
	T = 0
	bz = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bz
	goto c
X:
	au = 0
	by = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, au, au)
	a = m.M
	f = by
	goto c
W:
	bx = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bx
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		p = F
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		p = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = F
	goto f
m:
	goto R
G:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ag
	}
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aM, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aN = Fn8003(m, X)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto v
H:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aS = 2
	w = Y
	r = Z
	aT = b + 56
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		e = j
		g = G
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		e = j
		g = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = j
	g = G
	goto j
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a2, b, a3, F, G, T, a4, a5, j, t, a6, a7, a8, u, U int32
	var v, a9, h, ba, H, k, bb, V, I, w, bc, bd, be, W, X, Y int32
	var J, Z, bf, x, c, d, aa, bg, K, bh, o, ab, ac, bi, bj, bk int32
	var ad, e, bl, ae, bm, af, bn, bo, g, y, ag, bp, bq, L, N, ah int32
	var ai, aj, ak, al, p, n, am, br, bs, q, an, ao, ap, aq, ar, z int32
	var as, at, au, av, aw, ax, ay, r, bt, l, i, bu, az, bv, bw, bx int32
	var by, bz, O, aA, aB, P, bA, aC, Q, aD, bB, bC, R, bD, A, aE int32
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D int32
	var aS, aT, aU, aV, aW, aX, aY, f, E, aZ, a0, a1, s int32
	var bE int64
	_, _ = a8, be
	S = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	a3 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+122245, b)
	a = m.M
b:
	a1 = m.G1
	Fn8000(m, a1+55589, 3239, a1+3548)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		s = f
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		s = f
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		s = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn8000(m, aY+55589, 3244, aY+3548)
	a = m.M
	f = 0
	goto a
d:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		f = aO
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	f = aQ
	goto a
t:
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		e = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	e = o
u:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[126])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto D
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bn
E:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto F
	}
	if 1073741823 < y {
		goto v
	}
	ag = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G27
	if bp == bq {
		goto G
	}
	al = -2147483646
	p = g
	n = 0
	am = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	q = Fn7993(m, p, am, al)
	a = m.M
	if n == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	if z == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		f = q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = q
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
J:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
K:
	bf = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	x = k
	c = J
	d = bf
	goto t
L:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
n:
	a9 = m.G5
	if v == a9 {
		goto d
	}
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+92))
	H = ba
M:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto N
	}
	bb = m.G5
	if k != bb {
		goto I
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if V != 0 {
		H = V
		goto M
	}
	I = 0
	x = I
	c = I
	d = I
	goto t
r:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto n
s:
	a4 = m.G1
	a5 = Fn8137(m, l3, l1+l2<<2, b+64, b+60, l2, F, a4+55610)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < 0 {
		goto L
	}
	if l2 != 0 {
		v = j
		goto n
	}
	if j != 0 {
		v = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 55610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+122245, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto s
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bt = m.G4
	if r == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	if l != i {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	B = r
R:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	if C == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ac, bj)
	a = m.M
	if bk == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn8003(m, K)
	a = m.M
	if ad == 0 {
		goto c
	}
	e = ad
	goto u
D:
	bo = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bo
	goto E
F:
	if 1073741823 < y {
		goto c
	}
	ay = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	al = 3
	p = L
	n = N
	am = b + 64
	goto H
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if az&67108864 == 0 {
		goto V
	}
	bv = Fn8176(m, l, i)
	a = m.M
	R = bv
y:
	if R == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+88))
	A = bD
z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aE
	if A == aE {
		goto o
	}
	B = A
	goto R
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto g
	}
	if -1 < az {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if by&1073741824 == 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bz&64 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if O == 0 {
		goto W
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aA < 1 {
		goto f
	}
	aB = aA
	P = O + 16
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == i {
		A = r
		goto z
	}
	aC = aB + -1
	if aC == 0 {
		goto f
	}
	aB = aC
	P = P + 4
	goto X
g:
	bC = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	R = bC
	goto y
W:
	Q = l
Y:
	if Q == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if aD != i {
		Q = aD
		goto Y
	}
	A = r
	goto z
Z:
	bB = m.G15
	R = base.B2i32(i == bB)
	goto y
}
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, e, aN, A, B, J, C, K, aO, aP, L, aQ, N, aR, O int32
	var g, aS, aT, P, aU, aV, aW, aX, Q, aY, aZ, a0, a1, R, a2, a3 int32
	var a4, a5, S, a6, a7, a8, a9, T, ba, bb, bc, D, bd, E, U, F int32
	var V, be, c, bf, W, X, bg, Y, bh, bi, Z, G, bj, bk, aa, h int32
	var bl, bm, bn, bo, bp, H, bq, br, ab, bs, bt, I, bu, bv, ac, d int32
	var bw, ad, bx, i, ae, af, j, ag, ah, ai, aj, k, ak, al, l, am int32
	var an, n, ao, ap, o, aq, ar, by, p, as, bz, at, bA, bB, au, q int32
	var bC, bD, bE, r, av, aw, s, ax, ay, t, az, aA, u, aB, aC, v int32
	var aD, aE, w, aF, aG, x, aH, aI, y, aJ, aK, aL, f int32
	var z, bF, bG, bH, bI int64
	_, _ = bn, bE
	aM = m.G0
	b = aM - 144
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, h+122245, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aL = m.G1
	Fn8589(m, aL+40282, 140, aL+3904)
	a = m.M
	f = 0
b:
	m.G0 = b + 144
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 40381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, q+122245, b+32)
	a = m.M
	goto d
c:
	bw = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto A
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	by = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == 0 {
		f = by
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = m.G5
	if 1073741823 < as {
		f = bz
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	bA = m.G5
	if at != 0 {
		f = bA
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bB = m.G5
	f = bB
	goto b
w:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	if 1073741823 < H {
		goto B
	}
	br = m.G5
	ab = H + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = ab
	I = ab
C:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if 1073741823 < I {
		goto D
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = I + 1
D:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	d = ac
	goto c
x:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	H = bp
	goto w
r:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	be = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	if c < 1073741824 {
		goto G
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
H:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	G = bg
I:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	if 1073741823 < G {
		goto x
	}
	bk = m.G5
	aa = G + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = aa
	H = aa
	goto w
s:
	aO = m.G1
	aP = Fn8635(m, l3, l1+l2<<2, b+64, b+112, l2, A, aO+40381)
	a = m.M
	if aP < 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L != 0 {
		g = L
		goto J
	}
	aQ = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto K
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
K:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	g = O
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS != 0 {
		goto L
	}
	aT = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < P {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = P + 1
M:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aW != 0 {
		goto N
	}
	aX = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Q {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = Q + 1
O:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a0 != 0 {
		goto P
	}
	a1 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < R {
		goto Q
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = R + 1
Q:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a4 != 0 {
		goto R
	}
	a5 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < S {
		goto S
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = S + 1
S:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		goto T
	}
	a9 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < T {
		goto U
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = T + 1
U:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
T:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bc == 0 {
		au = l2
		goto u
	}
	D = l2 + 1
	if D == 2 {
		d = g
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+112+D<<2)))
	if bd == 0 {
		au = D
		goto u
	}
	d = g
	goto c
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto s
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto t
X:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	if c < 1073741822 {
		goto Y
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	goto x
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if c != 1073741823 {
		goto X
	}
	goto H
Y:
	bi = m.G5
	Z = c + 3
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z
	G = Z
	goto I
B:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	goto C
}
func Fn9029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, Q, a0, r, R, E, S, F, T, a1, a2, G, U, H, V int32
	var s, a3, a4, a5, a6, a7, W, I, J, X, a8, Y, Z, K, i, j int32
	var a9, ba, bb, bc, aa, c, ab, ac, bd, be, f, ad, ae, bf, bg, bh int32
	var bi, af, ag, ah, ai, bj, bk, k, bl, bm, n, aj, ak, al, am, bn int32
	var an, bo, ao, bp, bq, e, ap, aq, ar, br, bs, g, as, L, at, au int32
	var av, bt, bu, bv, bw, aw, ax, ay, az, aA, aB, bx, by, l, bz, bA int32
	var o, aC, aD, aE, aF, aG, aH, aI, aJ, t, u, aK, aL, v, w, aM int32
	var aN, d, aO, x, y, aP, aQ, N, bB, O, z, P, aR, h, A, aS int32
	var aT, p, B, bC, bD, bE, C, aU, aV, D, aW, aX, aY, q int32
	var bF int64
	_, _ = a5, bE
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 5514
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+122245, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aY = m.G1
	Fn8890(m, aY+5490, 1338, aY+2197)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5514
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+122245, b+32)
	a = m.M
	goto c
A:
	p = i + 2
	goto b
B:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f != 0 {
		goto D
	}
	d = 1340
a:
	aO = m.G1
	Fn8890(m, aO+5490, d, aO+2197)
	a = m.M
	N = c
E:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	z = 0
	P = bB
F:
	if 1073741823 < P {
		h = z
		goto g
	}
	aR = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	if aR != 0 {
		h = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = h
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		q = h
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto G
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		p = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto H
	}
	K = Y
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = K
	j = b + 72 + K<<2
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		p = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto J
	}
	p = i + 1
	goto b
x:
	a6 = m.G1
	a7 = Fn8994(m, l3, R, b+56, b+72, l2, r, a6+5514)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a1 = m.G1
	a2 = Fn8994(m, l3, R, b+56, b+72, l2, r, a1+5514)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
J:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto I
	}
	goto f
h:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8890(m, aP+5490, x, aP+2197)
	a = m.M
	if aQ != 0 {
		N = aQ
		goto E
	}
	h = 0
	goto g
D:
	bf = m.G22
	if f == bf {
		goto o
	}
	bg = m.G21
	if f == bg {
		goto o
	}
	bh = m.G5
	if f != bh {
		goto O
	}
o:
	bi = m.G22
	ag = base.B2i32(f == bi)
P:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ag == 0 {
		goto Q
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	k = Fn8875(m, bk)
	a = m.M
	if k != 0 {
		goto R
	}
	d = 1341
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN == 0 {
		x = v
		y = w
		goto h
	}
	d = v
	goto a
O:
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= af {
		ag = af
		goto P
	}
	v = 1340
	w = f
	goto q
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		d = t
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		d = t
		goto a
	}
	x = t
	y = u
	goto h
s:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if az != 0 {
		goto S
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[136])))
	l = Fn8875(m, by)
	a = m.M
	if l != 0 {
		goto T
	}
	d = 1343
	goto a
U:
	ax = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1341
	if ax != 0 {
		d = ay
		goto a
	}
	x = ay
	y = n
	goto h
Q:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[137])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ao == 0 {
		goto V
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bp
W:
	ap = 1342
	if e == 0 {
		d = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		au = L
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
Y:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if g == 0 {
		d = ap
		goto a
	}
	bt = m.G22
	if g == bt {
		goto u
	}
	bu = m.G21
	if g == bu {
		goto u
	}
	bv = m.G5
	if g != bv {
		goto Z
	}
u:
	bw = m.G22
	az = base.B2i32(g == bw)
	goto s
R:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[138])))
	n = Fn8888(m, k, bm, 0)
	a = m.M
	if n == 0 {
		v = 1341
		w = k
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	al = 0
	Fn8931(m, n, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am <= 1073741823 {
		goto U
	}
	d = 1341
	goto a
V:
	bq = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = bq
	goto W
Z:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		az = aw
		goto s
	}
	t = 1342
	u = g
	goto r
S:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	h = c
	goto g
T:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[139])))
	o = Fn8888(m, l, bA, 0)
	a = m.M
	if o == 0 {
		t = 1343
		u = l
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = 0
	Fn8931(m, o, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aF <= 1073741823) {
		d = 1343
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	aH = 1343
	if aG != 0 {
		d = aH
		goto a
	}
	x = aH
	y = o
	goto h
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	O = c
	z = c
	P = aJ
	goto F
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, t, P, A, Q, B, R, aW, aX, C, S, D, T int32
	var u, aY, aZ, a0, a1, a2, U, E, F, V, a3, W, X, G, i, j int32
	var a4, a5, a6, a7, Y, a8, Z, e, H, a9, aa, ba, bb, c, ab, bc int32
	var l, bd, be, I, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, J, ac int32
	var ad, n, ae, af, ag, bo, K, bp, o, ah, ai, bq, br, bs, aj, ak int32
	var al, am, an, d, ao, ap, bt, bu, p, aq, ar, bv, bw, L, N, as int32
	var at, au, av, aw, k, q, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, g, aK, h, v, aL, aM, w, aN, aO, r, x, bx, by int32
	var bz, y, aP, aQ, z, aR, aS, aT, s int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+122245, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aT = m.G1
	Fn8890(m, aT+68722, 1753, aT+2197)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+122245, b+32)
	a = m.M
	goto c
D:
	r = i + 2
	goto b
E:
	r = i + 3
	goto b
f:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[142])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto F
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, H, Z)
	a = m.M
	c = ba
G:
	ab = 1756
	if c == 0 {
		g = ab
		goto a
	}
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[143])))
	bd = m.G5
	if l != bd {
		goto H
	}
	be = m.G5
	if c != be {
		goto g
	}
	n = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto I
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, K, bp)
	a = m.M
	if o == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if p == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if bv == bw {
		goto M
	}
	aw = b + 60
	k = 0
	q = d
	ax = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = Fn8876(m, q, aw, ax)
	a = m.M
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if ay != 0 {
		h = ay
		goto k
	}
	g = 1759
a:
	aK = m.G1
	Fn8890(m, aK+68722, g, aK+2197)
	a = m.M
	h = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = h
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	V = U
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		r = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto P
	}
	G = W
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		r = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto R
	}
	r = i + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn8994(m, l3, P, b+56, b+72, l2, t, a1+68737)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn8994(m, l3, P, b+56, b+72, l2, t, aW+68737)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto Q
	}
	goto f
F:
	bb = m.Env.PyObject_GetAttr(m, H, Z)
	a = m.M
	c = bb
	goto G
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	g = aJ
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = ab
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 1756
	if am == 0 {
		aI = c
		aJ = an
		goto u
	}
	g = an
	goto a
g:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bj = m.G22
	if f == bj {
		goto w
	}
	bk = m.G21
	if f == bk {
		goto w
	}
	bl = m.G5
	if f != bl {
		goto W
	}
w:
	bm = m.G22
	J = base.B2i32(f == bm)
X:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if J < 0 {
		goto v
	}
	n = J
	goto h
H:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G25
	if I == bf {
		goto g
	}
	bg = m.G24
	if I != bg {
		goto Y
	}
	if c != l {
		goto g
	}
	n = 1
	goto h
Y:
	bh = m.G26
	if I != bh {
		goto g
	}
	if c == l {
		n = 1
		goto h
	}
	bi = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bi != 0)
	goto h
W:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bn
	goto X
I:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
	h = e
	goto k
J:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	g = 1759
	goto a
y:
	aj = Fn8893(m, K)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	g = 1759
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF <= 1073741823 {
		goto aa
	}
	g = 1759
	goto a
M:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aw = b + 56
	k = N
	q = L
	ax = 2
	goto N
aa:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 1759
	if aG != 0 {
		g = aH
		goto a
	}
	aI = d
	aJ = aH
	goto u
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 70534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122704
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+122245, b)
	a = m.M
a:
	be = m.G1
	Fn8890(m, be+70501, 1997, be+2197)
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
	Fn8890(m, a9+70501, B, a9+2197)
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
	R = 2005
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn8890(m, aU+70501, 2004, aU+2197)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 2004
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 2005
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
	bn = m.G24
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn9073(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[148])))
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
	bi = Fn8994(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+70534)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 122704
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+122245, b+32)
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
	bw = m.G26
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
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[150])))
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
	ab = 2005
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
	bx = m.G24
	if X != bx {
		goto W
	}
	by = m.G24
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
	aZ = 2005
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G25
	if X == bB {
		bC = m.G25
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[151])))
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
	Z = Fn8999(m, v)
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
	bQ = Fn9074(m, aa, J)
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
	bV = m.G26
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
	N = Fn9015(m, b+64, 3, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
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
	bW = m.G24
	if ac != bW {
		goto ac
	}
	bX = m.G24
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
	b0 = m.G25
	if ac == b0 {
		b1 = m.G25
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[151])))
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
	Fn8890(m, aT+70501, 2004, aT+2197)
	a = m.M
	goto s
}
func Fn10596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, b, be, J, K, af, bf, bg, i, x, bh, bi, bj, y, ag int32
	var j, L, k, bk, N, l, bl, ah, O, z, bm, bn, bo, ai, aj, ak int32
	var P, al, bp, q, e, f, am, bq, Q, br, r, an, ao, bs, bt, bu int32
	var ap, c, aq, ar, as, at, bv, bw, bx, by, n, au, av, aw, A, ax int32
	var ay, az, aA, aB, aC, aD, R, bz, bA, bB, aE, S, bC, g, bD, bE int32
	var s, t, aF, aG, T, U, aH, aI, o, B, C, u, h, aJ, aK, V int32
	var aL, bF, bG, p, bH, aM, aN, aO, W, aP, aQ, X, aR, aS, Y, aT int32
	var aU, aV, Z, aa, ab, D, aW, aX, v, ac, aY, E, aZ, a0, F, a1 int32
	var a2, a3, a4, a5, ad, G, H, a6, a7, a8, a9, d, I, ba, bb, bc int32
	var w int32
	var bI int64
	_, _ = bj, bo
	ae = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	be = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == ae {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 61183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 122704
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+122245, b)
	a = m.M
a:
	bc = m.G1
	Fn10462(m, bc+61156, 139, bc+1578)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
n:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[153])))
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[154])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	c = r
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto p
	}
	bv = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	n = bv
q:
	if n == 0 {
		aD = c
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if A == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		d = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = n
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC == 0 {
		a8 = n
		a9 = f
		goto t
	}
	d = n
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		w = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		w = d
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		w = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = d
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
G:
	bp = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	q = l
	e = P
	f = bp
	goto n
H:
	if i == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	N = bk
I:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		goto J
	}
	bl = m.G5
	if l != bl {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto I
	}
	O = 0
	q = O
	e = O
	f = O
	goto n
l:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto f
m:
	bf = m.G1
	bg = Fn10563(m, l3, l1+l2<<2, b+56, b+52, l2, J, bf+61183)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg < 0 {
		goto H
	}
	if l2 != 0 {
		j = i
		goto f
	}
	if i != 0 {
		j = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 61183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 122704
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+122245, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	d = a8
	goto b
r:
	Fn10442(m, aD)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bz = m.G39
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn10572(m, k, bA)
	a = m.M
	if bB != 0 {
		goto M
	}
	Fn10574(m, k, e, q, f)
	a = m.M
	aE = 0
	v = aE
	ac = aE
	aY = 142
N:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a5 = m.G1
	Fn10462(m, a5+61156, aY, a5+1578)
	a = m.M
	ad = 0
	if ac == ad {
		d = ad
		goto b
	}
	G = ad
	H = ac
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		d = G
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		d = G
		goto b
	}
	a8 = G
	a9 = H
	goto t
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto P
	}
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ap = Fn10465(m, Q)
	a = m.M
	if ap != 0 {
		c = ap
		goto o
	}
Q:
	aD = 0
	goto r
p:
	if ar == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bw != 0 {
		bx = Fn10466(m, c, j)
		a = m.M
		n = bx
		goto q
	}
R:
	by = Fn10467(m, c, j)
	a = m.M
	n = by
	goto q
M:
	S = m.G1
	Fn10462(m, S+61156, 142, S+1578)
	a = m.M
	Fn10573(m, k, b+72, b+76, b+68)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	g = Fn10454(m, bC)
	a = m.M
	if g == 0 {
		aV = R
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G27
	if bD == bE {
		goto S
	}
	o = g
	B = b + 60
	C = -2147483647
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	h = Fn10468(m, o, B, C, 0)
	a = m.M
	Fn10442(m, u)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	V = 0
	if h == V {
		aV = V
		goto u
	}
	aL = 145
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[154])))
	p = Fn10454(m, bG)
	a = m.M
	if p == 0 {
		Z = V
		aa = h
		ab = aL
		goto w
	}
	bH = m.Env.PyObject_SetItem(m, p, j, h)
	a = m.M
	if 0 <= bH {
		goto T
	}
	Z = p
	aa = h
	ab = aL
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10574(m, k, e, q, f)
	a = m.M
	if D == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	v = Z
	ac = aa
	aY = ab
	goto N
u:
	Z = aV
	aa = 0
	ab = 144
	goto w
S:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
U:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
V:
	T = 2
	U = b + 56
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = s
	B = U
	C = T
	u = t
	goto j
T:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn10574(m, k, e, q, f)
	a = m.M
	G = h
	H = h
	goto O
}
func Fn11356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	bG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122704
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, s+122245, b)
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
	Fn11121(m, aS+51307, 945, aS+2982)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, t+122245, b+32)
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
	aZ = Fn11254(m, U, b+64, C, b+124, aY+51324)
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
	a2 = Fn11256(m, l3, b+64, b+96, l2, i, a1+51324, 1)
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
