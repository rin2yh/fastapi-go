//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p102"
	"unsafe"
)

func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn225(m, a6+72199, 175, a6+2828)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 72256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+104387, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn351(m, l3, Y, b+72, G, b+64, l2, s, be+72256, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn351(m, l3, Y, b+72, D, b+64, l2, s, a9+72256, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 177
W:
	if i != 0 {
		goto X
	}
	P = bq + 2828
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G13
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn242(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn225(m, aC+72199, O, P)
	a = m.M
	Fn226(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn225(m, bB+72199, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G19
	T = base.B2i32(g == bz)
	goto w
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn225(m, a6+72128, 181, a6+2828)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 72186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+104387, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn351(m, l3, Y, b+72, G, b+64, l2, s, be+72186, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn351(m, l3, Y, b+72, D, b+64, l2, s, a9+72186, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 183
W:
	if i != 0 {
		goto X
	}
	P = bq + 2828
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G13
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn242(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn225(m, aC+72128, O, P)
	a = m.M
	Fn226(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn225(m, bB+72128, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G19
	T = base.B2i32(g == bz)
	goto w
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a5, b, d, R, a6, t, S, E, T, F, U, a7, a8, G, V int32
	var H, W, u, a9, ba, bb, bc, bd, X, I, J, Y, be, Z, aa, K int32
	var h, i, bf, bg, bh, bi, ab, ac, e, ad, bj, L, bk, l, ae, af int32
	var bl, bm, bn, ag, f, bo, bp, N, O, ah, ai, aj, ak, al, n, j int32
	var am, an, v, ao, ap, aq, ar, as, at, bq, au, br, av, bs, bt, c int32
	var o, p, bu, bv, P, Q, aw, ax, ay, az, q, k, aA, aB, w, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bw, bx, aM, aN, aO, aP, aQ int32
	var g, aR, x, y, aS, aT, z, aU, aV, aW, aX, r, A, by, bz, bA int32
	var B, aY, aZ, C, a0, a1, a2, a3, a4, s int32
	var bB int64
	_, _ = bb, bA
	D = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		s = D
		goto c
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+104387, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = m.G1
	Fn702(m, a4+747, 381, a4+1578)
	a = m.M
	s = D
c:
	m.G0 = b + 80
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+104387, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto b
D:
	r = h + 3
	goto b
f:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	f = l
o:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = m.G22
	if bo == bp {
		goto F
	}
	al = b + 68
	n = f
	j = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = 0
	v = Fn701(m, n, al, am, an)
	a = m.M
	if j == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if v != 0 {
		goto H
	}
	g = 385
a:
	aR = m.G1
	Fn702(m, aR+747, g, aR+1578)
	a = m.M
	x = 0
I:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aW {
		s = x
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		s = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = x
	goto c
q:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
K:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		r = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = K
	i = b + 56 + K<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		r = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto M
	}
	r = h + 1
	goto b
z:
	bc = m.G1
	bd = Fn785(m, l3, S, b+64, d, b+56, l2, t, bc+793, 1)
	a = m.M
	if bd < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a7 = m.G1
	a8 = Fn785(m, l3, S, b+64, d, b+56, l2, t, a7+793, 1)
	a = m.M
	if a8 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
M:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto D
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto L
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto r
	}
	bl = m.G17
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, af, bm)
	a = m.M
	if bn != 0 {
		goto R
	}
	g = 385
	goto a
r:
	ag = Fn709(m, L)
	a = m.M
	if ag != 0 {
		f = ag
		goto o
	}
	g = 385
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
F:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = b + 64
	n = N
	j = O
	am = 3
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bs
V:
	o = 386
	if c == 0 {
		g = o
		goto a
	}
	p = m.Env.PyDict_Copy(m, d)
	a = m.M
	if p == 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G22
	if bu == bv {
		goto X
	}
	q = c
	k = 0
	aA = b + 68
	aB = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	w = m.Env.PyObject_VectorcallDict(m, q, aA, aB, p)
	a = m.M
	if k == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if w == 0 {
		g = o
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
Z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aM = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aM != 0 {
		x = aM
		goto I
	}
	g = 387
	goto a
U:
	bt = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = bt
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		g = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto a
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = P
	k = Q
	aA = b + 64
	aB = 2
	goto Y
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a8, b, f, U, a9, t, V, D, W, E, X, ba, bb, F, Y int32
	var G, Z, u, bc, bd, be, bf, bg, aa, H, I, ab, bh, ac, ad, J int32
	var h, i, bi, bj, bk, bl, ae, bm, g, af, bn, ag, bo, ah, bp, bq int32
	var c, br, bs, bt, bu, ai, aj, bv, v, bw, bx, by, ak, K, bz, bA int32
	var l, L, al, am, N, bB, bC, n, an, ao, ap, aq, ar, as, bD, at int32
	var bE, au, bF, bG, d, O, P, o, bH, bI, Q, R, av, aw, ax, ay int32
	var p, j, az, aA, aB, aC, aD, S, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, e, w, aP, aQ, aR, T, aS, q, aT, aU, k, x, aV int32
	var aW, y, aX, aY, aZ, a0, r, z, bJ, bK, bL, A, a1, a2, B, a3 int32
	var a4, a5, a6, a7, s int32
	var bM int64
	_, _ = be, bL
	C = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == C {
		s = C
		goto c
	}
	U = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bM = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto m
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+104387, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a7 = m.G1
	Fn702(m, a7+35547, 389, a7+1578)
	a = m.M
	s = C
c:
	m.G0 = b + 96
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 35598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, z+104387, b+32)
	a = m.M
	goto d
E:
	r = h + 2
	goto b
F:
	r = h + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == af {
		goto G
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	c = bp
H:
	if c != 0 {
		goto I
	}
	e = 393
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aR = m.G1
	Fn702(m, aR+35547, e, aR+1578)
	a = m.M
	T = 0
	if c == T {
		k = T
		goto i
	}
	q = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		k = q
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		k = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = q
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		s = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = k
	goto c
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 80 + l2<<2
	ab = aa
K:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		r = H
		goto b
	}
	ac = H + 1
	ad = ab + -1
	if ad != 0 {
		H = ac
		I = I + 4
		ab = ad
		goto K
	}
	J = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 80 + J<<2
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi == 0 {
		r = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bj != 0 {
		goto M
	}
	r = h + 1
	goto b
B:
	bf = m.G1
	bg = Fn785(m, l3, V, b+64, f, b+80, l2, t, bf+35598, 1)
	a = m.M
	if bg < 0 {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	ba = m.G1
	bb = Fn785(m, l3, V, b+64, f, b+80, l2, t, ba+35598, 1)
	a = m.M
	if bb < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
M:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bk == 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bl == 0 {
		goto F
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto L
	}
	goto f
G:
	bq = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	c = bq
	goto H
r:
	aS = m.G1
	Fn702(m, aS+35547, 395, aS+1578)
	a = m.M
	q = 0
	goto p
I:
	br = m.G12
	if c == br {
		goto s
	}
	bs = m.G11
	if c == bs {
		goto s
	}
	bt = m.G5
	if c != bt {
		goto R
	}
s:
	bu = m.G12
	aj = base.B2i32(c == bu)
S:
	if aj != 0 {
		goto T
	}
	bv = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto r
R:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto S
	}
	e = 394
	goto a
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aO
	goto a
T:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[13])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto V
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	d = bF
W:
	O = 396
	if d == 0 {
		e = O
		goto a
	}
	P = m.Env.PyNumber_TrueDivide(m, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		goto u
	}
	o = m.Env.PyDict_Copy(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G22
	if bH == bI {
		goto X
	}
	p = d
	j = 0
	az = b + 68
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aB = m.Env.PyObject_VectorcallDict(m, p, az, aA, o)
	a = m.M
	if j == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aB == 0 {
		e = O
		goto a
	}
	q = aB
	goto p
U:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = m.G25
	if bx != by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
aa:
	K = 395
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[15])))
	l = Fn831(m, b+92, bA)
	a = m.M
	if l == 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto y
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = Fn701(m, bC, b+68, -2147483647, N)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if n == 0 {
		e = K
		goto a
	}
	ap = 0
	Fn735(m, n, ap, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = K
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 395
	if ar == 0 {
		aN = n
		aO = as
		goto t
	}
	e = as
	goto a
Z:
	ak = Fn829(m, v, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		goto r
	}
	goto aa
V:
	bG = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	d = bG
	goto W
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = O
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 396
	if aL != 0 {
		e = aM
		goto a
	}
	aN = d
	aO = aM
	goto t
X:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	p = Q
	j = R
	az = b + 64
	aA = 2
	goto Y
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aR, c, aS, D, E, T, aT, aU, k, u, aV, aW, aX, v, U int32
	var w, F, V, aY, e, aZ, W, a0, X, a1, x, a2, a3, a4, Y, Z int32
	var a5, b, aa, ab, a6, ac, a7, l, a8, a9, G, ba, bb, bc, bd, h int32
	var be, bf, bg, bh, bi, H, ad, ae, af, ag, bj, n, bk, bl, I, bm int32
	var bn, bo, bp, i, bq, br, bs, bt, bu, J, ah, ai, K, o, aj, ak int32
	var L, bv, al, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, y, f int32
	var bH, am, bI, an, bJ, bK, d, ao, N, bL, ap, aq, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, z, bX, A, O, ar, g, bY, bZ, as int32
	var b0, b1, at, au, av, aw, ax, B, ay, az, aA, aB, aC, aD, aE, b2 int32
	var aF, b3, aG, b4, b5, P, aH, Q, R, aI, p, q, r, s, aJ, j int32
	var aK, aL, aM, aN, C, aO, aP, aQ, t int32
	var b6 int64
	_, _ = aX, a4
	S = 0
	aR = m.G0
	c = aR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	aS = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b6
	if l3 == S {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 91836
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 104795
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+104387, c)
	a = m.M
a:
	aQ = m.G1
	Fn886(m, aQ+91829, 422, aQ+2447)
	a = m.M
	t = 0
b:
	m.G0 = c + 80
	return t
p:
	if b != 0 {
		goto G
	}
	Q = 0
	R = 424
q:
	aI = 0
	p = Q
	q = R
	r = aI
	s = aI
c:
	Fn871(m, r)
	a = m.M
	Fn871(m, p)
	a = m.M
	Fn871(m, s)
	a = m.M
	aJ = m.G1
	Fn886(m, aJ+91829, q, aJ+2447)
	a = m.M
	j = 0
d:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if b == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C == 0 {
		t = j
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		t = j
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		t = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = j
	goto b
H:
	a5 = m.Env.PyObject_GetAttr(m, e, W)
	a = m.M
	b = a5
	goto p
I:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		e = F
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = aY
J:
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if X == 0 {
		goto H
	}
	a1 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	b = a1
	goto p
n:
	if l2 != 1 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	w = v
	goto j
o:
	aT = m.G1
	aU = Fn978(m, l3, l1+l2<<2, c+64, c+60, l2, D, aT+91836)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aU < 0 {
		goto I
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 91836
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 104795
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104387, c+32)
	a = m.M
	goto a
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto o
G:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
M:
	ab = 425
	a6 = m.G5
	ac = Fn1038(m, b, a6)
	a = m.M
	if ac < 0 {
		goto k
	}
	if ac != 0 {
		goto e
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[19])))
	a8 = m.G5
	if l != a8 {
		goto N
	}
	a9 = m.G5
	if b != a9 {
		goto f
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	b2 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aG == 0 {
		goto O
	}
	b4 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	P = b4
P:
	if P != 0 {
		j = P
		goto d
	}
	Q = 0
	R = 426
	goto q
s:
	p = aH
	q = ab
	r = b
	s = 0
	goto c
k:
	aH = 0
	goto s
t:
	if ag != 0 {
		goto e
	}
	bj = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[20])))
	bk = m.G5
	if n != bk {
		goto Q
	}
	bl = m.G5
	if b != bl {
		goto g
	}
	o = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if o != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G25
	if L != bv {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		f = b
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 1
	f = b
v:
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[18])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if an == 0 {
		goto S
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	d = bJ
T:
	ao = 427
	if d != 0 {
		goto U
	}
	aC = 0
V:
	p = aC
	q = ao
	r = f
	s = 0
	goto c
f:
	h = m.Env.PyObject_RichCompare(m, b, l, int32(2))
	a = m.M
	if h == 0 {
		goto k
	}
	be = m.G12
	if h == be {
		goto w
	}
	bf = m.G11
	if h == bf {
		goto w
	}
	bg = m.G5
	if h != bg {
		goto W
	}
w:
	bh = m.G12
	H = base.B2i32(h == bh)
X:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto x
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	af = 0
	if H < af {
		aH = af
		goto s
	}
	ag = H
	goto t
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = m.G23
	if G == ba {
		goto f
	}
	bb = m.G24
	if G != bb {
		goto Y
	}
	if b == l {
		goto e
	}
	goto f
Y:
	bc = m.G25
	if G != bc {
		goto f
	}
	if b == l {
		goto e
	}
	bd = m.Env.PyUnicode_Equal(m, b, l)
	a = m.M
	ag = base.B2i32(bd != 0)
	goto t
W:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	H = bi
	goto X
g:
	i = m.Env.PyObject_RichCompare(m, b, n, int32(2))
	a = m.M
	if i == 0 {
		goto k
	}
	bq = m.G12
	if i == bq {
		goto y
	}
	br = m.G11
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto Z
	}
y:
	bt = m.G12
	J = base.B2i32(i == bt)
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	K = 0
	if J < K {
		p = K
		q = ab
		r = b
		s = K
		goto c
	}
	o = J
	goto h
Q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = m.G23
	if I == bm {
		goto g
	}
	bn = m.G24
	if I != bn {
		goto ab
	}
	if b != n {
		goto g
	}
	o = 1
	goto h
ab:
	bo = m.G25
	if I != bo {
		goto g
	}
	if b == n {
		o = 1
		goto h
	}
	bp = m.Env.PyUnicode_Equal(m, b, n)
	a = m.M
	o = base.B2i32(bp != 0)
	goto h
Z:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = bu
	goto aa
R:
	bw = m.G24
	if L != bw {
		goto ac
	}
	bx = m.G24
	by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	y = bz
A:
	if y != 0 {
		f = y
		goto v
	}
	Q = 0
	R = 427
	goto q
ac:
	bA = m.G23
	if L == bA {
		bB = m.G23
		bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
		bD = m.T0[bC].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		y = bD
		goto A
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[21])))
	bG = m.Env.PyObject_Format(m, b, bF)
	a = m.M
	y = bG
	goto A
S:
	bK = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	d = bK
	goto T
U:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G25
	if N != bL {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto ae
	}
	g = d
m:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = 25
	av = 31
	aw = 2
	ax = 7
	B = Fn1025(m, c+64, 3, b0+b1+1, at<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(at)>>(uint(aw)%32))&ax|(as<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(as)>>(uint(aw)%32))&ax))
	a = m.M
	if B != 0 {
		goto af
	}
	p = 0
	q = ao
	r = f
	s = g
	goto c
B:
	if 1073741823 < O {
		g = A
		goto m
	}
	ar = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		g = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = A
	goto m
ad:
	bM = m.G24
	if N != bM {
		goto ag
	}
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bP
C:
	if z == 0 {
		aC = d
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	O = bX
	goto B
ae:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	A = d
	O = aq
	goto B
ag:
	bQ = m.G23
	if N == bQ {
		bR = m.G23
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bT
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[21])))
	bW = m.Env.PyObject_Format(m, d, bV)
	a = m.M
	z = bW
	goto C
af:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto D
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		j = B
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		j = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = B
	goto d
O:
	b5 = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	P = b5
	goto P
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, K, L, Z, a9, ba, k, w, bb, bc, bd, x, aa int32
	var d, ab, ac, be, bf, l, ad, ae, af, y, bg, bh, bi, ag, ah, ai int32
	var aj, ak, bj, bk, bl, bm, bn, bo, bp, c, al, am, an, bq, br, bs int32
	var bt, ao, ap, e, bu, aq, bv, bw, bx, by, bz, g, bA, bB, ar, bC int32
	var bD, bE, z, N, as, at, au, av, aw, p, ax, O, P, Q, bF, bG int32
	var R, ay, bH, bI, S, bJ, bK, T, n, az, aA, aB, aC, aD, aE, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, A, aG, aH, f, bS, bT, aI, aJ, h int32
	var bU, bV, aK, B, aL, bW, aM, bX, bY, bZ, U, C, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, W, aW, D, q, E, F, aX, aY, G, H int32
	var I, aZ, a0, o, r, a1, X, s, t, a2, a3, j, i, J, a4, a5 int32
	var a6, u, v int32
	var b0 int64
	_, _, _, _ = bd, bi, bn, bP
	Y = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == Y {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+104387, b+32)
	a = m.M
a:
	a6 = m.G1
	Fn886(m, a6+43134, 1425, a6+2447)
	a = m.M
	u = 0
	v = b
d:
	m.G0 = v + 96
	return u
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if J == 0 {
		u = j
		v = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		u = j
		v = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		u = j
		v = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = j
	v = i
	goto d
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak != 0 {
		goto G
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+52717, b)
	a = m.M
H:
	al = 0
	D = al
	q = l
	E = 1426
	F = al
m:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if F == 0 {
		o = D
		r = E
		goto e
	}
	G = D
	H = E
	I = F
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		o = G
		r = H
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		o = G
		r = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = G
	r = H
e:
	a1 = m.G1
	Fn886(m, a1+43134, r, a1+2447)
	a = m.M
	X = 0
	if o == X {
		j = X
		i = b
		goto c
	}
	s = o
	t = X
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		j = t
		i = b
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		j = t
		i = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	i = b
	goto c
J:
	if k == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l != 0 {
		goto E
	}
	af = m.G1
	Fn886(m, af+43134, 1426, af+2447)
	a = m.M
	j = 0
	i = b
	goto c
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	d = x
	goto h
l:
	a9 = m.G1
	ba = Fn978(m, l3, l1+l2<<2, b+88, b+84, l2, K, a9+43152)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ba < 0 {
		goto J
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 43152
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 104795
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+104387, b+64)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto l
N:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bq = m.G12
	if c == bq {
		goto r
	}
	br = m.G11
	if c == br {
		goto r
	}
	bs = m.G5
	if c != bs {
		goto O
	}
r:
	bt = m.G12
	ap = base.B2i32(c == bt)
P:
	if ap != 0 {
		goto Q
	}
	f = c
f:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G24
	if bS != bT {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		h = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
	h = f
s:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G37
	if bU != bV {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= B {
		goto t
	}
	if B <= aK>>1 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bW+B<<2))) = h
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto U
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
U:
	s = f
	t = aU
	goto o
G:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	if c != 0 {
		goto N
	}
	goto H
O:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto P
	}
	o = c
	r = 1427
	goto e
v:
	G = c
	H = 1427
	I = e
	goto I
i:
	aW = m.G1
	Fn886(m, aW+43134, W, aW+2447)
	a = m.M
	s = V
	t = 0
	goto o
w:
	V = c
	W = 1428
	goto i
Q:
	e = Fn896(m, c, -1, 1)
	a = m.M
	if e == 0 {
		V = c
		W = 1427
		goto i
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[26])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bv == 0 {
		bw = m.G1
		bx = m.G16
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		m.Env.PyErr_SetString(m, by, bw+53006)
		a = m.M
		goto v
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	g = m.Env.PyLong_FromLong(m, bz)
	a = m.M
	if g == 0 {
		goto v
	}
	bA = m.G5
	if g != bA {
		goto V
	}
	bB = m.G5
	if e != bB {
		goto x
	}
	n = 1
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if n != 0 {
		goto W
	}
	f = c
	goto f
j:
	n = base.B2i32(T == 0)
	goto b
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = bJ - bK
	goto j
A:
	if 0 <= S {
		n = S
		goto b
	}
	D = c
	q = g
	E = 1427
	F = e
	goto m
x:
	bH = m.Env.PyObject_RichCompare(m, e, g, int32(2))
	a = m.M
	bI = Fn988(m, bH)
	a = m.M
	S = bI
	goto A
V:
	if e == g {
		n = 1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G23
	if ar == bC {
		bD = Fn1039(m, e, g)
		a = m.M
		S = bD
		goto A
	}
	bE = m.G24
	if ar != bE {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != N {
		goto Y
	}
	p = int32(uint32(z) >> 3)
Z:
	if p == 0 {
		n = 1
		goto b
	}
	if p == 1 {
		goto X
	}
	ax = p<<2 + 8
	O = p
	P = e + ax
	Q = g + ax
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bF - bG
	if uint32(O) < 2 {
		T = R
		goto j
	}
	ay = -4
	if R == 0 {
		O = O + -1
		P = P + ay
		Q = Q + ay
		goto aa
	}
	T = R
	goto j
Y:
	as = 3
	at = z & as
	if at != N&as {
		n = 0
		goto b
	}
	au = 0
	av = 3
	aw = int32(uint32(z) >> (uint(av) % 32))
	if base.B2i32(aw-int32(uint32(N)>>(uint(av)%32)) != au)&base.B2i32(at != 1) != 0 {
		n = au
		goto b
	}
	p = aw
	goto Z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto ac
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = m.G1
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, bM+52717, b+16)
	a = m.M
	goto w
ac:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[25])))
	A = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	if A == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = A
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = A
	goto f
R:
	aJ = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	V = f
	W = 1429
	goto i
B:
	D = f
	q = h
	E = 1429
	F = aV
	goto m
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = 0
	C = m.Env.PyObject_VectorcallMethod(m, bZ, b+88, int32(-2147483646), U)
	a = m.M
	if C == U {
		aV = U
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
t:
	aM = 0
	bX = m.Env.PyList_Append(m, d, h)
	a = m.M
	if aM <= bX {
		goto g
	}
	aV = aM
	goto B
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aW, b, aX, A, B, H, aY, aZ, j, r, a0, a1, a2, s, I int32
	var c, J, K, a3, a4, f, L, N, O, P, Q, a5, a6, a7, a8, a9 int32
	var t, ba, bb, bc, R, S, bd, be, d, T, U, V, W, bf, bg, o int32
	var X, C, Y, Z, aa, ab, D, bh, bi, g, ac, ad, ae, af, ag, ah int32
	var bj, bk, bl, bm, bn, bo, bp, e, ai, aj, ak, al, bq, br, am, p int32
	var an, E, ao, ap, aq, ar, as, bs, bt, at, h, au, av, bu, bv, aw int32
	var u, ax, bw, bx, by, bz, ay, v, az, aA, aB, aC, aD, aE, aF, w int32
	var x, y, aG, aH, aI, aJ, F, k, l, n, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, i, z, aU, aV, q int32
	var bA int64
	_, _, _, _ = a2, a9, bc, bn
	G = 0
	aW = m.G0
	b = aW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aX = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	if l3 == G {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 41204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+104387, b+32)
	a = m.M
a:
	aQ = m.G1
	Fn886(m, aQ+41186, 1664, aQ+2447)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == 0 {
		q = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		q = i
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = i
	goto c
n:
	i = 0
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aT = m.G1
	Fn886(m, aT+41186, 1665, aT+2447)
	a = m.M
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if k == 0 {
		i = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		i = l
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = l
	goto b
r:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = m.G1
	Fn886(m, aJ+41186, 1666, aJ+2447)
	a = m.M
	F = 0
	k = F
	l = F
	n = F
	goto f
d:
	aG = m.G1
	Fn886(m, aG+41186, y, aG+2447)
	a = m.M
	k = w
	l = 0
	n = x
	goto f
h:
	w = h
	x = p
	y = 1668
	goto d
t:
	k = h
	l = aF
	n = p
	goto f
u:
	aE = m.G1
	Fn886(m, aE+41186, 1665, aE+2447)
	a = m.M
	goto n
D:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	d = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	if d == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto v
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
E:
	W = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+96, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto i
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Z = C
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
F:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bi, b+96, int32(-2147483647), D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto w
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ae = 1666
	if g != 0 {
		goto H
	}
	w = 0
	x = D
	y = ae
	goto d
I:
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
J:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a4, b+96, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if f == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if P == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		goto D
	}
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = m.G1
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, a6+52717, b)
	a = m.M
	goto o
l:
	if l2 != 1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c = s
	goto j
m:
	aY = m.G1
	aZ = Fn978(m, l3, l1+l2<<2, b+96, b+92, l2, A, aY+41204)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aZ < 0 {
		goto I
	}
	if l2 != 0 {
		c = j
		goto j
	}
	if j != 0 {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 41204
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 104795
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+104387, b+64)
	a = m.M
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto m
H:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = m.G1
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+52717, b+16)
	a = m.M
	goto r
O:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	e = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	if e == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
P:
	al = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	am = 0
	p = m.Env.PyObject_VectorcallMethod(m, br, b+96, int32(-2147483646), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto k
	}
	E = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ap = E
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ar = 0
	if p == ar {
		w = ar
		x = am
		y = ae
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	at = 0
	h = m.Env.PyObject_VectorcallMethod(m, bt, b+96, int32(-2147483645), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if h == 0 {
		w = at
		x = p
		y = 1667
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G37
	if bu != bv {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw <= u {
		goto A
	}
	if u <= aw>>1 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bw+u<<2))) = h
e:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		aF = aB
		goto t
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	aF = aD
	goto t
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ay = 0
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483646), ay)
	a = m.M
	if v == ay {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
A:
	bx = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= bx {
		goto e
	}
	goto h
	goto h
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, n, y, a1, a2, a3, z, S int32
	var c, a4, T, a5, U, a6, A, a7, a8, a9, V, W, ba, f, X, bb int32
	var bc, Y, bd, Z, be, bf, bg, bh, h, aa, ab, bi, ac, bj, ad, bk int32
	var bl, e, bm, bn, ae, bo, af, bp, bq, br, bs, d, B, ag, bt, bu int32
	var bv, bw, ah, bx, J, by, t, ai, aj, bz, bA, bB, ak, al, bC, bD int32
	var g, am, an, bE, bF, ao, C, ap, bG, bH, bI, bJ, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, i, bK, bL, K, L, aA, aB, aC, aD int32
	var s, u, aE, aF, bM, bN, v, aG, aH, aI, aJ, E, N, aK, aL, j int32
	var k, aM, O, w, F, aN, aO, aP, P, o, p, aQ, aR, q, r, aS int32
	var aT, l, G, aU, aV, aW, x int32
	var bO int64
	_, _ = a3, a9
	Q = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 41140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+104387, b)
	a = m.M
b:
	aW = m.G1
	Fn886(m, aW+41122, 1671, aW+2447)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
l:
	if f != 0 {
		goto C
	}
	X = m.G1
	Fn886(m, X+41122, 1672, X+2447)
	a = m.M
	l = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		x = l
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		x = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = l
	goto c
D:
	ba = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	f = ba
	goto l
E:
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
g:
	a4 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[31])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if U == 0 {
		goto D
	}
	a6 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	f = a6
	goto l
j:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto g
k:
	aZ = m.G1
	a0 = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, H, aZ+41140)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto E
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 41140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+104387, b+32)
	a = m.M
	goto b
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto k
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G37
	if bb != bc {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y <= bd>>1 {
		goto I
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+Z<<2)))
	h = bf
m:
	if h != 0 {
		goto J
	}
	O = 1672
	w = f
	F = 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	aP = m.G1
	Fn886(m, aP+41122, O, aP+2447)
	a = m.M
	P = 0
	if h == P {
		q = F
		r = P
		goto h
	}
	o = F
	p = P
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		q = o
		r = p
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		q = o
		r = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = o
	r = p
h:
	if q == 0 {
		l = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		l = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		l = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto d
H:
	bh = Fn1099(m, f)
	a = m.M
	h = bh
	goto m
I:
	bg = Fn1098(m, f)
	a = m.M
	h = bg
	goto m
J:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[31])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto K
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = bk
L:
	if e != 0 {
		goto M
	}
	j = 1673
	k = 0
a:
	aM = m.G1
	Fn886(m, aM+41122, j, aM+2447)
	a = m.M
	o = k
	p = 0
	goto e
K:
	bl = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bl
	goto L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G37
	if bm != bn {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae <= bo>>1 {
		goto O
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+af<<2)))
	d = bq
q:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto P
	}
	if 1073741823 < B {
		goto r
	}
	ag = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = m.G25
	if bt != bu {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G25
	if bv == bw {
		goto R
	}
Q:
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if t == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		i = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	i = t
s:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G22
	if bK == bL {
		goto T
	}
	s = 0
	u = i
	aE = b + 68
	aF = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	v = Fn895(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	E = 1675
	if v == 0 {
		j = E
		k = d
		goto a
	}
	N = 0
	Fn934(m, v, N, N, N)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = E
		k = d
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		j = E
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = E
	k = d
	goto a
N:
	bs = Fn1099(m, e)
	a = m.M
	d = bs
	goto q
O:
	br = Fn1098(m, e)
	a = m.M
	d = br
	goto q
P:
	if 1073741823 < B {
		goto u
	}
	ax = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ay = m.G1
	Fn886(m, ay+41122, 1673, ay+2447)
	a = m.M
	az = 0
	o = az
	p = az
	goto e
R:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bD, b+64, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if g != 0 {
		goto W
	}
	j = 1676
	k = d
	goto a
S:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aj, bA)
	a = m.M
	if bB != 0 {
		goto X
	}
	j = 1675
	k = d
	goto a
w:
	ak = Fn899(m, J)
	a = m.M
	if ak != 0 {
		i = ak
		goto s
	}
	j = 1675
	k = d
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
W:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G37
	if bE != bF {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao <= C {
		goto x
	}
	if C <= ao>>1 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+C<<2))) = g
f:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		o = d
		p = au
		goto e
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	o = d
	p = aw
	goto e
Y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if D != 0 {
		goto aa
	}
	O = 1676
	w = g
	F = d
	goto n
x:
	bH = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= bH {
		goto f
	}
	O = 1676
	w = g
	F = d
	goto n
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
T:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	s = L
	u = K
	aE = b + 64
	aF = 2
	goto U
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, C, D, E, V, bc, bd, W, be, X, bf, Y, F, Z int32
	var bg, l, aa, G, ab, bh, n, ac, H, ad, bi, ae, bj, af, I, bk int32
	var o, bl, bm, bn, p, ag, ah, J, ai, bo, aj, bp, bq, br, q, ak int32
	var bs, r, al, bt, am, bu, an, bv, K, L, N, O, ao, bw, bx, P int32
	var by, i, ap, s, bz, bA, bB, t, aq, ar, u, as, at, v, au, av int32
	var w, aw, ax, ay, az, bC, bD, bE, aA, e, bF, bG, Q, R, aB, aC int32
	var aD, aE, c, f, aF, aG, bH, g, aH, d, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, bI, bJ, aQ, aR, S, aS, aT, aU, aV, aW, T, aX, aY, h int32
	var aZ, j, x, a0, a1, y, a2, a3, z, a4, a5, A, a6, a7, B, a8 int32
	var a9, k int32
	var ba, bK, bL, bM int64
	_, _ = bn, bB
	U = 0
	bb = m.G0
	b = bb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	C = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == U {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 57266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, s+104387, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	ay = m.G1
	Fn886(m, ay+57259, 1904, ay+2447)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		k = j
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		k = j
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = j
	goto c
a:
	aZ = m.G1
	Fn886(m, aZ+57259, h, aZ+2447)
	a = m.M
	j = 0
	goto t
m:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G22
	if bF == bG {
		goto A
	}
	c = 0
	f = e
	aF = b + 96 | 4
	aG = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bH = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	if g == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
D:
	d = m.Env.PyObject_Vectorcall(m, f, aF, aG, g)
	a = m.M
	if c == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d != 0 {
		goto E
	}
	h = 1906
	goto a
F:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto w
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, az, bD)
	a = m.M
	if bE != 0 {
		goto G
	}
	h = 1906
	goto a
o:
	ao = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bx, P, by)
	a = m.M
	if i == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		e = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	e = i
	goto m
r:
	if l2 != 1 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bo = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto I
	}
	bp = m.G12
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
I:
	bq = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[38])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bt = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < am {
		goto L
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = am + 1
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	bv = m.G12
	K = q
	L = r
	N = bv
	O = an
	goto o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	bc = m.G1
	bd = Fn978(m, l3, l1+l2<<2, b+96, b+64, l2, D, bc+57266)
	a = m.M
	if bd < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W != 0 {
		F = W
		goto M
	}
	be = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < X {
		goto N
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = X + 1
N:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	F = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		G = Z
		goto O
	}
	bg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	G = l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		H = ab
		goto Q
	}
	bh = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	H = n
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad != 0 {
		I = ad
		goto S
	}
	bi = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ae {
		goto T
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae + 1
T:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	I = af
S:
	if l2 != 0 {
		K = G
		L = H
		N = F
		O = I
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		K = G
		L = H
		N = F
		O = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+104387, b+32)
	a = m.M
	goto d
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto s
w:
	aA = Fn899(m, P)
	a = m.M
	if aA != 0 {
		e = aA
		goto m
	}
	h = 1906
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
A:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + 1
V:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	c = R
	f = Q
	aF = b + 96
	aG = 2
	goto B
C:
	if c == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	T = 1906
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = T
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = T
	goto a
E:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
X:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aQ = m.Env.PyObject_VectorcallMethod(m, bJ, b+96, int32(-2147483647), aP)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	S = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		aT = S
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS
Y:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if aQ != 0 {
		j = aQ
		goto t
	}
	h = 1907
	goto a
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>13)&1023, O, j, j, I, j, j, l2, l3, l3, Y&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aS, b, L, r, N, A, O, B, P, C, Q, aT, aU, D, R int32
	var E, S, F, T, s, aV, aW, aX, aY, aZ, U, V, G, H, a0, I int32
	var J, j, k, a1, a2, a3, a4, W, d, X, f, l, Y, a5, a6, c int32
	var Z, aa, ab, ac, ad, ae, n, af, a7, a8, e, ag, ah, ai, aj, ak int32
	var a9, ba, al, t, am, bb, bc, bd, be, u, an, ao, bf, bg, bh, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, o, aA, h, i, aB, aC int32
	var aD, aE, g, v, aF, aG, aH, aI, aJ, aK, p, w, bi, bj, bk, x int32
	var aL, aM, y, aN, aO, z, aP, aQ, aR, q int32
	var bl, bm int64
	_, _ = aX, bk
	K = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == K {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 37772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104387, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aR = m.G1
	Fn2460(m, aR+37721, 823, aR+2690)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 37772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+104387, b+32)
	a = m.M
	goto d
C:
	p = k + 2
	goto a
D:
	p = k + 3
	goto a
E:
	p = l2 + H
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if c == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
I:
	ae = 0
	n = m.Env.PyList_New(m, ae)
	a = m.M
	if n == ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto K
	}
	o = 825
h:
	aA = m.G1
	Fn2460(m, aA+37721, o, aA+2690)
	a = m.M
	h = e
	i = 0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		g = i
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		g = i
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = i
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		q = g
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = g
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto f
v:
	U = 3
	V = l2 & U
	if V == U {
		J = l2
		goto L
	}
	G = b + 80 + l2<<2
	H = 0
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		goto E
	}
	I = H + 1
	if V^I != 3 {
		G = G + 4
		H = I
		goto M
	}
	J = l2 + I
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + J<<2
	k = J
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	p = k + 1
	goto a
z:
	aY = m.G1
	aZ = Fn2662(m, l3, N, b+64, b+80, l2, r, aY+37772)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto v
m:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aT = m.G1
	aU = Fn2662(m, l3, N, b+64, b+80, l2, r, aT+37772)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto D
	}
	W = k + 4
	if W != 3 {
		j = j + 16
		k = W
		goto N
	}
	goto g
H:
	az = m.G1
	Fn2460(m, az+37721, 824, az+2690)
	a = m.M
	g = 0
	goto b
J:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = m.G1
	Fn2460(m, ax+37721, 825, ax+2690)
	a = m.M
	ay = 0
	h = ay
	i = ay
	goto k
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	au = m.G1
	Fn2460(m, au+37721, 824, au+2690)
	a = m.M
	g = 0
	goto b
K:
	ak = m.Env.PySequence_Contains(m, e, f)
	a = m.M
	if !(0 <= ak) {
		o = 830
		goto h
	}
	if ak != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G37
	if a9 != ba {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al <= t {
		goto y
	}
	if t <= al>>1 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+t<<2))) = f
c:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[47])))
	bh = m.Env.PyObject_SetItem(m, d, bg, c)
	a = m.M
	if 0 <= bh {
		goto X
	}
	o = 832
	goto h
V:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto Y
	}
	o = 831
	goto h
y:
	bc = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= bc {
		goto c
	}
	o = 831
	goto h
Y:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
X:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		h = e
		i = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	h = e
	i = ar
	goto k
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bp, b, bq, Y, Z, ao, aa, br, bs, o, F, bt, bu, bv, G int32
	var ap, d, ab, bw, aq, ar, as, H, bx, by, bz, at, au, e, av, bA int32
	var bB, aw, bC, ax, ay, az, aA, p, aB, aC, bD, bE, ac, ad, aD, aE int32
	var bF, I, J, z, ae, af, aF, i, aG, aH, ag, f, g, bG, u, aI int32
	var aJ, aK, c, aL, aM, aN, bH, ah, bI, A, aO, aP, bJ, bK, bL, ai int32
	var aQ, aR, aS, aT, B, aU, aV, aW, aX, aY, bM, bN, v, C, aZ, a0 int32
	var aj, ak, a1, a2, q, j, K, L, al, w, a3, a4, a5, a6, a7, a8 int32
	var a9, bO, bP, N, O, P, Q, R, ba, bb, r, s, t, S, bc, bd int32
	var x, y, D, T, be, bf, bg, bQ, U, V, W, am, bh, k, l, n int32
	var bi, bj, bk, bl, h, X, bm, bn, bo, E int32
	var bR int64
	_, _ = bv, bz
	an = 0
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bq = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == an {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 7982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104795
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, H+104387, b)
	a = m.M
a:
	bo = m.G1
	Fn3304(m, bo+7943, 800, bo+2006)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		E = h
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		E = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	E = h
	goto c
E:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto F
	}
	r = 0
	s = ab
	t = 805
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		x = r
		y = s
		D = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		x = r
		y = s
		D = t
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		x = r
		y = s
		D = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = r
	y = s
	D = t
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn3304(m, bg+7943, D, bg+2006)
	a = m.M
	if e != 0 {
		goto G
	}
	k = x
	l = y
	n = 0
e:
	if l == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		h = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		h = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = n
	goto b
H:
	if o == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bw = m.G5
	if d != bw {
		goto E
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
	goto b
r:
	if l2 != 1 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d = G
	goto j
s:
	aa = 0
	br = m.G1
	bs = Fn3405(m, l3, l1+l2<<2, b+56, aa, b+52, l2, Y, br+7982, aa)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < aa {
		goto H
	}
	if l2 != 0 {
		d = o
		goto j
	}
	if o != 0 {
		d = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 7982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104795
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+104387, b+32)
	a = m.M
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto s
t:
	if 1073741823 < am {
		k = U
		l = V
		n = W
		goto e
	}
	bh = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = U
		l = V
		n = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = U
	l = V
	n = W
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G10
	bB = m.G1
	if av == bA {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[53])))
	bC = m.G38
	if av != bC {
		goto L
	}
K:
	ax = m.Env.PyDict_Size(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		z = d
		ae = 1
		af = ax
		goto u
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + az
	z = d
	ae = az
	af = ax
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z != 0 {
		i = z
		aG = ae
		aH = af
		goto v
	}
	aF = 0
M:
	x = aF
	y = 0
	D = 806
	goto d
v:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	f = ag
	g = ag
k:
	bG = Fn3422(m, i, aH, b+76, b+72, b+68, aG)
	a = m.M
	switch bG + 1 {
	case 0:
		P = f
		Q = g
		R = 806
		goto N
	case 1:
		goto O
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[54])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[55])))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bH, ah, bI)
	a = m.M
	if A == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = A
R:
	aU = m.Env.PyObject_IsInstance(m, c, B)
	a = m.M
	if aU == -1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if aU == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
T:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G22
	if bM == bN {
		goto U
	}
	q = c
	j = 0
	K = -2147483648
	L = b + 60
o:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	w = Fn3295(m, q, L, K, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if j == al {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if w != 0 {
		goto V
	}
	N = c
	O = 808
q:
	P = N
	Q = u
	R = O
N:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		r = P
		s = Q
		t = R
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		r = P
		s = Q
		t = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = P
	s = Q
	t = R
	goto g
y:
	i = p
	aG = aA
	aH = 0
	goto v
L:
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), aA)
	a = m.M
	if p != 0 {
		goto X
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aF = aB
	goto M
f:
	z = I
	ae = 0
	af = J
	goto u
W:
	bF = m.Env.PyObject_GetIter(m, d)
	a = m.M
	I = bF
	J = 0
	goto f
X:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = m.G32
	if aC == bD {
		goto y
	}
	bE = m.G37
	if aC == bE {
		goto y
	}
	ac = m.Env.PyObject_GetIter(m, p)
	a = m.M
	ad = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		I = ac
		J = ad
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		I = ac
		J = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = ac
	J = ad
	goto f
Y:
	N = c
	O = 812
	goto q
S:
	bP = m.Env.PyDict_SetItem(m, e, u, c)
	a = m.M
	if 0 <= bP {
		f = c
		g = u
		goto k
	}
	goto Y
U:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
aa:
	aj = 1
	ak = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	j = v
	K = aj
	L = ak
	goto o
n:
	N = c
	O = 807
	goto q
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ab
	}
	k = f
	l = g
	n = e
	goto e
P:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aP, bK)
	a = m.M
	if bL != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
A:
	ai = Fn3307(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai != 0 {
		B = ai
		goto R
	}
	goto n
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	U = f
	V = g
	W = e
	am = aT
	goto t
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = m.G5
	if w == a9 {
		f = a9
		g = u
		goto k
	}
	bO = m.Env.PyDict_SetItem(m, e, u, w)
	a = m.M
	if 0 <= bO {
		f = w
		g = u
		goto k
	}
	N = w
	O = 810
	goto q
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	U = x
	V = y
	W = 0
	am = bQ
	goto t
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bP, b, c, bQ, bR, bS, bT, bU, k, au, bV, bW, bX, E, bY, bZ int32
	var av, aw, F, b0, ax, G, H, ad, ay, az, b1, ae, h, l, b2, aA int32
	var b3, af, aB, ag, aC, aD, ah, ai, s, aE, aj, aF, aG, b4, b5, b6 int32
	var t, aH, aI, aJ, aK, aL, d, g, aM, aN, aO, b7, b8, aP, aQ, I int32
	var aR, b9, aS, ak, aT, aU, u, ca, cb, cc, cd, al, aV, aW, ce, cf int32
	var cg, J, aX, am, aY, an, aZ, a0, v, w, a1, a2, f, a3, a4, ch int32
	var ao, n, x, a5, ci, cj, a6, a7, a8, a9, ba, y, z, K, bb, bc int32
	var L, bd, be, i, ck, cl, bf, ap, cm, bg, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, e, aq, bh, bi, bj, cz, cA, N, cB, cC int32
	var cD, bk, j, cE, cF, bl, cG, cH, bm, bn, bo, bp, bq, O, br, bs int32
	var bt, bu, P, Q, bv, bw, bx, by, bz, cI, bA, bB, cJ, cK, cL, R int32
	var bC, bD, ar, A, B, C, D, S, T, U, V, W, X, Y, Z, aa int32
	var ab, bE, bF, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN, as int32
	var cM, bO, ac, at int32
	_, _, _, _ = bX, cd, cg, cL
	bP = m.G0
	b = bP - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto J
	case 1:
		goto K
	default:
		at = 0
	}
r:
	m.G0 = b + 80
	return at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3655(m, l0)
	a = m.M
	at = ac
	goto r
a:
	as = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == as {
		ac = as
		goto c
	}
	bO = m.G1
	Fn3756(m)
	a = m.M
	Fn3641(m, bO+29050, 60, bO+1694)
	a = m.M
	ac = as
	goto c
d:
	if p == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if r == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	if bF != 0 {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = X
	p = Y
	q = aa
	r = ab
	goto d
m:
	if U == 0 {
		o = S
		p = T
		q = V
		r = W
		goto d
	}
	X = S
	Y = T
	Z = U
	aa = V
	ab = W
	goto s
b:
	S = A
	T = 0
	U = B
	V = C
	W = D
	goto m
t:
	ar = 0
	A = ar
	B = bD
	C = ar
	D = ar
	goto b
e:
	bC = 0
	S = bC
	T = d
	U = g
	V = bC
	W = R
	goto m
u:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cI = Fn3755(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	bA = m.G1
	if n != 0 {
		goto M
	}
	bB = 21106
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	cJ = m.G26
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bA+41674, b+48)
	a = m.M
L:
	A = 0
	B = g
	C = n
	D = 0
	goto b
w:
	A = e
	B = g
	C = 0
	D = aq
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = P
	goto r
O:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = m.Env.PyObject_Repr(m, cA)
	a = m.M
	if N == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[56])))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = m.G25
	if cC == cD {
		j = N
		goto P
	}
	bk = Fn3763(m, N, cB)
	a = m.M
	if bk == 0 {
		goto w
	}
	j = bk
P:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	O = Fn3760(m, b+68, 3, cG+cH+1, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if O == 0 {
		A = e
		B = g
		C = j
		D = aq
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		P = O
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		P = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	goto f
y:
	bj = 0
	A = bj
	B = bh
	C = bj
	D = bi
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G32
	if aO == b7 {
		goto Q
	}
	b8 = m.G37
	if aO != b8 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != 2 {
		u = aP
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		aS = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = b9
S:
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aT <= 1073741823 {
		an = ak
		aZ = I
		a0 = aT
		goto B
	}
	v = ak
	w = I
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		y = v
		z = w
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		a8 = v
		a9 = d
		ba = w
		goto D
	}
	y = v
	z = w
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if K == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	if L == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = m.G5
	if i != ck {
		goto T
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = m.Env.PyObject_Repr(m, cl)
	a = m.M
	if bf == 0 {
		bD = g
		goto t
	}
	P = bf
	goto f
h:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		ac = aJ
		goto c
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	ac = aL
	goto c
F:
	aF = m.T0[aj].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aF != 0 {
		d = aF
		g = s
		aM = aE
		aN = aj
		goto z
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		t = s
		goto h
	}
	b4 = m.G27
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn3667(m, aG, b5)
	a = m.M
	if b6 == 0 {
		bD = s
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto h
q:
	b2 = m.G37
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != b2 {
		goto U
	}
	if aA <= l {
		t = h
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b3+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if aB < 1073741824 {
		aD = aB
		ah = af
		goto G
	}
	ai = af
H:
	d = ai
	g = h
	aM = l + 1
	aN = 0
	goto z
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	if l2 == ad {
		bh = H
		bi = ad
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if az != 0 {
		s = H
		aE = ay
		aj = az
		goto F
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ae = b1
	h = H
	l = ay
	goto q
J:
	bR = m.G5
	if l2 == bR {
		goto V
	}
	if l2 == 0 {
		goto a
	}
	bS = m.G1
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+29677)
	a = m.M
	goto a
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 99464
		bV = m.G35
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, au+5851, b)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = m.G37
	if E == bY {
		goto W
	}
	bZ = m.G32
	if E != bZ {
		goto X
	}
W:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		ae = E
		h = k
		l = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	ae = E
	h = k
	l = av
	goto q
X:
	F = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if F == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ax != 0 {
		s = F
		aE = -1
		aj = ax
		goto F
	}
	G = 0
	X = G
	Y = G
	Z = F
	aa = G
	ab = G
	goto s
G:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
	ai = ah
	goto H
U:
	if aA <= l {
		t = h
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		ai = ag
		goto H
	}
	aD = aC
	ah = ag
	goto G
D:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	y = a8
	z = ba
	goto g
R:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto Y
	}
	R = 0
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	v = an
	w = aZ
	goto C
Z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aX + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= aY {
		v = am
		w = J
		goto C
	}
	an = am
	aZ = J
	a0 = aY
	goto B
A:
	if u < 3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ca = m.G1
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+104471, b+16)
	a = m.M
	R = 0
	goto e
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU == 2 {
		goto Z
	}
	u = aU
	goto A
ab:
	al = 0
	if u < al {
		R = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aV = m.G1
	if u != 0 {
		goto ac
	}
	aW = 21106
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + aW
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aV+41674, b+32)
	a = m.M
	R = al
	goto e
ac:
	aW = 104795
	goto ad
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	n = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		bx = 0
		goto u
	}
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		bx = 1
		goto u
	}
	a5 = 0
	ci = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn3754(m, ci)
	a = m.M
	if cj < a5 {
		S = x
		T = a5
		U = g
		V = n
		W = f
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		y = x
		z = n
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		y = x
		z = n
		goto g
	}
	a8 = x
	a9 = f
	ba = n
	goto D
T:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = m.G25
	if ap != cm {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = cn
i:
	aq = 0
	if e != 0 {
		goto O
	}
	bh = g
	bi = aq
	goto y
ae:
	co = m.G24
	if ap == co {
		cp = m.G24
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cr
		goto i
	}
	cs = m.G23
	if ap == cs {
		ct = m.G23
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cv
		goto i
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	cy = m.Env.PyObject_Format(m, i, cx)
	a = m.M
	e = cy
	goto i
M:
	bB = 104795
	goto N
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, ag, bg, z, ah, N, ai, O, aj, P, bh, bi, Q, ak, R int32
	var al, A, bj, bk, bl, S, bm, bn, am, T, U, an, bo, ao, ap, V int32
	var q, r, bp, bq, br, bs, aq, bt, e, f, bu, W, n, bv, ar, X int32
	var as, Y, at, bw, s, c, d, bx, by, Z, au, av, bz, bA, B, aw int32
	var aa, ax, t, ay, C, az, aA, aB, aC, aD, aE, D, bB, bC, bD, aF int32
	var ab, bE, g, bF, aG, bG, aH, bH, bI, o, aI, aJ, aK, aL, aM, bJ int32
	var aN, bK, ac, aO, aP, ad, aQ, aR, ae, aS, aT, bL, bM, bN, bO, bP int32
	var u, v, E, F, aU, aV, h, i, j, G, aW, aX, H, aY, aZ, a0 int32
	var a1, a2, a3, w, a4, af, a5, k, l, a6, a7, p, I, a8, a9, x int32
	var J, bQ, bR, bS, K, ba, bb, L, bc, bd, be, y int32
	var bT int64
	_, _ = bl, bS
	bf = m.G0
	b = bf - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bT = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 11434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+104387, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	be = m.G1
	Fn4108(m, be+11408, 102, be+1242)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+104387, b+32)
	a = m.M
	goto c
D:
	x = q + 2
	goto a
E:
	x = q + 3
	goto a
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(f)+92))
	W = bu
F:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto G
	}
	bv = m.G5
	if n != bv {
		goto H
	}
G:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ar != 0 {
		W = ar
		goto F
	}
	X = 0
	s = X
	c = X
	d = X
I:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+84))
	if by < 0 {
		goto J
	}
	Z = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if au < 1073741824 {
		aa = Z
		ax = au
		goto r
	}
	t = Z
s:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = s
	if C == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		k = e
		l = t
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		k = e
		l = t
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		k = e
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = e
	l = t
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		p = l
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		p = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = l
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		y = p
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		y = p
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = p
	goto e
t:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 80 + l2<<2
	an = am
L:
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if bo == 0 {
		x = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto L
	}
	V = ao
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = V
	r = b + 80 + V<<2
M:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp == 0 {
		x = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bq != 0 {
		goto N
	}
	x = q + 1
	goto a
A:
	S = 0
	bm = m.G1
	bn = Fn4159(m, l3, ah, b+64, S, b+80, l2, z, bm+11434, S)
	a = m.M
	if bn < S {
		goto c
	}
	goto t
p:
	if l2 != 2 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bh = m.G1
	bi = Fn4159(m, l3, ah, b+64, P, b+80, l2, z, bh+11434, P)
	a = m.M
	if bi < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto q
N:
	br = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if br == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bs == 0 {
		goto E
	}
	aq = q + 4
	if aq != 2 {
		q = aq
		r = r + 16
		goto M
	}
	goto f
H:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
S:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
T:
	bw = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	s = n
	c = bw
	d = Y
	goto I
U:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = Fn4173(m, f, bC)
	a = m.M
	if bD != 0 {
		goto V
	}
	Fn4174(m, f, d, s, c)
	a = m.M
	aF = 0
	h = 104
	i = aF
	j = aF
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if i == 0 {
		w = h
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		w = h
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		w = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = h
h:
	a4 = m.G1
	Fn4108(m, a4+11408, w, a4+1242)
	a = m.M
	af = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == af {
		p = af
		goto l
	}
	k = a5
	l = af
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
	t = aa
	goto s
J:
	av = m.Env.PyObject_IsSubclass(m, e, bt)
	a = m.M
	if av == -1 {
		goto U
	}
	bz = m.G11
	bA = m.G12
	if av != 0 {
		goto W
	}
	B = bz
X:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		t = B
		goto s
	}
	aa = B
	ax = aw
	goto r
W:
	B = bA
	goto X
V:
	ab = m.G1
	Fn4108(m, ab+11408, 104, ab+1242)
	a = m.M
	Fn4181(m, f, b+64, b+92, b+88)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60])))
	g = Fn4097(m, bE)
	a = m.M
	if g != 0 {
		goto Y
	}
	u = 0
	v = D
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4174(m, f, d, s, c)
	a = m.M
	F = 106
	if E == 0 {
		h = F
		i = u
		j = v
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		h = F
		i = u
		j = v
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		h = F
		i = u
		j = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = F
	i = u
	j = v
	goto g
Y:
	bF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aH == 0 {
		goto Z
	}
	bH = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	o = bH
aa:
	if o != 0 {
		goto ab
	}
	u = 0
	v = g
	goto u
Z:
	bI = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	o = bI
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aK = m.Env.PyObject_IsInstance(m, e, o)
	a = m.M
	if aK == -1 {
		u = o
		v = D
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if aK == 0 {
		goto ac
	}
	bJ = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aN {
		goto ad
	}
	bK = m.G11
	*(*int32)(unsafe.Add(a, uint32(bK))) = aN + 1
ad:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	Fn4174(m, f, d, s, c)
	a = m.M
	bL = m.G11
	k = e
	l = bL
	goto b
ac:
	bM = m.Env.PyThreadState_Get(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4177(m, bM, bN, bO, bP)
	a = m.M
	Fn4174(m, f, d, s, c)
	a = m.M
	w = 108
	goto h
}
func Fn4358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 182
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+30262, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 182
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 182
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 186
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+30262, 186, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[65])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 188
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 188
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 188
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 188
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 188
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 192
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+30207, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 192
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 192
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 196
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+30207, 196, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 198
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 198
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 198
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 198
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 198
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 207
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+31139, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 207
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 207
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[68])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 211
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+31139, 211, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[69])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 213
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 213
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 213
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 213
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 213
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 222
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+31084, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 222
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 222
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 226
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+31084, 226, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 228
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 228
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 228
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 228
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 228
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[72])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 232
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+31585, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 232
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 232
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 236
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+31585, 236, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 238
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 238
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 238
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 238
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 238
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 242
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn4242(m, bm+31528, u, bm+919)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 242
	goto d
q:
	Q = Fn4249(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 242
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G22
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4239(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G26
	H = 246
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn4339(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn4242(m, I+31528, 246, I+919)
	a = m.M
	Fn4340(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 248
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+8445)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn4249(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G19
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G17
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 248
	goto a
w:
	aY = Fn4249(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 248
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn4275(m, B, t, t, t)
	a = m.M
	ae = 248
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 248
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G18
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+40250)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn4802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a1, b, z, p, P, A, Q, B, R, C, S, D, T, E, U int32
	var a2, a3, F, V, G, W, H, X, I, Y, J, Z, q, a4, a5, a6 int32
	var a7, a8, aa, K, ab, L, a9, ac, ad, N, j, k, ba, bb, bc, bd int32
	var ae, be, af, e, f, g, h, c, bf, ag, bg, bh, ah, ai, bi, aj int32
	var bj, ak, bk, bl, al, bm, am, bn, an, bo, bp, ao, bq, ap, br, aq int32
	var bs, bt, ar, r, d, as, at, au, av, bu, aw, bv, ax, bw, bx, ay int32
	var s, az, aA, aB, aC, aD, i, aE, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, t, by, bz, bA, u, aP, aQ, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, aZ, o int32
	var a0, bB, bC, bD int64
	_, _ = a6, bA
	O = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	z = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == O {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+104387, b)
	a = m.M
d:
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aZ = m.G1
	Fn4675(m, aZ+76967, 39, aZ+1805)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+104387, b+32)
	a = m.M
	goto c
z:
	n = k + 2
	goto b
A:
	n = k + 3
	goto b
f:
	be = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ag == 0 {
		goto B
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, h)
	a = m.M
	ah = bg
C:
	ai = 0
	if ai <= ah {
		goto D
	}
	i = 40
a:
	aE = m.G1
	Fn4675(m, aE+76967, i, aE+1805)
	a = m.M
	l = ai
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		o = l
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		o = l
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto e
u:
	aa = (1 - l2) & 3
	if aa == 0 {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ab = aa
	L = l2
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		n = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		K = K + 4
		ab = ad
		L = ac
		goto F
	}
	N = ac
E:
	if uint32(l2+-2) < 3 {
		goto f
	}
	j = b + 96 + N<<2
	k = N
G:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		n = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb != 0 {
		goto H
	}
	n = k + 1
	goto b
w:
	a7 = m.G1
	a8 = Fn4803(m, l3, P, b+64, b+96, l2, p, a7+77019)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto u
n:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	a2 = m.G1
	a3 = Fn4803(m, l3, P, b+64, b+96, l2, p, a2+77019)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto u
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto r
H:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bd == 0 {
		goto A
	}
	ae = k + 4
	if ae != 5 {
		j = j + 16
		k = ae
		goto G
	}
	goto f
B:
	bh = m.Env.PyObject_SetAttr(m, c, af, h)
	a = m.M
	ah = bh
	goto C
D:
	bi = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ak == 0 {
		goto S
	}
	bk = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bk
T:
	if 0 <= al {
		goto U
	}
	i = 41
	goto a
S:
	bl = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bl
	goto T
U:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if an == 0 {
		goto V
	}
	bo = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, f)
	a = m.M
	ao = bo
W:
	if 0 <= ao {
		goto X
	}
	i = 42
	goto a
V:
	bp = m.Env.PyObject_SetAttr(m, c, am, f)
	a = m.M
	ao = bp
	goto W
X:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto Y
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bs
Z:
	if 0 <= ar {
		goto aa
	}
	i = 43
	goto a
Y:
	bt = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bt
	goto Z
aa:
	r = 45
	d = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if d == 0 {
		i = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[83])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ax == 0 {
		goto af
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, d)
	a = m.M
	ay = bw
ag:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < 0 {
		goto ah
	}
	if 1073741823 < s {
		goto v
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto s
af:
	bx = m.Env.PyObject_SetAttr(m, c, aw, d)
	a = m.M
	ay = bx
	goto ag
ah:
	if 1073741823 < s {
		i = r
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto a
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a3, b, a4, E, F, Q, G, a5, a6, j, v, a7, a8, a9, w int32
	var R, c, ba, S, bb, T, bc, x, bd, be, bf, U, V, bg, g, y int32
	var W, bh, H, bi, q, X, Y, bj, bk, bl, Z, l, aa, ab, ac, ad int32
	var bm, ae, bn, af, bo, bp, I, bq, ag, br, bs, ah, bt, ai, bu, bv int32
	var n, bw, aj, ak, al, am, bx, J, by, r, an, ao, bz, bA, bB, bC int32
	var bD, ap, f, bE, aq, bF, ar, bG, bH, d, z, as, bI, at, bJ, au int32
	var bK, bL, o, bM, bN, K, L, av, aw, ax, ay, s, az, p, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, bO, bP, aI, bQ, aJ, bR, e, bS, aK int32
	var bT, aL, bU, bV, aM, aN, aO, aP, aQ, t, aR, bW, aS, aT, bX, aU int32
	var bY, aV, aW, bZ, aX, b0, B, k, i, aY, b1, C, N, O, aZ, h int32
	var D, a0, a1, a2, u int32
	var b2 int64
	_, _ = a9, bf
	P = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a4 = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == P {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+104387, b)
	a = m.M
b:
	a2 = m.G1
	Fn5078(m, a2+59711, 1609, a2+1639)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
l:
	y = 1615
	if g == 0 {
		t = y
		goto e
	}
	W = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if q == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		l = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	l = q
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if g == l {
		goto B
	}
	bm = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if af == 0 {
		goto C
	}
	bo = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	I = bo
D:
	if I != 0 {
		h = I
		goto c
	}
	t = 1616
e:
	aR = m.G1
	Fn5078(m, aR+59711, t, aR+1639)
	a = m.M
	h = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		u = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = h
	goto d
E:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = bg
	goto l
F:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if T == 0 {
		goto E
	}
	bc = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = bc
	goto l
j:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
k:
	G = 0
	a5 = m.G1
	a6 = Fn5203(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a5+59807, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < G {
		goto F
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 59807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+104387, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
p:
	if 1073741823 < N {
		h = C
		goto c
	}
	aZ = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		h = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = C
	goto c
a:
	aY = m.G1
	Fn5078(m, aY+59711, k, aY+1639)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	C = 0
	N = b1
	O = i
	goto p
f:
	k = 1620
	i = B
	goto a
q:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	b0 = m.G5
	B = b0
	goto f
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = m.G5
	aV = 1620
	if 1073741823 < aU {
		k = aV
		i = bY
		goto a
	}
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	bZ = m.G5
	if aW != 0 {
		k = aV
		i = bZ
		goto a
	}
	aX = d
	goto q
J:
	bW = m.G5
	aS = 1620
	if 1073741823 < z {
		k = aS
		i = bW
		goto a
	}
	aT = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	bX = m.G5
	if aT == 0 {
		aX = f
		goto q
	}
	k = aS
	i = bX
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		t = y
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = y
	goto e
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn5081(m, H)
	a = m.M
	if Z == 0 {
		goto r
	}
	l = Z
	goto m
B:
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
L:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto M
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bu
N:
	bw = m.G5
	if n != 0 {
		goto O
	}
	k = 1619
	i = bw
	goto a
C:
	bp = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	I = bp
	goto D
M:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bv
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	al = m.G5
	if n == al {
		e = al
		goto h
	}
	am = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if r == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
t:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[90])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto Q
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bG
R:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto J
	}
	if 1073741823 < z {
		goto u
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto S
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	o = bK
T:
	if o == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G22
	if bM == bN {
		goto U
	}
	s = d
	az = b + 60
	p = 0
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aB = 0
	A = Fn5063(m, s, az, aA, aB)
	a = m.M
	if p == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bO = m.G5
	if A == 0 {
		B = bO
		goto f
	}
	bP = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aI {
		e = A
		goto h
	}
	bQ = m.G5
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ
	if aJ != 0 {
		e = A
		goto h
	}
	bR = m.G5
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = A
h:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[85])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aL == 0 {
		goto W
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, e)
	a = m.M
	aM = bU
X:
	if 0 <= aM {
		goto Y
	}
	k = 1622
	i = e
	goto a
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.G5
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bA)
	a = m.M
	if bC == 0 {
		B = bB
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	bD = m.G5
	ap = Fn5081(m, J)
	a = m.M
	if ap == 0 {
		B = bD
		goto f
	}
	f = ap
	goto t
Q:
	bH = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bH
	goto R
S:
	bL = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	o = bL
	goto T
U:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	s = K
	az = b + 56
	p = L
	aA = 2
	goto V
W:
	bV = m.Env.PyObject_SetAttr(m, c, aK, e)
	a = m.M
	aM = bV
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		h = e
		goto c
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	C = e
	N = aO
	O = e
	goto p
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, N, a5, t, O, C, P, D, Q, a6, a7, E, R, F, S int32
	var u, a8, a9, ba, bb, bc, T, G, H, U, bd, V, W, I, j, k int32
	var be, bf, bg, bh, X, bi, Y, h, e, bj, Z, bk, bl, g, aa, ab int32
	var v, ac, ad, ae, af, ag, bm, J, bn, o, ah, ai, bo, bp, bq, aj int32
	var ak, al, f, br, am, bs, an, bt, bu, c, ao, ap, aq, ar, bv, bw int32
	var l, as, at, au, av, bx, by, p, aw, ax, bz, bA, K, L, ay, az int32
	var aA, aB, n, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w int32
	var aN, aO, aP, aQ, aR, aS, aT, d, aU, i, x, aV, aW, y, aX, aY int32
	var r, z, bB, bC, bD, A, aZ, a0, B, a1, a2, a3, s int32
	var bE int64
	_, _ = ba, bD
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a3 = m.G1
	Fn6406(m, a3+83086, 1936, a3+1553)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+104387, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bi = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Z == 0 {
		goto G
	}
	bk = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	g = bk
H:
	aa = 1937
	if g == 0 {
		d = aa
		goto a
	}
	ab = m.Env.PyObject_IsInstance(m, h, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == -1 {
		goto I
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab != 0 {
		goto J
	}
	ad = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto h
	}
	af = m.G11
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = i
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
L:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		r = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto L
	}
	I = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = I
	k = b + 56 + I<<2
M:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bb = m.G1
	bc = Fn6510(m, l3, O, b+64, b+56, l2, t, bb+83556)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a6 = m.G1
	a7 = Fn6510(m, l3, O, b+64, b+56, l2, t, a6+83556)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
N:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto F
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto M
	}
	goto f
G:
	bl = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	g = bl
	goto H
a:
	aU = m.G1
	Fn6406(m, aU+83086, d, aU+1553)
	a = m.M
	i = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aT
	goto a
j:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[94])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto S
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bt
T:
	if c == 0 {
		w = f
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
V:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	p = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if p == 0 {
		w = l
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G22
	if bz == bA {
		goto W
	}
	n = 0
	q = c
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aE = Fn6392(m, q, aC, aD)
	a = m.M
	if n == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aE != 0 {
		i = aE
		goto h
	}
	d = 1940
	goto a
I:
	if 1073741823 < v {
		d = aa
		goto a
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 1937
	if ak == 0 {
		aS = g
		aT = al
		goto p
	}
	d = al
	goto a
J:
	ag = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[97])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
	goto j
Y:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ai, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	d = 1940
	goto a
y:
	aj = Fn6409(m, J)
	a = m.M
	if aj != 0 {
		f = aj
		goto j
	}
	d = 1940
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bu = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bu
	goto T
t:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto aa
	}
	d = 1940
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c != 0 {
		goto t
	}
	d = 1940
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	n = L
	q = K
	aC = b + 64
	aD = 3
	goto X
aa:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 1940
	if aQ != 0 {
		d = aR
		goto a
	}
	aS = c
	aT = aR
	goto p
}
func Fn6645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a4, b, V, t, W, E, X, F, Y, G, Z, a5, a6, H, aa int32
	var I, ab, J, ac, u, a7, a8, a9, ba, bb, ad, ae, K, L, bc, N int32
	var O, l, n, bd, be, bf, bg, af, d, ag, p, h, bh, bi, q, r int32
	var ah, ai, P, Q, aj, ak, v, f, i, w, c, al, am, an, ao, ap int32
	var bj, aq, bk, ar, bl, bm, e, as, at, bn, bo, g, au, R, av, aw int32
	var ax, ay, bp, j, az, bq, br, x, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, bs, y, S, aP, aQ, T, k, aR, aS int32
	var o, aT, aU, aV, aW, s, z, bt, bu, bv, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, a3, D int32
	var bw, bx int64
	_, _ = a9, bv
	U = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == U {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G1
	Fn6406(m, a3+88413, 2587, a3+1553)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+104387, b+32)
	a = m.M
	goto c
C:
	s = n + 2
	goto a
D:
	s = n + 3
	goto a
E:
	s = l2 + L
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G22
	if bh == bi {
		goto G
	}
	v = b + 68
	f = 0
	i = d
	w = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = Fn6392(m, i, v, w)
	a = m.M
	if f == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if c == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	bj = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ar == 0 {
		goto J
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	e = bl
K:
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto m
	}
	R = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aw = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto m
	}
	aw = av
M:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	if j == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	x = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483647), j)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if x == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto P
	}
	k = c
g:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		o = k
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		o = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = k
n:
	if p == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		D = o
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		D = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = o
	goto j
x:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto E
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto R
	}
	O = l2 + N
Q:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 80 + O<<2
	n = O
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if bd == 0 {
		s = n
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be != 0 {
		goto T
	}
	s = n + 1
	goto a
z:
	ba = m.G1
	bb = Fn6510(m, l3, W, b+64, b+80, l2, t, ba+89259)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
p:
	if l2 != 3 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a5 = m.G1
	a6 = Fn6510(m, l3, W, b+64, b+80, l2, t, a5+89259)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto x
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bg == 0 {
		goto D
	}
	af = n + 4
	if af != 3 {
		l = l + 16
		n = af
		goto S
	}
	goto e
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
ab:
	P = 2
	Q = b + 64
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = Q
	f = r
	i = q
	w = P
	goto k
H:
	aQ = m.G1
	Fn6406(m, aQ+88413, 2590, aQ+1553)
	a = m.M
	T = 0
	if h == T {
		o = T
		goto n
	}
	k = T
	goto g
J:
	bm = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	e = bm
	goto K
y:
	if 1073741823 < S {
		k = y
		goto g
	}
	aP = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		k = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = y
	goto g
f:
	aO = m.G1
	Fn6406(m, aO+88413, 2591, aO+1553)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	S = bs
	goto y
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
P:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	y = c
	S = aJ
	goto y
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a4, b, V, t, W, E, X, F, Y, G, Z, a5, a6, H, aa int32
	var I, ab, J, ac, u, a7, a8, a9, ba, bb, ad, ae, K, L, bc, N int32
	var O, l, n, bd, be, bf, bg, af, d, ag, p, h, bh, bi, q, r int32
	var ah, ai, P, Q, aj, ak, v, f, i, w, c, al, am, an, ao, ap int32
	var bj, aq, bk, ar, bl, bm, e, as, at, bn, bo, g, au, R, av, aw int32
	var ax, ay, bp, j, az, bq, br, x, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, bs, y, S, aP, aQ, T, k, aR, aS int32
	var o, aT, aU, aV, aW, s, z, bt, bu, bv, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, a3, D int32
	var bw, bx int64
	_, _ = a9, bv
	U = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == U {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G1
	Fn6406(m, a3+88585, 2686, a3+1553)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+104387, b+32)
	a = m.M
	goto c
C:
	s = n + 2
	goto a
D:
	s = n + 3
	goto a
E:
	s = l2 + L
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G22
	if bh == bi {
		goto G
	}
	v = b + 68
	f = 0
	i = d
	w = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = Fn6392(m, i, v, w)
	a = m.M
	if f == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if c == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	bj = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ar == 0 {
		goto J
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	e = bl
K:
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto m
	}
	R = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aw = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto m
	}
	aw = av
M:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	if j == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	x = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483647), j)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if x == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto P
	}
	k = c
g:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		o = k
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		o = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = k
n:
	if p == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		D = o
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		D = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = o
	goto j
x:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto E
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto R
	}
	O = l2 + N
Q:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 80 + O<<2
	n = O
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if bd == 0 {
		s = n
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be != 0 {
		goto T
	}
	s = n + 1
	goto a
z:
	ba = m.G1
	bb = Fn6510(m, l3, W, b+64, b+80, l2, t, ba+89259)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
p:
	if l2 != 3 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a5 = m.G1
	a6 = Fn6510(m, l3, W, b+64, b+80, l2, t, a5+89259)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto x
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bg == 0 {
		goto D
	}
	af = n + 4
	if af != 3 {
		l = l + 16
		n = af
		goto S
	}
	goto e
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
ab:
	P = 2
	Q = b + 64
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = Q
	f = r
	i = q
	w = P
	goto k
H:
	aQ = m.G1
	Fn6406(m, aQ+88585, 2689, aQ+1553)
	a = m.M
	T = 0
	if h == T {
		o = T
		goto n
	}
	k = T
	goto g
J:
	bm = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	e = bm
	goto K
y:
	if 1073741823 < S {
		k = y
		goto g
	}
	aP = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		k = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = y
	goto g
f:
	aO = m.G1
	Fn6406(m, aO+88585, 2690, aO+1553)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	S = bs
	goto y
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
P:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	y = c
	S = aJ
	goto y
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a1, b, z, p, P, A, Q, B, R, C, S, D, T, E, U int32
	var a2, a3, F, V, G, W, H, X, I, Y, J, Z, q, a4, a5, a6 int32
	var a7, a8, aa, K, ab, L, a9, ac, ad, N, j, k, ba, bb, bc, bd int32
	var ae, be, af, e, f, g, h, c, bf, ag, bg, bh, ah, ai, bi, aj int32
	var bj, ak, bk, bl, al, bm, am, bn, an, bo, bp, ao, bq, ap, br, aq int32
	var bs, bt, ar, r, d, as, at, au, av, bu, aw, bv, ax, bw, bx, ay int32
	var s, az, aA, aB, aC, aD, i, aE, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, t, by, bz, bA, u, aP, aQ, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, aZ, o int32
	var a0, bB, bC, bD int64
	_, _ = a6, bA
	O = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	z = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == O {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+104387, b)
	a = m.M
d:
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aZ = m.G1
	Fn7028(m, aZ+76996, 33, aZ+1830)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+104387, b+32)
	a = m.M
	goto c
z:
	n = k + 2
	goto b
A:
	n = k + 3
	goto b
f:
	be = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[108])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ag == 0 {
		goto B
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, h)
	a = m.M
	ah = bg
C:
	ai = 0
	if ai <= ah {
		goto D
	}
	i = 34
a:
	aE = m.G1
	Fn7028(m, aE+76996, i, aE+1830)
	a = m.M
	l = ai
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		o = l
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		o = l
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto e
u:
	aa = (1 - l2) & 3
	if aa == 0 {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ab = aa
	L = l2
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		n = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		K = K + 4
		ab = ad
		L = ac
		goto F
	}
	N = ac
E:
	if uint32(l2+-2) < 3 {
		goto f
	}
	j = b + 96 + N<<2
	k = N
G:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		n = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb != 0 {
		goto H
	}
	n = k + 1
	goto b
w:
	a7 = m.G1
	a8 = Fn7161(m, l3, P, b+64, b+96, l2, p, a7+77019)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto u
n:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	a2 = m.G1
	a3 = Fn7161(m, l3, P, b+64, b+96, l2, p, a2+77019)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto u
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto r
H:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bd == 0 {
		goto A
	}
	ae = k + 4
	if ae != 5 {
		j = j + 16
		k = ae
		goto G
	}
	goto f
B:
	bh = m.Env.PyObject_SetAttr(m, c, af, h)
	a = m.M
	ah = bh
	goto C
D:
	bi = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[109])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ak == 0 {
		goto S
	}
	bk = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bk
T:
	if 0 <= al {
		goto U
	}
	i = 35
	goto a
S:
	bl = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bl
	goto T
U:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if an == 0 {
		goto V
	}
	bo = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, f)
	a = m.M
	ao = bo
W:
	if 0 <= ao {
		goto X
	}
	i = 36
	goto a
V:
	bp = m.Env.PyObject_SetAttr(m, c, am, f)
	a = m.M
	ao = bp
	goto W
X:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto Y
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bs
Z:
	if 0 <= ar {
		goto aa
	}
	i = 37
	goto a
Y:
	bt = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bt
	goto Z
aa:
	r = 39
	d = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if d == 0 {
		i = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[112])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ax == 0 {
		goto af
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, d)
	a = m.M
	ay = bw
ag:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < 0 {
		goto ah
	}
	if 1073741823 < s {
		goto v
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto s
af:
	bx = m.Env.PyObject_SetAttr(m, c, aw, d)
	a = m.M
	ay = bx
	goto ag
ah:
	if 1073741823 < s {
		i = r
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto a
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, g, H, l, aU, aV, d, aW, L, aX, N, I, aY, aZ int32
	var O, a0, a1, a2, a3, P, a4, a5, a6, a7, Q, a8, a9, ba, bb, R int32
	var bc, bd, be, bf, S, bg, bh, bi, n, bj, bk, T, U, bl, h, bm int32
	var bn, V, W, bo, i, bp, bq, X, Y, br, bs, e, bt, Z, bu, aa int32
	var bv, bw, bx, f, by, ab, bz, ac, bA, bB, ad, bC, c, bD, ae, af int32
	var bE, ag, bF, ah, J, bG, bH, o, bI, bJ, bK, ai, aj, p, ak, al int32
	var q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av, v int32
	var aw, ax, w, ay, az, aA, j, x, bL, aB, aC, y, aD, aE, z, aF int32
	var aG, A, aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ int32
	var bM, F, aR, bN, aS, bO, bP, k int32
	var G, bQ, bR, bS, bT, bU int64
	_ = bK
	K = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	g = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	if l3 == K {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H <= -1 {
		goto a
	}
	if H == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	l = 0
	aU = m.G1
	aV = Fn7464(m, l3, l1+l2<<2, b+32, l, b+80, l, H, aU+11802, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV < l {
		goto y
	}
	if d != 0 {
		I = d
		goto z
	}
	aW = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < L {
		goto A
	}
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(aX))) = L + 1
A:
	N = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	I = N
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY != 0 {
		goto B
	}
	aZ = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < O {
		goto C
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = O + 1
C:
	a1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 != 0 {
		goto D
	}
	a3 = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < P {
		goto E
	}
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a4))) = P + 1
E:
	a5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		goto F
	}
	a7 = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Q {
		goto G
	}
	a8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q + 1
G:
	a9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		goto H
	}
	bb = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < R {
		goto I
	}
	bc = m.G11
	*(*int32)(unsafe.Add(a, uint32(bc))) = R + 1
I:
	bd = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be != 0 {
		goto J
	}
	bf = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < S {
		goto K
	}
	bg = m.G11
	*(*int32)(unsafe.Add(a, uint32(bg))) = S + 1
K:
	bh = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
J:
	bi = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != 0 {
		h = n
		goto L
	}
	if 1073741823 < n {
		U = n
		goto M
	}
	bk = m.G5
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	U = T
M:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	h = U
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm != 0 {
		i = h
		goto N
	}
	if 1073741823 < h {
		W = h
		goto O
	}
	bn = m.G5
	V = h + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = V
	W = V
O:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	i = W
N:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp != 0 {
		j = I
		x = i
		goto t
	}
	if 1073741823 < i {
		Y = i
		goto P
	}
	bq = m.G5
	X = i + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = X
	Y = X
P:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	j = I
	x = Y
t:
	if 1073741823 < x {
		goto Q
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = x + 1
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bM = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		k = bM
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	bN = m.G5
	if 1073741823 < aR {
		k = bN
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	bO = m.G5
	if aS != 0 {
		k = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bP = m.G5
	k = bP
b:
	m.G0 = b + 128
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto l
	}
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	aA = m.G1
	Fn7346(m, aA+11778, 141, aA+1454)
	a = m.M
	k = 0
	goto b
y:
	if d == 0 {
		goto a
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+104387, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	bs = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	if e < 1073741824 {
		goto R
	}
	bt = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
S:
	bu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
v:
	bw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = m.G11
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	if f < 1073741824 {
		goto T
	}
	by = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
U:
	bz = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
w:
	bB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	ad = 1073741824
	bC = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c < ad {
		goto V
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	af = c
W:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	J = af
x:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = m.G12
	j = bH
	x = J
	goto t
X:
	aa = m.G12
	*(*int32)(unsafe.Add(a, uint32(aa))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	if 1073741821 < e {
		goto v
	}
	bv = m.G12
	*(*int32)(unsafe.Add(a, uint32(bv))) = e + 3
	goto v
R:
	Z = m.G12
	*(*int32)(unsafe.Add(a, uint32(Z))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if e != 1073741823 {
		goto X
	}
	goto S
Y:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(ac))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if 1073741821 < f {
		goto w
	}
	bA = m.G11
	*(*int32)(unsafe.Add(a, uint32(bA))) = f + 3
	goto w
T:
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if f != 1073741823 {
		goto Y
	}
	goto U
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	if 1073741821 < c {
		J = 1073741824
		goto x
	}
	bF = m.G5
	ah = c + 3
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah
	J = ah
	goto x
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if c != 1073741823 {
		goto Z
	}
	af = ad
	goto W
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, v, U, C, V, D, W, E, bd, be, F, X, G int32
	var Y, w, bf, bg, bh, H, bi, bj, Z, I, J, aa, bk, ab, ac, K int32
	var f, g, bl, bm, bn, bo, ad, ae, bp, L, bq, N, br, n, af, ag int32
	var bs, bt, bu, ah, c, ai, bv, O, bw, o, aj, ak, bx, by, bz, al int32
	var e, bA, am, bB, an, bC, bD, d, ao, ap, bE, aq, bF, ar, bG, bH int32
	var h, bI, bJ, P, Q, as, at, au, av, p, i, aw, ax, ay, q, az int32
	var aA, aB, aC, aD, aE, aF, bK, bL, R, S, aG, aH, aI, aJ, j, aK int32
	var aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k, l, aV, aW, aX int32
	var aY, aZ, a0, a1, s, x, a2, a3, y, a4, a5, t, z, bM, bN, bO int32
	var A, a6, a7, B, a8, a9, ba, u int32
	var bP int64
	_, _ = bh, bO
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 71496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	ba = m.G1
	Fn7346(m, ba+71322, 274, ba+1454)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, z+104387, b+32)
	a = m.M
	goto c
E:
	t = f + 2
	goto b
F:
	t = f + 3
	goto b
f:
	ae = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[120])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if n == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	c = n
n:
	ai = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[122])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	e = o
o:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto I
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	d = bC
J:
	if d == 0 {
		aU = e
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto K
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, L, aq)
	a = m.M
	h = bG
L:
	if h != 0 {
		goto M
	}
	k = d
	l = 0
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a:
	a1 = m.G1
	Fn7346(m, a1+71322, 275, a1+1454)
	a = m.M
	s = 0
N:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		u = s
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		u = s
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = s
	goto e
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	aa = Z
P:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk == 0 {
		t = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto P
	}
	K = ab
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = K
	g = b + 56 + K<<2
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl == 0 {
		t = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bm != 0 {
		goto R
	}
	t = f + 1
	goto b
B:
	H = 0
	bi = m.G1
	bj = Fn7464(m, l3, U, b+64, H, b+56, l2, v, bi+71496, H)
	a = m.M
	if bj < H {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	bd = m.G1
	be = Fn7464(m, l3, U, b+64, E, b+56, l2, v, bd+71496, E)
	a = m.M
	if be < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
R:
	bn = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bo == 0 {
		goto F
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto Q
	}
	goto f
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto W
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ag, bt)
	a = m.M
	if bu == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ah = Fn7352(m, N)
	a = m.M
	if ah == 0 {
		goto a
	}
	c = ah
	goto n
p:
	k = 0
	l = aU
	goto r
u:
	aU = 0
	goto p
H:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto X
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ak, by)
	a = m.M
	if bz == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	al = Fn7352(m, O)
	a = m.M
	if al == 0 {
		goto u
	}
	e = al
	goto o
I:
	bD = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	d = bD
	goto J
K:
	bH = m.Env.PyObject_GetAttr(m, L, aq)
	a = m.M
	h = bH
	goto L
M:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G22
	if bI == bJ {
		goto Y
	}
	p = d
	i = 0
	aw = b + 68
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ay = 0
	q = Fn7343(m, p, aw, ax, ay)
	a = m.M
	if i == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q != 0 {
		goto aa
	}
	aF = 0
	k = aF
	l = aF
	goto r
Y:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	p = P
	i = Q
	aw = b + 64
	ax = 3
	goto Z
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G22
	if bK == bL {
		goto ad
	}
	j = 0
	aK = -2147483647
	aL = b + 68
	r = c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aM = 0
	aN = Fn7343(m, r, aL, aK, aM)
	a = m.M
	if j == aM {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aN != 0 {
		s = aN
		goto N
	}
	goto a
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	j = S
	aK = 2
	aL = b + 64
	r = R
	goto ae
}
