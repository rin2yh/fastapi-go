//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p98"
	"unsafe"
)

func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bt, b, bu, P, Q, ae, R, bv, bw, i, F, bx, by, bz, G int32
	var af, c, ag, p, bA, S, j, bB, ah, T, H, bC, bD, bE, ai, aj int32
	var ak, U, al, bF, I, k, l, bG, am, bH, an, bI, bJ, q, x, bK int32
	var bL, bM, V, ao, J, ap, aq, ar, as, at, au, av, aw, bN, ax, bO int32
	var ay, bP, bQ, f, y, az, bR, aA, bS, aB, bT, bU, n, bV, aC, bW int32
	var aD, bX, bY, r, bZ, b0, d, aE, aF, aG, aH, aI, aJ, aK, aL, b1 int32
	var b2, b3, b4, aM, aN, aO, aP, o, aQ, b5, W, aR, b6, b7, e, b8 int32
	var aS, b9, aT, ca, cb, aU, aV, X, aW, aX, cc, aY, cd, aZ, ce, cf int32
	var Y, Z, a0, a1, aa, a2, a3, ab, a4, a5, a6, K, s, t, u, v int32
	var w, z, A, B, C, a7, D, L, a8, a9, N, ba, bb, O, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, ac, bp, g, h, bq int32
	var br, bs, E int32
	var cg int64
	_, _ = bz, bE
	ad = 0
	bt = m.G0
	b = bt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bu = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	if l3 == ad {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104795
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, H+104387, b)
	a = m.M
a:
	bs = m.G1
	Fn225(m, bs+81146, 251, bs+2828)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
s:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if an == 0 {
		goto G
	}
	bI = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	q = bI
H:
	if q != 0 {
		goto I
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bK = m.G4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn224(m, p, bL)
	a = m.M
	if bM != 0 {
		goto J
	}
	V = 0
	s = V
	t = V
	u = x
	v = 255
	w = V
b:
	z = s
	A = 0
	B = t
	C = u
	a7 = v
	D = w
K:
	Fn227(m, p, k, I, l)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if D == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	bo = m.G1
	Fn225(m, bo+81146, a7, bo+2828)
	a = m.M
	ac = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp == ac {
		E = ac
		goto e
	}
	g = bp
	h = ac
c:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		E = h
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		E = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = h
	goto e
L:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	bF = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	I = j
	k = U
	l = bF
	goto s
O:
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
n:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bA
P:
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
		goto Q
	}
	bB = m.G5
	if j != bB {
		goto L
	}
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ah != 0 {
		S = ah
		goto P
	}
	T = 0
	I = T
	k = T
	l = T
	goto s
q:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto n
r:
	R = 0
	bv = m.G1
	bw = Fn351(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bv+81238, R)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw < R {
		goto O
	}
	if l2 != 0 {
		c = i
		goto n
	}
	if i != 0 {
		c = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104795
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, F+104387, b+32)
	a = m.M
	goto a
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
G:
	bJ = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	q = bJ
	goto H
J:
	av = m.G1
	Fn225(m, av+81146, 255, av+2828)
	a = m.M
	Fn226(m, p, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
T:
	bN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ay == 0 {
		goto U
	}
	bP = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = bP
V:
	y = 257
	if f != 0 {
		goto W
	}
	az = 0
	s = c
	t = az
	u = x
	v = y
	w = az
	goto b
I:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	if J == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		g = c
		h = q
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		g = c
		h = q
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		g = c
		h = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	h = q
	goto c
U:
	bQ = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = bQ
	goto V
W:
	bR = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aB == 0 {
		goto X
	}
	bT = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	n = bT
Y:
	if n != 0 {
		goto Z
	}
	s = c
	t = 0
	u = x
	v = y
	w = f
	goto b
X:
	bU = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	n = bU
	goto Y
Z:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto aa
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	r = bX
ab:
	if r != 0 {
		goto ac
	}
	s = c
	t = n
	u = x
	v = 258
	w = f
	goto b
aa:
	bY = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	r = bY
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483644), int32(0))
	a = m.M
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
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if d == 0 {
		a6 = y
		goto x
	}
	b1 = m.G12
	if d == b1 {
		goto y
	}
	b2 = m.G11
	if d == b2 {
		goto y
	}
	b3 = m.G5
	if d != b3 {
		goto ad
	}
y:
	b4 = m.G12
	aP = base.B2i32(d == b4)
ae:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP != 0 {
		goto af
	}
	if 1073741823 < o {
		goto z
	}
	aQ = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	b5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		e = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[6])))
	e = b7
d:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aT == 0 {
		goto ag
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, e)
	a = m.M
	aU = ca
ah:
	aV = 0
	if aV <= aU {
		goto ai
	}
	X = 0
	z = X
	A = e
	B = X
	C = aV
	a7 = y
	D = X
	goto K
x:
	K = 0
	s = K
	t = K
	u = K
	v = a6
	w = K
	goto b
ad:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ae
	}
	aO = 0
	s = aO
	t = aM
	u = d
	v = y
	w = aO
	goto b
af:
	if 1073741823 < o {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto d
ag:
	cb = m.Env.PyObject_SetAttr(m, c, aS, e)
	a = m.M
	aU = cb
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cc = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aZ == 0 {
		goto aj
	}
	ce = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	Y = ce
ak:
	if Y != 0 {
		goto al
	}
	a6 = 259
	goto x
aj:
	cf = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	Y = cf
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	Fn227(m, p, k, I, l)
	a = m.M
	g = c
	h = Y
	goto c
}
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, u, Y, H, Z, I, aa, J, bk, bl, K, ab, L int32
	var ac, v, bm, bn, bo, N, bp, bq, ad, O, P, ae, br, af, ag, Q int32
	var j, k, bs, bt, bu, bv, ah, d, g, ai, bw, aj, bx, ak, by, bz int32
	var e, bA, bB, bC, bD, al, am, bE, w, bF, bG, bH, an, bI, bJ, bK int32
	var bL, ao, ap, aq, ar, bM, bN, f, as, at, au, bO, bP, bQ, bR, av int32
	var aw, ax, ay, bS, az, x, bT, bU, bV, aA, h, bW, bX, l, y, aB int32
	var aC, bY, bZ, n, aD, aE, aF, R, aG, aH, aI, aJ, aK, o, b0, b1 int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, S, b2, b3, p, T, aV int32
	var aW, U, b4, b5, q, aX, aY, V, aZ, a0, a1, z, A, c, B, a2 int32
	var a3, a4, W, a5, a6, r, a7, a8, i, C, a9, ba, D, bb, bc, s int32
	var E, b6, b7, b8, F, bd, be, G, bf, bg, bh, t int32
	var b9 int64
	_, _ = bo, b8
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 3602
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+104387, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn225(m, bh+3545, 431, bh+2828)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 3602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+104387, b+32)
	a = m.M
	goto c
I:
	s = j + 2
	goto b
J:
	s = j + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	bw = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[9])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ak == ai {
		goto K
	}
	by = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	e = by
L:
	if e != 0 {
		goto M
	}
	c = 436
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a4 = m.G1
	Fn225(m, a4+3545, c, a4+2828)
	a = m.M
	W = 0
	if e == W {
		i = W
		goto j
	}
	r = W
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		i = r
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = i
	goto e
o:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 80 + l2<<2
	ae = ad
O:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		s = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto O
	}
	Q = af
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 80 + Q<<2
P:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == 0 {
		s = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bt != 0 {
		goto Q
	}
	s = j + 1
	goto b
F:
	N = 0
	bp = m.G1
	bq = Fn351(m, l3, Y, b+64, N, b+80, l2, u, bp+3602, N)
	a = m.M
	if bq < N {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = 0
	bk = m.G1
	bl = Fn351(m, l3, Y, b+64, J, b+80, l2, u, bk+3602, J)
	a = m.M
	if bl < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bv == 0 {
		goto J
	}
	ah = j + 4
	if ah != 2 {
		j = ah
		k = k + 16
		goto P
	}
	goto f
K:
	bz = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	e = bz
	goto L
p:
	a6 = m.G1
	Fn225(m, a6+3545, a5, a6+2828)
	a = m.M
	r = 0
	goto n
q:
	a5 = 439
	goto p
M:
	bA = m.G12
	if e == bA {
		goto r
	}
	bB = m.G11
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G12
	am = base.B2i32(e == bD)
W:
	if am != 0 {
		goto X
	}
	bE = m.G1
	w = m.Env.PyObject_Repr(m, g)
	a = m.M
	if w != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
V:
	al = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= al {
		am = al
		goto W
	}
	c = 437
	goto a
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
s:
	S = 439
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[10])))
	p = Fn435(m, b+92, b3)
	a = m.M
	if p == 0 {
		c = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn236(m, b5, b+68, -2147483647, U)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = S
		goto a
	}
	V = 0
	Fn273(m, q, V, V, V)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		c = S
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	a1 = 439
	if a0 != 0 {
		c = a1
		goto a
	}
	z = q
	A = a1
	goto g
X:
	bI = m.G12
	if d == bI {
		goto v
	}
	bJ = m.G11
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G12
	ap = base.B2i32(d == bL)
aa:
	if ap == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
ab:
	ar = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	au = 440
	if f == 0 {
		c = au
		goto a
	}
	bO = m.G12
	if f == bO {
		goto y
	}
	bP = m.G11
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G12
	aw = base.B2i32(f == bR)
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aw != 0 {
		goto w
	}
	bS = m.G1
	az = 441
	x = m.Env.PyObject_Repr(m, d)
	a = m.M
	if x == 0 {
		c = az
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[12])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G25
	if bU == bV {
		h = x
		goto ae
	}
	aA = Fn375(m, x, bT)
	a = m.M
	if aA == 0 {
		c = az
		goto a
	}
	h = aA
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[13])))
	l = m.Env.PyUnicode_Concat(m, bX, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto af
	}
	if 1073741823 < y {
		goto A
	}
	aB = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn236(m, bZ, b+68, -2147483647, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if n == aF {
		goto C
	}
	R = 0
	Fn273(m, n, R, R, R)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if aG <= 1073741823 {
		goto ag
	}
	c = 441
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G25
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	an = Fn375(m, w, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	if an == 0 {
		goto q
	}
	goto s
Z:
	ao = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto aa
	}
	c = 440
	goto a
C:
	a5 = 441
	goto p
af:
	if 1073741823 < y {
		goto C
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	aU = 441
	if aT != 0 {
		c = aU
		goto a
	}
	z = h
	A = aU
	goto g
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		c = au
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 440
	if aR == 0 {
		z = f
		A = aS
		goto g
	}
	c = aS
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ai:
	aK = 443
	o = Fn415(m, e, d)
	a = m.M
	if o == 0 {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aL = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if aL == 0 {
		c = aK
		goto a
	}
	r = aL
	goto n
ac:
	av = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if av < 0 {
		goto ah
	}
	aw = av
	goto ad
ag:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 441
	if aH == 0 {
		z = n
		A = aI
		goto g
	}
	c = aI
	goto a
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, I, br, J, K, X, L, Y, N, bs, bt, Z, bu, aa, bv int32
	var ab, r, ac, bw, ad, bx, ae, s, by, O, bz, P, af, Q, ag, bA int32
	var ah, bB, bC, bD, ai, bE, aj, bF, t, bG, bH, bI, u, v, c, ak int32
	var d, al, bJ, R, bK, n, am, an, bL, bM, bN, ao, f, bO, ap, bP int32
	var aq, bQ, bR, g, w, ar, bS, bT, S, T, as, at, au, av, l, o int32
	var aw, ax, bU, bV, ay, x, az, aA, aB, aC, aD, aE, bW, aF, bX, aG int32
	var bY, bZ, e, aH, aI, aJ, b0, b1, j, aK, U, aL, aM, aN, aO, aP int32
	var V, aQ, W, b2, k, aR, b3, b4, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, h, i, a4, p, y, a5, a6, z, a7, a8, A, a9 int32
	var ba, B, bb, bc, C, bd, be, bf, D, b5, b6, b7, E, bg, bh, F int32
	var bi, bj, G, bk, bl, H, bm, bn, bo, q int32
	var bp, b8, b9 int64
	_, _ = bI, b7
	bq = m.G0
	b = bq - 112
	m.G0 = b
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	b8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+104387, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bo = m.G1
	Fn225(m, bo+58643, 1072, bo+2828)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 58656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+104387, b+32)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	al = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	bK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, R, bK)
	a = m.M
	if n == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		f = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	f = n
s:
	bO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[20])))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aq == 0 {
		goto G
	}
	bQ = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	g = bQ
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto I
	}
	if 1073741823 < w {
		goto t
	}
	ar = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = m.G22
	if bS == bT {
		goto J
	}
	l = 0
	o = g
	aw = b + 64 | 4
	ax = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ay = 0
	x = Fn236(m, o, aw, ax, ay)
	a = m.M
	if l == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bW = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[22])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aG == 0 {
		goto L
	}
	bY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	e = bY
M:
	aH = 1078
	if e != 0 {
		goto N
	}
	h = c
	i = aH
a:
	a4 = m.G1
	Fn225(m, a4+58643, i, a4+2828)
	a = m.M
	p = 0
	y = h
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		q = p
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		q = p
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	goto c
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	bA = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ah {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah + 1
R:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = m.G11
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ai {
		goto S
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = ai + 1
S:
	aj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	bF = m.G5
	u = bF
	v = aj
	goto d
p:
	N = 0
	bs = m.G1
	bt = Fn351(m, l3, l1+l2<<2, b+64, N, b+96, l2, J, bs+58656, N)
	a = m.M
	if bt < N {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		r = Z
		goto T
	}
	bu = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aa {
		goto U
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	r = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		s = ac
		goto V
	}
	bw = m.G11
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto W
	}
	bx = m.G11
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
W:
	ae = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	s = ae
V:
	if 1 < uint32(l2) {
		u = r
		v = s
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if by == 0 {
		bf = l2
		goto r
	}
	O = l2 + 1
	if O == 2 {
		u = r
		v = s
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bz == 0 {
		bf = O
		goto r
	}
	u = r
	v = s
	goto d
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
e:
	h = c
	i = 1077
	goto a
F:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Z
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, an, bM)
	a = m.M
	if bN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ao = Fn244(m, R)
	a = m.M
	if ao == 0 {
		goto e
	}
	f = ao
	goto s
G:
	bR = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	g = bR
	goto H
x:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	h = a2
	i = a3
	goto a
I:
	if 1073741823 < w {
		goto e
	}
	aZ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = 1077
	if aZ != 0 {
		h = c
		i = a0
		goto a
	}
	a1 = f
	a2 = c
	a3 = a0
	goto x
J:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	l = T
	o = S
	aw = b + 64
	ax = 4
	goto K
L:
	bZ = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	e = bZ
	goto M
N:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto n
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aM = U
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL
ad:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j == 0 {
		h = c
		i = aH
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		W = V
		goto ae
	}
	aQ = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	W = aQ
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b2 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[25])))
	if k == 0 {
		goto af
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
ag:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[26])))
	aS = m.Env.PyObject_VectorcallMethod(m, b4, b+64, int32(-2147483646), k)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aS != 0 {
		p = aS
		y = j
		goto O
	}
	h = j
	i = 1079
	goto a
af:
	if !(W <= 1073741823) {
		h = j
		i = 1079
		goto a
	}
	aX = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = 1079
	if aX == 0 {
		a1 = d
		a2 = j
		a3 = aY
		goto x
	}
	h = j
	i = aY
	goto a
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, V, bj, u, W, H, X, I, Y, J, bk, bl, K, Z, L int32
	var aa, v, bm, bn, bo, N, bp, bq, ab, O, P, ac, br, ad, ae, Q int32
	var j, k, bs, bt, bu, bv, af, d, g, ag, bw, ah, bx, ai, by, bz int32
	var e, bA, bB, bC, bD, aj, ak, bE, w, bF, bG, bH, al, bI, bJ, bK int32
	var bL, am, an, ao, ap, bM, bN, f, aq, ar, as, bO, bP, bQ, bR, at int32
	var au, av, aw, bS, ax, x, bT, bU, bV, ay, h, bW, bX, l, y, az int32
	var aA, bY, bZ, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, b0, b1 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, R, b2, b3, p, S, aU int32
	var aV, T, b4, b5, q, aW, aX, aY, aZ, a0, a1, z, A, c, B, a2 int32
	var a3, a4, U, a5, a6, r, a7, a8, i, C, a9, ba, D, bb, bc, s int32
	var E, b6, b7, b8, F, bd, be, G, bf, bg, bh, t int32
	var b9 int64
	_, _ = bo, b8
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 3602
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+104387, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn702(m, bh+3574, 172, bh+1578)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 3602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+104387, b+32)
	a = m.M
	goto c
I:
	s = j + 2
	goto b
J:
	s = j + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == ag {
		goto K
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	e = by
L:
	if e != 0 {
		goto M
	}
	c = 177
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a4 = m.G1
	Fn702(m, a4+3574, c, a4+1578)
	a = m.M
	U = 0
	if e == U {
		i = U
		goto j
	}
	r = U
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		i = r
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 80 + l2<<2
	ac = ab
O:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		s = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto O
	}
	Q = ad
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 80 + Q<<2
P:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == 0 {
		s = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bt != 0 {
		goto Q
	}
	s = j + 1
	goto b
F:
	N = 0
	bp = m.G1
	bq = Fn785(m, l3, W, b+64, N, b+80, l2, u, bp+3602, N)
	a = m.M
	if bq < N {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = 0
	bk = m.G1
	bl = Fn785(m, l3, W, b+64, J, b+80, l2, u, bk+3602, J)
	a = m.M
	if bl < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bv == 0 {
		goto J
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto P
	}
	goto f
K:
	bz = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	e = bz
	goto L
p:
	a6 = m.G1
	Fn702(m, a6+3574, a5, a6+1578)
	a = m.M
	r = 0
	goto n
q:
	a5 = 180
	goto p
M:
	bA = m.G12
	if e == bA {
		goto r
	}
	bB = m.G11
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G12
	ak = base.B2i32(e == bD)
W:
	if ak != 0 {
		goto X
	}
	bE = m.G1
	w = m.Env.PyObject_Repr(m, g)
	a = m.M
	if w != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
V:
	aj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aj {
		ak = aj
		goto W
	}
	c = 178
	goto a
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
s:
	R = 180
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[30])))
	p = Fn831(m, b+92, b3)
	a = m.M
	if p == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn701(m, b5, b+68, -2147483647, T)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = R
		goto a
	}
	aY = 0
	Fn735(m, q, aY, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		c = R
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	a1 = 180
	if a0 != 0 {
		c = a1
		goto a
	}
	z = q
	A = a1
	goto g
X:
	bI = m.G12
	if d == bI {
		goto v
	}
	bJ = m.G11
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G12
	an = base.B2i32(d == bL)
aa:
	if an == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ab:
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	as = 181
	if f == 0 {
		c = as
		goto a
	}
	bO = m.G12
	if f == bO {
		goto y
	}
	bP = m.G11
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G12
	au = base.B2i32(f == bR)
ad:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if au != 0 {
		goto w
	}
	bS = m.G1
	ax = 182
	x = m.Env.PyObject_Repr(m, d)
	a = m.M
	if x == 0 {
		c = ax
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G25
	if bU == bV {
		h = x
		goto ae
	}
	ay = Fn829(m, x, bT)
	a = m.M
	if ay == 0 {
		c = ax
		goto a
	}
	h = ay
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	l = m.Env.PyUnicode_Concat(m, bX, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto af
	}
	if 1073741823 < y {
		goto A
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn701(m, bZ, b+68, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if n == aD {
		goto C
	}
	aE = 0
	Fn735(m, n, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF <= 1073741823 {
		goto ag
	}
	c = 182
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G25
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	al = Fn829(m, w, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto q
	}
	goto s
Z:
	am = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	c = 181
	goto a
C:
	a5 = 182
	goto p
af:
	if 1073741823 < y {
		goto C
	}
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 182
	if aS != 0 {
		c = aT
		goto a
	}
	z = h
	A = aT
	goto g
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		c = as
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 181
	if aQ == 0 {
		z = f
		A = aR
		goto g
	}
	c = aR
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ai:
	aJ = 184
	o = Fn812(m, e, d)
	a = m.M
	if o == 0 {
		c = aJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aK = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if aK == 0 {
		c = aJ
		goto a
	}
	r = aK
	goto n
ac:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if at < 0 {
		goto ah
	}
	au = at
	goto ad
ag:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	aH = 182
	if aG == 0 {
		z = n
		A = aH
		goto g
	}
	c = aH
	goto a
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, aa, br, v, ab, I, ac, J, ad, bs, bt, K, ae, L, af int32
	var w, bu, bv, bw, bx, by, ag, N, O, ah, bz, ai, aj, P, n, o int32
	var bA, bB, bC, bD, ak, bE, al, i, d, bF, am, bG, bH, e, bI, bJ int32
	var bK, bL, an, ao, ap, aq, ar, bM, as, bN, at, bO, bP, f, au, av int32
	var bQ, bR, aw, c, ax, Q, ay, az, aA, bS, bT, bU, bV, aB, aC, bW int32
	var bX, aD, aE, aF, aG, aH, bY, aI, aJ, bZ, b0, b1, b2, aK, R, b3 int32
	var aL, b4, aM, b5, b6, b7, b8, aN, aO, b9, ca, aP, aQ, aR, aS, aT int32
	var p, aU, aV, aW, S, cb, cc, j, cd, ce, T, U, aX, aY, aZ, a0 int32
	var V, a1, r, a2, cf, cg, s, a3, a4, W, a5, a6, a7, a8, a9, x int32
	var y, z, ba, bb, bc, bd, be, k, l, g, h, bf, A, X, ch, Y int32
	var Z, B, bg, C, q, D, bh, bi, E, bj, bk, t, F, ci, cj, ck int32
	var G, bl, bm, H, bn, bo, bp, u int32
	var cl int64
	var cm float64
	_, _ = bw, ck
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	cl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto m
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 57348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, w+104387, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	bp = m.G1
	Fn886(m, bp+57331, 284, bp+2447)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 57348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21106
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+104387, b+32)
	a = m.M
	goto d
G:
	t = n + 2
	goto c
H:
	t = n + 3
	goto c
g:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if am == 0 {
		goto I
	}
	bG = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	e = bG
J:
	if e != 0 {
		goto K
	}
	g = 0
	h = 285
a:
	bf = m.G1
	Fn886(m, bf+57331, h, bf+2447)
	a = m.M
	A = g
	X = 0
L:
	if A == 0 {
		C = X
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = A
	Z = ch
	B = X
M:
	if 1073741823 < Z {
		C = B
		goto i
	}
	bg = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg
	if bg != 0 {
		C = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = B
i:
	q = C
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = q
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		u = q
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = q
	goto f
p:
	ag = (2 - l2) & 3
	if ag == 0 {
		P = l2
		goto N
	}
	N = l2
	O = b + 72 + l2<<2
	ah = ag
O:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if bz == 0 {
		t = N
		goto c
	}
	ai = N + 1
	aj = ah + -1
	if aj != 0 {
		N = ai
		O = O + 4
		ah = aj
		goto O
	}
	P = ai
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = P
	o = b + 72 + P<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if bA == 0 {
		t = n
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bB != 0 {
		goto Q
	}
	t = n + 1
	goto c
D:
	bx = m.G1
	by = Fn978(m, l3, ab, b+56, b+72, l2, v, bx+57348)
	a = m.M
	if by < 0 {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	bs = m.G1
	bt = Fn978(m, l3, ab, b+56, b+72, l2, v, bs+57348)
	a = m.M
	if bt < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bD == 0 {
		goto H
	}
	ak = n + 4
	if ak != 2 {
		n = ak
		o = o + 16
		goto P
	}
	goto g
I:
	bH = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	e = bH
	goto J
K:
	bI = m.G12
	if e == bI {
		goto q
	}
	bJ = m.G11
	if e == bJ {
		goto q
	}
	bK = m.G5
	if e != bK {
		goto V
	}
q:
	bL = m.G12
	ap = base.B2i32(e == bL)
W:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if ap == 0 {
		goto X
	}
	bM = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if at == 0 {
		goto Y
	}
	bO = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	f = bO
Z:
	au = 286
	if f != 0 {
		goto aa
	}
	g = 0
	h = au
	goto a
b:
	g = k
	h = l
	goto a
s:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	k = bc
	l = be
	goto b
t:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		k = x
		l = z
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		g = x
		h = z
		goto a
	}
	bc = x
	bd = y
	be = z
	goto s
V:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if an <= ao {
		ap = ao
		goto W
	}
	x = an
	y = e
	z = 285
	goto t
k:
	aS = 290
	aT = m.Env.PyObject_Size(m, c)
	a = m.M
	if aT == -1 {
		k = c
		l = aS
		goto b
	}
	p = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	if p == 0 {
		k = c
		l = aS
		goto b
	}
	aU = Fn1006(m, p, i)
	a = m.M
	if 0 <= aU {
		goto ab
	}
	x = c
	y = p
	z = 290
	goto t
u:
	g = c
	h = 287
	goto a
v:
	if aH != 0 {
		goto k
	}
	bY = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[39])))
	if i == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G24
	if aJ != bZ {
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = (b0 ^ -1) & 1
w:
	if R == 0 {
		goto k
	}
	b3 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[38])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aM == 0 {
		goto ad
	}
	b5 = m.G5
	b6 = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, aL, b5)
	a = m.M
	aN = b6
ae:
	if 0 <= aN {
		goto af
	}
	g = c
	h = 288
	goto a
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aD = 0
	aE = m.Env.PyObject_VectorcallMethod(m, bX, b+56, int32(-2147483646), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if aE != 0 {
		q = aE
		goto o
	}
	g = aD
	h = 295
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	f = bP
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aw = 0
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+56, int32(-2147483646), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto l
	}
	Q = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		az = Q
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto l
	}
	az = ay
ai:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if c == 0 {
		g = aw
		h = au
		goto a
	}
	bS = m.G12
	if c == bS {
		goto y
	}
	bT = m.G11
	if c == bT {
		goto y
	}
	bU = m.G5
	if c != bU {
		goto aj
	}
y:
	bV = m.G12
	aH = base.B2i32(c == bV)
	goto v
aj:
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aB {
		aH = aB
		goto v
	}
	goto u
ac:
	b1 = m.G23
	if aJ == b1 {
		cm = *(*float64)(unsafe.Add(a, uint32(i)+8))
		R = base.F64_ne(cm, float64(0))
		goto w
	}
	b2 = m.Env.PyObject_RichCompare(m, i, aI, int32(3))
	a = m.M
	aK = Fn988(m, b2)
	a = m.M
	if aK < 0 {
		goto u
	}
	R = aK
	goto w
ad:
	b7 = m.G5
	b8 = m.Env.PyObject_SetAttr(m, d, aL, b7)
	a = m.M
	aN = b8
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aP = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if aP != 0 {
		A = c
		X = aP
		goto L
	}
	g = c
	h = 289
	goto a
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aU == 0 {
		goto al
	}
	S = 291
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[43])))
	j = Fn883(m, cc)
	a = m.M
	if j == 0 {
		k = c
		l = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = m.G22
	if cd == ce {
		goto am
	}
	V = 0
	a1 = b + 60
	r = j
	a2 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	s = Fn895(m, r, a1, a2)
	a = m.M
	Fn871(m, V)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if s == 0 {
		k = c
		l = S
		goto b
	}
	W = 0
	Fn934(m, s, W, W, W)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		k = c
		l = S
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	a7 = 291
	if a6 != 0 {
		g = c
		h = a7
		goto a
	}
	bc = c
	bd = s
	be = a7
	goto s
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		q = c
		goto o
	}
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	Y = c
	Z = a9
	B = c
	goto M
am:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	V = U
	a1 = b + 56
	r = T
	a2 = 2
	goto an
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, h, by, J, K, ag, L, ah, N, ai, O, aj, P, ak, Q int32
	var al, R, am, bz, bA, an, bB, ao, bC, ap, i, aq, bD, ar, bE, as int32
	var j, at, bF, au, bG, av, k, aw, bH, ax, bI, ay, l, az, bJ, aA int32
	var bK, aB, n, bL, S, bM, T, bN, U, aC, V, aD, W, aE, X, aF int32
	var Y, aG, Z, aH, aa, aI, aJ, bO, aK, bP, aL, ab, aM, bQ, aN, bR int32
	var aO, ac, aP, bS, aQ, bT, aR, ad, aS, bU, aT, bV, aU, ae, aV, bW int32
	var aW, bX, aX, o, bY, aY, aZ, bZ, b0, b1, c, d, e, f, g, b2 int32
	var b3, b4, q, r, a0, a1, s, a2, a3, t, a4, a5, u, a6, a7, v int32
	var a8, a9, w, ba, bb, x, bc, bd, y, be, bf, af, z, b5, b6, b7 int32
	var A, bg, bh, B, bi, bj, C, bk, bl, D, bm, bn, E, bo, bp, F int32
	var bq, br, G, bs, bt, H, bu, bv, bw, p int32
	var I, b8, b9, ca, cb int64
	_, _, _ = bY, b1, b7
	bx = m.G0
	b = bx - 144
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53703
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	bY = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	aY = o + 4536
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 3 {
		goto J
	}
	aZ = 7
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, o+104387, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto f
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bw = m.G1
	Fn886(m, bw+53687, 652, bw+2447)
	a = m.M
	p = 0
c:
	m.G0 = b + 144
	return p
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 53703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, z+104387, b+32)
	a = m.M
	goto d
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q = Fn1065(m, b2, b3, b4, c, e, d, f, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		p = q
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		p = q
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		p = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = q
	goto c
t:
	switch l2 + -3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto L
	default:
		goto G
	}
u:
	bz = m.G1
	bA = Fn978(m, l3, l1+l2<<2, b+64, b+112, l2, J, bz+53703)
	a = m.M
	if bA < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an != 0 {
		i = an
		goto M
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto N
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
N:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	i = ap
M:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		j = aq
		goto O
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto P
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
P:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	j = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at != 0 {
		k = at
		goto Q
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto R
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
R:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	k = av
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw != 0 {
		l = aw
		goto S
	}
	bH = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ax {
		goto T
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ax + 1
T:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	l = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		n = az
		goto U
	}
	bJ = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aA {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aA + 1
V:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	n = aB
U:
	if 2 < uint32(l2) {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bL != 0 {
		goto W
	}
	af = l2
	goto l
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto z
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto A
W:
	S = l2 + 1
	if S == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bM == 0 {
		af = S
		goto l
	}
	T = l2 + 2
	if T == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bN == 0 {
		af = T
		goto l
	}
	c = i
	d = k
	e = j
	f = l
	g = n
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		ab = aJ
		goto ah
	}
	bO = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aK {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK + 1
ai:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	ab = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		ac = aM
		goto aj
	}
	bQ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aN {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aN + 1
ak:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	ac = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		ad = aP
		goto al
	}
	bS = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aQ {
		goto am
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	ad = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ae = aS
		goto an
	}
	bU = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aT {
		goto ao
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT + 1
ao:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ae = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		c = ab
		d = ad
		e = ac
		f = ae
		g = aV
		goto a
	}
	bW = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aW {
		goto ap
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aW + 1
ap:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	c = ab
	d = ad
	e = ac
	f = ae
	g = aX
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
H:
	aY = o + 5039
	goto I
J:
	aZ = 3
	goto K
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 97125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104387, b)
	a = m.M
b:
	at = m.G1
	Fn886(m, at+97107, 1421, at+2447)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn886(m, aq+97107, 1422, aq+2447)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn899(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+97125)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 97125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+104387, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G22
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn895(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn896(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G37
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bh, b, bi, P, Q, af, bj, bk, l, B, bl, bm, bn, C, ag int32
	var c, R, bo, ah, bp, ai, bq, D, br, bs, bt, aj, ak, bu, n, al int32
	var am, bv, bw, bx, h, an, by, bz, E, F, ao, ap, aq, ar, S, as int32
	var u, at, bA, bB, q, au, av, T, aw, G, ax, ay, H, bC, U, o int32
	var bD, az, V, aA, W, aB, bE, r, s, t, bF, aC, bG, aD, bH, bI int32
	var i, aE, aF, d, aG, aH, X, aI, aJ, aK, aL, aM, aN, bJ, bK, aO int32
	var I, aP, bL, bM, bN, bO, bP, bQ, p, bR, bS, bT, Y, v, bU, j int32
	var bV, bW, Z, aa, aQ, aR, aS, aT, w, aU, ab, aV, bX, bY, x, aW int32
	var aX, ac, aY, aZ, f, J, a0, a1, bZ, b0, b1, K, a2, a3, a4, a5 int32
	var a6, g, e, L, a7, a8, N, a9, ba, bb, ad, y, z, bc, bd, k int32
	var O, be, bf, bg, A int32
	var b2 int64
	_, _, _ = bn, bt, bQ
	ae = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	bi = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	if l3 == ae {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 34854
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+104387, b+16)
	a = m.M
b:
	bg = m.G1
	Fn886(m, bg+34836, 1534, bg+2447)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	if n != 0 {
		goto B
	}
	g = 1535
	e = 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bb = m.G1
	Fn886(m, bb+34836, g, bb+2447)
	a = m.M
	ad = 0
	if e == ad {
		k = ad
		goto f
	}
	y = ad
	z = e
p:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		k = y
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		k = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		A = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		A = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = k
	goto e
C:
	bu = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bu
	goto o
D:
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ai == R {
		goto C
	}
	bq = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bq
	goto o
m:
	if l2 != 1 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = C
	goto i
n:
	bj = m.G1
	bk = Fn978(m, l3, l1+l2<<2, b+88, b+72, l2, P, bj+34854)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bk < 0 {
		goto D
	}
	if l2 != 0 {
		c = l
		goto i
	}
	if l != 0 {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 34854
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, B+104387, b+48)
	a = m.M
	goto b
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto n
B:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bv = m.G5
	if n != bv {
		goto G
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[43])))
	h = Fn883(m, bx)
	a = m.M
	if h != 0 {
		goto H
	}
	an = m.G1
	Fn886(m, an+34836, 1536, an+2447)
	a = m.M
	k = 0
	goto f
G:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(H)+92))
	U = bC
I:
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	if o == 0 {
		goto J
	}
	bD = m.G5
	if o != bD {
		goto K
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if az != 0 {
		U = az
		goto I
	}
	V = 0
	r = V
	s = V
	t = V
L:
	bF = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[56])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aD == 0 {
		goto M
	}
	bH = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = bH
N:
	if i == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aF == 0 {
		goto O
	}
	d = m.T0[aF].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if d != 0 {
		goto P
	}
	Fn1140(m)
	a = m.M
r:
	Fn871(m, i)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	bR = m.G27
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn885(m, H, bS)
	a = m.M
	if bT != 0 {
		goto Q
	}
	f = 1539
c:
	Fn888(m, H, s, r, t)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		g = f
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		g = f
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		g = f
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = f
	e = p
	goto a
H:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = m.G22
	if by == bz {
		goto R
	}
	S = 0
	as = b + 92
	u = h
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	q = Fn895(m, u, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	Fn871(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aw = 1536
	if q == T {
		g = aw
		e = T
		goto a
	}
	G = 0
	Fn934(m, q, G, G, G)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	g = aw
	e = G
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
T:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	S = E
	as = b + 88
	u = F
	at = 2
	goto S
K:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
V:
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
W:
	bE = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	s = W
	t = bE
	goto L
M:
	bI = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = bI
	goto N
d:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		y = a4
		z = d
		goto p
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	y = a6
	z = d
	goto p
X:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	K = m.Env.PyObject_VectorcallMethod(m, b1, b+88, int32(-2147483646), int32(0))
	a = m.M
	if K != 0 {
		goto Y
	}
	g = 1542
	e = d
	goto a
v:
	bZ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bZ {
		goto d
	}
	g = 1542
	e = d
	goto a
O:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	bN = m.G1
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+29486, b)
	a = m.M
	goto r
P:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if s == X {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if r == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G37
	if bJ != bK {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= I {
		goto v
	}
	if I <= aO>>1 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bL+I<<2))) = d
	goto d
Q:
	Y = m.G1
	Fn886(m, Y+34836, 1539, Y+2447)
	a = m.M
	Fn887(m, H, b+76, b+84, b+80)
	a = m.M
	v = 1541
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	j = Fn883(m, bU)
	a = m.M
	if j == 0 {
		f = v
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G22
	if bV == bW {
		goto aa
	}
	w = j
	aU = b + 92
	ab = 0
	aV = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	x = Fn895(m, w, aU, aV)
	a = m.M
	Fn871(m, ab)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		f = v
		goto c
	}
	ac = 0
	Fn934(m, x, ac, ac, ac)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		f = v
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = v
	goto c
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ + 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	w = Z
	aU = b + 88
	ab = aa
	aV = 2
	goto ab
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bM, b, bN, Q, R, ag, bO, bP, q, I, bQ, bR, bS, J, ah int32
	var d, bT, ai, bU, aj, bV, K, bW, bX, bY, ak, al, bZ, h, S, b0 int32
	var b1, am, b2, an, b3, b4, b5, b6, g, ao, ap, aq, ar, B, as, at int32
	var b7, au, b8, av, b9, ca, i, L, cb, cc, aw, cd, ax, ce, cf, cg int32
	var ch, e, T, ay, az, aA, aB, U, aC, aD, ci, aE, cj, aF, ck, cl int32
	var j, aG, cm, cn, aH, co, aI, cp, cq, cr, cs, c, aJ, aK, aL, ct int32
	var aM, cu, aN, cv, cw, f, n, aO, aP, aQ, o, aR, aS, cx, cy, aT int32
	var aU, r, k, aV, aW, aX, aY, cz, aZ, cA, cB, cC, a0, a1, a2, cD int32
	var a3, a4, a5, l, cE, a6, cF, cG, a7, cH, cI, cJ, a8, a9, p, ba int32
	var bb, bc, bd, be, bf, cK, cL, bg, N, bh, cM, bi, cN, cO, cP, V int32
	var O, bj, bk, bl, bm, bn, bo, bp, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cQ, s, t, u, v int32
	var w, x, y, z, A, bA, C, D, E, F, G, bB, bC, bD, bE, bF int32
	var bG, bH, bI, P, bJ, bK, bL, H int32
	var cR int64
	_, _ = bS, bY
	af = 0
	bM = m.G0
	b = bM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bN = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == af {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 4165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104795
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, K+104387, b)
	a = m.M
a:
	bL = m.G1
	Fn886(m, bL+4147, 1656, bL+2447)
	a = m.M
	H = 0
c:
	m.G0 = b + 64
	return H
l:
	if h != 0 {
		goto I
	}
	S = 0
	ap = S
	aq = S
	ar = S
J:
	B = 0
	s = B
	t = ap
	u = aq
	v = B
	w = B
	x = 1657
	y = ar
	z = B
	A = B
b:
	Fn871(m, t)
	a = m.M
	Fn871(m, s)
	a = m.M
	Fn871(m, w)
	a = m.M
	Fn871(m, z)
	a = m.M
	bA = m.G1
	Fn886(m, bA+4147, x, bA+2447)
	a = m.M
	C = u
	D = v
	E = 0
	F = y
	G = A
K:
	if G == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if C == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		H = E
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		H = E
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		H = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = E
	goto c
L:
	bZ = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	h = bZ
	goto l
M:
	if q == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
i:
	bT = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[59])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aj == 0 {
		goto L
	}
	bV = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	h = bV
	goto l
j:
	if l2 != 1 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	d = J
	goto i
k:
	bO = m.G1
	bP = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bO+4165)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bP < 0 {
		goto M
	}
	if l2 != 0 {
		d = q
		goto i
	}
	if q != 0 {
		d = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 4165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104795
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, I+104387, b+32)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto k
P:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b7 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if av == 0 {
		goto Q
	}
	b9 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	i = b9
R:
	if i != 0 {
		goto S
	}
	L = 0
	ay = L
	az = L
	aA = L
	aB = L
T:
	U = 0
	s = ay
	t = az
	u = aA
	v = U
	w = U
	x = 1658
	y = aB
	z = U
	A = g
	goto b
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = m.G37
	if b0 != b1 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if am <= b2>>1 {
		goto V
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+an<<2)))
	g = b4
n:
	if g != 0 {
		goto P
	}
	ao = 0
	ap = h
	aq = ao
	ar = ao
	goto J
U:
	b6 = Fn1099(m, h)
	a = m.M
	g = b6
	goto n
V:
	b5 = Fn1098(m, h)
	a = m.M
	g = b5
	goto n
Q:
	ca = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	i = ca
	goto R
W:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ci = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[59])))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aF == 0 {
		goto X
	}
	ck = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	j = ck
Y:
	aG = 1659
	if j != 0 {
		goto Z
	}
	aO = 0
	aP = aG
aa:
	aQ = 0
	W = aQ
	X = aO
	Y = aP
	Z = aQ
p:
	aa = 0
	ab = W
	ac = X
	ad = Y
	ae = Z
q:
	bq = aa
	br = ab
	bs = ac
	bt = 0
	bu = ad
	bv = ae
ab:
	s = bq
	t = br
	u = bs
	v = e
	w = bt
	x = bu
	y = bv
	z = 0
	A = g
	goto b
S:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G37
	if cb != cc {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw <= cd>>1 {
		goto ad
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+ax<<2)))
	e = cf
r:
	if e != 0 {
		goto W
	}
	T = 0
	ay = i
	az = T
	aA = T
	aB = T
	goto T
ac:
	ch = Fn1099(m, i)
	a = m.M
	e = ch
	goto r
ad:
	cg = Fn1098(m, i)
	a = m.M
	e = cg
	goto r
X:
	cl = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	j = cl
	goto Y
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, cQ, bw)
	a = m.M
	s = f
	t = 0
	u = c
	v = e
	w = bx
	x = n
	y = 0
	z = k
	A = by
	goto b
t:
	s = f
	t = 0
	u = c
	v = e
	w = l
	x = n
	y = 0
	z = k
	A = g
	goto b
ae:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o != 0 {
		goto af
	}
	aR = 0
	aa = f
	ab = aR
	ac = c
	ad = n
	ae = aR
	goto q
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cn = m.G37
	if cm != cn {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aH <= co>>1 {
		goto ah
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aI
	cp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aI<<2)))
	c = cq
u:
	if c != 0 {
		goto ai
	}
	aJ = 0
	W = j
	X = aJ
	Y = aG
	Z = aJ
	goto p
ag:
	cs = Fn1099(m, j)
	a = m.M
	c = cs
	goto u
ah:
	cr = Fn1098(m, j)
	a = m.M
	c = cr
	goto u
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ct = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[60])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aN == 0 {
		goto aj
	}
	cv = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	f = cv
ak:
	n = 1660
	if f != 0 {
		goto ae
	}
	aO = c
	aP = n
	goto aa
aj:
	cw = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	f = cw
	goto ak
af:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cy = m.G32
	if cx != cy {
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		r = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
	r = e
w:
	k = m.Env.PyNumber_Add(m, o, r)
	a = m.M
	if k != 0 {
		goto an
	}
	bq = f
	br = o
	bs = c
	bt = r
	bu = n
	bv = 0
	goto ab
am:
	aU = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aU != 0 {
		r = aU
		goto w
	}
	aa = f
	ab = o
	ac = c
	ad = n
	ae = 0
	goto q
an:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cz = m.G1
	aZ = m.G5
	cA = m.G13
	if g == aZ {
		bw = cz + 49899
		bx = 0
		by = aZ
		bz = cA
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G10
	if cB != cC {
		goto ao
	}
	a0 = m.Env.PyDict_Copy(m, g)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	a1 = 0
	a4 = a1
	a5 = a1
ap:
	s = f
	t = a4
	u = c
	v = e
	w = 0
	x = n
	y = a5
	z = k
	A = g
	goto b
z:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if a6 == 0 {
		goto aq
	}
	cF = m.G1
	cG = m.Env.Py_EnterRecursiveCall(m, cF+8445)
	a = m.M
	if cG != 0 {
		goto t
	}
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, f, k, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		p = a7
		goto A
	}
	cH = m.G1
	cI = m.G18
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto t
	}
	bw = cH + 40250
	bx = l
	by = g
	bz = cI
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	cD = m.G10
	a3 = Fn895(m, cD, b+60, -2147483647)
	a = m.M
	if a3 != 0 {
		l = a3
		goto z
	}
	a4 = a2
	a5 = 0
	goto ap
A:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G37
	if cK != cL {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg <= N {
		goto E
	}
	if N <= bg>>1 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bh + 1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+N<<2))) = p
d:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		bo = bl
		goto at
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	bo = bn
at:
	C = c
	D = e
	E = bo
	F = p
	G = g
	goto K
aq:
	a8 = m.Env.PyObject_Call(m, f, k, l)
	a = m.M
	if a8 != 0 {
		p = a8
		goto A
	}
	a9 = 0
	s = f
	t = a9
	u = c
	v = e
	w = l
	x = n
	y = a9
	z = k
	A = g
	goto b
F:
	W = bp
	X = c
	Y = 1661
	Z = p
	goto p
ar:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	V = 0
	O = m.Env.PyObject_VectorcallMethod(m, cP, b+56, int32(-2147483646), V)
	a = m.M
	if O == V {
		bp = V
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
E:
	bi = 0
	cN = m.Env.PyList_Append(m, d, p)
	a = m.M
	if bi <= cN {
		goto d
	}
	bp = bi
	goto F
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, V, W, ag, bu, bv, p, F, bw, bx, by, G, ah int32
	var g, ai, aj, bz, bA, f, ak, al, am, H, bB, bC, bD, an, ao, bE int32
	var ap, bF, aq, bG, bH, q, X, d, ar, as, at, au, av, aw, ax, z int32
	var Y, bI, bJ, ay, bK, bL, Z, bM, bN, az, bO, aA, bP, bQ, bR, bS int32
	var r, aB, aC, I, e, bT, aa, aD, aE, ab, x, J, aF, bU, bV, bW int32
	var bX, c, aG, aH, aI, bY, bZ, y, ac, aJ, aK, aL, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aM, aN, b8, s, t, aO, aP, aQ, aR, b9, ca, cb int32
	var cc, l, aS, aT, aU, aV, aW, aX, aY, cd, ce, cf, cg, n, aZ, ch int32
	var a0, a1, a2, a3, ad, K, a4, ci, cj, ck, a5, a6, a7, a8, a9, ae int32
	var A, B, C, D, ba, bb, h, i, j, k, L, bc, bd, N, O, P int32
	var Q, be, bf, R, S, T, bg, u, v, w, bh, bi, bj, bk, bl, bm int32
	var o, U, bn, bo, bp, E int32
	var cl, cm, cn, bq, br int64
	var co float64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 14780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+104387, b)
	a = m.M
b:
	bp = m.G1
	Fn886(m, bp+14762, 1836, bp+2447)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		E = o
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		E = o
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = o
	goto e
H:
	bE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aq == 0 {
		goto I
	}
	bG = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	q = bG
J:
	if q != 0 {
		goto K
	}
	X = 0
	h = X
	i = 1838
	j = X
	k = X
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if j == 0 {
		R = h
		S = i
		T = k
		goto g
	}
	N = h
	O = i
	P = j
	Q = k
L:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		R = N
		S = O
		T = Q
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		R = N
		S = O
		T = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
g:
	bg = m.G1
	Fn886(m, bg+14762, S, bg+2447)
	a = m.M
	u = R
	v = 0
	w = T
h:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if w == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if u == 0 {
		o = v
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		o = v
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		o = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = v
	goto c
M:
	if p == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
N:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if f != 0 {
		goto H
	}
	am = m.G1
	Fn886(m, am+14762, 1837, am+2447)
	a = m.M
	o = 0
	goto c
n:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	g = G
	goto j
o:
	bu = m.G1
	bv = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, V, bu+14780)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto M
	}
	if l2 != 0 {
		g = p
		goto j
	}
	if p != 0 {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 14780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+104387, b+32)
	a = m.M
	goto b
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto o
I:
	bH = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	q = bH
	goto J
K:
	d = Fn896(m, q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto Q
	}
	ar = 0
	A = q
	B = ar
	C = 1838
	D = ar
r:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = B
	i = C
	j = D
	k = d
	goto a
Q:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	av = m.Env.PyObject_Size(m, f)
	a = m.M
	if av == -1 {
		aw = m.G1
		Fn886(m, aw+14762, 1839, aw+2447)
		a = m.M
		ax = 0
		u = ax
		v = ax
		w = d
		goto h
	}
	z = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if z == 0 {
		ae = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	Y = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	ay = b + 64 | 4
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[62])))
	bL = m.G33
	Z = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bK != Z {
		goto R
	}
	az = 24
S:
	bO = m.G33
	aA = *(*int32)(unsafe.Add(a, uint32(bO+az)))
	if aA == 0 {
		goto t
	}
	bP = m.G33
	bQ = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, bP, ay, -2147483645, 0)
	a = m.M
	r = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	I = 0
	if r == I {
		ae = I
		goto k
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if e == 0 {
		ae = I
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aa != 0 {
		goto U
	}
	h = I
	i = 1839
	j = e
	k = d
	goto a
k:
	h = ae
	i = 1839
	j = 0
	k = d
	goto a
t:
	bR = m.G33
	bS = m.Env.PyObject_VectorcallDict(m, bR, ay, int32(-2147483645), int32(0))
	a = m.M
	r = bS
	goto T
R:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bM&8 == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = bN
	goto S
U:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if ab != 0 {
		goto V
	}
	K = 0
W:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto w
	}
	ci = m.G27
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn924(m, a4, cj)
	a = m.M
	if ck != 0 {
		goto X
	}
	h = K
	i = 1839
	j = e
	k = d
	goto a
V:
	x = 0
	J = ab
Y:
	aF = m.G5
	if J == aF {
		c = aF
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bV = m.G24
	if bU == bV {
		c = J
		goto l
	}
	bW = Fn1070(m, b+92)
	a = m.M
	if 0 <= bW {
		goto Z
	}
	h = x
	i = 1839
	j = e
	k = d
	goto a
aa:
	K = c
	goto W
l:
	if x == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G24
	bZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	if aI != bY {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac&1 == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	t = y
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto x
	}
	b9 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, t)
	a = m.M
	l = b9
y:
	if l != 0 {
		goto af
	}
	h = c
	i = 1840
	j = e
	k = d
	goto a
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = bX
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		t = s
		goto ae
	}
	N = c
	O = 1840
	P = e
	Q = d
	goto L
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK != 0 {
		goto ah
	}
	aN = aM
ai:
	b8 = m.Env.PyLong_FromLong(m, aN+1)
	a = m.M
	s = b8
	goto d
ab:
	b5 = m.G23
	if aI != b5 {
		goto aj
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	s = b6
	goto d
ac:
	aK = ac & 2
	aL = int32(uint32(ac) >> 3)
	if aL == 1 {
		goto ag
	}
	if aL != 2 {
		goto ak
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bq = cm<<30 | cn
	if aK != 0 {
		goto al
	}
	br = bq
am:
	b0 = m.Env.PyLong_FromLongLong(m, br+1)
	a = m.M
	s = b0
	goto d
ak:
	b1 = m.G24
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = b4
	goto d
al:
	br = 0 - bq
	goto am
aj:
	b7 = m.Env.PyNumber_Add(m, c, y)
	a = m.M
	s = b7
	goto d
ah:
	aN = 0 - aM
	goto ai
x:
	if aP == 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ca != 0 {
		cb = Fn1023(m, f, t)
		a = m.M
		l = cb
		goto y
	}
an:
	cc = Fn1024(m, f, t)
	a = m.M
	l = cc
	goto y
af:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	if aX == aU {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto A
	}
	cd = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	n = cd
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aZ = 1840
	if n == 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	ch = m.Env.PyObject_SetItem(m, d, n, l)
	a = m.M
	if ch < 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ad = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		x = c
		J = ad
		goto Y
	}
	goto aa
A:
	if aW == 0 {
		goto ao
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if ce != 0 {
		cf = Fn1023(m, f, c)
		a = m.M
		n = cf
		goto B
	}
ao:
	cg = Fn1024(m, f, c)
	a = m.M
	n = cg
	goto B
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		u = K
		v = a7
		w = d
		goto h
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	u = K
	v = a9
	w = d
	goto h
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, X, a7, x, Y, F, Z, G, aa, a8, a9, H, ab, I, ac int32
	var y, ba, bb, bc, bd, be, ad, J, K, ae, bf, af, ag, L, i, j int32
	var bg, bh, bi, bj, ah, ai, g, k, bk, N, bl, o, aj, ak, bm, bn int32
	var bo, al, h, am, an, ao, ap, aq, ar, as, at, bp, bq, d, au, av int32
	var aw, O, br, bs, c, ax, ay, p, bt, az, bu, bv, bw, P, bx, by int32
	var aA, bz, bA, aB, bB, z, Q, aC, aD, aE, aF, q, bC, aG, R, S int32
	var T, bD, bE, U, aH, bF, V, bG, bH, aI, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, aJ, bQ, bR, aK, bS, bT, bU, bV, bW, bX, aL, bY, bZ, b0 int32
	var b1, b2, b3, aM, W, b4, b5, l, aN, e, aO, aP, aQ, aR, r, n int32
	var s, aS, aT, aU, aV, aW, f, A, aX, aY, B, aZ, a0, t, C, b6 int32
	var b7, b8, D, a1, a2, E, a3, a4, a5, u int32
	var b9 int64
	var ca, cb, v, w float64
	_, _ = bc, b8
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto p
	}
	Y = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+104387, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	a5 = m.G1
	Fn4675(m, a5+83235, 252, a5+1805)
	a = m.M
	u = 0
i:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+104387, b+32)
	a = m.M
	goto g
D:
	t = i + 2
	goto f
E:
	t = i + 3
	goto f
j:
	ai = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, N, bl)
	a = m.M
	if o == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	h = o
r:
	am = m.Env.PyObject_IsInstance(m, g, h)
	a = m.M
	if am != -1 {
		goto G
	}
	n = 0
	s = h
s:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if n == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aW = m.G1
	Fn4675(m, aW+83235, 253, aW+1805)
	a = m.M
	f = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = f
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		u = f
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		u = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto i
u:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
I:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		t = J
		goto f
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto I
	}
	L = af
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = L
	j = b + 72 + L<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		t = i
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto K
	}
	t = i + 1
	goto f
A:
	bd = m.G1
	be = Fn4803(m, l3, Y, b+56, b+72, l2, x, bd+83556)
	a = m.M
	if be < 0 {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto j
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a8 = m.G1
	a9 = Fn4803(m, l3, Y, b+56, b+72, l2, x, a8+83556)
	a = m.M
	if a9 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto J
	}
	goto j
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto P
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn4680(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	h = al
	goto r
G:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if am != 0 {
		goto Q
	}
	ap = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto e
Q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
R:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if d == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if c == 0 {
		n = O
		s = d
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G23
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G23
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G12
	if base.F64_ne(cb, ca) != 0 {
		goto b
	}
	e = bv
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
	e = l
	goto a
n:
	b5 = m.G11
	l = b5
	goto m
o:
	b4 = m.G12
	if W == 0 {
		l = b4
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	n = c
	s = d
	goto s
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = b2 - b3
	goto o
W:
	bJ = m.G25
	if p != bJ {
		goto X
	}
	bK = m.G12
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G25
	if bL != bM {
		goto c
	}
	bN = m.G11
	bO = m.G12
	bP = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bP != 0 {
		goto Y
	}
	aJ = bN
Z:
	e = aJ
	goto a
b:
	bI = m.G11
	e = bI
	goto a
T:
	bz = m.G24
	if p != bz {
		goto W
	}
	bA = m.G12
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G24
	if aB != bB {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bC = m.G12
	if q == 0 {
		l = bC
		goto m
	}
	if q == 1 {
		goto V
	}
	aG = q<<2 + 8
	R = d + aG
	S = q
	T = c + aG
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bD - bE
	if uint32(S) < 2 {
		W = U
		goto o
	}
	aH = -4
	if U == 0 {
		R = R + aH
		S = S + -1
		T = T + aH
		goto ad
	}
	W = U
	goto o
U:
	bw = m.G24
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G12
	if base.F64_ne(v, base.F64_convert_i32_s(bx*(1-P&3))) != 0 {
		goto b
	}
	e = by
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aA = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(aA) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if aA == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bF = m.G23
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G12
	if base.F64_ne(w, base.F64_convert_i32_s(bG*(1-V&3))) != 0 {
		goto b
	}
	e = bH
	goto a
ab:
	aC = 3
	aD = z & aC
	if aD != Q&aC {
		goto n
	}
	aE = 3
	aF = int32(uint32(z) >> (uint(aE) % 32))
	if base.B2i32(aF-int32(uint32(Q)>>(uint(aE)%32)) != 0)&base.B2i32(aD != 1) != 0 {
		goto n
	}
	q = aF
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aI = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aI) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aI == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bQ = m.G39
	if p != bQ {
		goto ai
	}
	bR = m.G12
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G39
	if aK != bS {
		goto aj
	}
	bT = Fn4836(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G40
	if p != bW {
		goto c
	}
	bX = m.G12
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G40
	if aL != bY {
		goto ak
	}
	bZ = Fn4838(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G40
	if aK != bU {
		goto c
	}
	bV = Fn4837(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G39
	if aL != b0 {
		goto c
	}
	b1 = Fn4839(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a5, b, a6, d, c, a7, a8, ab, h, i, ac, ad, j, k, ae int32
	var a9, af, ag, ah, ba, bb, l, ai, n, aj, bc, ak, al, bd, be, bf int32
	var o, am, bg, p, an, bh, q, ao, bi, r, ap, bj, s, aq, bk, t int32
	var ar, bl, u, as, bm, v, at, bn, w, au, bo, x, av, bp, y, aw int32
	var bq, z, ax, br, A, ay, bs, B, az, bt, C, aA, bu, D, aB, bv int32
	var E, aC, bw, F, aD, bx, G, aE, by, H, aF, bz, I, aG, bA, J int32
	var aH, bB, K, aI, bC, L, aJ, bD, N, aK, bE, O, aL, bF, P, aM int32
	var bG, Q, aN, bH, R, aO, bI, S, aP, bJ, T, aQ, bK, U, aR, bL int32
	var V, aS, bM, bN, aT, aU, bO, bP, bQ, bR, bS, W, bT, bU, bV, bW int32
	var aV, e, bX, bY, bZ, X, Y, f, aW, aX, aY, aZ, b0, a0, b1, Z int32
	var g, a1, a2, b2, a3, a4 int32
	_, _, _ = bS, bW, bZ
	aa = 0
	a5 = m.G0
	b = a5 - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aa, int32(140))
	a6 = m.G1
	base.MemoryCopy(m, b+64, a6+717728, int32(144))
	if l3 == aa {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&4 == 0 {
		goto h
	}
	ab = l1 + l2<<2
	h = 0
i:
	i = h << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+i)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto j
	}
	j = b + 208
	k = b + 64 | 4
	ae = ad
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a9 == ac {
		goto l
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag != 0 {
		j = j + af
		k = k + af
		ae = ag
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ah = b + 64
	ba = m.G1
	bb = Fn5205(m, ac, ah, ah, b+348, ba+56344)
	a = m.M
	switch bb + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto m
	}
f:
	ak = h + 1
	if ak != d {
		h = ak
		goto i
	}
n:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bf != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bg != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bh != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
s:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bi != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = r
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bj != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bk != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bl != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bm != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bn != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
E:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bo != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
G:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bp != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = y
I:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bq != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = z
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if br != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = A
M:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bs != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
O:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bt != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = C
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bu != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = D
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bv != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = E
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bw != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = F
W:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bx != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = G
Y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if by != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = H
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bz != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = I
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bA != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = J
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bB != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = K
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bC != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = L
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bD != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = N
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bE != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = O
am:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bF != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = P
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bG != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Q
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bH != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = R
as:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bI != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = S
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bJ != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = T
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bK != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = U
ay:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bL != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = V
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bM != 0 {
		goto aC
	}
	aT = b + 64
aD:
	aU = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aU+91793, b+48)
	a = m.M
	X = 0
g:
	Y = X
aE:
	f = *(*int32)(unsafe.Add(a, uint32(b+208+Y)))
	if f == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	aY = Y + 4
	if aY != 140 {
		Y = aY
		goto aE
	}
	aZ = m.G1
	Fn5078(m, aZ+56303, 1205, aZ+1639)
	a = m.M
	a4 = 0
aF:
	m.G0 = b + 352
	return a4
aG:
	b0 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= a0 {
		goto aH
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a0 + 1
aH:
	Z = 0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+208+Z)))
	if g == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	b2 = m.G5
	a3 = Z + 4
	if a3 != 140 {
		Z = a3
		goto aI
	}
	a4 = b2
	goto aF
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 21106
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, e+104387, b+16)
	a = m.M
	X = aV
	goto g
a:
	X = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 56344
	bT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, W+91793, b)
	a = m.M
	goto a
h:
	al = 0
	bd = m.G1
	be = Fn5207(m, l3, b+64, b+208, al, d, bd+56344, 1)
	a = m.M
	if be < al {
		goto a
	}
	goto n
m:
	n = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+bc<<2))) = n
	goto f
l:
	l = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto f
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bN != 0 {
		goto aG
	}
	aT = b + 64 | 4
	goto aD
}
func Fn5264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a6, b, a7, d, c, a8, a9, ac, h, i, ad, ae, j, k, af int32
	var ba, ag, ah, ai, bb, bc, l, aj, n, ak, bd, al, am, be, bf, bg int32
	var o, an, bh, p, ao, bi, q, ap, bj, r, aq, bk, s, ar, bl, t int32
	var as, bm, u, at, bn, v, au, bo, w, av, bp, x, aw, bq, y, ax int32
	var br, z, ay, bs, A, az, bt, B, aA, bu, C, aB, bv, D, aC, bw int32
	var E, aD, bx, F, aE, by, G, aF, bz, H, aG, bA, I, aH, bB, J int32
	var aI, bC, K, aJ, bD, L, aK, bE, N, aL, bF, O, aM, bG, P, aN int32
	var bH, Q, aO, bI, R, aP, bJ, S, aQ, bK, T, aR, bL, U, aS, bM int32
	var V, aT, bN, W, aU, bO, aV, bP, bQ, bR, bS, bT, X, bU, bV, bW int32
	var bX, aW, e, bY, bZ, b0, Y, Z, f, aX, aY, aZ, a0, b1, a1, b2 int32
	var aa, g, a2, a3, b3, a4, a5 int32
	_, _, _ = bT, bX, b0
	ab = 0
	a6 = m.G0
	b = a6 - 352
	m.G0 = b
	base.MemoryFill(m, b+208, ab, int32(140))
	a7 = m.G1
	base.MemoryCopy(m, b+64, a7+717872, int32(144))
	if l3 == ab {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto h
	}
	ac = l1 + l2<<2
	h = 0
i:
	i = h << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l3+16+i)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto j
	}
	j = b + 208
	k = b + 64 | 4
	af = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if ba == ad {
		goto l
	}
	ag = 4
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != 0 {
		j = j + ag
		k = k + ag
		af = ah
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ai = b + 64
	bb = m.G1
	bc = Fn5205(m, ad, ai, ai, b+348, bb+56344)
	a = m.M
	switch bc + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto m
	}
f:
	al = h + 1
	if al != d {
		h = al
		goto i
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bg != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
o:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bh != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bi != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bj != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bk != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s
w:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bl != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t
y:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bm != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bn != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
C:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bo != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w
E:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bp != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x
G:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bq != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
I:
	br = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if br != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
K:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bs != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bt != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bu != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bv != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bw != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = E
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bx != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = F
W:
	by = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if by != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bz != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bB != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bC != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bD != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = L
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bE != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = N
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bF != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = O
am:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bG != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = P
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bH != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Q
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bI != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = R
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bJ != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
au:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bK != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = T
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bL != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = U
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bM != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = V
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bN != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = W
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bO != 0 {
		goto aE
	}
	aV = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aV+91793, b+48)
	a = m.M
	Y = 0
g:
	Z = Y
aF:
	f = *(*int32)(unsafe.Add(a, uint32(b+208+Z)))
	if f == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	aZ = Z + 4
	if aZ != 140 {
		Z = aZ
		goto aF
	}
	a0 = m.G1
	Fn5078(m, a0+56303, 1245, a0+1639)
	a = m.M
	a5 = 0
aG:
	m.G0 = b + 352
	return a5
aE:
	b1 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < a1 {
		goto aH
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = a1 + 1
aH:
	aa = 0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+208+aa)))
	if g == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	b3 = m.G5
	a4 = aa + 4
	if a4 != 140 {
		aa = a4
		goto aI
	}
	a5 = b3
	goto aG
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 21106
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, e+104387, b+16)
	a = m.M
	Y = aW
	goto g
a:
	Y = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 56344
	bU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, X+91793, b)
	a = m.M
	goto a
h:
	am = 0
	be = m.G1
	bf = Fn5207(m, l3, b+64, b+208, am, d, be+56344, 1)
	a = m.M
	if bf < am {
		goto a
	}
	goto n
m:
	n = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+bd<<2))) = n
	goto f
l:
	l = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto f
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, aa, bc, y, ab, J, ac, K, ad, bd, be, L, ae, N, af int32
	var z, bf, bg, bh, bi, bj, ag, O, P, ah, bk, ai, aj, Q, i, j int32
	var bl, bm, bn, bo, ak, bp, al, k, f, bq, am, br, bs, g, R, an int32
	var bt, ao, bu, ap, bv, bw, l, aq, ar, as, at, bx, A, au, by, av int32
	var bz, aw, bA, bB, d, B, bC, ax, bD, ay, bE, bF, c, s, bG, az int32
	var bH, bI, bJ, S, bK, bL, bM, aA, bN, bO, bP, aB, bQ, t, T, bR int32
	var aC, U, aD, aE, aF, aG, u, aH, V, W, X, bS, bT, Y, aI, bU int32
	var Z, bV, bW, bX, aJ, bY, bZ, b0, b1, b2, aK, b3, b4, b5, aL, b6 int32
	var aM, b7, b8, b9, ca, cb, aN, cc, cd, ce, cf, cg, ch, aO, aP, ci int32
	var v, aQ, aR, cj, ck, n, aS, e, aT, aU, aV, aW, aX, aY, aZ, C int32
	var D, E, a0, a1, o, p, a2, a3, h, F, a4, a5, w, G, cl, cm int32
	var cn, H, a6, a7, I, a8, a9, ba, x int32
	var co int64
	var cp, cq, q, r float64
	_, _ = bh, cn
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	co = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 72319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+104387, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ba = m.G1
	Fn5905(m, ba+72268, 277, ba+1278)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 72319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+104387, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[72])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto E
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = br
F:
	R = 0
	an = 278
	if g == R {
		aX = an
		goto r
	}
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[72])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ap == 0 {
		goto G
	}
	bv = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bv
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn5883(m, D)
	a = m.M
	Fn5883(m, C)
	a = m.M
	a0 = m.G1
	Fn5905(m, a0+72268, E, a0+1278)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 == 0 {
		h = R
		goto l
	}
	o = R
	p = a1
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		h = o
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = h
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		w = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bi = m.G1
	bj = Fn5962(m, l3, ab, b+56, b+72, l2, y, bi+72319)
	a = m.M
	if bj < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bd = m.G1
	be = Fn5962(m, l3, ab, b+56, b+72, l2, y, bd+72319)
	a = m.M
	if be < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	bs = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = bs
	goto F
t:
	C = aY
	D = 0
	E = aZ
	goto k
r:
	aY = 0
	aZ = aX
	goto t
G:
	bw = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bw
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bx = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	by = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aw == 0 {
		goto S
	}
	bA = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bA
T:
	B = 280
	if d == 0 {
		aX = B
		goto r
	}
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[74])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto U
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bE
V:
	if c == 0 {
		aY = d
		aZ = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G23
	if s != bG {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G23
	if az != bH {
		goto X
	}
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bI = m.G12
	if base.F64_lt(cq, cp) == 0 {
		goto b
	}
	e = bI
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bB = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bB
	goto T
U:
	bF = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bF
	goto V
n:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
	e = n
	goto a
i:
	ck = m.G11
	n = ck
	goto n
y:
	cj = m.G12
	if aR < 0 {
		n = cj
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aQ = v
Z:
	aR = aQ
	goto y
b:
	ci = m.G11
	e = ci
	goto a
c:
	aO = 0
	aP = m.Env.PyObject_RichCompare(m, d, c, aO)
	a = m.M
	if aP == aO {
		C = d
		D = c
		E = B
		goto k
	}
	e = aP
	goto a
W:
	bP = m.G24
	if s != bP {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G24
	if aB != bQ {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bS - bT
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bJ = m.G24
	if az != bJ {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.G12
	if base.F64_lt(q, base.F64_convert_i32_s(bK*(1-S&3))) == 0 {
		goto b
	}
	e = bL
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bM = m.G12
	if base.F64_lt(q, float64(0)) == 0 {
		goto b
	}
	e = bM
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	if 1 < uint32(aA) {
		goto b
	}
	bN = m.G12
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ai:
	bO = m.G12
	if aA == 0 {
		e = bO
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cg - ch
	goto o
aa:
	b0 = m.G25
	if s != b0 {
		goto aj
	}
	if d == c {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G25
	if b1 != b2 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b4 = m.G11
	b5 = m.G12
	if aK < 0 {
		goto al
	}
	aL = b4
am:
	e = aL
	goto a
ab:
	bU = m.G23
	if aB != bU {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = m.G12
	if base.F64_gt(r, base.F64_convert_i32_s(bV*(1-Z&3))) != 0 {
		e = bW
		goto a
	}
	goto b
ac:
	bR = m.G12
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		n = bR
		goto n
	}
	if uint32(U) < uint32(aD) {
		goto i
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aR = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bX = m.G12
	if base.F64_gt(r, float64(0)) == 0 {
		goto b
	}
	e = bX
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	bY = m.G12
	if 1 < uint32(aJ) {
		e = bY
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ap:
	if aJ == 0 {
		goto b
	}
	bZ = m.G12
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bZ
	goto a
aj:
	b6 = m.G39
	if s != b6 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G39
	if aM != b7 {
		goto ar
	}
	b8 = Fn6002(m, d, c)
	a = m.M
	e = b8
	goto a
al:
	aL = b5
	goto am
aq:
	cb = m.G40
	if s != cb {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G40
	if aN != cc {
		goto as
	}
	cd = Fn6004(m, d, c)
	a = m.M
	e = cd
	goto a
ar:
	b9 = m.G40
	if aM != b9 {
		goto c
	}
	ca = Fn6003(m, d, c)
	a = m.M
	e = ca
	goto a
as:
	ce = m.G39
	if aN != ce {
		goto c
	}
	cf = Fn6005(m, d, c)
	a = m.M
	e = cf
	goto a
Y:
	aQ = 0 - v
	goto Z
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, i, j int32
	var bk, bl, bm, bn, ak, bo, al, k, f, bp, am, bq, br, g, R, an int32
	var bs, ao, bt, ap, bu, bv, l, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, aB, bP, t, T, aC int32
	var U, aD, bQ, aE, aF, aG, u, aH, V, W, X, bR, bS, Y, aI, bT int32
	var Z, bU, bV, bW, aJ, bX, bY, bZ, b0, b1, aK, b2, b3, b4, aL, b5 int32
	var aM, b6, b7, b8, b9, ca, aN, cb, cc, cd, ce, cf, cg, ch, aO, v int32
	var aP, aQ, ci, cj, n, aR, e, aS, aT, aU, aV, aW, aX, aY, C, D int32
	var E, aZ, a0, o, p, a1, a2, h, F, a3, a4, w, G, ck, cl, cm int32
	var H, a5, a6, I, a7, a8, a9, x int32
	var cn int64
	var co, cp, q, r float64
	_, _ = bg, cm
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	cn = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn5905(m, a9+77028, 282, a9+1278)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 77079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, G+104387, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = bq
F:
	R = 0
	an = 283
	if g == R {
		aW = an
		goto r
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bu
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn5883(m, D)
	a = m.M
	Fn5883(m, C)
	a = m.M
	aZ = m.G1
	Fn5905(m, aZ+77028, E, aZ+1278)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		h = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		h = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = h
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		w = i
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bl != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bh = m.G1
	bi = Fn5962(m, l3, ab, b+56, b+72, l2, y, bh+77079)
	a = m.M
	if bi < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn5962(m, l3, ab, b+56, b+72, l2, y, bc+77079)
	a = m.M
	if bd < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bn == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = br
	goto F
t:
	C = aX
	D = 0
	E = aY
	goto k
r:
	aX = 0
	aY = aW
	goto t
G:
	bv = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[73])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[74])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 285
	if d == 0 {
		aW = B
		goto r
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G23
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G23
	if az != bG {
		goto X
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G12
	if base.F64_gt(cp, co) == 0 {
		goto b
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bE
	goto V
n:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	e = n
	goto a
i:
	cj = m.G11
	n = cj
	goto n
y:
	ci = m.G12
	if 0 < aQ {
		n = ci
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
c:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
b:
	ch = m.G11
	e = ch
	goto a
W:
	bO = m.G24
	if s != bO {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G24
	if aB != bP {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bR - bS
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bI = m.G24
	if az != bI {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G12
	if base.F64_gt(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto b
	}
	e = bK
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bL = m.G12
	if base.F64_gt(q, float64(0)) == 0 {
		goto b
	}
	e = bL
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	bM = m.G12
	if 1 < uint32(aA) {
		e = bM
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ai:
	if aA == 0 {
		goto b
	}
	bN = m.G12
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cf - cg
	goto o
aa:
	bZ = m.G25
	if s != bZ {
		goto aj
	}
	if d == c {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G25
	if b0 != b1 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b3 = m.G11
	b4 = m.G12
	if 0 < aK {
		goto al
	}
	aL = b3
am:
	e = aL
	goto a
ab:
	bT = m.G23
	if aB != bT {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = m.G12
	if base.F64_lt(r, base.F64_convert_i32_s(bU*(1-Z&3))) == 0 {
		goto b
	}
	e = bV
	goto a
ac:
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		goto i
	}
	bQ = m.G12
	if uint32(U) < uint32(aD) {
		n = bQ
		goto n
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bW = m.G12
	if base.F64_lt(r, float64(0)) == 0 {
		goto b
	}
	e = bW
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	if 1 < uint32(aJ) {
		goto b
	}
	bX = m.G12
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bX
		goto a
	}
	goto c
ap:
	bY = m.G12
	if aJ == 0 {
		e = bY
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aj:
	b5 = m.G39
	if s != b5 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G39
	if aM != b6 {
		goto ar
	}
	b7 = Fn6007(m, d, c)
	a = m.M
	e = b7
	goto a
al:
	aL = b4
	goto am
aq:
	ca = m.G40
	if s != ca {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G40
	if aN != cb {
		goto as
	}
	cc = Fn6009(m, d, c)
	a = m.M
	e = cc
	goto a
ar:
	b8 = m.G40
	if aM != b8 {
		goto c
	}
	b9 = Fn6008(m, d, c)
	a = m.M
	e = b9
	goto a
as:
	cd = m.G39
	if aN != cd {
		goto c
	}
	ce = Fn6010(m, d, c)
	a = m.M
	e = ce
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, j, k int32
	var bk, bl, bm, bn, ak, bo, al, l, f, bp, am, bq, br, h, R, an int32
	var bs, ao, bt, ap, bu, bv, n, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, bP, aB, bQ, t, T int32
	var aC, U, aD, bR, aE, aF, aG, u, bS, aH, V, W, X, bT, bU, Y int32
	var aI, bV, Z, bW, bX, bY, aJ, bZ, b0, b1, b2, b3, b4, b5, aK, b6 int32
	var b7, b8, aL, b9, ca, aM, cb, cc, cd, ce, cf, cg, aN, ch, ci, cj int32
	var ck, cl, cm, aO, v, cn, aP, aQ, co, cp, g, aR, e, aS, aT, aU int32
	var aV, aW, aX, aY, C, D, E, aZ, a0, o, p, a1, a2, i, F, a3 int32
	var a4, w, G, cq, cr, cs, H, a5, a6, I, a7, a8, a9, x int32
	var ct int64
	var cu, cv, q, r float64
	_, _ = bg, cs
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn5905(m, a9+87743, 292, a9+1278)
	a = m.M
	x = 0
h:
	m.G0 = b + 80
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 87794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, G+104387, b+32)
	a = m.M
	goto f
C:
	w = j + 2
	goto d
D:
	w = j + 3
	goto d
i:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	h = bq
F:
	R = 0
	an = 293
	if h == R {
		aW = an
		goto q
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	n = bu
H:
	if n != 0 {
		goto I
	}
	C = 0
	D = h
	E = an
k:
	Fn5883(m, D)
	a = m.M
	Fn5883(m, C)
	a = m.M
	aZ = m.G1
	Fn5905(m, aZ+87743, E, aZ+1278)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		i = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		i = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		i = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = i
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = i
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = i
	goto h
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = Q
	k = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if bk == 0 {
		w = j
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bl != 0 {
		goto M
	}
	w = j + 1
	goto d
z:
	bh = m.G1
	bi = Fn5962(m, l3, ab, b+56, b+72, l2, y, bh+87794)
	a = m.M
	if bi < 0 {
		goto f
	}
	goto r
o:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn5962(m, l3, ab, b+56, b+72, l2, y, bc+87794)
	a = m.M
	if bd < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto r
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto p
M:
	bm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bn == 0 {
		goto D
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto L
	}
	goto i
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	h = br
	goto F
s:
	C = aX
	D = 0
	E = aY
	goto k
q:
	aX = 0
	aY = aW
	goto s
G:
	bv = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	n = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == n {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[73])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[74])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 295
	if d == 0 {
		aW = B
		goto q
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G23
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G23
	if az != bG {
		goto X
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G12
	if base.F64_ge(cv, cu) == 0 {
		goto c
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, l, ax)
	a = m.M
	c = bE
	goto V
e:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
	e = g
	goto a
x:
	cp = m.G11
	g = cp
	goto e
y:
	co = m.G12
	if -1 < aQ {
		g = co
		goto e
	}
	goto x
n:
	cn = m.G12
	if v == 0 {
		g = cn
		goto e
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
b:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cl - cm
	goto n
ab:
	b2 = m.G25
	if s != b2 {
		goto ac
	}
	b3 = m.G12
	if d == c {
		e = b3
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G25
	if b4 != b5 {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ad
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ad:
	b7 = m.G11
	b8 = m.G12
	if -1 < aK {
		goto ae
	}
	aL = b7
af:
	e = aL
	goto a
c:
	b1 = m.G11
	e = b1
	goto a
W:
	bO = m.G24
	if s != bO {
		goto ab
	}
	bP = m.G12
	if d == c {
		e = bP
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G24
	if aB != bQ {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ah
	}
	u = int32(uint32(t) >> 3)
ai:
	bS = m.G12
	if u == 0 {
		g = bS
		goto e
	}
	if u == 1 {
		goto aa
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bT - bU
	if uint32(V) < 2 {
		v = Y
		goto n
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto aj
	}
	v = Y
	goto n
X:
	bI = m.G24
	if az != bI {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ak
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G12
	if base.F64_ge(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto c
	}
	e = bK
	goto a
ak:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto al
	}
	bL = m.G12
	if base.F64_ge(q, float64(0)) == 0 {
		goto c
	}
	e = bL
	goto a
al:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto am
	}
	bM = m.G12
	if 1 < uint32(aA) {
		e = bM
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
am:
	if aA == 0 {
		goto c
	}
	bN = m.G12
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bN
	goto a
ag:
	bV = m.G23
	if aB != bV {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = m.G12
	if base.F64_le(r, base.F64_convert_i32_s(bW*(1-Z&3))) == 0 {
		goto c
	}
	e = bX
	goto a
ah:
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		goto x
	}
	bR = m.G12
	if uint32(U) < uint32(aD) {
		g = bR
		goto e
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ai
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bY = m.G12
	if base.F64_le(r, float64(0)) == 0 {
		goto c
	}
	e = bY
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	if 1 < uint32(aJ) {
		goto c
	}
	bZ = m.G12
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bZ
		goto a
	}
	goto b
ap:
	b0 = m.G12
	if aJ == 0 {
		e = b0
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ac:
	b9 = m.G39
	if s != b9 {
		goto aq
	}
	ca = m.G12
	if d == c {
		e = ca
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G39
	if aM != cb {
		goto ar
	}
	cc = Fn6017(m, d, c)
	a = m.M
	e = cc
	goto a
ae:
	aL = b8
	goto af
aq:
	cf = m.G40
	if s != cf {
		goto b
	}
	cg = m.G12
	if d == c {
		e = cg
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G40
	if aN != ch {
		goto as
	}
	ci = Fn6019(m, d, c)
	a = m.M
	e = ci
	goto a
ar:
	cd = m.G40
	if aM != cd {
		goto b
	}
	ce = Fn6018(m, d, c)
	a = m.M
	e = ce
	goto a
as:
	cj = m.G39
	if aN != cj {
		goto b
	}
	ck = Fn6020(m, d, c)
	a = m.M
	e = ck
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, Y, br, w, Z, H, aa, I, ab, bs, bt, J, ac, K, ad int32
	var x, bu, bv, bw, bx, by, ae, L, N, af, bz, ag, ah, O, k, l int32
	var bA, bB, bC, bD, ai, P, c, aj, g, ak, bE, bF, bG, al, f, am int32
	var an, ao, ap, aq, ar, bH, Q, bI, q, as, at, bJ, bK, bL, au, h int32
	var av, aw, ax, bM, bN, ay, az, aA, bO, R, y, aB, i, aC, bP, bQ int32
	var S, T, aD, aE, aF, aG, aH, aI, n, r, o, aJ, aK, aL, aM, d int32
	var aN, bR, bS, bT, aO, aP, aQ, bU, bV, aR, e, aS, aT, bW, aU, bX int32
	var aV, bY, bZ, aW, aX, aY, b0, b1, b2, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, U, p, a7, a8, a9, ba, z, bb, bc, bd, be, s, t, bf, A int32
	var V, b3, W, B, X, bg, j, C, bh, bi, D, bj, bk, u, E, b4 int32
	var b5, b6, F, bl, bm, G, bn, bo, bp, v int32
	var b7 int64
	_, _, _, _, _ = bw, bG, bT, b2, b6
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	Y = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 40940
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+104387, b+48)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bp = m.G1
	Fn5905(m, bp+40884, 358, bp+1278)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 40940
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 21106
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+104387, b+80)
	a = m.M
	goto b
F:
	u = k + 2
	goto a
G:
	u = k + 3
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if g != 0 {
		goto I
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 53745
	bE = m.G14
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+50000, b)
	a = m.M
	s = c
	t = 359
f:
	bf = m.G1
	Fn5905(m, bf+40884, t, bf+1278)
	a = m.M
	A = s
	V = 0
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = A
	B = V
	X = b3
J:
	if 1073741823 < X {
		j = B
		goto i
	}
	bg = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	if bg != 0 {
		j = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		v = j
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		v = j
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		v = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = j
	goto d
p:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 120 + l2<<2
	af = ae
L:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if bz == 0 {
		u = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto L
	}
	O = ag
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = O
	l = b + 120 + O<<2
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA == 0 {
		u = k
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bB != 0 {
		goto N
	}
	u = k + 1
	goto a
C:
	bx = m.G1
	by = Fn5962(m, l3, Z, b+104, b+120, l2, w, bx+40940)
	a = m.M
	if by < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	bs = m.G1
	bt = Fn5962(m, l3, Z, b+104, b+120, l2, w, bs+40940)
	a = m.M
	if bt < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto n
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bC == 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bD == 0 {
		goto G
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto M
	}
	goto e
I:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto T
	}
	z = g
	bb = 359
U:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	be = m.G1
	Fn5905(m, be+40884, bb, be+1278)
	a = m.M
	A = c
	V = 0
	goto o
T:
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
	if am == 0 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto W
	}
	j = c
	goto i
V:
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		h = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	h = q
s:
	av = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if av != -1 {
		goto Y
	}
	z = h
	bb = 361
	goto U
W:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	W = c
	B = c
	X = aq
	goto J
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, at, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	s = c
	t = 361
	goto f
t:
	au = Fn5908(m, Q)
	a = m.M
	if au != 0 {
		h = au
		goto s
	}
	s = c
	t = 361
	goto f
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Y:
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
	if av != 0 {
		goto aa
	}
	i = c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G22
	if bP == bQ {
		goto ac
	}
	aH = -2147483647
	aI = b + 108
	n = 0
	r = f
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = Fn5898(m, r, aI, aH)
	a = m.M
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if o != 0 {
		goto ae
	}
	s = i
	t = 363
	goto f
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G25
	if bM != bN {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto ag
	}
	i = c
	goto g
w:
	if 1073741823 < R {
		i = y
		goto g
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = y
	goto g
af:
	aA = m.Env.PyObject_Str(m, c)
	a = m.M
	if aA != 0 {
		goto ah
	}
	s = c
	t = 362
	goto f
ag:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	R = az
	y = c
	goto w
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bO
	y = aA
	goto w
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = 2
	aI = b + 104
	n = T
	r = S
	goto ad
ae:
	d = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if d != 0 {
		goto ak
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 53745
	bR = m.G14
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+50000, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 364
	a4 = a2
am:
	a5 = m.G1
	Fn5905(m, a5+40884, a3, a5+1278)
	a = m.M
	a6 = a4
an:
	U = 0
	p = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	A = i
	V = U
	goto o
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		aQ = d
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aP == 0 {
		goto ap
	}
	aQ = aP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aR = 0
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+104, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		a2 = aR
		goto al
	}
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aV == 0 {
		goto aq
	}
	bY = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, e, aU, o)
	a = m.M
	aW = bY
ar:
	if 0 <= aW {
		goto as
	}
	a3 = 365
	a4 = e
	goto am
ap:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 53745
	b0 = m.G14
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+50000, b+32)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	a1 = m.G1
	Fn5905(m, a1+40884, 364, a1+1278)
	a = m.M
	a6 = 0
	goto an
aq:
	bZ = m.Env.PyObject_SetAttr(m, e, aU, o)
	a = m.M
	aW = bZ
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aX <= 1073741823) {
		U = e
		p = e
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
	U = e
	p = e
	goto y
}
func Fn6045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, h, bp, y, z, J, bq, br, K, bs, L, bt, N, O, P int32
	var bu, Q, bv, R, S, T, bw, U, bx, V, W, X, by, Y, bz, Z int32
	var aa, ab, bA, ac, bB, ad, ae, af, bC, ag, bD, ah, ai, aj, bE, ak int32
	var bF, al, am, an, bG, ao, bH, ap, aq, bI, ar, as, bJ, bK, bL, bM int32
	var bN, A, bO, bP, bQ, bR, t, bS, bT, bU, c, at, au, bV, B, bW int32
	var o, av, aw, bX, bY, bZ, ax, d, b0, ay, b1, az, b2, b3, e, aA int32
	var aB, aC, b4, b5, C, D, aD, aE, aF, aG, f, i, aH, aI, b6, g int32
	var aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b7, b8, E, F, aT int32
	var aU, aV, aW, aX, aY, q, j, aZ, a0, a1, a2, a3, a4, a5, u, b9 int32
	var ca, cb, G, k, l, n, a6, a7, a8, a9, ba, bb, v, bc, bd, r int32
	var be, bf, H, w, bg, bh, bi, I, x, bj, bk, bl, bm, bn int32
	var s, cc, cd, ce, cf, cg int64
	_, _, _, _ = bN, bR, bU, cb
	bo = m.G0
	b = bo - 192
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	h = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 104795
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, t+104387, b+16)
	a = m.M
a:
	I = 0
y:
	x = *(*int32)(unsafe.Add(a, uint32(b+144+I)))
	if x == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	bl = I + 4
	if bl != 40 {
		I = bl
		goto y
	}
	bm = m.G1
	Fn5905(m, bm+55552, 515, bm+1278)
	a = m.M
	bn = 0
z:
	m.G0 = b + 192
	return bn
l:
	H = 0
A:
	w = *(*int32)(unsafe.Add(a, uint32(b+144+H)))
	if w == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	bi = H + 4
	if bi != 40 {
		H = bi
		goto A
	}
	bn = bf
	goto z
b:
	be = m.G1
	Fn5905(m, be+55552, r, be+1278)
	a = m.M
	bf = 0
	goto l
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	v = 549
	if l == 0 {
		r = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		r = v
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = v
	goto b
n:
	G = 0
	k = G
	l = G
	n = G
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 104795
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, u+104387, b+48)
	a = m.M
	goto a
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
D:
	au = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77])))
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[87])))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bV, B, bW)
	a = m.M
	if o == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	d = o
o:
	b0 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[88])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if az == 0 {
		goto F
	}
	b2 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	e = b2
G:
	if e != 0 {
		goto H
	}
	aA = 0
	k = aA
	l = aA
	n = d
	goto e
j:
	if l2 != 1 {
		goto x
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 55621
	bO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, A+91793, b)
	a = m.M
	goto a
k:
	bq = m.G1
	br = Fn5962(m, l3, l1+l2<<2, b+96, b+144, l2, y, bq+55621)
	a = m.M
	if br < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if K != 0 {
		O = K
		goto I
	}
	bs = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < L {
		goto J
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = L + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = N
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P != 0 {
		S = P
		goto K
	}
	bu = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Q {
		goto L
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q + 1
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	S = R
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		W = T
		goto M
	}
	bw = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < U {
		goto N
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
N:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	W = V
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X != 0 {
		aa = X
		goto O
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = Z
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab != 0 {
		ae = ab
		goto Q
	}
	bA = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ac {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = ad
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if af != 0 {
		ai = af
		goto S
	}
	bC = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ag {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		am = aj
		goto U
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto V
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	am = al
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		aq = an
		goto W
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto X
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ap
	aq = ap
W:
	if l2 != 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto B
	}
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar != 0 {
		goto C
	}
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, as+91793, b+80)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	goto k
E:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto aa
	}
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ax = Fn5908(m, B)
	a = m.M
	if ax == 0 {
		goto n
	}
	d = ax
	goto o
F:
	b3 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	e = b3
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G22
	if b4 == b5 {
		goto ab
	}
	f = 0
	i = e
	aH = b + 96 | 4
	aI = -2147483648
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	b6 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	if g == 0 {
		aR = f
		aS = i
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ae:
	p = m.Env.PyObject_Vectorcall(m, i, aH, aI, g)
	a = m.M
	if f == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto af
	}
	aQ = 0
	aR = aQ
	aS = aQ
ad:
	k = aR
	l = aS
	n = 0
	goto e
ab:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	f = D
	i = C
	aH = b + 96
	aI = 1
	goto ac
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G22
	if b7 == b8 {
		goto ai
	}
	aX = -2147483647
	aY = b + 100
	q = c
	j = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	aZ = Fn5898(m, q, aY, aX)
	a = m.M
	if j == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aZ != 0 {
		bf = aZ
		goto l
	}
	r = 548
	goto b
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
al:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aX = 2
	aY = b + 96
	q = E
	j = F
	goto aj
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, Y, br, w, Z, H, aa, I, ab, bs, bt, J, ac, K, ad int32
	var x, bu, bv, bw, bx, by, ae, L, N, af, bz, ag, ah, O, k, l int32
	var bA, bB, bC, bD, ai, P, c, aj, g, ak, bE, bF, bG, al, f, am int32
	var an, ao, ap, aq, ar, bH, Q, bI, q, as, at, bJ, bK, bL, au, h int32
	var av, aw, ax, bM, bN, ay, az, aA, bO, R, y, aB, i, aC, bP, bQ int32
	var S, T, aD, aE, aF, aG, aH, aI, n, r, o, aJ, aK, aL, aM, d int32
	var aN, bR, bS, bT, aO, aP, aQ, bU, bV, aR, e, aS, aT, bW, aU, bX int32
	var aV, bY, bZ, aW, aX, aY, b0, b1, b2, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, U, p, a7, a8, a9, ba, z, bb, bc, bd, be, s, t, bf, A int32
	var V, b3, W, B, X, bg, j, C, bh, bi, D, bj, bk, u, E, b4 int32
	var b5, b6, F, bl, bm, G, bn, bo, bp, v int32
	var b7 int64
	_, _, _, _, _ = bw, bG, bT, b2, b6
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	Y = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 40940
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+104387, b+48)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bp = m.G1
	Fn5905(m, bp+40810, 576, bp+1278)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 40940
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 21106
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+104387, b+80)
	a = m.M
	goto b
F:
	u = k + 2
	goto a
G:
	u = k + 3
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if g != 0 {
		goto I
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 53745
	bE = m.G14
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+50000, b)
	a = m.M
	s = c
	t = 577
f:
	bf = m.G1
	Fn5905(m, bf+40810, t, bf+1278)
	a = m.M
	A = s
	V = 0
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = A
	B = V
	X = b3
J:
	if 1073741823 < X {
		j = B
		goto i
	}
	bg = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	if bg != 0 {
		j = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		v = j
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		v = j
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		v = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = j
	goto d
p:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 120 + l2<<2
	af = ae
L:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if bz == 0 {
		u = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto L
	}
	O = ag
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = O
	l = b + 120 + O<<2
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA == 0 {
		u = k
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bB != 0 {
		goto N
	}
	u = k + 1
	goto a
C:
	bx = m.G1
	by = Fn5962(m, l3, Z, b+104, b+120, l2, w, bx+40940)
	a = m.M
	if by < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	bs = m.G1
	bt = Fn5962(m, l3, Z, b+104, b+120, l2, w, bs+40940)
	a = m.M
	if bt < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto n
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bC == 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bD == 0 {
		goto G
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto M
	}
	goto e
I:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto T
	}
	z = g
	bb = 577
U:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	be = m.G1
	Fn5905(m, be+40810, bb, be+1278)
	a = m.M
	A = c
	V = 0
	goto o
T:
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
	if am == 0 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto W
	}
	j = c
	goto i
V:
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		h = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	h = q
s:
	av = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if av != -1 {
		goto Y
	}
	z = h
	bb = 579
	goto U
W:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	W = c
	B = c
	X = aq
	goto J
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, at, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	s = c
	t = 579
	goto f
t:
	au = Fn5908(m, Q)
	a = m.M
	if au != 0 {
		h = au
		goto s
	}
	s = c
	t = 579
	goto f
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Y:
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
	if av != 0 {
		goto aa
	}
	i = c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G22
	if bP == bQ {
		goto ac
	}
	aH = -2147483647
	aI = b + 108
	n = 0
	r = f
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = Fn5898(m, r, aI, aH)
	a = m.M
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if o != 0 {
		goto ae
	}
	s = i
	t = 581
	goto f
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G25
	if bM != bN {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto ag
	}
	i = c
	goto g
w:
	if 1073741823 < R {
		i = y
		goto g
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = y
	goto g
af:
	aA = m.Env.PyObject_Str(m, c)
	a = m.M
	if aA != 0 {
		goto ah
	}
	s = c
	t = 580
	goto f
ag:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	R = az
	y = c
	goto w
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bO
	y = aA
	goto w
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = 2
	aI = b + 104
	n = T
	r = S
	goto ad
ae:
	d = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if d != 0 {
		goto ak
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 53745
	bR = m.G14
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+50000, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 582
	a4 = a2
am:
	a5 = m.G1
	Fn5905(m, a5+40810, a3, a5+1278)
	a = m.M
	a6 = a4
an:
	U = 0
	p = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	A = i
	V = U
	goto o
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		aQ = d
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aP == 0 {
		goto ap
	}
	aQ = aP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aR = 0
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+104, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		a2 = aR
		goto al
	}
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aV == 0 {
		goto aq
	}
	bY = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, e, aU, o)
	a = m.M
	aW = bY
ar:
	if 0 <= aW {
		goto as
	}
	a3 = 583
	a4 = e
	goto am
ap:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 53745
	b0 = m.G14
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+50000, b+32)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	a1 = m.G1
	Fn5905(m, a1+40810, 582, a1+1278)
	a = m.M
	a6 = 0
	goto an
aq:
	bZ = m.Env.PyObject_SetAttr(m, e, aU, o)
	a = m.M
	aW = bZ
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aX <= 1073741823) {
		U = e
		p = e
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
	U = e
	p = e
	goto y
}
func Fn6554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, V, a3, w, W, E, X, F, Y, a4, a5, G, Z, H, aa int32
	var x, a6, a7, a8, a9, ba, ab, I, J, ac, bb, ad, ae, K, j, k int32
	var bc, bd, be, bf, af, bg, ag, h, g, bh, ah, bi, bj, i, ai, aj int32
	var ak, al, am, an, ao, ap, bk, bl, d, aq, ar, as, L, bm, bn, c int32
	var at, au, o, bo, av, bp, bq, br, N, bs, bt, aw, bu, bv, ax, bw int32
	var y, O, ay, az, aA, aB, p, bx, aC, P, Q, R, by, bz, S, aD int32
	var bA, T, bB, bC, aE, bD, bE, bF, bG, bH, bI, bJ, bK, aF, bL, bM int32
	var aG, bN, bO, bP, bQ, bR, bS, aH, bT, bU, bV, bW, bX, bY, aI, U int32
	var bZ, b0, l, aJ, e, aK, aL, aM, aN, q, r, n, aO, aP, aQ, aR int32
	var aS, f, z, aT, aU, A, aV, aW, s, B, b1, b2, b3, C, aX, aY int32
	var D, aZ, a0, a1, t int32
	var b4 int64
	var b5, b6, u, v float64
	_, _ = a8, b3
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+104387, b)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	a1 = m.G1
	Fn6406(m, a1+83529, 1561, a1+1553)
	a = m.M
	t = 0
i:
	m.G0 = b + 80
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+104387, b+32)
	a = m.M
	goto g
C:
	s = j + 2
	goto e
D:
	s = j + 3
	goto e
j:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[93])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto E
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	i = bi
F:
	if i == 0 {
		goto f
	}
	ai = m.Env.PyObject_IsInstance(m, h, i)
	a = m.M
	if ai != -1 {
		goto G
	}
	r = i
	n = 0
r:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aS = m.G1
	Fn6406(m, aS+83529, 1562, aS+1553)
	a = m.M
	f = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = f
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		t = f
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		t = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = f
	goto i
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
I:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		s = I
		goto e
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto I
	}
	K = ad
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	j = K
	k = b + 72 + K<<2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		s = j
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto K
	}
	s = j + 1
	goto e
z:
	a9 = m.G1
	ba = Fn6510(m, l3, W, b+56, b+72, l2, w, a9+83556)
	a = m.M
	if ba < 0 {
		goto g
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto j
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn6510(m, l3, W, b+56, b+72, l2, w, a4+83556)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto t
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
K:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto J
	}
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	i = bj
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ai != 0 {
		goto P
	}
	al = m.G11
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
	goto d
P:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
R:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), L)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if c == 0 {
		r = d
		n = L
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G23
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G23
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G12
	if base.F64_ne(b6, b5) != 0 {
		goto b
	}
	e = bq
a:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	e = l
	goto a
n:
	b0 = m.G11
	l = b0
	goto m
o:
	bZ = m.G12
	if U == 0 {
		l = bZ
		goto m
	}
	goto n
c:
	aI = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aI != 0 {
		e = aI
		goto a
	}
	r = d
	n = c
	goto r
U:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = bX - bY
	goto o
V:
	bE = m.G25
	if o != bE {
		goto W
	}
	bF = m.G12
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G25
	if bG != bH {
		goto c
	}
	bI = m.G11
	bJ = m.G12
	bK = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bK != 0 {
		goto X
	}
	aF = bI
Y:
	e = aF
	goto a
b:
	bD = m.G11
	e = bD
	goto a
S:
	bu = m.G24
	if o != bu {
		goto V
	}
	bv = m.G12
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G24
	if ax != bw {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != O {
		goto aa
	}
	p = int32(uint32(y) >> 3)
ab:
	bx = m.G12
	if p == 0 {
		l = bx
		goto m
	}
	if p == 1 {
		goto U
	}
	aC = p<<2 + 8
	P = d + aC
	Q = p
	R = c + aC
ac:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	S = by - bz
	if uint32(Q) < 2 {
		U = S
		goto o
	}
	aD = -4
	if S == 0 {
		P = P + aD
		Q = Q + -1
		R = R + aD
		goto ac
	}
	U = S
	goto o
T:
	br = m.G24
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G12
	if base.F64_ne(u, base.F64_convert_i32_s(bs*(1-N&3))) != 0 {
		goto b
	}
	e = bt
	goto a
ad:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aw = N & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ae
	}
	if 1 < uint32(aw) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ae:
	if aw == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	bA = m.G23
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G12
	if base.F64_ne(v, base.F64_convert_i32_s(bB*(1-T&3))) != 0 {
		goto b
	}
	e = bC
	goto a
aa:
	ay = 3
	az = y & ay
	if az != O&ay {
		goto n
	}
	aA = 3
	aB = int32(uint32(y) >> (uint(aA) % 32))
	if base.B2i32(aB-int32(uint32(O)>>(uint(aA)%32)) != 0)&base.B2i32(az != 1) != 0 {
		goto n
	}
	p = aB
	goto ab
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aE = T & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aE) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if aE == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bL = m.G39
	if o != bL {
		goto ah
	}
	bM = m.G12
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G39
	if aG != bN {
		goto ai
	}
	bO = Fn6555(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G40
	if o != bR {
		goto c
	}
	bS = m.G12
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G40
	if aH != bT {
		goto aj
	}
	bU = Fn6557(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G40
	if aG != bP {
		goto c
	}
	bQ = Fn6556(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G39
	if aH != bV {
		goto c
	}
	bW = Fn6558(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, X, a7, x, Y, F, Z, G, aa, a8, a9, H, ab, I, ac int32
	var y, ba, bb, bc, bd, be, ad, J, K, ae, bf, af, ag, L, i, j int32
	var bg, bh, bi, bj, ah, ai, g, k, bk, N, bl, o, aj, ak, bm, bn int32
	var bo, al, h, am, an, ao, ap, aq, ar, as, at, bp, bq, d, au, av int32
	var aw, O, br, bs, c, ax, ay, p, bt, az, bu, bv, bw, P, bx, by int32
	var aA, bz, bA, aB, bB, z, Q, aC, aD, aE, aF, q, bC, aG, R, S int32
	var T, bD, bE, U, aH, bF, V, bG, bH, aI, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, aJ, bQ, bR, aK, bS, bT, bU, bV, bW, bX, aL, bY, bZ, b0 int32
	var b1, b2, b3, aM, W, b4, b5, l, aN, e, aO, aP, aQ, aR, r, n int32
	var s, aS, aT, aU, aV, aW, f, A, aX, aY, B, aZ, a0, t, C, b6 int32
	var b7, b8, D, a1, a2, E, a3, a4, a5, u int32
	var b9 int64
	var ca, cb, v, w float64
	_, _ = bc, b8
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto p
	}
	Y = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+104387, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	a5 = m.G1
	Fn7028(m, a5+83263, 201, a5+1830)
	a = m.M
	u = 0
i:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+104387, b+32)
	a = m.M
	goto g
D:
	t = i + 2
	goto f
E:
	t = i + 3
	goto f
j:
	ai = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, N, bl)
	a = m.M
	if o == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	h = o
r:
	am = m.Env.PyObject_IsInstance(m, g, h)
	a = m.M
	if am != -1 {
		goto G
	}
	n = 0
	s = h
s:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if n == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aW = m.G1
	Fn7028(m, aW+83263, 202, aW+1830)
	a = m.M
	f = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = f
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		u = f
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		u = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto i
u:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
I:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		t = J
		goto f
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto I
	}
	L = af
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = L
	j = b + 72 + L<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		t = i
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto K
	}
	t = i + 1
	goto f
A:
	bd = m.G1
	be = Fn7161(m, l3, Y, b+56, b+72, l2, x, bd+83556)
	a = m.M
	if be < 0 {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto j
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a8 = m.G1
	a9 = Fn7161(m, l3, Y, b+56, b+72, l2, x, a8+83556)
	a = m.M
	if a9 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto J
	}
	goto j
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto P
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn7031(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	h = al
	goto r
G:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if am != 0 {
		goto Q
	}
	ap = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto e
Q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
R:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if d == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if c == 0 {
		n = O
		s = d
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G23
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G23
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G12
	if base.F64_ne(cb, ca) != 0 {
		goto b
	}
	e = bv
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
	e = l
	goto a
n:
	b5 = m.G11
	l = b5
	goto m
o:
	b4 = m.G12
	if W == 0 {
		l = b4
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	n = c
	s = d
	goto s
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = b2 - b3
	goto o
W:
	bJ = m.G25
	if p != bJ {
		goto X
	}
	bK = m.G12
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G25
	if bL != bM {
		goto c
	}
	bN = m.G11
	bO = m.G12
	bP = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bP != 0 {
		goto Y
	}
	aJ = bN
Z:
	e = aJ
	goto a
b:
	bI = m.G11
	e = bI
	goto a
T:
	bz = m.G24
	if p != bz {
		goto W
	}
	bA = m.G12
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G24
	if aB != bB {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bC = m.G12
	if q == 0 {
		l = bC
		goto m
	}
	if q == 1 {
		goto V
	}
	aG = q<<2 + 8
	R = d + aG
	S = q
	T = c + aG
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bD - bE
	if uint32(S) < 2 {
		W = U
		goto o
	}
	aH = -4
	if U == 0 {
		R = R + aH
		S = S + -1
		T = T + aH
		goto ad
	}
	W = U
	goto o
U:
	bw = m.G24
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G12
	if base.F64_ne(v, base.F64_convert_i32_s(bx*(1-P&3))) != 0 {
		goto b
	}
	e = by
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aA = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(aA) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if aA == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bF = m.G23
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G12
	if base.F64_ne(w, base.F64_convert_i32_s(bG*(1-V&3))) != 0 {
		goto b
	}
	e = bH
	goto a
ab:
	aC = 3
	aD = z & aC
	if aD != Q&aC {
		goto n
	}
	aE = 3
	aF = int32(uint32(z) >> (uint(aE) % 32))
	if base.B2i32(aF-int32(uint32(Q)>>(uint(aE)%32)) != 0)&base.B2i32(aD != 1) != 0 {
		goto n
	}
	q = aF
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aI = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aI) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aI == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bQ = m.G39
	if p != bQ {
		goto ai
	}
	bR = m.G12
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G39
	if aK != bS {
		goto aj
	}
	bT = Fn7194(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G40
	if p != bW {
		goto c
	}
	bX = m.G12
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G40
	if aL != bY {
		goto ak
	}
	bZ = Fn7196(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G40
	if aK != bU {
		goto c
	}
	bV = Fn7195(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G39
	if aL != b0 {
		goto c
	}
	b1 = Fn7197(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, av, bM, w, aw, Y, ax, Z, ay, aa, bN, bO, ab, az, ac int32
	var aA, x, bP, bQ, bR, ad, bS, bT, aB, ae, af, aC, bU, aD, aE, ag int32
	var k, l, bV, bW, bX, bY, aF, ah, n, aG, bZ, b0, b1, o, b2, b3 int32
	var b4, b5, aH, aI, b6, aJ, aK, q, y, b7, aL, aM, aN, aO, z, b8 int32
	var aP, aQ, b9, ai, aR, aj, ca, A, e, aS, B, h, C, aT, aU, cb int32
	var D, aV, E, F, G, cc, aW, cd, aX, ce, aY, cf, ak, al, am, aZ int32
	var an, cg, a0, a1, ch, a2, d, a3, a4, ci, a5, r, H, cj, a6, a7 int32
	var a8, a9, I, ck, ba, bb, cl, ao, bc, ap, cm, J, f, aq, K, i int32
	var L, bd, be, cn, N, bf, O, P, Q, co, bg, cp, bh, cq, bi, cr int32
	var ar, as, at, bj, au, cs, bk, bl, ct, bm, g, bn, cu, cv, cw, cx int32
	var s, j, bo, bp, R, bq, br, bs, bt, bu, bv, bw, cy, cz, t, bx int32
	var by, S, bz, bA, c, bB, p, T, bC, bD, U, bE, bF, u, V, cA int32
	var cB, cC, W, bG, bH, X, bI, bJ, bK, v int32
	var cD int64
	_, _, _, _, _ = bR, b1, b9, cl, cC
	bL = m.G0
	b = bL - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	cD = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 16680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 21106
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, x+104387, b+16)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	bK = m.G1
	Fn7649(m, bK+16608, 227, bK+1729)
	a = m.M
	v = 0
e:
	m.G0 = b + 112
	return v
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 16680
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 21106
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+104387, b+48)
	a = m.M
	goto c
z:
	u = k + 2
	goto b
A:
	u = k + 3
	goto b
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if n != 0 {
		goto B
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 16597
	bZ = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aG+50000, b)
	a = m.M
	c = 229
a:
	bB = m.G1
	Fn7649(m, bB+16608, c, bB+1729)
	a = m.M
	p = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		v = p
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		v = p
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = p
	goto e
o:
	aB = (2 - l2) & 3
	if aB == 0 {
		ag = l2
		goto C
	}
	ae = l2
	af = b + 80 + l2<<2
	aC = aB
D:
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if bU == 0 {
		u = ae
		goto b
	}
	aD = ae + 1
	aE = aC + -1
	if aE != 0 {
		ae = aD
		af = af + 4
		aC = aE
		goto D
	}
	ag = aD
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ag
	l = b + 80 + ag<<2
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		u = k
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto F
	}
	u = k + 1
	goto b
w:
	ad = 0
	bS = m.G1
	bT = Fn7715(m, l3, aw, b+96, ad, b+80, l2, w, bS+16680, ad)
	a = m.M
	if bT < ad {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto f
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 0
	bN = m.G1
	bO = Fn7715(m, l3, aw, b+96, aa, b+80, l2, w, bN+16680, aa)
	a = m.M
	if bO < aa {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto m
F:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto A
	}
	aF = k + 4
	if aF != 2 {
		k = aF
		l = l + 16
		goto E
	}
	goto f
B:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b2 = m.G12
	if n == b2 {
		goto p
	}
	b3 = m.G11
	if n == b3 {
		goto p
	}
	b4 = m.G5
	if n != b4 {
		goto K
	}
p:
	b5 = m.G12
	aI = base.B2i32(n == b5)
L:
	b6 = m.G5
	if o == b6 {
		goto M
	}
	if aI == 0 {
		goto N
	}
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		p = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	p = o
	goto n
K:
	aH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto L
	}
	c = 229
	goto a
N:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = b + 111
	y = aK
O:
	b7 = m.G1
	aL = 100
	aM = base.I32_div_s(y, aL)
	aN = y - aM*aL
	aO = aN >> 31
	z = aN ^ aO - aO
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+564992+z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(q+-3))) = uint16(b8)
	aP = q + -2
	if 198 < uint32(y+99) {
		q = aP
		y = aM
		goto O
	}
	aQ = q + -3
	b9 = base.B2i32(uint32(z) < 10)
	if uint32(z) < 10 {
		goto P
	}
	ai = aQ
Q:
	aR = b + 110 - ai
	if -1 < aK {
		A = ai
		e = aR
		goto R
	}
	if uint32(z) < 10 {
		goto S
	}
	aj = q + -4
T:
	ca = 45
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ca)
	A = aj
	e = aR + 1
R:
	if e == 1 {
		goto U
	}
	aS = 0
	if aS < e {
		goto V
	}
	B = aS
W:
	h = m.Env.PyUnicode_New(m, B, int32(127))
	a = m.M
	if h != 0 {
		goto X
	}
	c = 232
	goto a
P:
	ai = aP
	goto Q
S:
	aj = aQ
	goto T
g:
	a3 = 0
	a4 = m.Env.PyObject_Size(m, o)
	a = m.M
	if a4 == -1 {
		j = a3
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	a5 = ci + a4
	r = b + 111
	H = a5
Y:
	cj = m.G1
	a6 = 100
	a7 = base.I32_div_s(H, a6)
	a8 = H - a7*a6
	a9 = a8 >> 31
	I = a8 ^ a9 - a9
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+564992+I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(r+-3))) = uint16(ck)
	ba = r + -2
	if 198 < uint32(H+99) {
		r = ba
		H = a7
		goto Y
	}
	bb = r + -3
	cl = base.B2i32(uint32(I) < 10)
	if uint32(I) < 10 {
		goto Z
	}
	ao = bb
aa:
	bc = b + 110 - ao
	if -1 < a5 {
		J = ao
		f = bc
		goto ab
	}
	if uint32(I) < 10 {
		goto ac
	}
	ap = r + -4
ad:
	cm = 45
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cm)
	J = ap
	f = bc + 1
ab:
	if f == 1 {
		goto ae
	}
	aq = 0
	if aq < f {
		goto af
	}
	K = aq
ag:
	i = m.Env.PyUnicode_New(m, K, int32(127))
	a = m.M
	if i == 0 {
		j = aq
		goto j
	}
	L = K - f
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bd&32 == 0 {
		goto ah
	}
	if bd&64 != 0 {
		goto ai
	}
	be = 28
aj:
	N = i + be
ak:
	if L < 1 {
		goto q
	}
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, N, int32(32), L)
q:
	if f < 1 {
		g = i
		goto k
	}
	bf = f & 3
	if uint32(f) < 4 {
		as = 0
		goto al
	}
	O = 0
am:
	P = N + L + O
	Q = J + O
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(co)
	bg = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bg))))
	*(*uint8)(unsafe.Add(a, uint32(P+bg))) = uint8(cp)
	bh = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bh))))
	*(*uint8)(unsafe.Add(a, uint32(P+bh))) = uint8(cq)
	bi = 3
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bi))))
	*(*uint8)(unsafe.Add(a, uint32(P+bi))) = uint8(cr)
	ar = O + 4
	if f&2147483644 != ar {
		O = ar
		goto am
	}
	if bf == 0 {
		g = i
		goto k
	}
	as = ar
al:
	at = N + (as + K - f)
	bj = bf
	au = J + as
an:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cs)
	bk = 1
	bl = bj + -1
	if bl != 0 {
		at = at + bk
		bj = bl
		au = au + bk
		goto an
	}
	g = i
k:
	bn = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = Fn7729(m, b+96, 4, cw+cx+41, 0)
	a = m.M
	if s != 0 {
		goto ao
	}
	j = g
j:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	R = 232
	if j == 0 {
		c = R
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		c = R
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = R
	goto a
U:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	a2 = m.Env.PyUnicode_FromOrdinal(m, ch)
	a = m.M
	if a2 != 0 {
		d = a2
		goto g
	}
	c = 232
	goto a
X:
	C = B - e
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT&32 == 0 {
		goto ap
	}
	if aT&64 != 0 {
		goto aq
	}
	aU = 28
ar:
	D = h + aU
as:
	if C < 1 {
		goto s
	}
	if C == 0 {
		goto s
	}
	base.MemoryFill(m, D, int32(32), C)
s:
	if e < 1 {
		d = h
		goto g
	}
	aV = e & 3
	if uint32(e) < 4 {
		al = 0
		goto at
	}
	E = 0
au:
	F = D + C + E
	G = A + E
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cc)
	aW = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G+aW))))
	*(*uint8)(unsafe.Add(a, uint32(F+aW))) = uint8(cd)
	aX = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(G+aX))))
	*(*uint8)(unsafe.Add(a, uint32(F+aX))) = uint8(ce)
	aY = 3
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G+aY))))
	*(*uint8)(unsafe.Add(a, uint32(F+aY))) = uint8(cf)
	ak = E + 4
	if e&2147483644 != ak {
		E = ak
		goto au
	}
	if aV == 0 {
		d = h
		goto g
	}
	al = ak
at:
	am = D + (al + B - e)
	aZ = aV
	an = A + al
av:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cg)
	a0 = 1
	a1 = aZ + -1
	if a1 != 0 {
		am = am + a0
		aZ = a1
		an = an + a0
		goto av
	}
	d = h
	goto g
V:
	B = e
	goto W
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	D = cb
	goto as
aq:
	aU = 20
	goto ar
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	t = Fn7646(m, cz, b+92, -2147483647, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	S = 232
	if t == 0 {
		c = S
		goto a
	}
	Fn7730(m, t, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		c = S
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = S
	goto a
Z:
	ao = ba
	goto aa
ac:
	ap = bb
	goto ad
ae:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	bm = m.Env.PyUnicode_FromOrdinal(m, ct)
	a = m.M
	if bm == 0 {
		j = a3
		goto j
	}
	g = bm
	goto k
af:
	K = f
	goto ag
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	N = cn
	goto ak
ai:
	be = 20
	goto aj
}
func Fn8848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, bs, b, d, aa, ab, P, Q, ac, bt, bu, ad, bv, ae, bw, af int32
	var R, ag, x, ah, S, bx, y, by, bz, bA, z, ai, aj, T, ak, bB int32
	var al, bC, bD, A, am, bE, U, V, an, e, bF, bG, i, bH, bI, g int32
	var s, ao, ap, bJ, aq, bK, ar, bL, B, bM, bN, bO, bP, h, bQ, as int32
	var bR, at, bS, bT, c, au, av, aw, bU, k, ax, bV, bW, j, ay, az int32
	var aA, aB, aC, W, f, aD, aE, aF, aG, bX, bY, bZ, X, b0, b1, b2 int32
	var b3, b4, b5, aH, aI, b6, b7, Y, Z, aJ, aK, aL, aM, t, p, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, u, C int32
	var D, E, a2, a3, F, G, H, a4, a5, l, n, o, a6, a7, a8, a9 int32
	var q, ba, I, bb, bc, r, J, bd, be, K, bf, bg, L, bh, bi, bj int32
	var bk, N, bl, bm, O, bn, bo, bp, bq, br, v int32
	var b8, b9 int64
	_, _ = bA, bO
	w = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == w {
		v = w
		goto b
	}
	aa = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 37293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+104387, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	br = m.G1
	Fn8637(m, br+37266, 691, br+2181)
	a = m.M
	v = w
b:
	m.G0 = b + 96
	return v
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bj {
		v = r
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		v = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = r
	goto b
t:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		r = I
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		r = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = I
	goto d
a:
	ba = m.G1
	Fn8637(m, ba+37266, q, ba+2181)
	a = m.M
	I = 0
	goto t
e:
	if l == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		q = o
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		q = o
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		q = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = o
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		l = F
		n = G
		o = H
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		l = F
		n = G
		o = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = F
	n = G
	o = H
	goto e
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if c == 0 {
		l = C
		n = D
		o = E
		goto e
	}
	F = C
	G = D
	H = E
	goto u
w:
	r = 0
	goto d
K:
	a1 = m.G1
	Fn8637(m, a1+37266, 695, a1+2181)
	a = m.M
	goto w
L:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a0 = m.G1
	Fn8637(m, a0+37266, 695, a0+2181)
	a = m.M
	goto w
y:
	if h != 0 {
		goto M
	}
	q = 697
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bP
	goto y
n:
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107])))
	i = Fn8620(m, bG, b+64, 1)
	a = m.M
	if i == 0 {
		goto K
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[106])))
	g = Fn8621(m, i, bI)
	a = m.M
	if g == 0 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bJ = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ar == 0 {
		goto N
	}
	bL = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bL
	goto y
q:
	if l2 != 1 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bB = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < al {
		goto P
	}
	bC = m.G12
	*(*int32)(unsafe.Add(a, uint32(bC))) = al + 1
P:
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	A = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bE = m.G12
	U = A
	V = bE
	goto n
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn8768(m, l3, l1+l2<<2, b+64, d, b+80, l2, P, bt+37293, 1)
	a = m.M
	if bu < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad != 0 {
		R = ad
		goto R
	}
	bv = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ae {
		goto S
	}
	bw = m.G12
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae + 1
S:
	af = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	R = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		S = ag
		goto T
	}
	x = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	S = x
T:
	if l2 != 0 {
		U = S
		V = R
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bx != 0 {
		U = S
		V = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 37293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+104387, b+32)
	a = m.M
	goto f
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	goto r
M:
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[109])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto W
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	c = bS
X:
	if c != 0 {
		goto Y
	}
	aD = h
	aE = 697
Z:
	aF = 0
	u = aD
	C = aF
	D = aF
	E = aE
	goto m
W:
	bT = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	c = bT
	goto X
aa:
	aG = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[110])))
	bZ = m.Env.PyDict_SetItem(m, f, bY, g)
	a = m.M
	if aG <= bZ {
		goto ab
	}
	u = j
	C = f
	D = aG
	E = W
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[111])))
	if k == 0 {
		aC = e
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
ae:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[112])))
	j = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), k)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if j != 0 {
		goto af
	}
	aC = 0
ad:
	F = aC
	G = 0
	H = 698
	goto u
af:
	W = 698
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aa
	}
	aD = j
	aE = W
	goto Z
ab:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+84))
	b1 = m.G38
	if X == b1 {
		goto D
	}
	if b0&536870912 != 0 {
		goto D
	}
	b2 = m.G38
	b3 = m.Env.PyType_IsSubtype(m, X, b2)
	a = m.M
	if b3 == 0 {
		goto ag
	}
D:
	b4 = Fn8837(m, f, d)
	a = m.M
	aH = b4
ah:
	aI = 0
	if aI <= aH {
		goto ai
	}
	u = j
	C = aI
	D = f
	E = W
	goto m
ag:
	b5 = Fn8838(m, f, d)
	a = m.M
	aH = b5
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G22
	if b6 == b7 {
		goto aj
	}
	t = c
	p = 0
	aN = b + 68
	aO = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aP = m.Env.PyObject_VectorcallDict(m, t, aN, aO, f)
	a = m.M
	if p == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if aP != 0 {
		I = aP
		goto t
	}
	q = 697
	goto a
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
al:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
am:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	t = Y
	p = Z
	aN = b + 64
	aO = 2
	goto ak
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, e, a8, n, o, G, p, H, q, a9, ba, I, bb, J, bc int32
	var K, r, L, bd, N, be, O, s, P, bf, Q, bg, R, t, S, bh int32
	var T, bi, U, u, V, bj, g, W, v, X, bk, Y, bl, Z, w, aa int32
	var bm, ab, bn, ac, x, ad, bo, ae, bp, af, y, ag, bq, ah, br, ai int32
	var z, bs, A, bt, B, bu, bv, bw, bx, h, by, bz, bA, aj, i, bB int32
	var bC, bD, C, ak, bE, bF, bG, bH, bI, D, j, al, am, an, ao, bJ int32
	var bK, c, ap, bL, bM, bN, aq, k, ar, bO, as, bP, at, au, bQ, av int32
	var bR, aw, bS, bT, ax, bU, ay, bV, az, bW, bX, aA, bY, aB, bZ, aC int32
	var b0, b1, aD, b2, aE, b3, aF, b4, b5, aG, b6, aH, b7, aI, b8, b9 int32
	var aJ, ca, aK, cb, aL, cc, cd, aM, ce, aN, cf, aO, cg, ch, aP, ci int32
	var aQ, cj, aR, ck, cl, aS, cm, aT, cn, aU, co, cp, aV, cq, aW, cr int32
	var aX, cs, ct, aY, aZ, a0, a1, d, a2, E, F, l, a3, a4, a5, a6 int32
	var f, cu, cv, cw, cx, cy, cz int64
	_, _, _, _ = bx, bA, bD, bI
	a7 = m.G0
	b = a7 - 208
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	e = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	cu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	if l3 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+104387, b+16)
	a = m.M
b:
	D = 0
o:
	j = *(*int32)(unsafe.Add(a, uint32(b+160+D)))
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	an = D + 4
	if an != 48 {
		D = an
		goto o
	}
	ao = m.G1
	Fn8910(m, ao+75659, 187, ao+1306)
	a = m.M
	a6 = 0
p:
	m.G0 = b + 208
	return a6
q:
	bJ = m.G25
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto r
	}
	bL = m.G25
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[121])))
	aq = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	k = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		goto i
	}
	bO = m.G25
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = as
	if as != 0 {
		goto i
	}
	bP = m.G25
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
i:
	if k != 0 {
		goto s
	}
	d = 202
a:
	a2 = m.G1
	Fn8910(m, a2+75659, d, a2+1306)
	a = m.M
	E = 0
j:
	F = 0
t:
	l = *(*int32)(unsafe.Add(a, uint32(b+160+F)))
	if l == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a5 = F + 4
	if a5 != 48 {
		F = a5
		goto t
	}
	a6 = E
	goto p
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if C != 0 {
		goto q
	}
	ak = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, ak+91793, b+48)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21106
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, i+104387, b+64)
	a = m.M
	goto b
f:
	if l2 != 2 {
		goto n
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 77019
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+91793, b)
	a = m.M
	goto b
g:
	q = 0
	a9 = m.G1
	ba = Fn9038(m, l3, l1+l2<<2, b+96, q, b+160, l2, n, a9+77019, q)
	a = m.M
	if ba < q {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I != 0 {
		r = I
		goto u
	}
	bb = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < J {
		goto v
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = J + 1
v:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	r = K
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if L != 0 {
		s = L
		goto w
	}
	bd = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < N {
		goto x
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = N + 1
x:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	s = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if P != 0 {
		t = P
		goto y
	}
	bf = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Q {
		goto z
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q + 1
z:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	t = R
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if S != 0 {
		u = S
		goto A
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto B
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
B:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	u = U
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if V != 0 {
		v = V
		goto C
	}
	bj = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[122])))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	v = g
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if X != 0 {
		w = X
		goto E
	}
	bk = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Y {
		goto F
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y + 1
F:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	w = Z
E:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aa != 0 {
		x = aa
		goto G
	}
	bm = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto H
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
H:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
	x = ac
G:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ad != 0 {
		y = ad
		goto I
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto J
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
J:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
	y = af
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ag != 0 {
		z = ag
		goto K
	}
	bq = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ah {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	z = ai
K:
	if 2 <= uint32(l2) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if bs == 0 {
		aj = l2
		goto k
	}
	A = l2 + 1
	if A == 2 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+160+A<<2)))
	if bt != 0 {
		goto e
	}
	aj = A
	goto k
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	goto h
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aw == 0 {
		goto O
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, C)
	a = m.M
	ax = bS
P:
	if 0 <= ax {
		goto Q
	}
	d = 203
	goto a
O:
	bT = m.Env.PyObject_SetAttr(m, c, av, C)
	a = m.M
	ax = bT
	goto P
Q:
	bU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[123])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if az == 0 {
		goto R
	}
	bW = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, r)
	a = m.M
	aA = bW
S:
	if 0 <= aA {
		goto T
	}
	d = 204
	goto a
R:
	bX = m.Env.PyObject_SetAttr(m, c, ay, r)
	a = m.M
	aA = bX
	goto S
T:
	bY = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[124])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aC == 0 {
		goto U
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, s)
	a = m.M
	aD = b0
V:
	if 0 <= aD {
		goto W
	}
	d = 205
	goto a
U:
	b1 = m.Env.PyObject_SetAttr(m, c, aB, s)
	a = m.M
	aD = b1
	goto V
W:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[125])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aF == 0 {
		goto X
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, t)
	a = m.M
	aG = b4
Y:
	if 0 <= aG {
		goto Z
	}
	d = 206
	goto a
X:
	b5 = m.Env.PyObject_SetAttr(m, c, aE, t)
	a = m.M
	aG = b5
	goto Y
Z:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[126])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aI == 0 {
		goto aa
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, u)
	a = m.M
	aJ = b8
ab:
	if 0 <= aJ {
		goto ac
	}
	d = 207
	goto a
aa:
	b9 = m.Env.PyObject_SetAttr(m, c, aH, u)
	a = m.M
	aJ = b9
	goto ab
ac:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[127])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aL == 0 {
		goto ad
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, v)
	a = m.M
	aM = cc
ae:
	if 0 <= aM {
		goto af
	}
	d = 208
	goto a
ad:
	cd = m.Env.PyObject_SetAttr(m, c, aK, v)
	a = m.M
	aM = cd
	goto ae
af:
	ce = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[128])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aO == 0 {
		goto ag
	}
	cg = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, w)
	a = m.M
	aP = cg
ah:
	if 0 <= aP {
		goto ai
	}
	d = 209
	goto a
ag:
	ch = m.Env.PyObject_SetAttr(m, c, aN, w)
	a = m.M
	aP = ch
	goto ah
ai:
	ci = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[129])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aR == 0 {
		goto aj
	}
	ck = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, x)
	a = m.M
	aS = ck
ak:
	if 0 <= aS {
		goto al
	}
	d = 210
	goto a
aj:
	cl = m.Env.PyObject_SetAttr(m, c, aQ, x)
	a = m.M
	aS = cl
	goto ak
al:
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[130])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aU == 0 {
		goto am
	}
	co = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, y)
	a = m.M
	aV = co
an:
	if 0 <= aV {
		goto ao
	}
	d = 211
	goto a
am:
	cp = m.Env.PyObject_SetAttr(m, c, aT, y)
	a = m.M
	aV = cp
	goto an
ao:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[131])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto ap
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, z)
	a = m.M
	aY = cs
aq:
	if 0 <= aY {
		goto ar
	}
	d = 212
	goto a
ap:
	ct = m.Env.PyObject_SetAttr(m, c, aW, z)
	a = m.M
	aY = ct
	goto aq
ar:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		E = aZ
		goto j
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	E = a1
	goto j
}
