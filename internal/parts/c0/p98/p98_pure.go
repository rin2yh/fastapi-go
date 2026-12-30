//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p97"
	"unsafe"
)

func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bh, b, U, V, c, W, bi, G, H, X, I, Y, Z, aa, bj int32
	var ab, bk, ac, J, K, ad, bl, ae, af, L, l, n, bm, bn, bo, bp int32
	var ag, N, ah, O, ai, v, bq, br, bs, bt, aj, bu, bv, bw, P, bx int32
	var q, ak, al, by, bz, bA, am, bB, Q, bC, r, an, ao, bD, bE, bF int32
	var ap, d, bG, w, aq, x, ar, f, bH, as, bI, at, bJ, bK, i, au int32
	var av, bL, y, aw, ax, g, bM, ay, bN, az, bO, bP, o, aA, aB, bQ int32
	var bR, R, S, aC, aD, aE, aF, s, p, aG, aH, bS, bT, bU, e, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, bV, bW, z, aR, aS, aT, aU, aV int32
	var A, aW, j, k, aX, aY, aZ, a0, a1, a2, a3, h, B, a4, a5, C int32
	var a6, a7, a8, a9, t, D, bX, bY, bZ, E, ba, bb, F, bc, bd, be int32
	var bf, bg, u int32
	var b0 int64
	_, _ = bs, bZ
	T = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = 2
	if U < l2 {
		goto C
	}
	V = U
D:
	c = m.Env.PyTuple_FromArray(m, l1+8, V+-2)
	a = m.M
	if c == 0 {
		u = T
		goto b
	}
	W = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	b0 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto o
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
E:
	Z = 2
	if l2 < Z {
		goto I
	}
	aa = Z
J:
	bj = m.G1
	ab = 0
	bk = Fn529(m, l3, l1+l2<<2, b+64, 0, b+56, aa, G, bj+66911, ab)
	a = m.M
	if bk < ab {
		goto o
	}
	if 1 < l2 {
		goto c
	}
	ac = (2 - l2) & 3
	if ac == 0 {
		L = l2
		goto K
	}
	J = b + 56 + l2<<2
	K = l2
	ad = ac
L:
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if bl == 0 {
		t = K
		goto d
	}
	ae = K + 1
	af = ad + -1
	if af != 0 {
		J = J + 4
		K = ae
		ad = af
		goto L
	}
	L = ae
K:
	if uint32(l2+1) < 3 {
		goto c
	}
	l = b + 56 + L<<2
	n = L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm == 0 {
		t = n
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bn != 0 {
		goto N
	}
	t = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24710
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, D+98279, b+32)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bg = m.G1
	Fn393(m, bg+66810, 158, bg+1936)
	a = m.M
	u = T
b:
	m.G0 = b + 96
	return u
C:
	V = l2
	goto D
O:
	t = n + 2
	goto d
P:
	t = n + 3
	goto d
c:
	bt = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == 0 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aj, P, bx)
	a = m.M
	if q == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG == 0 {
		goto S
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		f = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	f = w
r:
	bH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if at == 0 {
		goto T
	}
	bJ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	i = bJ
U:
	if i != 0 {
		goto V
	}
	j = f
	k = 0
h:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if j == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a3 = m.G1
	Fn393(m, a3+66810, 160, a3+1936)
	a = m.M
W:
	h = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a8 {
		u = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = h
	goto b
n:
	if l2 < 2 {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto c
I:
	aa = l2
	goto J
N:
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bo == 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bp == 0 {
		goto P
	}
	ag = n + 4
	if ag != 2 {
		l = l + 16
		n = ag
		goto M
	}
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+98279, b)
	a = m.M
	goto e
f:
	aW = m.G1
	Fn393(m, aW+66810, A, aW+1936)
	a = m.M
	goto W
Q:
	bB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aj, Q, bC)
	a = m.M
	if r == 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	h = r
	goto a
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto t
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, al, bz)
	a = m.M
	if bA != 0 {
		goto ab
	}
	A = 160
	goto f
t:
	am = Fn415(m, P)
	a = m.M
	if am != 0 {
		d = am
		goto q
	}
	A = 160
	goto f
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
aa:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ac
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ao, bE)
	a = m.M
	if bF == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ap = Fn415(m, Q)
	a = m.M
	if ap != 0 {
		h = ap
		goto a
	}
ad:
	A = 162
	goto f
S:
	x = 0
	ar = Fn536(m, c, x)
	a = m.M
	if ar == x {
		j = x
		k = x
		goto h
	}
	f = ar
	goto r
T:
	bK = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	i = bK
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL == 0 {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
	g = y
v:
	bM = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if az == 0 {
		goto af
	}
	bO = m.T0[az].(func(*base.Module, int32, int32) int32)(m, g, ay)
	a = m.M
	o = bO
ag:
	if o == 0 {
		j = g
		k = i
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G43
	if bQ == bR {
		goto ah
	}
	s = d
	p = 0
	aG = b + 64 | 4
	aH = -2147483644
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	e = Fn404(m, s, aG, aH)
	a = m.M
	if p == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if e != 0 {
		goto aj
	}
	A = 160
	goto f
ae:
	ax = Fn536(m, c, 0)
	a = m.M
	if ax != 0 {
		g = ax
		goto v
	}
	j = 0
	k = i
	goto h
af:
	bP = m.Env.PyObject_GetAttr(m, g, ay)
	a = m.M
	o = bP
	goto ag
ah:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	s = R
	p = S
	aG = b + 64
	aH = 5
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	z = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if z != 0 {
		goto an
	}
	aT = m.G1
	Fn393(m, aT+66810, 161, aT+1936)
	a = m.M
an:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		h = z
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = z
	goto a
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, be, b, O, B, C, P, D, Q, E, R, F, bf, bg, bh, bi int32
	var S, bj, bk, bl, G, bm, H, T, U, I, V, J, W, bn, X, bo int32
	var bp, k, bq, Y, Z, br, bs, bt, e, aa, i, ab, bu, K, bv, l int32
	var ac, ad, bw, bx, by, ae, c, bz, bA, r, g, af, ag, ah, ai, bB int32
	var bC, aj, bD, L, bE, ak, h, n, o, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, bF, bG, d, ay, az, aA, aB, bH, bI int32
	var j, aC, aD, aE, bJ, bK, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, t, p, aY, aZ, u, a0 int32
	var a1, v, a2, a3, w, a4, a5, a6, x, bL, bM, bN, y, a7, a8, z int32
	var a9, ba, A, bb, bc, bd, q int32
	var bO, bP int64
	_, _, _ = bq, bt, bN
	N = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54746
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	Y = k + 5792
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto K
	}
	Z = 3
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, k+98279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	bd = m.G1
	Fn393(m, bd+54727, 3072, bd+1936)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 54746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24710
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, x+98279, b+32)
	a = m.M
	goto e
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	c = l
q:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G43
	if bz != bA {
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bC = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[12])))
	if aj == 0 {
		goto R
	}
	h = aj
	n = r
	o = g
	al = b + 64
	am = 2
S:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
T:
	f = m.Env.PyObject_Vectorcall(m, n, al, am, h)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if f == 0 {
		goto d
	}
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
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if d != 0 {
		goto V
	}
	aU = f
	aV = 3080
W:
	aW = m.G1
	Fn393(m, aW+54727, aV, aW+1936)
	a = m.M
	aX = aU
X:
	t = aX
	p = 0
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = p
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		q = p
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
l:
	switch l2 + -2 {
	case 0:
		U = 1
		goto x
	case 1:
		goto Z
	default:
		goto H
	}
m:
	F = 0
	bf = m.G1
	bg = Fn529(m, l3, l1+l2<<2, b+64, F, b+80, l2, B, bf+54746, F)
	a = m.M
	if bg < F {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 0 {
		goto aa
	}
	bi = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < S {
		goto ab
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = S + 1
ab:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
aa:
	if 1 < uint32(l2) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a6 = l2
		goto p
	}
	G = l2 + 1
	if G == 2 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if bm == 0 {
		a6 = G
		goto p
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
G:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if U == 0 {
		goto a
	}
	bn = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < X {
		goto ah
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = X + 1
ah:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	goto a
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	U = 0
	goto x
I:
	Y = k + 6863
	goto J
K:
	Z = 2
	goto L
y:
	aU = e
	aV = 3078
	goto W
N:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto aj
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ad, bx)
	a = m.M
	if by == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ae = Fn415(m, K)
	a = m.M
	if ae == 0 {
		goto y
	}
	c = ae
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if j == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = f
	p = aP
	goto Y
B:
	aO = m.G1
	Fn393(m, aO+54727, aN, aO+1936)
	a = m.M
	aP = 0
	goto z
d:
	aM = m.G1
	Fn393(m, aM+54727, 3078, aM+1936)
	a = m.M
	aX = e
	goto X
C:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
R:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = r
	goto C
O:
	bD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bE = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	if ak == L {
		s = c
		goto C
	}
	h = ak
	n = c
	o = L
	al = b + 68
	am = -2147483647
	goto S
V:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
ak:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if j == 0 {
		aN = 3081
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if aF != 0 {
		aP = aF
		goto z
	}
	aN = 3082
	goto B
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, W, bm, I, J, X, K, Y, L, bn, bo, Z, bp, aa, bq int32
	var ab, N, br, x, bs, bt, bu, y, ac, ad, z, ae, O, P, af, bv int32
	var ag, bw, ah, g, d, ai, bx, aj, by, Q, bz, l, ak, i, bA, al int32
	var am, an, bB, bC, bD, A, ao, ap, aq, ar, bE, bF, bG, bH, bI, as int32
	var e, bJ, bK, R, S, at, au, av, aw, j, n, ax, ay, az, B, aA int32
	var aB, aC, aD, bL, bM, aE, bN, aF, bO, f, aG, aH, bP, T, bQ, o int32
	var aI, aJ, bR, bS, bT, aK, c, bU, aL, bV, aM, bW, bX, h, bY, bZ int32
	var p, aN, aO, b0, b1, U, V, aP, aQ, aR, aS, k, q, aT, aU, b2 int32
	var aV, r, aW, aX, aY, aZ, a0, a1, b3, b4, a2, a3, a4, a5, a6, a7 int32
	var s, t, a8, a9, ba, bb, C, bc, bd, u, D, E, be, F, v, bf int32
	var bg, G, bh, bi, H, bj, bk, w int32
	var b5 int64
	_, _, _ = bu, bA, bD
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	b5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8844
	bA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	al = i + 5792
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto L
	}
	am = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto N
	}
	an = i + 24710
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, i+98279, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aq = m.G1
	Fn393(m, aq+8825, 3465, aq+1936)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
r:
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		w = v
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		w = v
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = v
	goto c
d:
	be = m.G1
	Fn393(m, be+8825, E, be+1936)
	a = m.M
	F = D
	v = 0
	goto r
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
P:
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if o == 0 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		c = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
	c = o
t:
	bU = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[15])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aM == 0 {
		goto R
	}
	bW = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	h = bW
S:
	if h == 0 {
		a7 = c
		goto u
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[16])))
	p = m.Env.PyNumber_Multiply(m, bZ, h)
	a = m.M
	if p == 0 {
		s = h
		t = c
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G43
	if b0 == b1 {
		goto T
	}
	k = 0
	q = c
	aT = b + 64 | 4
	aU = -2147483645
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	b2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	r = Fn404(m, q, aT, aU)
	a = m.M
	if k == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a2 = m.Env.PyObject_VectorcallMethod(m, b4, b+64, int32(-2147483645), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if a2 == 0 {
		goto V
	}
	F = f
	v = a2
	goto r
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G43
	if bJ == bK {
		goto W
	}
	j = 0
	n = e
	ax = b + 68
	ay = -2147483648
X:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	B = Fn404(m, n, ax, ay)
	a = m.M
	if j == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bL = m.G5
	if B != 0 {
		goto Y
	}
	D = bL
	E = 3471
	goto d
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto C
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.G5
	bH = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bH != 0 {
		goto aa
	}
	D = bG
	E = 3471
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
ab:
	bx = m.G5
	if g != bx {
		f = g
		goto e
	}
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, by, Q, bz)
	a = m.M
	if l == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	e = l
	goto l
o:
	switch l2 + -1 {
	case 0:
		O = 0
		goto D
	case 1:
		goto ac
	default:
		goto I
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	L = 0
	bn = m.G1
	bo = Fn529(m, l3, l1+l2<<2, b+64, L, b+56, l2, I, bn+8844, L)
	a = m.M
	if bo < L {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z != 0 {
		N = Z
		goto ad
	}
	bp = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto ae
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
ae:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	N = ab
ad:
	if l2 != 0 {
		g = N
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br != 0 {
		g = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 8844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+98279, b+32)
	a = m.M
	goto g
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto p
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto q
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if O != 0 {
		g = O
		goto f
	}
	bv = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ag {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	g = ah
	goto f
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	O = z
	goto D
J:
	al = i + 6863
	goto K
L:
	am = 1
	goto M
N:
	an = i + 98896
	goto O
C:
	bI = m.G5
	as = Fn415(m, Q)
	a = m.M
	if as != 0 {
		e = as
		goto l
	}
	D = bI
	E = 3471
	goto d
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ak:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
al:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto E
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	j = S
	n = R
	ax = b + 64
	ay = 1
	goto X
Y:
	bM = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aE {
		f = B
		goto e
	}
	bN = m.G5
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF
	if aF != 0 {
		f = B
		goto e
	}
	bO = m.G5
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = B
	goto e
a:
	D = f
	E = u
	goto d
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if t == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	C = 3472
	if s == 0 {
		u = C
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		u = C
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		u = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = C
	goto a
u:
	s = 0
	t = a7
	goto v
k:
	a7 = 0
	goto u
Q:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto am
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aJ, bS)
	a = m.M
	if bT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aK = Fn415(m, T)
	a = m.M
	if aK == 0 {
		goto k
	}
	c = aK
	goto t
R:
	bX = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	h = bX
	goto S
T:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto G
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	k = V
	q = U
	aT = b + 64
	aU = 4
	goto U
V:
	u = 3472
	goto a
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bm, b, bn, I, J, U, K, bo, bp, k, C, bq, br, bs, D int32
	var V, c, W, bt, bu, bv, X, bw, L, bx, t, Y, E, by, bz, bA int32
	var Z, aa, ab, bB, bC, bD, ac, bE, N, bF, u, ad, ae, bG, bH, bI int32
	var af, l, ag, ah, ai, bJ, aj, bK, ak, bL, bM, v, al, am, an, f int32
	var ao, ap, bN, bO, aq, o, ar, as, at, bP, bQ, O, P, au, av, aw int32
	var ax, p, ay, g, az, aA, bR, n, aB, h, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, bS, aL, bT, aM, bU, bV, w, F, aN, aO, aP, aQ, j int32
	var aR, bW, Q, bX, x, aS, aT, bY, bZ, b0, aU, i, b1, b2, R, S int32
	var aV, aW, aX, aY, q, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, r, z, s, bb, bc, bd, be, bf, bg, d, e, bh, A, G int32
	var bi, bj, H, bk, bl, B int32
	var b3 int64
	_, _ = bs, bA
	T = 0
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	bn = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == T {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 47207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 98896
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, E+98279, b)
	a = m.M
b:
	an = m.G1
	Fn1639(m, an+47203, 51, an+787)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
n:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = A
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		B = A
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		B = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = A
	goto d
a:
	bh = m.G1
	Fn1639(m, bh+47203, e, bh+787)
	a = m.M
	A = 0
	G = d
	goto n
e:
	d = j
	e = 64
	goto a
p:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	d = c
	e = bg
	goto a
f:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if r == 0 {
		d = c
		e = s
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		d = c
		e = s
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		d = c
		e = s
		goto a
	}
	bf = r
	bg = s
	goto p
H:
	if g == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	r = o
	z = p
	s = at
	goto f
I:
	if 1073741823 < F {
		d = c
		e = aK
		goto a
	}
	a7 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	a8 = 61
	if a7 == 0 {
		bf = h
		bg = a8
		goto p
	}
	d = c
	e = a8
	goto a
c:
	aR = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Q, bX)
	a = m.M
	if x == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = m.G43
	if b1 == b2 {
		goto K
	}
	q = 0
	aZ = b + 68
	y = i
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a1 = 0
	a2 = Fn1637(m, y, aZ, a0, a1)
	a = m.M
	if q == a1 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if a2 == 0 {
		goto e
	}
	A = a2
	G = j
	goto n
t:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = aQ
	goto c
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
M:
	ap = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aq = 0
	o = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = 61
	if o == 0 {
		r = aq
		z = f
		s = at
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G43
	if bP == bQ {
		goto N
	}
	p = f
	ay = b + 68
	g = 0
	az = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aA = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	n = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	if n == 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
P:
	h = m.Env.PyObject_Vectorcall(m, p, ay, az, n)
	a = m.M
	if g == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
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
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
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
	aK = 61
	if h == 0 {
		d = c
		e = aK
		goto a
	}
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[23])))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto Q
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	w = bU
R:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == 0 {
		goto I
	}
	if 1073741823 < F {
		goto y
	}
	aN = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		j = w
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		j = w
		goto c
	}
	aQ = w
	goto t
S:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[22])))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, X, N, bF)
	a = m.M
	if u == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		l = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	l = u
z:
	ag = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	if ag != -1 {
		goto U
	}
	r = 0
	z = l
	s = 62
	goto f
V:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto A
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ab, bC)
	a = m.M
	if bD != 0 {
		goto W
	}
	d = c
	e = 61
	goto a
X:
	if k == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	bv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[21])))
	if bu&16 == 0 {
		goto S
	}
	bw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, X, L, bx)
	a = m.M
	if t == 0 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		f = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
	f = t
	goto i
l:
	if l2 != 1 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto k
m:
	K = 0
	bo = m.G1
	bp = Fn1757(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bo+47207, K)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp < K {
		goto X
	}
	if l2 != 0 {
		c = k
		goto k
	}
	if k != 0 {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 47207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+98279, b+32)
	a = m.M
	goto b
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
A:
	ac = Fn1646(m, L)
	a = m.M
	if ac != 0 {
		f = ac
		goto i
	}
	d = c
	e = 61
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
T:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto B
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, ae, bH)
	a = m.M
	if bI != 0 {
		goto ab
	}
	d = c
	e = 62
	goto a
B:
	af = Fn1646(m, N)
	a = m.M
	if af != 0 {
		l = af
		goto z
	}
	d = c
	e = 62
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto C
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ag == 0 {
		j = c
		goto c
	}
	bJ = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ak == 0 {
		goto ac
	}
	bL = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	v = bL
ad:
	if v != 0 {
		goto ae
	}
	d = c
	e = 63
	goto a
ac:
	bM = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	v = bM
	goto ad
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		j = v
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		j = v
		goto c
	}
	aQ = v
	goto t
N:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
af:
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	p = O
	ay = b + 64
	g = P
	az = 2
	goto O
Q:
	bV = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	w = bV
	goto R
J:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ah
	}
	bY = m.G11
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aT, bZ)
	a = m.M
	if b0 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aU = Fn1646(m, Q)
	a = m.M
	if aU == 0 {
		goto e
	}
	i = aU
	goto r
K:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = S
	aZ = b + 64
	y = R
	a0 = 2
	goto L
}
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, r, bu, L, N, ag, O, ah, P, ai, Q, aj, R, ak, S int32
	var bv, bw, al, bx, s, am, i, an, by, ao, bz, ap, j, aq, bA, ar int32
	var bB, as, k, bC, T, bD, U, bE, V, t, at, au, u, av, W, X int32
	var Y, aw, Z, ax, aa, ay, bF, v, az, aA, bG, aB, bH, aC, aD, bI int32
	var aE, bJ, aF, l, bK, aG, aH, bL, bM, bN, f, g, h, aI, w, ab int32
	var ac, ad, aJ, bO, aK, aL, d, bP, bQ, aM, aN, aO, aP, c, aQ, aR int32
	var aS, aT, aU, aV, bR, n, bS, bT, bU, bV, bW, x, aW, aX, o, aY int32
	var aZ, a0, a1, a2, a3, e, y, a4, a5, z, a6, a7, A, a8, a9, B int32
	var ba, bb, C, bc, bd, D, be, bf, ae, E, bX, bY, bZ, F, bg, bh int32
	var G, bi, bj, H, bk, bl, I, bm, bn, J, bo, bp, K, bq, br, bs int32
	var p int32
	var af, b0, b1, b2, q int64
	_, _, _, _ = bK, bN, bP, bZ
	bt = m.G0
	b = bt - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	b0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66402
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	bK = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aG = l + 5792
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto F
	}
	aH = 5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, l+98279, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bs = m.G1
	Fn1958(m, bs+66368, 948, bs+1003)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 66402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+98279, b+32)
	a = m.M
	goto e
a:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	if aJ < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bO != 44 {
		goto x
	}
	aK = m.G1
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36]))) = aL
	d = *(*int32)(unsafe.Add(a, uint32(aK+787972+aL<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	bP = m.Env.PyObject_Init(m, d, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
N:
	bR = m.G2
	n = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	x = Fn2282(m, bS, bR+1067, bT, c, bU, bV, bW)
	a = m.M
	if x == 0 {
		o = c
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		e = x
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a2 = c
		a3 = x
		goto y
	}
	e = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		p = e
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		p = e
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = e
	goto c
r:
	V = 0
	switch l2 + -3 {
	case 0:
		W = V
		X = V
		goto z
	case 1:
		au = V
		goto A
	case 2:
		goto O
	default:
		goto C
	}
s:
	S = 0
	bv = m.G1
	bw = Fn2256(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bv+66402, S)
	a = m.M
	if bw < S {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		i = al
		goto P
	}
	bx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	i = s
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		j = an
		goto R
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto S
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	j = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		k = aq
		goto T
	}
	bA = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto U
	}
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
U:
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	k = as
T:
	if 2 < uint32(l2) {
		f = j
		g = i
		h = k
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bC != 0 {
		goto V
	}
	ae = l2
	goto k
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto v
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto w
V:
	T = l2 + 1
	if T == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bD == 0 {
		ae = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bE == 0 {
		ae = U
		goto k
	}
	f = j
	g = i
	h = k
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		aA = X
		goto ae
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34])))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aA = v
ae:
	if W != 0 {
		aD = W
		goto ag
	}
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
ah:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = aC
ag:
	bI = m.G31
	aE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aE {
		goto ai
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
ai:
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	f = aD
	g = aA
	h = aF
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	W = au
	X = u
	goto z
O:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
	goto A
D:
	aG = l + 6863
	goto E
F:
	aH = 3
	goto G
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a3
	goto d
l:
	aY = m.G1
	Fn1958(m, aY+66368, 948, aY+1003)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		e = 0
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	a1 = 0
	if a0 != 0 {
		e = a1
		goto d
	}
	a2 = o
	a3 = a1
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aM = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto H
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		o = aN
		goto l
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	o = aP
	goto l
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, r, bu, L, N, ag, O, ah, P, ai, Q, aj, R, ak, S int32
	var bv, bw, al, bx, s, am, j, an, by, ao, bz, ap, k, aq, bA, ar int32
	var bB, as, l, bC, T, bD, U, bE, V, t, at, au, u, av, W, X int32
	var Y, aw, Z, ax, aa, ay, bF, v, az, aA, bG, aB, bH, aC, aD, bI int32
	var aE, bJ, aF, n, bK, aG, aH, bL, bM, bN, f, g, h, aI, w, ab int32
	var ac, ad, aJ, bO, aK, aL, d, bP, bQ, aM, aN, aO, aP, c, aQ, aR int32
	var aS, aT, aU, aV, bR, o, bS, bT, bU, bV, bW, x, aW, aX, p, aY int32
	var aZ, a0, a1, a2, a3, e, y, a4, a5, z, a6, a7, A, a8, a9, B int32
	var ba, bb, C, bc, bd, D, be, bf, ae, E, bX, bY, bZ, F, bg, bh int32
	var G, bi, bj, H, bk, bl, I, bm, bn, J, bo, bp, K, bq, br, bs int32
	var q int32
	var af, b0, b1, b2, i int64
	_, _, _, _ = bK, bN, bP, bZ
	bt = m.G0
	b = bt - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	b0 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66501
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	bK = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aG = n + 5792
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto F
	}
	aH = 5
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, n+98279, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bs = m.G1
	Fn1958(m, bs+66467, 1251, bs+1003)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 66501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, E+98279, b+32)
	a = m.M
	goto e
a:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[47])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[48])))
	if aJ < 1 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bO != 48 {
		goto x
	}
	aK = m.G1
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48]))) = aL
	d = *(*int32)(unsafe.Add(a, uint32(aK+787972+aL<<2)+uint32(_consts[52])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	bP = m.Env.PyObject_Init(m, d, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
N:
	bR = m.G2
	o = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	x = Fn2282(m, bS, bR+1077, bT, c, bU, bV, bW)
	a = m.M
	if x == 0 {
		p = c
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		e = x
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a2 = c
		a3 = x
		goto y
	}
	e = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		q = e
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		q = e
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = e
	goto c
r:
	V = 0
	switch l2 + -3 {
	case 0:
		W = V
		X = V
		goto z
	case 1:
		au = V
		goto A
	case 2:
		goto O
	default:
		goto C
	}
s:
	S = 0
	bv = m.G1
	bw = Fn2256(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bv+66501, S)
	a = m.M
	if bw < S {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		j = al
		goto P
	}
	bx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	j = s
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		k = an
		goto R
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto S
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	k = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		l = aq
		goto T
	}
	bA = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto U
	}
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
U:
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	l = as
T:
	if 2 < uint32(l2) {
		f = k
		g = j
		h = l
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bC != 0 {
		goto V
	}
	ae = l2
	goto k
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto v
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto w
V:
	T = l2 + 1
	if T == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bD == 0 {
		ae = T
		goto k
	}
	U = l2 + 2
	if U == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bE == 0 {
		ae = U
		goto k
	}
	f = k
	g = j
	h = l
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		aA = X
		goto ae
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34])))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aA = v
ae:
	if W != 0 {
		aD = W
		goto ag
	}
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
ah:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = aC
ag:
	bI = m.G31
	aE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aE {
		goto ai
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
ai:
	aF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	f = aD
	g = aA
	h = aF
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	W = au
	X = u
	goto z
O:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
	goto A
D:
	aG = n + 6863
	goto E
F:
	aH = 3
	goto G
y:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	e = a3
	goto d
l:
	aY = m.G1
	Fn1958(m, aY+66467, 1251, aY+1003)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		e = 0
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	a1 = 0
	if a0 != 0 {
		e = a1
		goto d
	}
	a2 = p
	a3 = a1
	goto y
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aM = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto H
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		p = aN
		goto l
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	p = aP
	goto l
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bp, b, bq, O, P, X, br, bs, l, F, bt, bu, bv, G, Y int32
	var c, bw, Z, bx, aa, by, H, bz, bA, bB, ab, ac, bC, e, bD, ad int32
	var ae, bE, bF, bG, af, bH, ag, I, ah, ai, bI, aj, bJ, ak, bK, bL int32
	var d, al, bM, Q, bN, s, am, an, bO, bP, bQ, ao, h, bR, ap, bS int32
	var aq, bT, bU, n, t, ar, as, R, at, au, av, aw, bV, S, bW, u int32
	var ax, ay, bX, bY, bZ, az, i, b0, aA, b1, aB, b2, b3, o, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, b4, T, b5, v, aN, aO, b6 int32
	var b7, b8, aP, j, b9, aQ, ca, aR, cb, cc, k, aS, aT, cd, aU, ce int32
	var aV, cf, cg, aW, aX, aY, aZ, ch, a0, ci, a1, cj, ck, f, a2, a3 int32
	var a4, cl, cm, J, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, w, x int32
	var y, z, r, A, B, be, bf, K, L, N, bg, bh, p, q, bi, bj int32
	var g, bk, V, bl, C, D, bm, bn, bo, E int32
	var cn int64
	var co float64
	_, _ = bv, bB
	W = 0
	bp = m.G0
	b = bp - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	bq = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == W {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 11882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 98896
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+98279, b)
	a = m.M
b:
	bo = m.G1
	Fn3033(m, bo+11860, 569, bo+1449)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
o:
	if e != 0 {
		goto H
	}
	g = 572
a:
	bk = m.G1
	Fn3033(m, bk+11860, g, bk+1449)
	a = m.M
	V = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl == V {
		E = V
		goto d
	}
	C = bl
	D = V
p:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		E = D
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		E = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = D
	goto d
I:
	bC = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = bC
	goto o
J:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	bw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aa == 0 {
		goto I
	}
	by = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = by
	goto o
m:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	c = G
	goto j
n:
	br = m.G1
	bs = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, O, br+11882)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < 0 {
		goto J
	}
	if l2 != 0 {
		c = l
		goto j
	}
	if l != 0 {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 11882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+98279, b+32)
	a = m.M
	goto b
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto n
H:
	bD = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	if e != ad {
		goto M
	}
	I = 1
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if I == 0 {
		goto e
	}
	bI = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[56])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ak == 0 {
		goto N
	}
	bK = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bK
O:
	if d != 0 {
		goto P
	}
	g = 573
	goto a
f:
	if p == 0 {
		g = q
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		g = q
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	goto a
r:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		p = L
		q = N
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		p = L
		q = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = L
	q = N
	goto f
g:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if z == 0 {
		p = A
		q = B
		goto f
	}
	K = z
	L = A
	N = B
	goto r
c:
	z = w
	r = x
	A = 0
	B = y
	goto g
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G36
	if ae == bE {
		bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = bF & 1
		goto k
	}
	bG = m.G35
	if ae == bG {
		co = *(*float64)(unsafe.Add(a, uint32(e)+8))
		I = base.F64_eq(co, float64(0))
		goto k
	}
	af = 0
	bH = m.Env.PyObject_RichCompare(m, e, ad, int32(2))
	a = m.M
	ag = Fn3248(m, bH)
	a = m.M
	if af <= ag {
		I = ag
		goto k
	}
	w = af
	x = e
	y = 572
	goto c
t:
	w = 0
	x = d
	y = 573
	goto c
u:
	w = 0
	x = d
	y = t
	goto c
e:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		C = c
		D = bb
		goto p
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	C = c
	D = bd
	goto p
N:
	bL = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bL
	goto O
P:
	al = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[57])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[58])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bM, Q, bN)
	a = m.M
	if s == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		h = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
	h = s
v:
	bR = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[59])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aq == 0 {
		goto R
	}
	bT = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	n = bT
S:
	t = 573
	if n == 0 {
		w = h
		x = d
		y = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	R = 0
	at = Fn3274(m, d, n)
	a = m.M
	if at < R {
		z = R
		r = d
		A = n
		B = t
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if at != 0 {
		goto T
	}
	aw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	bW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bV, S, bW)
	a = m.M
	if u == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		i = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	i = u
y:
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[60])))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aB == 0 {
		goto V
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, i, aA)
	a = m.M
	o = b2
W:
	if o == 0 {
		z = R
		r = d
		A = i
		B = t
		goto g
	}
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
	aE = 0
	aF = Fn3274(m, d, o)
	a = m.M
	if aE <= aF {
		goto X
	}
	z = o
	r = d
	A = aE
	B = t
	goto g
Q:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Y
	}
	bO = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, an, bP)
	a = m.M
	if bQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ao = Fn3040(m, Q)
	a = m.M
	if ao == 0 {
		goto t
	}
	h = ao
	goto v
R:
	bU = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	n = bU
	goto S
h:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[61])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a1 == 0 {
		goto Z
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	f = cj
aa:
	a2 = 575
	if f == 0 {
		g = a2
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto l
	}
	U = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		a7 = U
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
ac:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if J == 0 {
		g = a2
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
i:
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[57])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[58])))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b4, T, b5)
	a = m.M
	if v == 0 {
		goto ad
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
	j = v
A:
	b9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[63])))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aR == 0 {
		goto ae
	}
	cb = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, j, aQ)
	a = m.M
	k = cb
af:
	if k != 0 {
		goto ag
	}
	w = 0
	x = j
	y = 574
	goto c
T:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ah
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, ay, bY)
	a = m.M
	if bZ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	az = Fn3040(m, S)
	a = m.M
	if az == 0 {
		goto u
	}
	i = az
	goto y
V:
	b3 = m.Env.PyObject_GetAttr(m, i, aA)
	a = m.M
	o = b3
	goto W
X:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if aF != 0 {
		goto i
	}
	goto h
ad:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto D
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aO, b7)
	a = m.M
	if b8 != 0 {
		goto ai
	}
	g = 574
	goto a
D:
	aP = Fn3040(m, T)
	a = m.M
	if aP != 0 {
		j = aP
		goto A
	}
	g = 574
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ae:
	cc = m.Env.PyObject_GetAttr(m, j, aQ)
	a = m.M
	k = cc
	goto af
ag:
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
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[56])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aV == 0 {
		goto aj
	}
	cf = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, k)
	a = m.M
	aW = cf
ak:
	aX = 0
	if aX <= aW {
		goto al
	}
	K = k
	L = aX
	N = 574
	goto r
aj:
	cg = m.Env.PyObject_SetAttr(m, c, aU, k)
	a = m.M
	aW = cg
	goto ak
al:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
Z:
	ck = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	f = ck
	goto aa
}
func Fn3452(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, e, an, ao, ap, aq, ar, as, at, H, g, au, av int32
	var aw, ax, ay, az, I, s, aA, aB, aC, aD, aE, J, h, aF, aG, aH int32
	var aI, aJ, aK, K, i, aL, aM, aN, aO, aP, aQ, L, t, aR, aS, aT int32
	var aU, aV, N, j, aW, aX, aY, aZ, a0, a1, O, k, a2, a3, a4, a5 int32
	var a6, P, u, a7, a8, a9, ba, bb, Q, v, bc, bd, be, bf, bg, R int32
	var w, bh, bi, bj, bk, S, x, bl, bm, bn, bo, bp, T, y, bq, br int32
	var bs, bt, bu, U, z, bv, bw, bx, by, bz, V, A, bA, bB, bC, bD int32
	var bE, W, l, bF, bG, bH, bI, bJ, bK, X, n, bL, bM, bN, bO, bP int32
	var bQ, Y, B, bR, bS, bT, bU, bV, Z, d, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, aa, o, b4, b5, b6, b7, b8, b9, ab, f, ca, cb, cc, cd int32
	var ce, cf, cg, ac, p, ch, ci, cj, ck, cl, cm, ad, q, cn, co, cp int32
	var cq, cr, cs, ae, r, ct, cu, cv, cw, cx, cy, af, C, cz, cA, cB int32
	var cC, cD, ag, ah, ai, E, aj, F, ak, al, D int32
	var cE, cF int64
	am = m.G0
	b = am - 128
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	H = Fn3471(m, b+108, b+112, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	I = Fn3471(m, b+104, b+112, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	J = Fn3471(m, b+100, b+112, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	K = Fn3471(m, b+96, b+112, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	L = Fn3471(m, b+92, b+112, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	N = Fn3471(m, b+88, b+112, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	O = Fn3471(m, b+84, b+112, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	cE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = base.I64_rotl(cE, int64(32))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	P = Fn3471(m, b+80, b+112, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	Q = Fn3471(m, b+76, b+112, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	R = Fn3471(m, b+72, b+112, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))) = R
	if R == 0 {
		goto a
	}
	w = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	cF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(cF, int64(32))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	S = Fn3471(m, b+68, b+112, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	T = Fn3471(m, b+64, b+112, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	U = Fn3471(m, b+60, b+112, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	V = Fn3471(m, b+56, b+112, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	W = Fn3471(m, b+52, b+112, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	X = Fn3471(m, b+48, b+112, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	Y = Fn3471(m, b+44, b+112, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))) = Y
	if Y == 0 {
		goto a
	}
	B = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	Z = Fn3471(m, b+40, b+112, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	aa = Fn3471(m, b+36, b+112, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	ab = Fn3471(m, b+32, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = ab
	if ab == 0 {
		goto a
	}
	f = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	ac = Fn3471(m, b+28, b+112, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	ad = Fn3471(m, b+24, b+112, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = ad
	if ad == 0 {
		goto a
	}
	q = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	ae = Fn3471(m, b+20, b+112, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	af = Fn3471(m, b+16, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	ag = Fn3471(m, b+12, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[163]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 128
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a4, b, a5, z, A, G, a6, a7, i, o, a8, a9, ba, p, H int32
	var c, I, J, bb, bc, g, K, L, q, bd, be, bf, N, O, bg, bh int32
	var bi, bj, P, Q, R, S, T, bk, bl, r, bm, bn, n, B, U, V int32
	var W, X, bo, bp, h, Y, Z, bq, br, bs, bt, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, bu, bv, s, aj, ak, al, am, j, bw, bx, by, an int32
	var ao, ap, t, C, bz, bA, bB, aq, ar, bC, bD, e, as, at, au, av int32
	var aw, bE, bF, u, ax, D, ay, az, aA, aB, aC, bG, aD, bH, aE, bI int32
	var bJ, l, aF, aG, bK, bL, aH, bM, aI, bN, bO, f, aJ, aK, aL, bP int32
	var bQ, v, aM, E, aN, aO, aP, aQ, aR, bR, aS, bS, aT, bT, bU, bV int32
	var bW, aU, aV, aW, aX, w, x, aY, aZ, d, a0, k, a1, a2, a3, y int32
	var bX int64
	_, _ = ba, bf
	F = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	a5 = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, q+98279, b)
	a = m.M
b:
	a3 = m.G1
	Fn3792(m, a3+61393, 100, a3+969)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		y = k
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		y = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = k
	goto d
a:
	a0 = m.G1
	Fn3792(m, a0+61393, d, a0+969)
	a = m.M
	k = 0
	goto c
z:
	bg = m.G31
	if g == bg {
		goto j
	}
	bh = m.G30
	if g == bh {
		goto j
	}
	bi = m.G5
	if g != bi {
		goto A
	}
j:
	bj = m.G31
	Q = base.B2i32(g == bj)
B:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if Q == 0 {
		goto C
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	r = 102
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = Fn3797(m, bn, b+68, -2147483647)
	a = m.M
	if n == T {
		d = r
		goto a
	}
	B = 0
	Fn3842(m, n, B, B, B)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		d = r
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = r
	goto a
D:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
E:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto z
	}
	d = 101
	goto a
h:
	if l2 != 1 {
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	c = p
	goto e
i:
	a6 = m.G1
	a7 = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, z, a6+61545)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 < 0 {
		goto D
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+98279, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
m:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		d = w
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = w
	goto a
A:
	P = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= P {
		Q = P
		goto B
	}
	w = 101
	x = g
	goto m
C:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
H:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		d = 103
		goto a
	}
	bq = m.G31
	if h == bq {
		goto o
	}
	br = m.G30
	if h == br {
		goto o
	}
	bs = m.G5
	if h != bs {
		goto I
	}
o:
	bt = m.G31
	ab = base.B2i32(h == bt)
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab == 0 {
		goto K
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		k = ae
		goto c
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	k = ag
	goto c
I:
	aa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto J
	}
	w = 103
	x = h
	goto m
K:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
L:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if s == 0 {
		d = 105
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		bw = m.G1
		bx = m.G6
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		m.Env.PyErr_SetString(m, by, bw+46286)
		a = m.M
		d = 106
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[168])))
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[169])))
	if C != bz {
		goto N
	}
	aq = 24
O:
	ar = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ar == 0 {
		goto s
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ao, -2147483646, 0)
	a = m.M
	e = bC
P:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	au = 106
	if e == 0 {
		d = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
Q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto f
	}
	D = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		az = D
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto f
	}
	az = ay
R:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if u == 0 {
		d = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	bG = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[172])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aE == 0 {
		goto S
	}
	bI = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	l = bI
T:
	if l != 0 {
		goto U
	}
	d = 107
	goto a
s:
	bD = m.Env.PyObject_VectorcallDict(m, t, ao, int32(-2147483646), int32(0))
	a = m.M
	e = bD
	goto P
N:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if bA&8 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aq = bB
	goto O
S:
	bJ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	l = bJ
	goto T
U:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bK = m.G5
	if l == bK {
		goto V
	}
	bL = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[172])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aI == 0 {
		goto W
	}
	bN = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	f = bN
X:
	aJ = 108
	if f == 0 {
		d = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
Y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	v = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto g
	}
	E = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		aO = E
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN
Z:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if v == 0 {
		d = aJ
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[172])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if aT == 0 {
		goto aa
	}
	bT = m.G5
	bU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, bT)
	a = m.M
	aU = bU
ab:
	if !(0 <= aU) {
		d = 109
		goto a
	}
V:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		k = aV
		goto c
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	k = aX
	goto c
W:
	bO = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	f = bO
	goto X
aa:
	bV = m.G5
	bW = m.Env.PyObject_SetAttr(m, c, aS, bV)
	a = m.M
	aU = bW
	goto ab
}
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, a9, c, ba, x, y, I, bb, bc, j, p, bd, be, bf, q, J int32
	var b, K, bg, L, bh, N, bi, r, bj, bk, bl, O, P, bm, g, Q int32
	var R, bn, bo, n, S, z, T, U, V, bp, bq, s, W, X, Y, Z int32
	var aa, ab, br, ac, bs, ad, bt, bu, h, ae, af, ag, bv, bw, t, ah int32
	var A, ai, aj, ak, al, am, bx, an, by, ao, bz, bA, bB, bC, ap, bD int32
	var aq, bE, ar, bF, bG, i, as, at, au, bH, bI, u, av, B, aw, ax int32
	var ay, az, aA, bJ, aB, bK, aC, bL, bM, bN, bO, aD, bP, aE, bQ, aF int32
	var bR, bS, d, C, aG, bT, bU, aH, D, bV, aI, aJ, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, aK, aL, aM, aN, aO, b4, f, v, aP, b5, aQ, b6 int32
	var aR, b7, b8, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, e, a1, E int32
	var F, a2, a3, G, k, l, a4, a5, a6, o int32
	var b9, ca, cb, a7, a8 int64
	var cc float64
	_, _ = bf, bl
	H = 0
	a9 = m.G0
	c = a9 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	ba = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b9
	if l3 == H {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 63598
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 98896
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+98279, c)
	a = m.M
b:
	a6 = m.G1
	Fn3792(m, a6+63552, 111, a6+969)
	a = m.M
	o = 0
d:
	m.G0 = c + 64
	return o
m:
	if g == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = R
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	n = m.Env.PyObject_VectorcallMethod(m, bo, c+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto e
	}
	z = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		U = z
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T
y:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	s = m.Env.PyObject_VectorcallMethod(m, bq, c+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s != 0 {
		goto z
	}
	e = 112
a:
	a1 = m.G1
	Fn3792(m, a1+63552, e, a1+969)
	a = m.M
	k = 0
	l = b
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		o = k
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = k
	goto d
A:
	bm = m.Env.PyObject_GetAttr(m, b, L)
	a = m.M
	g = bm
	goto m
B:
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
C:
	bg = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[173])))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if N == 0 {
		goto A
	}
	bi = m.T0[N].(func(*base.Module, int32, int32) int32)(m, b, L)
	a = m.M
	g = bi
	goto m
k:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	b = q
	goto g
l:
	bb = m.G1
	bc = Fn3958(m, l3, l1+l2<<2, c+56, c+52, l2, x, bb+63598)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bc < 0 {
		goto B
	}
	if l2 != 0 {
		b = j
		goto g
	}
	if j != 0 {
		b = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 63598
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, p+98279, c+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto l
h:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn3792(m, a2+63552, E, a2+969)
	a = m.M
	G = 0
	if a3 == G {
		o = G
		goto d
	}
	k = G
	l = a3
	goto f
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < v {
		goto q
	}
	aP = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[176])))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aR == 0 {
		goto G
	}
	b7 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, b, aQ, f)
	a = m.M
	aS = b7
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 0 {
		goto I
	}
	if 1073741823 < w {
		goto r
	}
	aT = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		k = aU
		l = b
		goto f
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	k = aW
	l = b
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aI != 0 {
		goto K
	}
	aO = aN
L:
	b4 = m.Env.PyLong_FromLong(m, aO+-1)
	a = m.M
	f = b4
	goto c
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK <= 1073741823 {
		goto M
	}
	e = 112
	goto a
z:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	br = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[173])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ad == 0 {
		goto N
	}
	bt = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	h = bt
O:
	ae = 113
	if h == 0 {
		e = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
P:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bw, c+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		aj = A
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai
Q:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if t == 0 {
		e = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if ao == 0 {
		goto R
	}
	bz = m.G5
	bA = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, b, an, bz)
	a = m.M
	ap = bA
S:
	if 0 <= ap {
		goto T
	}
	e = 114
	goto a
N:
	bu = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	h = bu
	goto O
R:
	bB = m.G5
	bC = m.Env.PyObject_SetAttr(m, b, an, bB)
	a = m.M
	ap = bC
	goto S
T:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[177])))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto U
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	i = bF
V:
	as = 115
	if i == 0 {
		e = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
W:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bI, c+56, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto j
	}
	B = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		ax = B
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw
X:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if u == 0 {
		e = as
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[177])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if aC == 0 {
		goto Y
	}
	bL = m.G5
	bM = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, b, aB, bL)
	a = m.M
	aD = bM
Z:
	if 0 <= aD {
		goto aa
	}
	e = 116
	goto a
U:
	bG = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	i = bG
	goto V
Y:
	bN = m.G5
	bO = m.Env.PyObject_SetAttr(m, b, aB, bN)
	a = m.M
	aD = bO
	goto Z
aa:
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[176])))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aF == 0 {
		goto ab
	}
	bR = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, aE)
	a = m.M
	d = bR
ac:
	C = 117
	if d == 0 {
		e = C
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = m.G36
	bU = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[178])))
	if aG != bT {
		goto ad
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&1 == 0 {
		goto ae
	}
	bV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bV
	goto c
ab:
	bS = m.Env.PyObject_GetAttr(m, b, aE)
	a = m.M
	d = bS
	goto ac
ad:
	b1 = m.G35
	if aG != b1 {
		goto af
	}
	cc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b2 = m.Env.PyFloat_FromDouble(m, base.F64_add(cc, float64(-1)))
	a = m.M
	f = b2
	goto c
ae:
	aI = D & 2
	aJ = int32(uint32(D) >> 3)
	if aJ == 1 {
		goto J
	}
	if aJ != 2 {
		goto ag
	}
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a7 = ca<<30 | cb
	if aI != 0 {
		goto ah
	}
	a8 = a7
ai:
	bW = m.Env.PyLong_FromLongLong(m, a8+-1)
	a = m.M
	f = bW
	goto c
ag:
	bX = m.G36
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	f = b0
	goto c
ah:
	a8 = 0 - a7
	goto ai
af:
	b3 = m.Env.PyNumber_InPlaceSubtract(m, d, aH)
	a = m.M
	f = b3
	goto c
M:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = 112
	if aL != 0 {
		e = aM
		goto a
	}
	E = aM
	F = b
	goto h
K:
	aO = 0 - aN
	goto L
I:
	if 1073741823 < w {
		e = C
		goto a
	}
	aZ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = 117
	if aZ == 0 {
		E = a0
		F = f
		goto h
	}
	e = a0
	goto a
F:
	if 1073741823 < v {
		e = C
		goto a
	}
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = 117
	if aX != 0 {
		e = aY
		goto a
	}
	E = aY
	F = d
	goto h
G:
	b8 = m.Env.PyObject_SetAttr(m, b, aQ, f)
	a = m.M
	aS = b8
	goto H
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bf, b, bg, A, B, O, bh, bi, l, s, bj, bk, bl, t, P int32
	var c, Q, R, bm, bn, g, S, T, u, bo, bp, bq, U, V, br, bs int32
	var bt, bu, W, X, Y, Z, aa, ab, ac, bv, ad, bw, ae, bx, by, bz int32
	var bA, af, bB, ag, bC, ah, bD, bE, d, C, ai, bF, aj, bG, ak, bH int32
	var bI, n, bJ, bK, v, al, am, an, ao, ap, aq, ar, as, bL, at, bM int32
	var au, bN, bO, f, av, aw, ax, bP, bQ, h, ay, D, az, aA, aB, bR int32
	var bS, bT, bU, aC, aD, E, aE, aF, aG, aH, bV, F, bW, p, aI, aJ int32
	var bX, bY, bZ, aK, i, b0, aL, b1, aM, b2, b3, j, aN, aO, b4, b5 int32
	var G, H, aP, aQ, aR, aS, q, o, aT, aU, b6, b7, w, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, I, J, a4, K, L, a5, a6, x, y, a7 int32
	var a8, a9, ba, e, bb, k, z, bc, bd, be, r int32
	var b8 int64
	_, _ = bl, bq
	N = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	bg = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	if l3 == N {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+98279, b)
	a = m.M
b:
	be = m.G1
	Fn3792(m, be+54015, 851, be+969)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = k
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		r = k
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = k
	goto d
a:
	bb = m.G1
	Fn3792(m, bb+54015, e, bb+969)
	a = m.M
	k = 0
	goto c
C:
	br = m.G31
	if g == br {
		goto k
	}
	bs = m.G30
	if g == bs {
		goto k
	}
	bt = m.G5
	if g != bt {
		goto D
	}
k:
	bu = m.G31
	X = base.B2i32(g == bu)
E:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if X != 0 {
		goto F
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		k = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	k = ac
	goto c
G:
	if l == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
H:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto C
	}
	e = 852
	goto a
i:
	if l2 != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto f
j:
	bh = m.G1
	bi = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, A, bh+54215)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto G
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+98279, b+32)
	a = m.M
	goto b
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto j
n:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	e = a9
	goto a
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		e = x
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		e = x
		goto a
	}
	a9 = x
	ba = y
	goto n
D:
	W = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= W {
		X = W
		goto E
	}
	x = 852
	y = g
	goto o
F:
	bv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[180])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ae == 0 {
		goto K
	}
	bx = m.G31
	by = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bx)
	a = m.M
	af = by
L:
	if 0 <= af {
		goto M
	}
	e = 854
	goto a
K:
	bz = m.G31
	bA = m.Env.PyObject_SetAttr(m, c, ad, bz)
	a = m.M
	af = bA
	goto L
M:
	bB = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[181])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ah == 0 {
		goto N
	}
	bD = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bD
O:
	C = 855
	if d == 0 {
		e = C
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
P:
	bF = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[182])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ak == 0 {
		goto Q
	}
	bH = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	n = bH
R:
	if n == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if v == 0 {
		e = C
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bL = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[181])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if au == 0 {
		goto T
	}
	bN = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bN
U:
	av = 856
	if f == 0 {
		e = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
V:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	h = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto g
	}
	D = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aA = D
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto g
	}
	aA = az
W:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if h == 0 {
		e = av
		goto a
	}
	bR = m.G31
	if h == bR {
		goto t
	}
	bS = m.G30
	if h == bS {
		goto t
	}
	bT = m.G5
	if h != bT {
		goto X
	}
t:
	bU = m.G31
	aE = base.B2i32(h == bU)
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aE == 0 {
		goto e
	}
	aH = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[184])))
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[185])))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bV, F, bW)
	a = m.M
	if p == 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		i = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
	i = p
v:
	b0 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[186])))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aM == 0 {
		goto aa
	}
	b2 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	j = b2
ab:
	if j != 0 {
		goto ac
	}
	I = 857
	J = i
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		e = I
		goto a
	}
	K = I
	L = J
	a5 = a4
ae:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		e = K
		goto a
	}
	a9 = K
	ba = L
	goto n
N:
	bE = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bE
	goto O
Q:
	bI = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	n = bI
	goto R
S:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = C
		goto a
	}
	E = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		K = 855
		L = d
		a5 = E
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = 855
	J = d
	goto ad
T:
	bO = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bO
	goto U
X:
	aC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aC {
		aE = aC
		goto Y
	}
	x = 856
	y = h
	goto o
e:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		k = a1
		goto c
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	k = a3
	goto c
Z:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto w
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aJ, bY)
	a = m.M
	if bZ != 0 {
		goto af
	}
	e = 857
	goto a
w:
	aK = Fn3813(m, F)
	a = m.M
	if aK != 0 {
		i = aK
		goto v
	}
	e = 857
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aa:
	b3 = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	j = b3
	goto ab
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = m.G43
	if b4 == b5 {
		goto ag
	}
	q = j
	o = 0
	aT = b + 68
	aU = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	w = Fn3797(m, q, aT, aU)
	a = m.M
	if o == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if w != 0 {
		goto ai
	}
	e = 857
	goto a
ag:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	q = G
	o = H
	aT = b + 64
	aU = 3
	goto ah
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
}
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bl, b, E, F, Q, bm, bn, bo, bp, R, bq, S, br, bs, k, T int32
	var bt, J, bu, u, U, V, bv, bw, bx, W, g, by, X, bz, Y, bA int32
	var bB, l, Z, aa, ab, K, ac, ad, ae, af, ag, d, ah, bC, bD, bE int32
	var ai, aj, bF, bG, G, ak, al, am, an, ao, bH, bI, bJ, bK, ap, bL int32
	var aq, bM, bN, f, ar, bO, L, bP, v, as, at, bQ, bR, bS, au, h int32
	var bT, av, bU, aw, bV, bW, n, ax, ay, az, aA, aB, aC, aD, e, aE int32
	var bX, bY, bZ, aF, aG, b0, b1, H, aH, aI, aJ, aK, aL, b2, b3, b4 int32
	var b5, aM, b6, aN, b7, b8, i, aO, b9, N, ca, w, aP, aQ, cb, cc int32
	var cd, aR, j, ce, aS, cf, aT, cg, ch, o, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, p, a2, ci, cj, ck, a3, a4, cl, cm, I, a5, a6, a7, a8 int32
	var O, a9, ba, bb, bc, bd, x, y, q, z, be, bf, r, s, t, bg int32
	var bh, A, B, C, D, bi, bj, c, bk, P int32
	_, _, _, _, _, _ = bo, bE, bJ, bZ, b4, ck
	bl = m.G0
	b = bl - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto C
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 55428
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, Q+63452, b)
	a = m.M
	c = 879
a:
	bk = m.G1
	Fn4117(m, bk+64929, c, bk+1880)
	a = m.M
	P = 0
h:
	m.G0 = b + 96
	return P
C:
	bp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if S == 0 {
		goto D
	}
	br = m.T0[S].(func(*base.Module, int32, int32) int32)(m, F, R)
	a = m.M
	k = br
E:
	if k != 0 {
		goto F
	}
	c = 879
	goto a
D:
	bs = m.Env.PyObject_GetAttr(m, F, R)
	a = m.M
	k = bs
	goto E
F:
	T = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[189])))
	J = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bt, J, bu)
	a = m.M
	if u == 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		g = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	g = u
i:
	by = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if Y == 0 {
		goto H
	}
	bA = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	l = bA
I:
	Z = 879
	if l == 0 {
		bc = g
		bd = Z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	K = 0
	ac = Fn4240(m, k, l)
	a = m.M
	if ac < K {
		x = K
		y = Z
		q = k
		z = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	d = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ac == 0 {
		goto J
	}
	if d != 0 {
		goto K
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 55428
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, ah+63452, b+80)
	a = m.M
L:
	c = 880
	goto a
f:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		c = C
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = C
	goto a
d:
	if B == 0 {
		c = A
		goto a
	}
	C = A
	D = B
	goto f
e:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		A = s
		B = t
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		A = s
		B = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = s
	B = t
	goto d
c:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if x == 0 {
		A = y
		B = z
		goto d
	}
	r = x
	s = y
	t = z
	goto e
j:
	x = bc
	y = bd
	q = k
	z = 0
	goto c
o:
	bc = 0
	bd = 879
	goto j
G:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto M
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, V, bw)
	a = m.M
	if bx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	W = Fn4133(m, J)
	a = m.M
	if W == 0 {
		goto o
	}
	g = W
	goto i
H:
	bB = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	l = bB
	goto I
p:
	r = i
	s = 883
	t = 0
	goto e
b:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		P = a9
		goto h
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	P = bb
	goto h
g:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
J:
	if d != 0 {
		goto N
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 55428
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, ao+63452, b+16)
	a = m.M
	c = 881
	goto a
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
O:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	G = m.Env.PyObject_VectorcallMethod(m, bG, b+88, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if G == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an == 0 {
		O = G
		goto g
	}
	goto b
N:
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[188])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aq == 0 {
		goto P
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	f = bM
Q:
	if f != 0 {
		goto R
	}
	c = 881
	goto a
P:
	bN = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	f = bN
	goto Q
R:
	ar = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, L, bP)
	a = m.M
	if v == 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		h = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	h = v
r:
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[193])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aw == 0 {
		goto T
	}
	bV = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	n = bV
U:
	if n != 0 {
		goto V
	}
	x = K
	y = 881
	q = h
	z = f
	goto c
S:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto s
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, at, bR)
	a = m.M
	if bS != 0 {
		goto W
	}
	C = 881
	D = f
	goto f
s:
	au = Fn4133(m, L)
	a = m.M
	if au != 0 {
		h = au
		goto r
	}
	C = 881
	D = f
	goto f
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
T:
	bW = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	n = bW
	goto U
V:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	az = Fn4240(m, f, n)
	a = m.M
	if !(0 <= az) {
		r = n
		s = 881
		t = f
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	e = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if az == 0 {
		goto X
	}
	if e != 0 {
		goto Y
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE + 55428
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aE+63452, b+64)
	a = m.M
	c = 882
	goto a
X:
	if e != 0 {
		goto Z
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 55428
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, aL+63452, b+32)
	a = m.M
	c = 883
	goto a
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
aa:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	H = m.Env.PyObject_VectorcallMethod(m, b1, b+88, int32(-2147483647), aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if H == 0 {
		c = 882
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aK
	if aK == 0 {
		O = H
		goto g
	}
	goto b
Z:
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[188])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aN == 0 {
		goto ab
	}
	b7 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	i = b7
ac:
	if i != 0 {
		goto ad
	}
	c = 883
	goto a
ab:
	b8 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	i = b8
	goto ac
ad:
	aO = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[189])))
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[190])))
	ca = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b9, N, ca)
	a = m.M
	if w == 0 {
		goto ae
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		j = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	j = w
x:
	ce = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[195])))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aT == 0 {
		goto af
	}
	cg = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	o = cg
ag:
	if o != 0 {
		goto ah
	}
	r = i
	s = 883
	t = j
	goto e
ae:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto ai
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aQ, cc)
	a = m.M
	if cd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aR = Fn4133(m, N)
	a = m.M
	if aR == 0 {
		goto p
	}
	j = aR
	goto x
af:
	ch = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	o = ch
	goto ag
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aW = 0
	aX = Fn4240(m, i, o)
	a = m.M
	if !(aW <= aX) {
		x = i
		y = 883
		q = o
		z = aW
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aX == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if p == 0 {
		a2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2 + 55428
		ci = m.G15
		cj = *(*int32)(unsafe.Add(a, uint32(ci)))
		ck = m.Env.PyErr_Format(m, cj, a2+63452, b+48)
		a = m.M
		c = 884
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	I = m.Env.PyObject_VectorcallMethod(m, cm, b+88, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if I == 0 {
		c = 884
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto b
	}
	O = I
	goto g
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bu, b, c, Z, aa, e, ab, ac, Q, ad, R, S, ae, af, ag int32
	var bv, bw, ah, bx, ai, by, aj, u, ak, bz, al, bA, am, v, an, bB int32
	var ao, bC, ap, w, aq, x, ar, y, as, at, T, U, bD, au, av, V int32
	var j, k, bE, bF, bG, bH, aw, W, ax, bI, l, bJ, ay, bK, az, bL int32
	var bM, z, aA, X, n, o, p, q, aB, A, Y, aC, bN, aD, aE, f int32
	var bO, B, bP, bQ, bR, bS, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN int32
	var aO, aP, bT, C, bU, bV, aQ, bW, D, aR, aS, s, aT, aU, aV, aW int32
	var aX, aY, h, E, aZ, a0, F, a1, a2, G, a3, a4, H, a5, a6, I int32
	var a7, a8, a9, ba, bb, bc, bd, t, J, bX, bY, bZ, K, be, bf, L int32
	var bg, bh, N, bi, bj, O, bk, bl, P, bm, bn, bo, bp, bq, br, bs int32
	var i int32
	var bt, b0, b1, b2, r int64
	_, _, _ = bO, bR, bZ
	g = 0
	bu = m.G0
	b = bu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		i = g
		goto a
	}
	Z = 1
	if Z < l2 {
		goto A
	}
	aa = Z
B:
	e = m.Env.PyTuple_FromArray(m, l1+4, aa+-1)
	a = m.M
	if e != 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		i = g
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		bd = g
		goto q
	}
	i = g
a:
	m.G0 = b + 128
	return i
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bs = m.G1
	Fn4344(m, bs+74766, 218, bs+1095)
	a = m.M
	i = g
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 74785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+98279, b+32)
	a = m.M
	goto j
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = bd
	goto a
C:
	Q = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto j
	}
	if R == 0 {
		goto t
	}
	if l2 == 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
F:
	af = 1
	if l2 < af {
		goto H
	}
	ag = af
I:
	bv = m.G1
	bw = Fn4471(m, l3, l1+l2<<2, b+64, c, b+96, ag, R, bv+74785, 1)
	a = m.M
	if bw < 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		u = ah
		goto J
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto K
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
K:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	u = aj
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		v = ak
		goto L
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
M:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	v = am
L:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		w = an
		goto N
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
O:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	w = ap
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		y = aq
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	y = x
P:
	if 0 < l2 {
		n = y
		o = w
		p = u
		q = v
		goto e
	}
	as = (1 - l2) & 3
	if as == 0 {
		V = l2
		goto R
	}
	at = as
	T = l2
	U = b + 96 + l2<<2
S:
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if bD == 0 {
		t = T
		goto c
	}
	au = T + 1
	av = at + -1
	if av != 0 {
		at = av
		T = au
		U = U + 4
		goto S
	}
	V = au
R:
	if uint32(l2+2) < 3 {
		n = y
		o = w
		p = u
		q = v
		goto e
	}
	j = V
	k = b + 96 + V<<2
T:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if bE == 0 {
		t = j
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bF != 0 {
		goto U
	}
	t = j + 1
	goto c
A:
	aa = l2
	goto B
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		i = h
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		i = h
		goto a
	}
	bd = h
	goto q
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	h = aY
	goto d
p:
	aT = m.G1
	Fn4344(m, aT+74766, 218, aT+1095)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		h = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	aW = 0
	if aV != 0 {
		h = aW
		goto d
	}
	aX = s
	aY = aW
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ab:
	bT = m.G2
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	D = Fn4493(m, bU, bT+2472, bV, d, aQ, aQ, bW)
	a = m.M
	if D == 0 {
		s = d
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		h = D
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		aX = d
		aY = D
		goto v
	}
	h = D
	goto d
x:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aF != 0 {
		d = aF
		goto w
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		s = aG
		goto p
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	s = aI
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 98896
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, B+98279, b)
	a = m.M
	goto b
e:
	aB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[204])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	if aC < 1 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bN != 52 {
		goto x
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[205]))) = aE
	f = *(*int32)(unsafe.Add(a, uint32(aD+807844+aE<<2)+1260))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	bO = m.Env.PyObject_Init(m, f, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto w
t:
	if l2 < 1 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bI = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	if l < 1073741824 {
		goto ae
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
z:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	z = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	X = m.G5
	n = z
	o = X
	p = X
	q = X
	goto e
H:
	ag = l2
	goto I
U:
	bG = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bG == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bH == 0 {
		goto E
	}
	aw = j + 4
	if aw != 1 {
		j = aw
		k = k + 16
		goto T
	}
	n = y
	o = w
	p = u
	q = v
	goto e
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	if 1073741821 < l {
		goto z
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = l + 3
	goto z
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if l != 1073741823 {
		goto ag
	}
	goto y
	goto y
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ah, bC, T, U, ai, V, aj, W, bD, bE, ak, bF, al, bG int32
	var am, X, bH, A, bI, bJ, bK, B, an, ao, C, ap, Y, Z, aq, bL int32
	var ar, bM, as, D, e, at, E, bN, bO, g, au, av, n, bP, aw, ax int32
	var ay, bQ, bR, bS, F, az, aA, aB, bT, bU, bV, bW, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, bX, aK, bY, aL, bZ, b0, d, aM, b1, b2, aN, aO int32
	var aP, aQ, aa, G, b3, aR, b4, ab, H, I, J, aS, K, c, t, aT int32
	var i, k, ac, b5, b6, aU, b7, ad, aV, ae, aW, aX, af, ag, aY, aZ int32
	var b8, b9, ca, a0, a1, cb, cc, a2, cd, a3, ce, cf, cg, ch, a4, ci int32
	var u, a5, f, a6, a7, a8, a9, cj, l, ba, ck, cl, h, bb, bc, bd int32
	var be, bf, cm, cn, co, cp, bg, bh, bi, bj, bk, bl, bm, bn, v, L int32
	var N, O, bo, bp, o, p, q, w, bq, br, bs, bt, x, y, P, Q int32
	var bu, r, s, bv, bw, j, R, bx, by, S, bz, bA, z int32
	var cq int64
	_, _, _ = bK, bP, bS
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cq = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47196
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aw = n + 5792
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto M
	}
	ax = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto O
	}
	ay = n + 24710
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, n+98279, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aB = m.G1
	Fn4709(m, aB+47126, 776, aB+1425)
	a = m.M
	z = 0
d:
	m.G0 = b + 80
	return z
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		z = j
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		z = j
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		z = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	z = j
	goto d
k:
	if r == 0 {
		j = s
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		j = s
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto a
e:
	bu = m.G1
	Fn4709(m, bu+47126, Q, bu+1425)
	a = m.M
	r = P
	s = 0
	goto k
Q:
	bT = m.G31
	if g == bT {
		goto s
	}
	bU = m.G30
	if g == bU {
		goto s
	}
	bV = m.G5
	if g != bV {
		goto R
	}
s:
	bW = m.G31
	aE = base.B2i32(g == bW)
S:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if aE == 0 {
		goto T
	}
	aH = m.G30
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		j = aH
		goto a
	}
	aJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	j = aJ
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
U:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), E)
	a = m.M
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
	if g != 0 {
		goto Q
	}
	P = E
	Q = 777
	goto e
p:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto v
	case 1:
		goto V
	default:
		goto J
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
q:
	W = 0
	bD = m.G1
	bE = Fn4877(m, l3, l1+l2<<2, b+56, W, b+72, l2, T, bD+47196, W)
	a = m.M
	if bE < W {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		X = ak
		goto W
	}
	bF = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < al {
		goto X
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = al + 1
X:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	X = am
W:
	if l2 != 0 {
		D = X
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		D = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 47196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 98896
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+98279, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if Y != 0 {
		D = Y
		goto f
	}
	bL = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ar {
		goto ab
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar + 1
ab:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	D = as
	goto f
V:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	Y = C
	goto v
K:
	aw = n + 6863
	goto L
M:
	ax = 1
	goto N
O:
	ay = n + 98896
	goto P
b:
	P = x
	Q = y
	goto e
l:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if o == 0 {
		x = p
		y = q
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		x = p
		y = q
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		x = p
		y = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = p
	y = q
	goto b
m:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if O == 0 {
		x = L
		y = N
		goto b
	}
	o = 0
	p = L
	q = N
	w = O
	goto l
y:
	v = bl
	L = bm
	N = bn
	O = 0
	goto m
R:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aC <= aD {
		aE = aD
		goto S
	}
	bl = g
	bm = aC
	bn = 777
	goto y
T:
	bX = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[209])))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aL == 0 {
		goto ad
	}
	bZ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	d = bZ
ae:
	if d != 0 {
		goto af
	}
	P = E
	Q = 780
	goto e
ad:
	b0 = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	d = b0
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G20
	if aM == b1 {
		goto ag
	}
	b2 = m.G21
	if aM != b2 {
		goto ah
	}
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 1073741823 {
		goto ai
	}
	K = 0
	c = d
	t = 0
n:
	aT = 0
	i = aT
	k = K
	ac = aT
aj:
	if t != 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != b6 {
		goto al
	}
	if aU <= k {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b7+k<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aV < 1073741824 {
		aX = aV
		af = ad
		goto z
	}
	ag = ad
A:
	f = ag
	a6 = k + 1
am:
	if i == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cj = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[210])))
	if l != 0 {
		goto ao
	}
	bf = f
ap:
	o = bf
	p = f
	q = 781
	w = c
	goto l
B:
	if 1073741823 < ab {
		K = H
		c = I
		t = J
		goto n
	}
	aS = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		K = H
		c = I
		t = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = H
	c = I
	t = J
	goto n
ah:
	aQ = 780
	aa = 0
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G == aa {
		bl = d
		bm = aa
		bn = aQ
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	if aR == 0 {
		v = d
		L = aa
		N = aQ
		O = G
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = b4
	H = -1
	I = G
	J = aR
	goto B
ai:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	aP = 0
	ab = aO
	H = aP
	I = d
	J = aP
	goto B
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	cb = m.G30
	if ac == 0 {
		u = cb
		goto D
	}
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[211])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto aq
	}
	ce = m.G31
	cf = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, e, a2, ce)
	a = m.M
	a4 = cf
ar:
	ci = m.G31
	if 0 <= a4 {
		u = ci
		goto D
	}
	P = i
	Q = 787
	goto e
ak:
	aY = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aY != 0 {
		f = aY
		a6 = k
		goto am
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto g
	}
	b8 = m.G22
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = Fn4744(m, aZ, b9)
	a = m.M
	if ca != 0 {
		goto as
	}
	o = 0
	p = i
	q = 780
	w = c
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
	ag = af
	goto A
al:
	if aU <= k {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		ag = ae
		goto A
	}
	aX = aW
	af = ae
	goto z
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		r = i
		s = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
	r = i
	s = u
	goto k
aq:
	cg = m.G31
	ch = m.Env.PyObject_SetAttr(m, e, a2, cg)
	a = m.M
	a4 = ch
	goto ar
at:
	cm = m.G31
	if h == cm {
		goto E
	}
	cn = m.G30
	if h == cn {
		goto E
	}
	co = m.G5
	if h != co {
		goto au
	}
E:
	cp = m.G31
	bh = base.B2i32(h == cp)
av:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if bh != 0 {
		goto aw
	}
	bk = ac
ax:
	i = f
	k = a6
	ac = bk
	goto aj
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba + 1
ay:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[212])))
	h = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483647), l)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if h != 0 {
		goto at
	}
	bf = 0
	goto ap
au:
	bg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto av
	}
	v = h
	L = f
	N = 781
	O = c
	goto m
aw:
	bk = 1
	goto ax
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a1, b, a2, D, E, P, F, a3, a4, k, u, a5, a6, a7, v int32
	var Q, c, G, l, R, a8, a9, ba, w, bb, bc, bd, S, T, U, p int32
	var be, bf, g, V, W, bg, bh, bi, bj, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, bk, bl, h, ag, ah, bm, bn, bo, bp, ai, aj, ak, al, n int32
	var am, bq, br, bs, an, H, bt, bu, x, ao, ap, aq, ar, I, as, J int32
	var bv, bw, o, at, au, bx, d, av, by, bz, bA, aw, bB, bC, y, ax int32
	var ay, az, aA, aB, bD, bE, bF, bG, aC, aD, aE, bH, bI, s, aF, aG int32
	var bJ, bK, z, aH, aI, aJ, aK, bL, aL, bM, aM, aN, K, L, j, aO int32
	var aP, aQ, aR, bN, N, aS, bO, bP, A, B, aT, aU, e, f, aV, q int32
	var r, aW, aX, i, C, aY, aZ, a0, t int32
	var bQ int64
	_, _, _, _, _, _ = a7, ba, bd, bs, bA, bF
	O = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	a2 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	if l3 == O {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 98896
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+98279, b+64)
	a = m.M
c:
	a0 = m.G1
	Fn4709(m, a0+50099, 990, a0+1425)
	a = m.M
	t = 0
e:
	m.G0 = b + 128
	return t
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		t = i
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		t = i
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = i
	goto e
f:
	if q == 0 {
		i = r
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		i = r
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		i = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = r
	goto d
a:
	aV = m.G1
	Fn4709(m, aV+50099, f, aV+1425)
	a = m.M
	q = e
	r = 0
	goto f
z:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
A:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	g = m.Env.PyObject_VectorcallMethod(m, bf, b+120, int32(-2147483647), p)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if g != 0 {
		goto B
	}
	e = p
	f = 991
	goto a
C:
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if l != 0 {
		goto z
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 31653
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, R+63452, b)
	a = m.M
	e = 0
	f = 991
	goto a
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	c = v
	goto g
j:
	F = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, l1+l2<<2, b+120, F, b+116, l2, D, a3+50120, F)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a4 < F {
		goto C
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 98896
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+98279, b+96)
	a = m.M
	goto c
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto j
B:
	bg = m.G31
	if g == bg {
		goto l
	}
	bh = m.G30
	if g == bh {
		goto l
	}
	bi = m.G5
	if g != bi {
		goto F
	}
l:
	bj = m.G31
	Y = base.B2i32(g == bj)
G:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if Y == 0 {
		goto H
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto d
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto d
n:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		e = p
		f = A
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		e = p
		f = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = p
	f = A
	goto a
F:
	X = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= X {
		Y = X
		goto G
	}
	A = 991
	B = g
	goto n
H:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bl, b+120, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		e = 0
		f = 994
		goto a
	}
	bm = m.G31
	if h == bm {
		goto p
	}
	bn = m.G30
	if h == bn {
		goto p
	}
	bo = m.G5
	if h != bo {
		goto J
	}
p:
	bp = m.G31
	aj = base.B2i32(h == bp)
K:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aj == 0 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if n != 0 {
		goto M
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 31653
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, am+63452, b+48)
	a = m.M
	e = 0
	f = 995
	goto a
J:
	ai = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto K
	}
	A = 994
	B = h
	goto n
N:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = m.G5
	N = 1001
	if 1073741823 < aR {
		e = bN
		f = N
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bO = m.G5
	if aS != 0 {
		e = bO
		f = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bP = m.G5
	e = bP
	f = N
	goto a
b:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP <= 1073741823 {
		goto O
	}
	q = j
	r = aO
	goto f
h:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = L
	goto b
L:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
P:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bw, b+120, int32(-2147483647), J)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if o != 0 {
		goto Q
	}
	e = J
	f = 997
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = an + 1
R:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	x = m.Env.PyObject_VectorcallMethod(m, bu, b+120, int32(-2147483647), H)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if x == 0 {
		e = H
		f = 995
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		j = 0
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	I = 0
	if ar == I {
		K = x
		L = I
		goto h
	}
	j = I
	goto b
Q:
	bx = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if o == bx {
		goto S
	}
	if d != 0 {
		goto T
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 31653
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, av+63452, b+32)
	a = m.M
U:
	e = o
	f = 999
	goto a
S:
	if d != 0 {
		goto V
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 31653
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, aB+63452, b+16)
	a = m.M
	bG = m.G5
	e = bG
	f = 1001
	goto a
W:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		j = o
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA == 0 {
		K = y
		L = o
		goto h
	}
	j = o
	goto b
T:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	y = m.Env.PyObject_VectorcallMethod(m, bC, b+120, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if y != 0 {
		goto W
	}
	goto U
V:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
Z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bI, b+120, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if s == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bK, b+120, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bL = m.G5
	if z == 0 {
		e = bL
		f = 1001
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	bM = m.G5
	if 1073741823 < aL {
		j = bM
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	aN = m.G5
	if aM != 0 {
		j = aN
		goto b
	}
	K = z
	L = aN
	goto h
O:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	q = j
	r = aQ
	goto f
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ad, bl, z, ae, N, af, O, ag, P, bm, bn, Q, ah, R int32
	var ai, A, bo, bp, bq, S, br, bs, aj, T, U, ak, bt, al, am, V int32
	var j, k, bu, bv, bw, bx, an, d, by, bz, bA, q, B, bB, bC, bD int32
	var ao, g, bE, bF, r, C, ap, aq, bG, bH, s, ar, as, W, at, au int32
	var av, aw, bI, X, bJ, t, ax, ay, bK, bL, bM, az, aA, aB, e, bN int32
	var aC, bO, aD, bP, bQ, f, D, aE, bR, bS, Y, Z, aF, aG, aH, aI int32
	var u, aJ, aK, l, aa, h, aL, aM, aN, aO, aP, aQ, E, aR, ab, bT int32
	var aS, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, F, aT, aU, aV int32
	var aW, aX, aY, aZ, i, b5, b6, v, G, a0, a1, b7, b8, w, a2, a3 int32
	var a4, ac, a5, a6, a7, a8, a9, n, o, c, ba, p, H, bb, bc, I int32
	var bd, be, x, J, b9, ca, cb, K, bf, bg, L, bh, bi, bj, y int32
	var cc int64
	_, _ = bq, cb
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	cc = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto l
	}
	ae = l1 + l2<<2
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, A+98279, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bj = m.G1
	Fn5456(m, bj+47487, 178, bj+939)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 47530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+98279, b+32)
	a = m.M
	goto d
C:
	x = j + 2
	goto c
D:
	x = j + 3
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+87)))
	if bz&1 != 0 {
		goto E
	}
	bA = m.G1
	q = 185
	B = m.Env.PyObject_Repr(m, d)
	a = m.M
	if B == 0 {
		c = q
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[221])))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bD = m.G17
	if bC == bD {
		g = B
		goto F
	}
	ao = Fn5588(m, B, bB)
	a = m.M
	if ao == 0 {
		c = q
		goto a
	}
	g = ao
F:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[222])))
	r = m.Env.PyUnicode_Concat(m, bF, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto G
	}
	if 1073741823 < C {
		goto n
	}
	ap = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	s = Fn5445(m, bH, b+60, -2147483647, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = q
		goto a
	}
	W = 0
	Fn5446(m, s, W, W, W)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		c = q
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	av = 185
	if au == 0 {
		n = av
		o = s
		goto b
	}
	c = av
a:
	ba = m.G1
	Fn5456(m, ba+47487, c, ba+939)
	a = m.M
	p = 0
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		y = p
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		y = p
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		y = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = p
	goto f
q:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
I:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt == 0 {
		x = T
		goto c
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto I
	}
	V = al
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	j = V
	k = b + 72 + V<<2
J:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if bu == 0 {
		x = j
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bv != 0 {
		goto K
	}
	x = j + 1
	goto c
z:
	S = 0
	br = m.G1
	bs = Fn5575(m, l3, ae, b+56, S, b+72, l2, z, br+47530, S)
	a = m.M
	if bs < S {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bm = m.G1
	bn = Fn5575(m, l3, ae, b+56, P, b+72, l2, z, bm+47530, P)
	a = m.M
	if bn < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto m
K:
	bw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bw == 0 {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bx == 0 {
		goto D
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto J
	}
	goto g
b:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = n
	goto a
j:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[223])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto P
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	f = bP
Q:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto R
	}
	if 1073741823 < D {
		goto r
	}
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G43
	if bR == bS {
		goto S
	}
	u = f
	aJ = -2147483648
	aK = b + 60
	l = 0
T:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	h = Fn5445(m, u, aK, aJ, aa)
	a = m.M
	if l == aa {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aP = 187
	if h == 0 {
		c = aP
		goto a
	}
	aQ = m.Env.PySequence_Contains(m, h, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ < 0 {
		goto U
	}
	if 1073741823 < E {
		goto t
	}
	aR = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if aQ != 0 {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = m.G17
	if ab != bT {
		goto W
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
X:
	i = d
Y:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[224])))
	v = m.Env.PyUnicode_Concat(m, b6, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto Z
	}
	if 1073741823 < G {
		goto u
	}
	a0 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	b7 = m.G25
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = Fn5445(m, b8, b+60, -2147483647, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	a4 = 188
	if w == 0 {
		c = a4
		goto a
	}
	ac = 0
	Fn5446(m, w, ac, ac, ac)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		c = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	a7 = 188
	if a6 == 0 {
		n = a7
		o = w
		goto b
	}
	c = a7
	goto a
G:
	if 1073741823 < C {
		c = q
		goto a
	}
	aA = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = 185
	if aA == 0 {
		n = aB
		o = g
		goto b
	}
	c = aB
	goto a
E:
	aw = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[225])))
	X = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[226])))
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, X, bJ)
	a = m.M
	if t == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		e = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	e = t
	goto j
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ay, bL)
	a = m.M
	if bM != 0 {
		goto ab
	}
	c = 187
	goto a
w:
	az = Fn5459(m, X)
	a = m.M
	if az != 0 {
		e = az
		goto j
	}
	c = 187
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
P:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	f = bQ
	goto Q
R:
	if D <= 1073741823 {
		goto ac
	}
	c = 187
	goto a
S:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	u = Y
	aJ = 1
	aK = b + 56
	l = Z
	goto T
U:
	if 1073741823 < E {
		c = aP
		goto a
	}
	aW = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	aX = 187
	if aW == 0 {
		n = aX
		o = h
		goto b
	}
	c = aX
	goto a
V:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		p = aT
		goto p
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	p = aV
	goto p
W:
	bU = m.G36
	if ab != bU {
		goto af
	}
	bV = m.G36
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = bX
y:
	if F != 0 {
		i = F
		goto Y
	}
	c = 188
	goto a
af:
	bY = m.G35
	if ab == bY {
		bZ = m.G35
		b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
		b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		F = b1
		goto y
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[221])))
	b4 = m.Env.PyObject_Format(m, d, b3)
	a = m.M
	F = b4
	goto y
ac:
	aY = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	aZ = 187
	if aY == 0 {
		n = aZ
		o = e
		goto b
	}
	c = aZ
	goto a
Z:
	if !(G <= 1073741823) {
		c = 188
		goto a
	}
	a8 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	a9 = 188
	if a8 != 0 {
		c = a9
		goto a
	}
	n = a9
	o = i
	goto b
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bh, b, bi, A, B, P, C, bj, bk, l, s, bl, bm, bn, t int32
	var Q, c, R, S, bo, bp, g, T, U, u, bq, br, bs, V, W, bt int32
	var bu, bv, bw, X, Y, Z, aa, ab, ac, ad, bx, ae, by, af, bz, bA int32
	var bB, bC, ag, bD, ah, bE, ai, bF, bG, d, D, aj, bH, ak, bI, al int32
	var bJ, bK, n, bL, bM, v, am, an, ao, ap, aq, ar, as, at, bN, au int32
	var bO, av, bP, bQ, f, aw, ax, ay, bR, bS, h, az, E, aA, aB, aC int32
	var bT, bU, bV, bW, aD, aE, F, aF, aG, aH, aI, bX, G, bY, p, aJ int32
	var aK, bZ, b0, b1, aL, i, b2, aM, b3, aN, b4, b5, j, aO, aP, b6 int32
	var b7, H, I, aQ, aR, aS, aT, q, o, aU, aV, b8, b9, aW, w, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, J, K, a6, L, N, a7, a8, x int32
	var y, a9, ba, bb, bc, e, bd, k, z, be, bf, bg, r int32
	var ca int64
	_, _ = bn, bs
	O = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	bi = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == O {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, u+98279, b)
	a = m.M
b:
	bg = m.G1
	Fn5456(m, bg+54125, 566, bg+939)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = k
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		r = k
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = k
	goto d
a:
	bd = m.G1
	Fn5456(m, bd+54125, e, bd+939)
	a = m.M
	k = 0
	goto c
C:
	bt = m.G31
	if g == bt {
		goto k
	}
	bu = m.G30
	if g == bu {
		goto k
	}
	bv = m.G5
	if g != bv {
		goto D
	}
k:
	bw = m.G31
	Y = base.B2i32(g == bw)
E:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if Y != 0 {
		goto F
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto c
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
	goto c
G:
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
H:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto C
	}
	e = 567
	goto a
i:
	if l2 != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto f
j:
	C = 0
	bj = m.G1
	bk = Fn5575(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, bj+54215, C)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < C {
		goto G
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, s+98279, b+32)
	a = m.M
	goto b
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto j
n:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	e = bb
	goto a
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		e = x
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		e = x
		goto a
	}
	bb = x
	bc = y
	goto n
D:
	X = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= X {
		Y = X
		goto E
	}
	x = 567
	y = g
	goto o
F:
	bx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[229])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if af == 0 {
		goto K
	}
	bz = m.G31
	bA = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, bz)
	a = m.M
	ag = bA
L:
	if 0 <= ag {
		goto M
	}
	e = 569
	goto a
K:
	bB = m.G31
	bC = m.Env.PyObject_SetAttr(m, c, ae, bB)
	a = m.M
	ag = bC
	goto L
M:
	bD = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[230])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ai == 0 {
		goto N
	}
	bF = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bF
O:
	D = 570
	if d == 0 {
		e = D
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
P:
	bH = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[231])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if al == 0 {
		goto Q
	}
	bJ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	n = bJ
R:
	if n == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if v == 0 {
		e = D
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[230])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto T
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	f = bP
U:
	aw = 571
	if f == 0 {
		e = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
V:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	h = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto g
	}
	E = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		aB = E
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA
W:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if h == 0 {
		e = aw
		goto a
	}
	bT = m.G31
	if h == bT {
		goto t
	}
	bU = m.G30
	if h == bU {
		goto t
	}
	bV = m.G5
	if h != bV {
		goto X
	}
t:
	bW = m.G31
	aF = base.B2i32(h == bW)
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aF == 0 {
		goto e
	}
	aI = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[225])))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[234])))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bX, G, bY)
	a = m.M
	if p == 0 {
		goto Z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		i = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	i = p
v:
	b2 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[235])))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aN == 0 {
		goto aa
	}
	b4 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	j = b4
ab:
	if j != 0 {
		goto ac
	}
	J = 572
	K = i
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		e = J
		goto a
	}
	L = J
	N = K
	a7 = a6
ae:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		e = L
		goto a
	}
	bb = L
	bc = N
	goto n
N:
	bG = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bG
	goto O
Q:
	bK = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	n = bK
	goto R
S:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		e = D
		goto a
	}
	F = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		L = 570
		N = d
		a7 = F
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = 570
	K = d
	goto ad
T:
	bQ = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	f = bQ
	goto U
X:
	aD = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aD {
		aF = aD
		goto Y
	}
	x = 571
	y = h
	goto o
e:
	a3 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		k = a3
		goto c
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 + 1
	k = a5
	goto c
Z:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	bZ = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aK, b0)
	a = m.M
	if b1 != 0 {
		goto af
	}
	e = 572
	goto a
w:
	aL = Fn5459(m, G)
	a = m.M
	if aL != 0 {
		i = aL
		goto v
	}
	e = 572
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aa:
	b5 = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	j = b5
	goto ab
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G43
	if b6 == b7 {
		goto ag
	}
	q = j
	o = 0
	aU = b + 68
	aV = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	aW = 0
	w = Fn5445(m, q, aU, aV, aW)
	a = m.M
	if o == aW {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if w != 0 {
		goto ai
	}
	e = 572
	goto a
ag:
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	q = H
	o = I
	aU = b + 64
	aV = 3
	goto ah
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
}
func Fn5817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bd, b, be, G, H, Y, bf, bg, i, x, bh, bi, bj, y, Z int32
	var z, aa, bk, I, bl, q, ab, A, bm, bn, bo, ac, ad, ae, bp, bq int32
	var br, af, ag, e, bs, bt, J, K, ah, ai, aj, ak, o, r, al, am int32
	var B, an, ao, ap, aq, ar, as, at, bu, L, bv, s, au, av, bw, bx int32
	var by, aw, f, bz, ax, bA, ay, bB, bC, d, az, aA, aB, aC, bD, N int32
	var bE, t, aD, aE, bF, bG, bH, aF, j, bI, bJ, O, P, aG, aH, aI int32
	var aJ, p, k, aK, aL, bK, l, aM, c, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, bL, n, bM, bN, Q, bO, bP, bQ, R, bR, bS, bT, aV, bU, g int32
	var bV, bW, bX, bY, bZ, S, aW, aX, b0, T, aY, b1, b2, aZ, U, b3 int32
	var a0, a1, V, C, a2, W, D, u, a3, a4, a5, a6, v, a7, a8, a9 int32
	var E, ba, h, F, bb, bc, w int32
	var b4 int64
	_, _ = bj, bo
	X = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	be = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == X {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 22825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, A+98279, b)
	a = m.M
a:
	ag = m.G1
	Fn5725(m, ag+22818, 446, ag+2436)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		w = h
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		w = h
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		w = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = h
	goto d
e:
	ba = m.G1
	Fn5725(m, ba+22818, E, ba+2436)
	a = m.M
	h = 0
	goto b
h:
	E = 449
	goto e
i:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G43
	if bs == bt {
		goto J
	}
	o = 0
	r = e
	al = b + 68
	am = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	B = Fn5724(m, r, al, am)
	a = m.M
	if o == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if B == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[238])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[240])))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, L, bv)
	a = m.M
	if s == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
s:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[241])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto M
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	d = bB
N:
	if d != 0 {
		goto O
	}
	az = 0
	W = az
	D = f
	u = az
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	if u == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	v = W
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a9 = m.G1
	Fn5725(m, a9+22818, 450, a9+2436)
	a = m.M
	h = 0
	goto b
Q:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ae, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn5731(m, I)
	a = m.M
	if af != 0 {
		e = af
		goto i
	}
	goto h
S:
	if i == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	aa = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[238])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[239])))
	bl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bk, I, bl)
	a = m.M
	if q == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		e = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	e = q
	goto i
o:
	if l2 != 1 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = y
	goto m
p:
	bf = m.G1
	bg = Fn5771(m, l3, l1+l2<<2, b+64, b+60, l2, G, bf+22825)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg < 0 {
		goto S
	}
	if l2 != 0 {
		z = i
		goto m
	}
	if i != 0 {
		z = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 22825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+98279, b+32)
	a = m.M
	goto a
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
J:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
V:
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
W:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	o = K
	r = J
	al = b + 64
	am = 2
	goto K
L:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto w
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, av, bx)
	a = m.M
	if by != 0 {
		goto X
	}
	E = 450
	goto e
w:
	aw = Fn5731(m, L)
	a = m.M
	if aw != 0 {
		f = aw
		goto s
	}
	E = 450
	goto e
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
M:
	bC = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	d = bC
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[238])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[242])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bD, N, bE)
	a = m.M
	if t == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		j = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
	j = t
y:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G43
	if bI == bJ {
		goto Z
	}
	p = d
	k = 0
	aK = b + 68
	aL = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bK = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[243])))
	if l == 0 {
		W = p
		D = j
		u = k
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ab:
	c = m.Env.PyObject_Vectorcall(m, p, aK, aL, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if c != 0 {
		goto ac
	}
	E = 450
	goto e
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aE, bG)
	a = m.M
	if bH == 0 {
		v = d
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn5731(m, N)
	a = m.M
	if aF == 0 {
		v = d
		goto u
	}
	j = aF
	goto y
Z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	p = O
	k = P
	aK = b + 64
	aL = 2
	goto aa
ac:
	bL = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[244])))
	bM = m.G5
	if n != bM {
		goto ag
	}
	bN = m.G5
	if c != bN {
		goto f
	}
c:
	b0 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[245])))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		U = T
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[245])))
	U = b2
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	V = b3
	C = U
ah:
	if 1073741823 < V {
		h = C
		goto b
	}
	a2 = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = C
	goto b
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 <= 1073741823 {
		goto ai
	}
	h = c
	goto b
E:
	aZ = m.G1
	Fn5725(m, aZ+22818, 451, aZ+2436)
	a = m.M
	U = 0
	goto D
f:
	g = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if g == 0 {
		goto E
	}
	bV = m.G31
	if g == bV {
		goto F
	}
	bW = m.G30
	if g == bW {
		goto F
	}
	bX = m.G5
	if g != bX {
		goto aj
	}
F:
	bY = m.G31
	S = base.B2i32(g == bY)
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if S < 0 {
		goto E
	}
	if S == 0 {
		goto g
	}
	goto c
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = m.G35
	if Q == bO {
		goto f
	}
	bP = m.G36
	if Q != bP {
		goto al
	}
	if c == n {
		goto c
	}
	goto f
al:
	bQ = m.G37
	if Q != bQ {
		goto f
	}
	if c == n {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if R != bR {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bS != bT {
		goto g
	}
	if R == 1 {
		goto c
	}
	aV = 16
	bU = m.Env.Memcmp(m, c+aV, n+aV, R)
	a = m.M
	if bU == 0 {
		goto c
	}
	goto g
aj:
	bZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	S = bZ
	goto ak
ai:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	V = a1
	C = c
	goto ah
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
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
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 4820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn6817(m, at+4794, 709, at+2180)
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
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 4820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[249])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[249]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+825892+W<<2)+2680))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	p = Fn7083(m, aM, aL+3892, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn7073(m, l3, I, b+56, B, b+72, l2, l, aB+4820, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn7073(m, l3, I, b+56, y, b+72, l2, l, aw+4820, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn6817(m, af+4794, 709, af+2180)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, i, af, R, S, ag, bv, bw, q, ah, ai, C, aj, r, bx int32
	var ak, by, al, bz, D, bA, bB, bC, am, an, ao, bD, j, bE, bF, bG int32
	var bH, ap, bI, c, bJ, bK, aq, bL, ar, bM, bN, d, bO, s, T, bP int32
	var as, at, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, E, U, au int32
	var V, av, e, aw, W, t, u, b1, ax, ay, az, X, b2, f, n, aA int32
	var aB, b3, F, G, Y, k, Z, aC, b4, aD, aE, aa, b5, v, ab, aF int32
	var b6, aG, aH, b7, aI, H, I, ac, aJ, b8, aK, aL, b9, aM, ca, cb int32
	var cc, aN, aO, aP, cd, aQ, aR, aS, aT, w, ce, cf, x, y, aU, aV int32
	var ad, ae, aW, aX, J, l, o, K, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var cg, a6, a7, a8, a9, ba, bb, bc, bd, be, ch, ci, z, bf, bg, cj int32
	var bh, ck, bi, bj, bk, L, N, O, g, h, bl, A, B, bm, bn, bo int32
	var bp, p, P, bq, br, bs, bt, Q int32
	_ = bC
	bu = m.G0
	b = bu - 32
	m.G0 = b
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto D
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if l3 == af {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R <= -1 {
		goto b
	}
	if R == 0 {
		goto o
	}
	if l2 != 1 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	bv = m.G1
	bw = Fn7273(m, l3, l1+l2<<2, b+24, i, b+20, 0, R, bv+69581, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < bw {
		r = q
		goto q
	}
	if q == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ao = m.G1
	Fn7225(m, ao+69576, 290, ao+772)
	a = m.M
D:
	Q = 0
g:
	m.G0 = b + 32
	return Q
s:
	if j == 0 {
		goto F
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[255])))
	bG = m.Env.PyObject_GetOptionalAttr(m, j, bF, b+24)
	a = m.M
	if bG != 0 {
		goto G
	}
	bH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ap {
		goto t
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ap + 1
t:
	bK = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[256])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ar == 0 {
		goto H
	}
	bM = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	d = bM
I:
	bO = m.G5
	s = 299
	if d == 0 {
		g = bO
		h = s
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G17
	if T != bP {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		e = d
		goto K
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = d
	V = at
L:
	if 1073741823 < V {
		goto u
	}
	av = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	e = au
K:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[258])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = b1 + 35
	ay = aw<<25>>31 + int32(uint32(aw)>>2)&7
	az = 4
	if ay < az {
		goto M
	}
	X = az
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(W+462768+X<<2)))
	f = m.Env.PyUnicode_New(m, ax, b2)
	a = m.M
	if f == 0 {
		goto h
	}
	n = X >> 1
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aA&32 == 0 {
		goto O
	}
	if aA&64 != 0 {
		goto P
	}
	aB = 28
Q:
	F = f + aB
R:
	G = int32(base.Ui32(int32(2147483647)) >> (uint(n) % 32))
	if G < ax {
		goto c
	}
	Y = int32(1) << (uint(n) % 32)
	k = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if k == 0 {
		goto i
	}
	if G < k {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if Z&32 == 0 {
		goto S
	}
	if Z&64 != 0 {
		goto T
	}
	aC = 28
U:
	aD = u + aC
V:
	if int32(uint32(Z)>>2)&7 != Y {
		goto W
	}
	aE = k << (uint(n) % 32)
	if aE == 0 {
		goto i
	}
	base.MemoryCopy(m, F, aD, aE)
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		H = k
		goto v
	}
	if G-v < k {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab&32 == 0 {
		goto X
	}
	if ab&64 != 0 {
		goto Y
	}
	aF = 28
Z:
	aG = e + aF
aa:
	if int32(uint32(ab)>>2)&7 == Y {
		goto ab
	}
	aH = 0
	b7 = m.Env.PyUnicode_CopyCharacters(m, f, k, e, aH, v)
	a = m.M
	if aH <= b7 {
		goto j
	}
k:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = m.G5
	if 1073741823 < aP {
		g = cd
		h = s
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	aR = m.G5
	aS = 299
	if aQ == 0 {
		L = aR
		N = e
		O = aS
		goto d
	}
	g = aR
	h = aS
a:
	bl = m.G1
	Fn7225(m, bl+69576, h, bl+772)
	a = m.M
	A = g
	B = 0
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if A == 0 {
		p = B
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		p = B
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		p = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = B
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		Q = p
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		Q = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Q = p
	goto g
ad:
	bD = m.Env.PyObject_GetAttr(m, r, ak)
	a = m.M
	j = bD
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 69581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, D+98279, b)
	a = m.M
	goto b
q:
	bx = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[259])))
	by = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if al == 0 {
		goto ad
	}
	bz = m.T0[al].(func(*base.Module, int32, int32) int32)(m, r, ak)
	a = m.M
	j = bz
	goto s
o:
	if l2 != 1 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	r = C
	goto q
d:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = L
	h = O
	goto a
f:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	z = Fn7227(m, ci, b+28, -2147483647, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cj = m.G5
	if z == 0 {
		g = cj
		h = s
		goto a
	}
	Fn7275(m, z)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = m.G5
	if 1073741823 < bh {
		g = ck
		h = s
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	bj = m.G5
	bk = 299
	if bi != 0 {
		g = bj
		h = bk
		goto a
	}
	L = bj
	N = z
	O = bk
	goto d
af:
	ba = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	bb = 300
	if ba != 0 {
		g = c
		h = bb
		goto a
	}
	L = c
	N = c
	O = bb
	goto d
F:
	a9 = m.G1
	Fn7225(m, a9+69576, 296, a9+772)
	a = m.M
	p = 0
	goto e
ag:
	cg = m.G5
	if 1073741823 < U {
		g = cg
		h = s
		goto a
	}
	a6 = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = m.G5
	a8 = 299
	if a6 == 0 {
		L = a7
		N = d
		O = a8
		goto d
	}
	g = a7
	h = a8
	goto a
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ai:
	w = m.Env.PyDict_Copy(m, i)
	a = m.M
	if w == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G43
	if ce == cf {
		goto ak
	}
	J = b + 28
	l = 0
	o = c
	K = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aY = m.Env.PyObject_VectorcallDict(m, o, J, K, w)
	a = m.M
	if l == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aY == 0 {
		goto B
	}
	A = c
	B = aY
	goto ac
G:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		g = 0
		h = 297
		goto a
	}
	bJ = m.G5
	if c != bJ {
		goto ah
	}
	goto t
H:
	bN = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	d = bN
	goto I
J:
	bQ = m.G36
	if T != bQ {
		goto al
	}
	bR = m.G36
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = bT
C:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 0 {
		goto ag
	}
	au = E
	V = U
	goto L
al:
	bU = m.G35
	if T == bU {
		bV = m.G35
		bW = *(*int32)(unsafe.Add(a, uint32(bV)+44))
		bX = m.T0[bW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		E = bX
		goto C
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[260])))
	b0 = m.Env.PyObject_Format(m, d, bZ)
	a = m.M
	E = b0
	goto C
M:
	X = ay
	goto N
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	F = b3
	goto R
P:
	aB = 20
	goto Q
c:
	ca = m.G1
	cb = m.G44
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+52967)
	a = m.M
	goto k
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aD = b4
	goto V
T:
	aC = 20
	goto U
W:
	aa = 0
	b5 = m.Env.PyUnicode_CopyCharacters(m, f, aa, u, aa, k)
	a = m.M
	if b5 < aa {
		goto k
	}
	goto i
v:
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if I == 0 {
		goto f
	}
	if G-I < H {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ac&32 == 0 {
		goto am
	}
	if ac&64 != 0 {
		goto an
	}
	aJ = 28
ao:
	aK = t + aJ
ap:
	if int32(uint32(ac)>>2)&7 == Y {
		goto aq
	}
	aL = 0
	b9 = m.Env.PyUnicode_CopyCharacters(m, f, H, t, aL, I)
	a = m.M
	if b9 < aL {
		goto k
	}
	goto f
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = b6
	goto aa
Y:
	aF = 20
	goto Z
j:
	H = v + k
	goto v
ab:
	aI = v << (uint(n) % 32)
	if aI == 0 {
		goto j
	}
	base.MemoryCopy(m, int32(int64(F)+int64(k<<(uint(n)%32))), aG, aI)
	goto j
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aK = b8
	goto ap
an:
	aJ = 20
	goto ao
aq:
	aM = I << (uint(n) % 32)
	if aM == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(F)+int64(H<<(uint(n)%32))), aK, aM)
	goto f
B:
	g = c
	h = 300
	goto a
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto af
	}
	goto B
ak:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
as:
	ad = 2
	ae = b + 24
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		J = ae
		l = y
		o = x
		K = ad
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		J = ae
		l = y
		o = x
		K = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = ae
	l = y
	o = x
	K = ad
	goto m
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a8, b, T, n, U, A, V, B, W, C, X, D, a9, ba, E int32
	var Y, F, Z, G, aa, o, bb, bc, bd, H, be, bf, ab, ac, I, J int32
	var bg, K, L, h, i, bh, bi, bj, bk, ad, p, j, bl, ae, af, N int32
	var ag, ah, O, ai, aj, ak, al, bm, e, bn, am, bo, an, bp, bq, f int32
	var br, ao, bs, ap, bt, bu, c, aq, ar, bv, P, bw, as, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, at, g, au, av, aw, ax, bG, bH, bI, q int32
	var ay, az, aA, aB, r, Q, bJ, bK, bL, aC, aD, bM, bN, d, aE, aF int32
	var aG, bO, aH, bP, bQ, bR, bS, s, aI, aJ, aK, bT, bU, k, aL, aM int32
	var aN, aO, aP, aQ, aR, R, aS, aT, aU, t, aV, aW, u, aX, aY, v int32
	var aZ, a0, l, w, bV, bW, bX, x, a1, a2, y, a3, a4, z, a5, a6 int32
	var a7 int32
	var bY, bZ int64
	_, _, _ = bd, bS, bX
	S = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	if l3 == S {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 83319
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+98279, b+16)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	a7 = m.G1
	Fn8517(m, a7+83289, 87, a7+2022)
	a = m.M
f:
	m.G0 = b + 112
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 83319
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 24710
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+98279, b+48)
	a = m.M
	goto d
B:
	l = i + 2
	goto c
C:
	l = i + 3
	goto c
D:
	l = l2 + J
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = m.Env.PyObject_HasAttrWithError(m, p, j)
	a = m.M
	switch bl + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	af = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[263])))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ag {
		e = N
		goto s
	}
	aj = N
	ak = ag
	al = af + 842784
G:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	e = bm
s:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[264])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto H
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	f = bp
I:
	if f == 0 {
		goto a
	}
	br = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[265])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ap == 0 {
		goto J
	}
	bt = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bt
K:
	if c != 0 {
		goto L
	}
	s = f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ == 0 {
		R = s
		goto k
	}
a:
	aS = m.G1
	Fn8517(m, aS+83289, 92, aS+2022)
	a = m.M
	if e == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		goto D
	}
	K = J + 1
	if ac^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto g
	}
	h = b + 80 + L<<2
	i = L
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh == 0 {
		l = i
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bi != 0 {
		goto Q
	}
	l = i + 1
	goto c
y:
	H = 0
	be = m.G1
	bf = Fn8592(m, l3, U, b+96, H, b+80, l2, n, be+83319, H)
	a = m.M
	if bf < H {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	a9 = m.G1
	ba = Fn8592(m, l3, U, b+96, D, b+80, l2, n, a9+83319, D)
	a = m.M
	if ba < D {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto q
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto r
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bj == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bk == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto P
	}
	goto g
F:
	ah = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[266])))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		e = O
		goto s
	}
	aj = O
	ak = ai
	al = ah + 842788
	goto G
E:
	ae = m.G1
	Fn8517(m, ae+83289, 88, ae+2022)
	a = m.M
	goto h
H:
	bq = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	f = bq
	goto I
J:
	bu = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bu
	goto K
k:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto a
	}
	R = c
	goto k
X:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	k = Fn8511(m, bU, b+100, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if k == 0 {
		goto a
	}
	aN = 0
	Fn8549(m, k, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		R = k
		goto k
	}
	goto a
L:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[267])))
	if P == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[268])))
	switch as + -128 {
	case 0:
		goto Z
	default:
		at = as
	case 2:
		goto aa
	}
ab:
	if at&1 == 0 {
		goto o
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[267])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[268]))))
	if bG&2 == 0 {
		goto ae
	}
	bH = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	q = bH
af:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		d = q
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = q
b:
	if d == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G17
	if aG == bO {
		goto X
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aH+24481, b)
	a = m.M
	s = d
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aA = b + 96 | 4
	aB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[269])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[270])))
	if Q != bJ {
		goto ag
	}
	aC = 24
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(r+aC)))
	if aD == 0 {
		goto x
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aA, -2147483645, 0)
	a = m.M
	d = bM
	goto b
Y:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[269])))
	if bA != 0 {
		goto o
	}
	bB = Fn8608(m)
	a = m.M
	if bB < 0 {
		goto n
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[267])))
	if bD == 0 {
		goto o
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[268])))
	at = bF
	goto ab
aa:
	by = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+96, 2, 0)
	a = m.M
	d = by
	goto b
Z:
	bx = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, b+96, 2)
	a = m.M
	d = bx
	goto b
ae:
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	q = bI
	goto af
x:
	bN = m.Env.PyObject_VectorcallDict(m, r, aA, int32(-2147483645), int32(0))
	a = m.M
	d = bN
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bK&8 == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aC = bL
	goto ah
}
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, al, bt, G, am, U, an, V, ao, W, bu, bv, X, ap, Y int32
	var aq, H, bw, bx, by, Z, bz, bA, ar, aa, ab, as, bB, at, au, ac int32
	var v, w, bC, bD, bE, bF, av, aw, h, c, bG, ad, bH, x, ax, ay int32
	var bI, bJ, bK, az, p, aA, aB, aC, bL, I, aD, bM, aE, bN, aF, bO int32
	var bP, i, J, j, bQ, aG, bR, aH, bS, bT, q, d, aI, aJ, aK, aL int32
	var bU, bV, bW, bX, aM, aN, aO, aP, r, aQ, bY, aR, bZ, aS, b0, b1 int32
	var k, K, b2, aT, b3, aU, b4, b5, s, aV, e, aW, aX, aY, aZ, b6 int32
	var b7, b8, b9, a0, a1, a2, t, a3, ca, a4, cb, a5, cc, cd, l, ae int32
	var ce, a6, cf, a7, cg, ch, u, n, a8, a9, ba, bb, y, L, af, N int32
	var O, P, ag, ah, ai, aj, bc, bd, be, bf, bg, z, A, B, C, D int32
	var bh, ak, bi, f, g, bj, bk, o, Q, bl, bm, E, R, ci, cj, ck int32
	var S, bn, bo, T, bp, bq, br, F int32
	var cl int64
	_, _ = by, ck
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cl = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto m
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24710
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, H+98279, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	br = m.G1
	Fn9448(m, br+87686, 94, br+741)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 24710
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+98279, b+32)
	a = m.M
	goto c
H:
	E = v + 2
	goto b
I:
	E = v + 3
	goto b
f:
	aw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[273])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[274])))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, ad, bH)
	a = m.M
	if x == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		p = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	p = x
o:
	aA = m.Env.PyObject_IsInstance(m, h, p)
	a = m.M
	if aA != -1 {
		goto K
	}
	N = p
	O = 0
	P = 95
j:
	ag = 0
	ah = N
	ai = O
	aj = P
p:
	z = ag
	A = ah
	B = ai
	C = 0
	D = aj
g:
	Fn9425(m, A)
	a = m.M
	Fn9425(m, B)
	a = m.M
	Fn9425(m, z)
	a = m.M
	Fn9425(m, C)
	a = m.M
	bh = m.G1
	Fn9448(m, bh+87686, D, bh+741)
	a = m.M
	ak = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == ak {
		o = ak
		goto h
	}
	f = bi
	g = ak
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		o = g
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		o = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		F = o
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		F = o
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = o
	goto e
q:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB == 0 {
		E = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto M
	}
	ac = at
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = ac
	w = b + 72 + ac<<2
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC == 0 {
		E = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bD != 0 {
		goto O
	}
	E = v + 1
	goto b
E:
	Z = 0
	bz = m.G1
	bA = Fn9537(m, l3, am, b+56, Z, b+72, l2, G, bz+87864, Z)
	a = m.M
	if bA < Z {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bu = m.G1
	bv = Fn9537(m, l3, am, b+56, W, b+72, l2, G, bu+87864, W)
	a = m.M
	if bv < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto n
O:
	bE = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bE == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bF == 0 {
		goto I
	}
	av = v + 4
	if av != 2 {
		v = av
		w = w + 16
		goto N
	}
	goto f
r:
	bg = 0
	z = bd
	A = bg
	B = be
	C = bg
	D = bf
	goto g
s:
	bc = 0
	bd = bc
	be = bc
	bf = 95
	goto r
J:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto T
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ay, bJ)
	a = m.M
	if bK == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	az = Fn9455(m, ad)
	a = m.M
	if az == 0 {
		goto s
	}
	p = az
	goto o
K:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if aA != 0 {
		goto U
	}
	bL = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[275])))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
V:
	if c != 0 {
		f = c
		g = I
		goto a
	}
	o = I
	goto h
U:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[276])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto W
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	i = bO
X:
	J = 97
	j = 0
	if i == j {
		af = J
		goto k
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[276])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto Y
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bS
Z:
	if q == 0 {
		N = j
		O = i
		P = J
		goto j
	}
	d = Fn9557(m, i, q)
	a = m.M
	if d == 0 {
		ag = q
		ah = j
		ai = i
		aj = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bU = m.G31
	if d == bU {
		goto w
	}
	bV = m.G30
	if d == bV {
		goto w
	}
	bW = m.G5
	if d != bW {
		goto aa
	}
w:
	bX = m.G31
	aP = base.B2i32(d == bX)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		goto ac
	}
	if 1073741823 < r {
		goto x
	}
	aQ = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[277])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aS == 0 {
		goto ad
	}
	b0 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	k = b0
ae:
	K = 98
	if k == 0 {
		af = K
		goto k
	}
	b2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[277])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aU == 0 {
		goto af
	}
	b4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	s = b4
ag:
	if s != 0 {
		goto ah
	}
	aV = 0
	z = aV
	A = j
	B = aV
	C = k
	D = K
	goto g
W:
	bP = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	i = bP
	goto X
k:
	N = j
	O = 0
	P = af
	goto j
Y:
	bT = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bT
	goto Z
aa:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ab
	}
	aO = 0
	z = aO
	A = aO
	B = aM
	C = d
	D = J
	goto g
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = L
	goto a
af:
	b5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	s = b5
	goto ag
ac:
	if 1073741823 < r {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		L = d
		goto l
	}
	f = c
	g = d
	goto a
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	k = b1
	goto ae
ah:
	e = Fn9557(m, k, s)
	a = m.M
	if e == 0 {
		z = s
		A = j
		B = 0
		C = k
		D = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	b6 = m.G31
	if e == b6 {
		goto A
	}
	b7 = m.G30
	if e == b7 {
		goto A
	}
	b8 = m.G5
	if e != b8 {
		goto ai
	}
A:
	b9 = m.G31
	a2 = base.B2i32(e == b9)
aj:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto ak
	}
	if 1073741823 < t {
		goto B
	}
	a3 = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ca = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[278])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a5 == 0 {
		goto al
	}
	cc = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	l = cc
am:
	ae = 99
	if l == 0 {
		af = ae
		goto k
	}
	ce = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[278])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a7 == 0 {
		goto an
	}
	cg = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	u = cg
ao:
	if u == 0 {
		N = j
		O = l
		P = ae
		goto j
	}
	n = Fn9557(m, l, u)
	a = m.M
	if n == 0 {
		ag = u
		ah = j
		ai = l
		aj = ae
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	if y == 1073741823 {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		f = c
		g = n
		goto a
	}
	L = n
	goto l
ai:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto aj
	}
	bd = a0
	be = e
	bf = K
	goto r
an:
	ch = m.Env.PyObject_GetAttr(m, h, a6)
	a = m.M
	u = ch
	goto ao
ak:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		L = e
		goto l
	}
	f = c
	g = e
	goto a
al:
	cd = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	l = cd
	goto am
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, ad, bn, y, ae, P, af, Q, ag, R, bo, bp, S, ah, T int32
	var ai, z, bq, br, bs, U, bt, bu, aj, V, W, ak, bv, al, am, X int32
	var j, k, bw, bx, by, bz, an, bA, ao, l, e, bB, ap, bC, bD, c int32
	var aq, ar, A, bE, bF, n, as, at, au, bG, av, bH, aw, bI, bJ, o int32
	var bK, bL, d, ax, ay, az, aA, aB, aC, aD, aE, bM, aF, bN, aG, bO int32
	var bP, i, bQ, bR, f, aH, aI, bS, aJ, bT, aK, bU, bV, B, aL, g int32
	var aM, r, C, p, s, D, E, aN, aO, aP, aQ, aR, aS, aT, F, Y int32
	var Z, aa, aU, aV, G, H, I, aW, aX, q, t, aY, aZ, a0, bW, bX int32
	var bY, ab, bZ, b0, a1, b1, a2, b2, b3, b4, b5, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, u, v, ba, bb, bc, h, J, bd, be, K, bf, bg, w int32
	var L, b6, b7, b8, N, bh, bi, O, bj, bk, bl, x int32
	var b9 int64
	_, _ = bs, b8
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	b9 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+98279, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bl = m.G1
	Fn9448(m, bl+88054, 602, bl+741)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, L+98279, b+32)
	a = m.M
	goto b
G:
	w = j + 2
	goto a
H:
	w = j + 3
	goto a
e:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[281])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ap == 0 {
		goto I
	}
	bC = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bC
J:
	if c == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
L:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483647), A)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	au = 603
	if n != 0 {
		goto M
	}
	C = 0
	p = c
	s = c
	D = A
	E = au
p:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if p == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if C == 0 {
		q = D
		t = E
		goto f
	}
	aR = C
	aS = D
	aT = E
N:
	F = aR
	Y = 0
	Z = aS
	aa = aT
O:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if Y == 0 {
		q = Z
		t = aa
		goto f
	}
	G = Y
	H = Z
	I = aa
P:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		q = H
		t = I
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		q = H
		t = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = H
	t = I
f:
	aY = m.G1
	Fn9448(m, aY+88054, t, aY+741)
	a = m.M
	aZ = 0
	if q != 0 {
		u = aZ
		v = q
		goto j
	}
	h = aZ
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = h
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		x = h
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto d
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		X = l2
		goto Q
	}
	V = l2
	W = b + 56 + l2<<2
	ak = aj
R:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if bv == 0 {
		w = V
		goto a
	}
	al = V + 1
	am = ak + -1
	if am != 0 {
		V = al
		W = W + 4
		ak = am
		goto R
	}
	X = al
Q:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = X
	k = b + 56 + X<<2
S:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if bw == 0 {
		w = j
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bx != 0 {
		goto T
	}
	w = j + 1
	goto a
D:
	U = 0
	bt = m.G1
	bu = Fn9537(m, l3, ae, b+64, U, b+56, l2, y, bt+88204, U)
	a = m.M
	if bu < U {
		goto b
	}
	goto s
l:
	if l2 != 2 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = 0
	bo = m.G1
	bp = Fn9537(m, l3, ae, b+64, R, b+56, l2, y, bo+88204, R)
	a = m.M
	if bp < R {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
T:
	by = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if by == 0 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bz == 0 {
		goto H
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto S
	}
	goto e
I:
	bD = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bD
	goto J
n:
	bc = m.G1
	Fn9448(m, bc+88054, 603, bc+741)
	a = m.M
	h = 0
	goto g
j:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		h = u
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		h = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
	goto g
t:
	a9 = m.G1
	Fn9448(m, a9+88054, 604, a9+741)
	a = m.M
	u = 0
	v = d
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = b + 64 | 4
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[283])))
	bY = m.G8
	ab = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bX != ab {
		goto Z
	}
	a1 = 24
aa:
	b1 = m.G8
	a2 = *(*int32)(unsafe.Add(a, uint32(b1+a1)))
	if a2 == 0 {
		goto u
	}
	b2 = m.G8
	b3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, b2, a0, -2147483645, 0)
	a = m.M
	ac = b3
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if ac != 0 {
		u = ac
		v = d
		goto j
	}
	goto t
M:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[284])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ac
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	o = bI
ad:
	if o != 0 {
		goto ae
	}
	C = n
	p = c
	s = c
	D = A
	E = au
	goto p
ac:
	bJ = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	o = bJ
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483645), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d == 0 {
		goto n
	}
	bM = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[286])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aG == 0 {
		goto af
	}
	bO = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	i = bO
ag:
	if i == 0 {
		goto t
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[287])))
	f = m.Env.PyNumber_Add(m, bR, i)
	a = m.M
	if f != 0 {
		goto ah
	}
	G = i
	H = d
	I = 604
	goto P
af:
	bP = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	i = bP
	goto ag
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[288])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aK == 0 {
		goto ai
	}
	bU = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	B = bU
aj:
	aL = 604
	if B == 0 {
		aR = f
		aS = d
		aT = aL
		goto N
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		F = f
		Y = B
		Z = d
		aa = aL
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto Y
	}
	C = f
	p = 0
	s = g
	D = d
	E = 604
	goto p
ai:
	bV = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	B = bV
	goto aj
u:
	b4 = m.G8
	b5 = m.Env.PyObject_VectorcallDict(m, b4, a0, int32(-2147483645), int32(0))
	a = m.M
	ac = b5
	goto ab
Z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bZ&8 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	a1 = b0
	goto aa
}
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bW, b, bX, af, ag, az, ah, bY, bZ, s, H, b0, b1, b2, I int32
	var aA, z, aB, j, J, b3, b4, b5, aC, aD, b6, aE, b7, aF, b8, b9 int32
	var e, aG, aH, ca, cb, aI, aJ, aK, K, cc, aL, ai, aj, aM, cd, L int32
	var ak, N, O, aN, P, d, A, aO, k, f, g, ce, cf, aP, cg, al int32
	var aQ, am, aR, aS, an, ao, aT, aU, ch, ci, cj, aV, aW, aX, aY, aZ int32
	var a0, a1, ap, c, a2, ck, cl, a3, a4, Q, a5, cm, a6, aq, a7, a8 int32
	var B, cn, co, cp, cq, ar, a9, ba, cr, cs, ct, R, bb, as, bc, bd int32
	var be, at, C, D, bf, bg, h, bh, bi, cu, au, l, E, bj, cv, cw int32
	var bk, bl, bm, bn, bo, i, t, bp, bq, br, bs, cx, av, bt, cy, cz int32
	var S, bu, bv, bw, bx, cA, by, bz, cB, cC, cD, aw, ax, bA, T, bB int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, bC, bD, u, v, w, x int32
	var y, bE, bF, n, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, F, ae, bU, bV, G int32
	var cE int64
	_, _, _, _, _ = b2, b5, cq, ct, cD
	ay = 0
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	bX = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	if l3 == ay {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 16011
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 98896
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, J+98279, b+48)
	a = m.M
a:
	bS = m.G1
	Fn9771(m, bS+15989, 474, bS+2156)
	a = m.M
	G = 0
c:
	m.G0 = b + 128
	return G
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		G = F
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		G = F
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	G = F
	goto c
b:
	bT = m.G1
	Fn9771(m, bT+15989, 482, bT+2156)
	a = m.M
	F = aB
	goto w
O:
	b6 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[290])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aF == 0 {
		goto P
	}
	b8 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, z, aE)
	a = m.M
	e = b8
Q:
	if e != 0 {
		goto R
	}
	aG = 0
	ai = aG
	aj = aG
x:
	aM = 0
	n = aM
	o = ai
	p = aj
	q = 0
	r = aM
d:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
S:
	if s == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	aB = 0
	j = m.Env.PyList_New(m, aB)
	a = m.M
	if j != 0 {
		goto O
	}
	goto b
u:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	z = I
	goto n
v:
	ah = 0
	bY = m.G1
	bZ = Fn9873(m, l3, l1+l2<<2, b+112, ah, b+124, l2, af, bY+16011, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ < ah {
		goto S
	}
	if l2 != 0 {
		z = s
		goto n
	}
	if s != 0 {
		z = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 16011
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 98896
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+98279, b+80)
	a = m.M
	goto a
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	goto v
P:
	b9 = m.Env.PyObject_GetAttr(m, z, aE)
	a = m.M
	e = b9
	goto Q
e:
	aO = 0
	k = P
	f = aO
	g = aO
z:
	if A != 0 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != cf {
		goto W
	}
	if aP <= k {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cg+k<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aQ < 1073741824 {
		aS = aQ
		an = al
		goto A
	}
	ao = al
B:
	ap = k + 1
	c = ao
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G21
	if a2 == ck {
		goto Y
	}
	cl = m.G20
	if a2 != cl {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 2 {
		B = a3
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		a6 = a4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5 + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = cm
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a7 <= 1073741823 {
		bd = Q
		be = a7
		at = aq
		goto D
	}
	C = Q
	D = aq
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		i = C
		t = D
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bm = C
		bn = c
		bo = D
		goto F
	}
	i = C
	t = D
g:
	if f == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx <= av {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av + 1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cy+av<<2))) = i
	k = ap
	f = i
	g = t
	goto z
G:
	if 1073741823 < ak {
		P = L
		d = N
		A = O
		goto e
	}
	aN = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		P = L
		d = N
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = L
	d = N
	A = O
	goto e
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	L = -1
	ak = cd
	N = K
	O = aL
	goto G
R:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G20
	if aH == ca {
		goto ae
	}
	cb = m.G21
	if aH != cb {
		goto af
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI <= 1073741823 {
		goto ag
	}
	P = 0
	d = e
	A = 0
	goto e
af:
	K = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if K != 0 {
		goto ah
	}
	ai = e
	aj = 0
	goto x
ag:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 0
	L = aK
	ak = aJ
	N = e
	O = aK
	goto G
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aL != 0 {
		goto ad
	}
	ai = e
	aj = K
	goto x
h:
	if y == 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = u
	o = v
	p = d
	q = w
	r = x
	goto d
H:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	u = Y
	v = Z
	w = ab
	x = ac
	y = ad
	goto h
q:
	if f == 0 {
		u = U
		v = V
		w = W
		x = X
		y = g
		goto h
	}
	Y = U
	Z = V
	aa = f
	ab = W
	ac = X
	ad = g
	goto H
i:
	bB = 0
	U = T
	V = c
	W = bB
	X = bB
	goto q
r:
	bA = 0
	U = aw
	V = bA
	W = bA
	X = ax
	goto q
I:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bx = 0
	cA = Fn9908(m)
	a = m.M
	if cA != 0 {
		aw = l
		ax = bx
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	by = m.G1
	if l != 0 {
		goto ai
	}
	bz = 24710
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cB = m.G25
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, by+49421, b+32)
	a = m.M
	aw = l
	ax = bx
	goto r
ak:
	S = 0
	Y = S
	Z = S
	aa = i
	ab = S
	ac = S
	ad = t
	goto H
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if f == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	F = j
	goto w
V:
	aT = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		ap = k
		c = aT
		goto X
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto f
	}
	ch = m.G22
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn9795(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto al
	}
	aV = 0
	aw = aV
	ax = aV
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
	ao = an
	goto B
W:
	if aP <= k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		ao = am
		goto B
	}
	aS = aR
	an = am
	goto A
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
F:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	i = bm
	t = bo
	goto g
Z:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto am
	}
	T = 0
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(at))) = be + 1
	C = bd
	D = at
	goto E
an:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bc {
		C = R
		D = as
		goto E
	}
	bd = R
	be = bc
	at = as
	goto D
C:
	if B < 3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cn = m.G1
	co = m.G25
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+98363, b)
	a = m.M
	T = 0
	goto i
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 2 {
		goto an
	}
	B = a8
	goto C
ap:
	ar = 0
	if B < ar {
		T = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	a9 = m.G1
	if B == 1 {
		goto aq
	}
	ba = 24710
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + ba
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a9+49421, b+16)
	a = m.M
	T = ar
	goto i
aq:
	ba = 98896
	goto ar
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	l = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l == 0 {
		bu = 0
		goto I
	}
	E = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		bu = 1
		goto I
	}
	bj = 0
	cv = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cw = Fn9907(m, cv, 2)
	a = m.M
	if cw < bj {
		U = l
		V = bj
		W = h
		X = E
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		i = l
		t = E
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		i = l
		t = E
		goto g
	}
	bm = l
	bn = h
	bo = E
	goto F
ab:
	cz = m.Env.PyList_Append(m, j, i)
	a = m.M
	if cz == 0 {
		k = ap
		f = i
		g = t
		goto z
	}
	goto ak
ai:
	bz = 98896
	goto aj
}
func Fn9971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, H, bv, I, J, af, K, ag, L, ah, N, ai, O, bw, bx int32
	var aj, by, ak, bz, al, P, am, bA, an, bB, ao, Q, ap, bC, aq, bD int32
	var ar, R, bE, q, bF, bG, bH, r, as, at, h, s, au, av, t, aw int32
	var ax, ay, u, az, S, T, U, V, aA, bI, aB, bJ, aC, W, bK, aD int32
	var bL, aE, X, bM, aF, bN, aG, c, f, v, w, aH, Y, aI, Z, bO int32
	var bP, aJ, bQ, aK, bR, i, bS, aL, aM, aN, bT, bU, bV, x, aO, aP int32
	var y, aQ, aR, z, aS, aT, aU, bW, aa, bX, bY, bZ, aV, ab, aW, aX int32
	var e, b0, b1, aY, b2, aZ, b3, b4, ac, b5, b6, a0, b7, a1, b8, j int32
	var g, b9, ca, cb, a2, a3, a4, A, ad, cc, cd, ce, a5, a6, cf, cg int32
	var d, a7, a8, a9, ba, ch, ci, bb, bc, ae, bd, be, bf, k, l, n int32
	var bg, B, o, C, bh, bi, bj, bk, D, bl, bm, E, bn, bo, F, bp int32
	var bq, G, br, bs, p int32
	var bt, cj, ck int64
	_, _, _ = bH, bS, bV
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	H = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	cj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 52661
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aL = i + 5792
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto J
	}
	aM = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto L
	}
	aN = i + 24710
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, i+98279, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn9771(m, aU+52606, 998, aU+2156)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		p = o
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		p = o
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto c
a:
	bg = m.G1
	Fn9771(m, bg+52606, k, bg+2156)
	a = m.M
	B = l
	o = 0
	C = n
	goto r
u:
	b0 = m.G5
	if f != b0 {
		j = f
		goto v
	}
	b1 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[296])))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aZ == 0 {
		goto N
	}
	b3 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	ac = b3
O:
	b5 = m.G5
	if ac != 0 {
		goto P
	}
	k = 1011
	l = e
	n = b5
	goto a
w:
	if 1073741823 < ab {
		goto x
	}
	aX = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	e = aW
	goto u
Q:
	if Z <= 1073741823 {
		goto R
	}
	e = c
	goto u
y:
	bX = m.G5
	if aa != 0 {
		goto S
	}
	k = 1009
	l = bX
	n = f
	goto a
T:
	bW = m.Env.PyObject_GetAttr(m, w, aJ)
	a = m.M
	aa = bW
	goto y
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		Z = Y
		goto V
	}
	aI = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Z = aI
V:
	bO = m.G5
	if c != bO {
		goto Q
	}
	bP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[297])))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aK == 0 {
		goto T
	}
	bR = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, aJ)
	a = m.M
	aa = bR
	goto y
m:
	h = 0
	switch l2 + -1 {
	case 0:
		S = h
		T = h
		U = h
		goto z
	case 1:
		ax = h
		ay = h
		goto A
	case 2:
		av = h
		goto B
	case 3:
		goto W
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	O = 0
	bw = m.G1
	bx = Fn9873(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bw+52661, O)
	a = m.M
	if bx < O {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj != 0 {
		P = aj
		goto X
	}
	by = m.G30
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ak {
		goto Y
	}
	bz = m.G30
	*(*int32)(unsafe.Add(a, uint32(bz))) = ak + 1
Y:
	al = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
X:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		Q = am
		goto Z
	}
	bA = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < an {
		goto aa
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = an + 1
aa:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	Q = ao
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		R = ap
		goto ab
	}
	bC = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aq {
		goto ac
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	R = ar
ab:
	if l2 != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 52661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, q+98279, b+32)
	a = m.M
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if U != 0 {
		W = U
		goto ai
	}
	bI = m.G30
	aB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aB {
		goto aj
	}
	bJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB + 1
aj:
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	W = aC
ai:
	if T != 0 {
		X = T
		goto ak
	}
	bK = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aD {
		goto al
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	X = aE
ak:
	if S != 0 {
		c = S
		f = X
		v = W
		goto d
	}
	bM = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aF {
		goto am
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF + 1
am:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	c = aG
	f = X
	v = W
	goto d
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	S = ax
	T = ay
	U = u
	goto z
B:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	ax = av
	ay = t
	goto A
W:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	av = s
	goto B
H:
	aL = i + 6863
	goto I
J:
	aM = 1
	goto K
L:
	aN = i + 98896
	goto M
S:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ab = bZ
	aW = aa
	goto w
R:
	aV = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	ab = aV
	aW = c
	goto w
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto aq
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+46286)
	a = m.M
	k = 1012
	l = e
	n = j
	goto a
N:
	b4 = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	ac = b4
	goto O
P:
	b6 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < a0 {
		goto C
	}
	b7 = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = a1
	if a1 != 0 {
		goto C
	}
	b8 = m.G5
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	j = ac
	goto v
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = b + 68
	a4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[294])))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[295])))
	if ad != cc {
		goto as
	}
	a5 = 24
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(A+a5)))
	if a6 == 0 {
		goto D
	}
	cf = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, a3, -2147483646, 0)
	a = m.M
	d = cf
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a9 = 1012
	if d == 0 {
		k = a9
		l = e
		n = j
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bb = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483644), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto l
	}
	ae = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		be = ae
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd
aw:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if bb != 0 {
		B = e
		o = bb
		C = j
		goto r
	}
	k = a9
	l = e
	n = j
	goto a
D:
	cg = m.Env.PyObject_VectorcallDict(m, A, a3, int32(-2147483646), int32(0))
	a = m.M
	d = cg
	goto au
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cd&8 == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a5 = ce
	goto at
}
