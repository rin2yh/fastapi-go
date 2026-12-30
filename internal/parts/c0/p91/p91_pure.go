//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p90"
	"unsafe"
)

func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = Fn524(m, l3, l1+l2<<2, b+64, 0, b+56, aa, G, bj+80408, ab)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, D+122397, b+32)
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
	Fn388(m, bg+80307, 158, bg+2351)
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
	Fn388(m, a3+80307, 160, a3+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 80408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+122397, b)
	a = m.M
	goto e
f:
	aW = m.G1
	Fn388(m, aW+80307, A, aW+2351)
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
	am = Fn410(m, P)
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
	ap = Fn410(m, Q)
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
	ar = Fn531(m, c, x)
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
	e = Fn399(m, s, aG, aH)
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
	ax = Fn531(m, c, 0)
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
	Fn388(m, aT+80307, 161, aT+2351)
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
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, bT, b, c, bU, bV, al, bW, bX, bY, bZ, R, am, b0, b1, F int32
	var an, b2, S, b3, v, ao, ap, b4, b5, b6, aq, f, b7, ar, b8, as int32
	var b9, ca, d, G, at, au, av, cb, aw, T, cc, ax, cd, ce, g, ay int32
	var cf, az, cg, aA, ch, ci, h, aB, aC, cj, aD, U, ck, aE, cl, cm int32
	var j, aF, cn, co, V, W, aG, aH, aI, aJ, q, k, aK, aL, cp, cq int32
	var l, aM, w, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cr, X, H, a0, a1, Y, Z, aa, a2, a3, i, e, I, J, cs, a4 int32
	var ab, ct, a5, cu, cv, n, cw, cx, ac, ad, a6, a7, a8, a9, ba, r int32
	var bb, o, cy, p, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var x, bo, bp, bq, br, bs, ae, af, ag, ah, s, t, bt, bu, bv, bw int32
	var bx, by, K, bz, bA, ai, aj, bB, bC, bD, bE, L, N, O, P, Q int32
	var y, z, A, B, C, D, E, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, u, cz, bR, cA, bS int32
	ak = 0
	bT = m.G0
	b = bT - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bU {
	case 0:
		goto I
	case 1:
		goto J
	default:
		bS = ak
	}
K:
	m.G0 = b + 32
	return bS
q:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = cA
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto q
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cz == 0 {
		goto a
	}
	Fn2880(m, 0)
	a = m.M
	bR = m.G1
	Fn2373(m, bR+45869, u, bR+2228)
	a = m.M
	goto a
r:
	if B == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		u = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		u = A
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		u = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = A
	goto b
c:
	y = 0
	z = L
	A = N
	B = F
	C = O
	D = P
	E = Q
	goto r
s:
	L = bB
	N = bC
	O = bD
	P = bE
	Q = 0
	goto c
i:
	aj = 0
	bB = aj
	bC = ai
	bD = aj
	bE = aj
	goto s
t:
	ai = 558
	goto i
L:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	if K == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
j:
	if t == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bv = 0
	if s == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	by = 0
	y = ae
	z = by
	A = af
	B = ag
	C = ah
	D = bv
	E = by
	goto r
m:
	cs = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a5 == 0 {
		goto M
	}
	cu = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ab, a4)
	a = m.M
	n = cu
N:
	if n != 0 {
		goto O
	}
	ae = i
	af = 561
	ag = e
	ah = 0
	s = I
	t = J
	goto j
J:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	if l2 != 0 {
		goto P
	}
	ae = 0
	af = 558
	ag = aa
	ah = a2
	s = Y
	t = Z
	goto j
I:
	bV = m.G5
	if l2 == bV {
		goto Q
	}
	al = 553
	if l2 == 0 {
		u = al
		goto b
	}
	bW = m.G1
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+77816)
	a = m.M
	u = al
	goto b
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		F = R
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	F = b1
R:
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, S, b3)
	a = m.M
	if v == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		f = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	f = v
u:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = b9
U:
	G = 558
	if d != 0 {
		goto V
	}
	at = 0
	bB = f
	bC = G
	bD = at
	bE = at
	goto s
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ap, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn2376(m, S)
	a = m.M
	if aq == 0 {
		goto t
	}
	f = aq
	goto u
T:
	ca = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = ca
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[12])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ax == 0 {
		goto X
	}
	cd = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, T, aw)
	a = m.M
	g = cd
Y:
	ay = 0
	if g != 0 {
		goto Z
	}
	aF = 0
aa:
	L = 0
	N = 559
	O = d
	P = aF
	Q = ay
	goto c
X:
	ce = m.Env.PyObject_GetAttr(m, T, aw)
	a = m.M
	g = ce
	goto Y
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G43
	if cn == co {
		goto ac
	}
	q = d
	k = 0
	aK = b | 4
	aL = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	cq = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[15])))
	if l == 0 {
		L = j
		N = G
		O = q
		P = h
		Q = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	w = m.Env.PyObject_Vectorcall(m, q, aK, aL, l)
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
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if w == 0 {
		ai = G
		goto i
	}
	aX = Fn2879(m, l0, w, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aX == 1 {
		goto af
	}
	if aX != 0 {
		ai = G
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	i = cr
	e = F
	I = X
	J = X
	goto m
Z:
	cf = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[13])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto ag
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	h = ch
ah:
	if h != 0 {
		goto ai
	}
	L = g
	N = 559
	O = d
	P = 0
	Q = ay
	goto c
ag:
	ci = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	h = ci
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aE == 0 {
		goto aj
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, U, aD)
	a = m.M
	j = cl
ak:
	if j != 0 {
		goto ab
	}
	aF = h
	goto aa
aj:
	cm = m.Env.PyObject_GetAttr(m, U, aD)
	a = m.M
	j = cm
	goto ak
ac:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
al:
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
am:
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
	q = V
	k = W
	aK = b
	aL = 3
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		i = l2
		e = aa
		I = Y
		J = Z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
	i = l2
	e = aa
	I = Y
	J = Z
	goto m
M:
	cv = m.Env.PyObject_GetAttr(m, ab, a4)
	a = m.M
	n = cv
	goto N
O:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G43
	if cw == cx {
		goto an
	}
	ba = b + 4
	r = e
	bb = -2147483647
	o = I
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[15])))
	if p == 0 {
		bo = i
		bp = r
		bq = n
		br = o
		bs = J
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
aq:
	bd = m.Env.PyObject_Vectorcall(m, r, ba, bb, p)
	a = m.M
	if o == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bd != 0 {
		goto L
	}
	x = 0
	bo = x
	bp = x
	bq = x
	br = x
	bs = x
ap:
	ae = bo
	af = 557
	ag = bp
	ah = bq
	s = br
	t = bs
	goto j
an:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = b
	r = ac
	bb = 2
	o = ad
	goto ao
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, bT, b, c, bU, bV, al, bW, bX, bY, bZ, R, am, b0, b1, F int32
	var an, b2, S, b3, v, ao, ap, b4, b5, b6, aq, f, b7, ar, b8, as int32
	var b9, ca, d, G, at, au, av, cb, aw, T, cc, ax, cd, ce, g, ay int32
	var cf, az, cg, aA, ch, ci, h, aB, aC, cj, aD, U, ck, aE, cl, cm int32
	var j, aF, cn, co, V, W, aG, aH, aI, aJ, q, k, aK, aL, cp, cq int32
	var l, aM, w, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cr, X, H, a0, a1, Y, Z, aa, a2, a3, i, e, I, J, cs, a4 int32
	var ab, ct, a5, cu, cv, n, cw, cx, ac, ad, a6, a7, a8, a9, ba, r int32
	var bb, o, cy, p, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var x, bo, bp, bq, br, bs, ae, af, ag, ah, s, t, bt, bu, bv, bw int32
	var bx, by, K, bz, bA, ai, aj, bB, bC, bD, bE, L, N, O, P, Q int32
	var y, z, A, B, C, D, E, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, u, cz, bR, cA, bS int32
	ak = 0
	bT = m.G0
	b = bT - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bU {
	case 0:
		goto I
	case 1:
		goto J
	default:
		bS = ak
	}
K:
	m.G0 = b + 32
	return bS
q:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = cA
	goto K
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto q
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cz == 0 {
		goto a
	}
	Fn2880(m, 0)
	a = m.M
	bR = m.G1
	Fn2373(m, bR+37356, u, bR+2228)
	a = m.M
	goto a
r:
	if B == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		u = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		u = A
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		u = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = A
	goto b
c:
	y = 0
	z = L
	A = N
	B = F
	C = O
	D = P
	E = Q
	goto r
s:
	L = bB
	N = bC
	O = bD
	P = bE
	Q = 0
	goto c
i:
	aj = 0
	bB = aj
	bC = ai
	bD = aj
	bE = aj
	goto s
t:
	ai = 598
	goto i
L:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	if K == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
j:
	if t == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bv = 0
	if s == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	by = 0
	y = ae
	z = by
	A = af
	B = ag
	C = ah
	D = bv
	E = by
	goto r
m:
	cs = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a5 == 0 {
		goto M
	}
	cu = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ab, a4)
	a = m.M
	n = cu
N:
	if n != 0 {
		goto O
	}
	ae = i
	af = 601
	ag = e
	ah = 0
	s = I
	t = J
	goto j
J:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	if l2 != 0 {
		goto P
	}
	ae = 0
	af = 598
	ag = aa
	ah = a2
	s = Y
	t = Z
	goto j
I:
	bV = m.G5
	if l2 == bV {
		goto Q
	}
	al = 596
	if l2 == 0 {
		u = al
		goto b
	}
	bW = m.G1
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+77816)
	a = m.M
	u = al
	goto b
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		F = R
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	F = b1
R:
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, S, b3)
	a = m.M
	if v == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		f = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	f = v
u:
	b7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if as == 0 {
		goto T
	}
	b9 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	d = b9
U:
	G = 598
	if d != 0 {
		goto V
	}
	at = 0
	bB = f
	bC = G
	bD = at
	bE = at
	goto s
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ap, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn2376(m, S)
	a = m.M
	if aq == 0 {
		goto t
	}
	f = aq
	goto u
T:
	ca = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	d = ca
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[12])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if ax == 0 {
		goto X
	}
	cd = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, T, aw)
	a = m.M
	g = cd
Y:
	ay = 0
	if g != 0 {
		goto Z
	}
	aF = 0
aa:
	L = 0
	N = 599
	O = d
	P = aF
	Q = ay
	goto c
X:
	ce = m.Env.PyObject_GetAttr(m, T, aw)
	a = m.M
	g = ce
	goto Y
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G43
	if cn == co {
		goto ac
	}
	q = d
	k = 0
	aK = b | 4
	aL = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	cp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	cq = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[17])))
	if l == 0 {
		L = j
		N = G
		O = q
		P = h
		Q = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	w = m.Env.PyObject_Vectorcall(m, q, aK, aL, l)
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
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if w == 0 {
		ai = G
		goto i
	}
	aX = Fn2879(m, l0, w, b+28)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aX == 1 {
		goto af
	}
	if aX != 0 {
		ai = G
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	i = cr
	e = F
	I = X
	J = X
	goto m
Z:
	cf = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[16])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto ag
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	h = ch
ah:
	if h != 0 {
		goto ai
	}
	L = g
	N = 599
	O = d
	P = 0
	Q = ay
	goto c
ag:
	ci = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	h = ci
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aE == 0 {
		goto aj
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, U, aD)
	a = m.M
	j = cl
ak:
	if j != 0 {
		goto ab
	}
	aF = h
	goto aa
aj:
	cm = m.Env.PyObject_GetAttr(m, U, aD)
	a = m.M
	j = cm
	goto ak
ac:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
al:
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
am:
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
	q = V
	k = W
	aK = b
	aL = 2
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		i = l2
		e = aa
		I = Y
		J = Z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
	i = l2
	e = aa
	I = Y
	J = Z
	goto m
M:
	cv = m.Env.PyObject_GetAttr(m, ab, a4)
	a = m.M
	n = cv
	goto N
O:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G43
	if cw == cx {
		goto an
	}
	ba = b + 4
	r = e
	bb = -2147483647
	o = I
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[15])))
	if p == 0 {
		bo = i
		bp = r
		bq = n
		br = o
		bs = J
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
aq:
	bd = m.Env.PyObject_Vectorcall(m, r, ba, bb, p)
	a = m.M
	if o == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bd != 0 {
		goto L
	}
	x = 0
	bo = x
	bp = x
	bq = x
	br = x
	bs = x
ap:
	ae = bo
	af = 597
	ag = bp
	ah = bq
	s = br
	t = bs
	goto j
an:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ba = b
	r = ac
	bb = 2
	o = ad
	goto ao
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, bM, b, y, bN, bO, al, bP, bQ, bR, am, bS, V, bT, A, an int32
	var ao, bU, bV, bW, ap, aq, j, bX, ar, bY, as, bZ, b0, c, B, W int32
	var X, at, au, av, b1, Y, b2, C, aw, ax, b3, b4, b5, ay, k, b6 int32
	var az, b7, aA, b8, b9, d, aB, aC, aD, ca, aE, Z, cb, aF, cc, cd int32
	var e, aG, ce, aH, aa, cf, aI, cg, ch, g, ci, cj, ab, ac, aJ, aK int32
	var aL, aM, l, h, aN, aO, ck, s, aP, D, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cl, R, a6, a7, ad, a8 int32
	var ae, a9, ba, cm, af, i, cn, bb, bc, co, cp, t, cq, cr, ag, ah int32
	var bd, be, bf, bg, u, z, bh, bi, cs, ct, v, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, ai, bt, bu, bv, S, bw, bx, by, bz, n, o int32
	var p, q, r, bA, bB, E, F, G, H, I, aj, J, K, L, N, O int32
	var bC, bD, P, w, Q, x, bE, bF, bG, bH, T, U, bI, bJ, f, cu int32
	var bK, cv, bL int32
	ak = 0
	bM = m.G0
	b = bM - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bL = ak
	}
H:
	m.G0 = b + 32
	return bL
n:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = cv
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto n
a:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cu == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	bK = m.G1
	Fn2373(m, bK+58102, f, bK+2228)
	a = m.M
	goto c
o:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		f = T
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		f = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
d:
	if x == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if Q == 0 {
		f = P
		goto a
	}
	T = P
	U = Q
	goto o
h:
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		P = K
		w = L
		Q = N
		x = O
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		P = K
		w = L
		Q = N
		x = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	P = K
	w = L
	Q = N
	x = O
	goto d
p:
	aj = 0
	J = c
	K = 874
	L = aj
	N = aj
	O = aj
	goto h
e:
	if E == 0 {
		P = F
		w = G
		Q = H
		x = I
		goto d
	}
	J = E
	K = F
	L = G
	N = H
	O = I
	goto h
b:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		E = n
		F = p
		G = q
		H = W
		I = r
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		E = n
		F = p
		G = q
		H = W
		I = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	E = n
	F = p
	G = q
	H = W
	I = r
	goto e
I:
	if h == 0 {
		n = l
		o = e
		p = B
		q = g
		r = d
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		n = l
		o = e
		p = B
		q = g
		r = d
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		n = l
		o = e
		p = B
		q = g
		r = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	o = e
	p = B
	q = g
	r = d
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ad
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		af = a8
		i = ae
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	af = ba
	i = cm
J:
	cn = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if bc == 0 {
		goto K
	}
	co = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, af, bb)
	a = m.M
	t = co
L:
	if t != 0 {
		goto M
	}
	T = 876
	U = i
	goto o
j:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if as == 0 {
		goto N
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	c = bZ
O:
	B = 873
	W = 0
	if c != 0 {
		goto P
	}
	X = 0
	n = X
	o = j
	p = B
	q = X
	r = X
	goto b
G:
	if l2 != 0 {
		goto Q
	}
	f = 873
	goto a
F:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	al = 872
	if l2 == 0 {
		f = al
		goto a
	}
	bP = m.G1
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+77816)
	a = m.M
	f = al
	goto a
R:
	am = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[9])))
	V = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bS, V, bT)
	a = m.M
	if A == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		j = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
	j = A
	goto j
S:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto q
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ao, bV)
	a = m.M
	if bW != 0 {
		goto T
	}
	f = 873
	goto a
q:
	ap = Fn2376(m, V)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	f = 873
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		ad = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	ad = l2
	goto i
N:
	b0 = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	c = b0
	goto O
P:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	av = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b1, Y, b2)
	a = m.M
	if C == 0 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		k = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
	k = C
s:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[19])))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto V
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, k, az)
	a = m.M
	d = b8
W:
	if d != 0 {
		goto X
	}
	aB = 0
	n = c
	o = k
	p = 874
	q = aB
	r = aB
	goto b
U:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto Y
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ax, b4)
	a = m.M
	if b5 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ay = Fn2376(m, Y)
	a = m.M
	if ay == 0 {
		goto p
	}
	k = ay
	goto s
V:
	b9 = m.Env.PyObject_GetAttr(m, k, az)
	a = m.M
	d = b9
	goto W
X:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ca = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aF == 0 {
		goto Z
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, Z, aE)
	a = m.M
	e = cc
aa:
	if e != 0 {
		goto ab
	}
	aG = 0
	J = c
	K = 874
	L = aG
	N = aG
	O = d
	goto h
Z:
	cd = m.Env.PyObject_GetAttr(m, Z, aE)
	a = m.M
	e = cd
	goto aa
ab:
	ce = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[14])))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aI == 0 {
		goto ac
	}
	cg = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, aa, aH)
	a = m.M
	g = cg
ad:
	if g != 0 {
		goto ae
	}
	n = c
	o = e
	p = 874
	q = 0
	r = d
	goto b
ac:
	ch = m.Env.PyObject_GetAttr(m, aa, aH)
	a = m.M
	g = ch
	goto ad
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G43
	if ci == cj {
		goto af
	}
	l = c
	h = 0
	aN = b | 4
	aO = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ck = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[15])))
	if s == 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aP + 1
ah:
	D = m.Env.PyObject_Vectorcall(m, l, aN, aO, s)
	a = m.M
	if h == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a2 = 873
	if D == 0 {
		f = a2
		goto a
	}
	a3 = Fn2879(m, l0, D, b+28)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if a3 == 1 {
		goto ai
	}
	if a3 != 0 {
		f = a2
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = cl
	goto i
af:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	l = ab
	h = ac
	aN = b
	aO = 3
	goto ag
ai:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
K:
	cp = m.Env.PyObject_GetAttr(m, af, bb)
	a = m.M
	t = cp
	goto L
M:
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cr = m.G43
	if cq == cr {
		goto al
	}
	u = 0
	z = i
	bh = -2147483647
	bi = b + 4
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	cs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[15])))
	if v == 0 {
		bt = u
		bu = t
		bv = z
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
ao:
	bk = m.Env.PyObject_Vectorcall(m, z, bi, bh, v)
	a = m.M
	if u == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if bk != 0 {
		goto ap
	}
	ai = 0
	bt = ai
	bu = ai
	bv = ai
an:
	E = bt
	F = 876
	G = bu
	H = bv
	I = 0
	goto e
al:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	u = ah
	z = ag
	bh = 2
	bi = b
	goto am
ap:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	if S == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bm, b, bn, O, P, ad, bo, bp, n, C, bq, br, bs, D, ae int32
	var g, bt, af, bu, ag, bv, E, bw, bx, by, ah, ai, bz, h, w, F int32
	var bA, aj, bB, ak, bC, bD, d, al, am, Q, bE, an, ao, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, G, R, bQ, S, H, ap, c, bR int32
	var aq, bS, ar, bT, bU, i, bV, as, bW, at, bX, bY, j, au, av, bZ int32
	var aw, b0, ax, b1, b2, o, ay, az, e, aA, aB, T, b3, aC, aD, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, I, cf, U, J, aE, f int32
	var cg, aF, ch, aG, ci, cj, p, aH, ck, K, cl, cm, cn, aI, l, aJ int32
	var aK, x, co, cp, cq, cr, aL, cs, ct, cu, aM, aN, V, W, X, Y int32
	var aO, aP, aQ, Z, cv, k, L, aR, aS, cw, aT, aU, aV, v, aa, y int32
	var z, ab, aW, cx, aX, aY, aZ, cy, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var cz, cA, cB, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, q, r, s int32
	var t, u, bi, A, N, bj, bk, bl, B int32
	var cC int64
	_, _ = bs, by
	ac = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bn = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == ac {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122975
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, E+122397, b)
	a = m.M
a:
	bl = m.G1
	Fn3107(m, bl+105859, 187, bl+1859)
	a = m.M
	B = 0
c:
	m.G0 = b + 96
	return B
k:
	w = 189
	if h != 0 {
		goto G
	}
	F = 0
	q = F
	r = F
	s = w
	t = F
	u = F
b:
	Fn3088(m, r)
	a = m.M
	Fn3088(m, u)
	a = m.M
	Fn3088(m, q)
	a = m.M
	Fn3088(m, t)
	a = m.M
	bi = m.G1
	Fn3107(m, bi+105859, s, bi+1859)
	a = m.M
	A = 0
H:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = A
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		B = A
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = A
	goto c
I:
	bz = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	h = bz
	goto k
J:
	if n == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
e:
	bt = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ag == 0 {
		goto I
	}
	bv = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	h = bv
	goto k
i:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	g = D
	goto e
j:
	bo = m.G1
	bp = Fn3208(m, l3, l1+l2<<2, b+64, b+60, l2, O, bo+106022)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp < 0 {
		goto J
	}
	if l2 != 0 {
		g = n
		goto e
	}
	if n != 0 {
		g = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b+32)
	a = m.M
	goto a
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto j
G:
	bA = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[22])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ak == 0 {
		goto M
	}
	bC = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	d = bC
N:
	if d == 0 {
		bd = h
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G17
	if Q != bE {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto P
	}
	c = d
f:
	bR = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ar == 0 {
		goto Q
	}
	bT = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, g, aq)
	a = m.M
	i = bT
R:
	if i == 0 {
		bd = c
		goto l
	}
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto S
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, i, as)
	a = m.M
	j = bX
T:
	if j == 0 {
		bb = i
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ax == 0 {
		goto U
	}
	b1 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	o = b1
V:
	if o == 0 {
		ba = j
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	e = Fn3100(m, o, b+64|4, -2147483648)
	a = m.M
	if e == 0 {
		bb = o
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = m.G17
	if T != b3 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC <= 1073741823 {
		goto X
	}
	f = e
g:
	cg = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[26])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aG == 0 {
		goto Y
	}
	ci = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	p = ci
Z:
	if p != 0 {
		goto aa
	}
	aH = 0
	q = aH
	r = c
	s = 190
	t = aH
	u = f
	goto b
M:
	bD = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	d = bD
	goto N
s:
	q = bf
	r = bg
	s = w
	t = bh
	u = 0
	goto b
l:
	be = 0
	bf = be
	bg = bd
	bh = be
	goto s
t:
	if 1073741823 < S {
		c = H
		goto f
	}
	ap = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		c = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = H
	goto f
O:
	bF = m.G36
	if Q != bF {
		goto ab
	}
	bG = m.G36
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	G = bI
u:
	if G != 0 {
		goto ac
	}
	R = 0
	q = R
	r = R
	s = w
	t = R
	u = d
	goto b
P:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	S = ao
	H = d
	goto t
ab:
	bJ = m.G35
	if Q == bJ {
		bK = m.G35
		bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
		bM = m.T0[bL].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		G = bM
		goto u
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[27])))
	bP = m.Env.PyObject_Format(m, d, bO)
	a = m.M
	G = bP
	goto u
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bQ
	H = G
	goto t
Q:
	bU = m.Env.PyObject_GetAttr(m, g, aq)
	a = m.M
	i = bU
	goto R
S:
	bY = m.Env.PyObject_GetAttr(m, i, as)
	a = m.M
	j = bY
	goto T
n:
	bc = 0
	q = bc
	r = c
	s = w
	t = bc
	u = bb
	goto b
U:
	b2 = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	o = b2
	goto V
p:
	bf = ba
	bg = c
	bh = 0
	goto s
v:
	if 1073741823 < U {
		f = J
		goto g
	}
	aE = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		f = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = J
	goto g
W:
	b4 = m.G36
	if T != b4 {
		goto ad
	}
	b5 = m.G36
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = b7
w:
	if I == 0 {
		ba = e
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	U = cf
	J = I
	goto v
X:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	U = aD
	J = e
	goto v
ad:
	b8 = m.G35
	if T == b8 {
		b9 = m.G35
		ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
		cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		I = cb
		goto w
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[27])))
	ce = m.Env.PyObject_Format(m, e, cd)
	a = m.M
	I = ce
	goto w
Y:
	cj = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	p = cj
	goto Z
aa:
	ck = m.G1
	K = m.Env.PyObject_Repr(m, p)
	a = m.M
	if K == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[27])))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cn = m.G17
	if cm == cn {
		l = K
		goto ae
	}
	aI = Fn3235(m, K, cl)
	a = m.M
	if aI == 0 {
		goto x
	}
	l = aI
ae:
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
	x = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = cs + ct + cu + 9
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = 25
	W = 31
	X = 2
	Y = 7
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aP = aN<<(uint(V)%32)>>(uint(W)%32) + int32(uint32(aN)>>(uint(X)%32))&Y | (aL<<(uint(V)%32)>>(uint(W)%32) + int32(uint32(aL)>>(uint(X)%32))&Y) | (aO<<(uint(V)%32)>>(uint(W)%32) + int32(uint32(aO)>>(uint(X)%32))&Y)
	aQ = 4
	if aP < aQ {
		goto af
	}
	Z = aQ
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(x+302224+Z<<2)))
	k = m.Env.PyUnicode_New(m, aM, cv)
	a = m.M
	if k == 0 {
		goto d
	}
	L = Z >> 1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aR&32 == 0 {
		goto ah
	}
	if aR&64 != 0 {
		goto ai
	}
	aS = 28
aj:
	aT = k + aS
ak:
	aU = int32(base.Ui32(int32(2147483647)) >> (uint(L) % 32))
	if aU < aM {
		goto z
	}
	aV = 0
	v = aV
	aa = aV
al:
	y = *(*int32)(unsafe.Add(a, uint32(b+64+aa)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z == 0 {
		a0 = v
		goto am
	}
	if aU-z < v {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ab&32 == 0 {
		goto an
	}
	if ab&64 != 0 {
		goto ao
	}
	aW = 28
ap:
	aX = y + aW
aq:
	if int32(uint32(ab)>>2)&7 != int32(1)<<(uint(L)%32) {
		goto ar
	}
	aY = z << (uint(L) % 32)
	if aY == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(aT)+int64(v<<(uint(L)%32))), aX, aY)
h:
	a0 = z + v
am:
	a1 = aa + 4
	if a1 != 28 {
		v = a0
		aa = a1
		goto al
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	A = k
	goto H
x:
	q = p
	r = c
	s = 190
	t = 0
	u = f
	goto b
d:
	q = 0
	r = c
	s = w
	t = l
	u = f
	goto b
af:
	Z = aP
	goto ag
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aT = cw
	goto ak
ai:
	aS = 20
	goto aj
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
z:
	cz = m.G1
	cA = m.G44
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+62629)
	a = m.M
	goto D
an:
	cx = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aX = cx
	goto aq
ao:
	aW = 20
	goto ap
ar:
	aZ = 0
	cy = m.Env.PyUnicode_CopyCharacters(m, k, v, y, aZ, z)
	a = m.M
	if cy < aZ {
		goto D
	}
	goto h
	goto h
}
func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, a2, e, b, a3, a4, V, a5, a6, a7, C, W, a8, a9, ba, bb int32
	var X, bc, bd, be, bf, bg, Y, bh, bi, bj, bk, bl, bm, h, bn, f int32
	var Z, bo, D, bp, aa, i, bq, br, bs, bt, bu, y, ab, ac, bv, q int32
	var E, ad, F, ae, af, ag, ah, r, ai, G, H, I, bw, bx, J, aj int32
	var by, bz, s, ak, bA, bB, t, al, z, am, bC, k, bD, bE, bF, bG int32
	var an, bH, K, bI, u, ao, ap, bJ, bK, bL, aq, j, bM, bN, L, N int32
	var ar, as, at, au, v, av, o, aw, O, l, ax, ay, az, aA, bO, aB int32
	var bP, aC, bQ, bR, g, aD, aE, A, c, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, P, Q, aF, aG, aH, aI, w, R, aJ, aK, cw, x, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, B, S, aV, aW, n, aX, aY, d, cx int32
	var aZ, T, cy, a0, a1 int32
	var p float64
	U = 0
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		a0 = e
		a1 = U
	}
A:
	m.G0 = a0 + 16
	return a1
k:
	cy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a0 = T
	a1 = cy
	goto A
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	T = e
	goto k
a:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto e
	}
	aZ = m.G1
	Fn3937(m)
	a = m.M
	Fn3808(m, aZ+23216, d, aZ+1758)
	a = m.M
	goto e
d:
	an = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bH, K, bI)
	a = m.M
	if u == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
	j = u
l:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G43
	if bM == bN {
		goto C
	}
	v = j
	av = e + 8
	o = 0
	aw = -2147483648
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	l = Fn3838(m, v, av, aw, O)
	a = m.M
	if o == O {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if l != 0 {
		goto E
	}
	d = 184
	goto a
c:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[34])))
	bG = m.Env.PyDict_SetItem(m, bE, bF, k)
	a = m.M
	if 0 <= bG {
		goto d
	}
	d = 182
	goto a
n:
	if am == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = bC
	goto c
f:
	am = int32(uint32(z^-1) >> 31)
	goto n
j:
	if t == 0 {
		k = f
		goto c
	}
	if q&2 != 0 {
		goto F
	}
	al = t
G:
	z = al
	goto f
H:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = bA - bB
	goto j
z:
	if l2 != 0 {
		goto I
	}
	d = 184
	goto a
y:
	a4 = m.G5
	if l2 == a4 {
		goto J
	}
	V = 122
	if l2 == 0 {
		d = V
		goto a
	}
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+77816)
	a = m.M
	d = V
	goto a
J:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		d = 171
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = m.G5
	if W == a8 {
		goto K
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[35])))
	bb = m.Env.PyDict_SetItem(m, C, ba, W)
	a = m.M
	if !(0 <= bb) {
		d = 173
		goto a
	}
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bc = m.G5
	if X == bc {
		goto L
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[36])))
	bg = m.Env.PyDict_SetItem(m, be, bf, X)
	a = m.M
	if !(0 <= bg) {
		d = 176
		goto a
	}
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = m.G5
	if Y == bh {
		goto M
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	bl = m.Env.PyDict_SetItem(m, bj, bk, Y)
	a = m.M
	if !(0 <= bl) {
		d = 179
		goto a
	}
M:
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[38])))
	bn = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h == bn {
		goto o
	}
	if f == h {
		k = f
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G35
	if Z != bo {
		goto N
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(D) {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ge(p, base.F64_convert_i32_s(bp*(1-D&3))) == 0 {
		goto d
	}
	k = f
	goto c
g:
	if 0 <= s {
		am = s
		goto n
	}
	d = 181
	goto a
o:
	by = m.Env.PyObject_RichCompare(m, f, h, int32(5))
	a = m.M
	bz = Fn3936(m, by)
	a = m.M
	s = bz
	goto g
N:
	bv = m.G36
	if Z != bv {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != E {
		goto P
	}
	r = int32(uint32(q) >> 3)
Q:
	if r == 0 {
		k = f
		goto c
	}
	if r == 1 {
		goto H
	}
	ai = r<<2 + 8
	G = f + ai
	H = r
	I = h + ai
R:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	J = bw - bx
	if uint32(H) < 2 {
		t = J
		goto j
	}
	aj = -4
	if J == 0 {
		G = G + aj
		H = H + -1
		I = I + aj
		goto R
	}
	t = J
	goto j
O:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto S
	}
	if base.F64_ge(p, float64(0)) != 0 {
		k = f
		goto c
	}
	goto d
S:
	aa = D & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(aa) {
		k = f
		goto c
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto d
	}
U:
	i = m.Env.PyObject_RichCompare(m, f, h, int32(5))
	a = m.M
	if i != 0 {
		goto V
	}
	d = 181
	goto a
T:
	if aa == 0 {
		goto d
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) != 0 {
		k = f
		goto c
	}
	goto U
V:
	bq = m.G31
	if i == bq {
		goto p
	}
	br = m.G30
	if i == br {
		goto p
	}
	bs = m.G5
	if i != bs {
		goto W
	}
p:
	bt = m.G31
	y = base.B2i32(i == bt)
X:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		s = y
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		s = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = y
	goto g
W:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	y = bu
	goto X
P:
	ad = 3
	F = q & ad
	ae = E & ad
	if !(uint32(F) <= uint32(ae)) {
		z = -1
		goto f
	}
	if !(uint32(ae) <= uint32(F)) {
		z = 1
		goto f
	}
	af = 3
	ag = int32(uint32(q) >> (uint(af) % 32))
	ah = (ag - int32(uint32(E)>>(uint(af)%32))) * (1 - F)
	if ah != 0 {
		z = ah
		goto f
	}
	r = ag
	goto Q
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	goto e
F:
	al = 0 - t
	goto G
B:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto q
	}
	bJ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ap, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	d = 184
	goto a
q:
	aq = Fn3811(m, K)
	a = m.M
	if aq != 0 {
		j = aq
		goto l
	}
	d = 184
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
aa:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	v = L
	av = e + 4
	o = N
	aw = 1
	goto D
E:
	bO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aC == 0 {
		goto ac
	}
	bQ = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	g = bQ
ad:
	if g != 0 {
		goto ae
	}
	B = l
	S = 184
af:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if g == 0 {
		d = S
		goto a
	}
	n = S
h:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		d = n
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = n
	goto a
ac:
	bR = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	g = bR
	goto ad
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	A = 186
	c = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if c == 0 {
		n = A
		goto h
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[40])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bV = m.Env.PyDict_SetItem(m, c, bT, bU)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bZ = m.Env.PyDict_SetItem(m, c, bX, bY)
	a = m.M
	if bZ < 0 {
		goto b
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = m.Env.PyDict_SetItem(m, c, b1, b2)
	a = m.M
	if b3 < 0 {
		goto b
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = m.Env.PyDict_SetItem(m, c, b5, b6)
	a = m.M
	if b7 < 0 {
		goto b
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[44])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = m.Env.PyDict_SetItem(m, c, b9, ca)
	a = m.M
	if cb < 0 {
		goto b
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[45])))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cf = m.Env.PyDict_SetItem(m, c, cd, ce)
	a = m.M
	if cf < 0 {
		goto b
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[46])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = m.Env.PyDict_SetItem(m, c, ch, ci)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[47])))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cn = m.Env.PyDict_SetItem(m, c, cl, cm)
	a = m.M
	if cn < 0 {
		goto b
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[48])))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cr = m.Env.PyDict_SetItem(m, c, cp, cq)
	a = m.M
	if cr < 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ct = Fn3943(m, c, cs)
	a = m.M
	if 0 <= ct {
		goto ag
	}
	B = c
	S = 195
	goto af
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		n = A
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		n = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = A
	goto h
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G43
	if cu == cv {
		goto ah
	}
	w = g
	R = 0
	aJ = e + 8
	aK = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cw
	x = Fn3838(m, w, aJ, aK, c)
	a = m.M
	Fn3789(m, R)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	aP = 184
	if x == 0 {
		d = aP
		goto a
	}
	aQ = Fn3934(m, l0, x, e+12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if aQ == 1 {
		goto aj
	}
	if aQ != 0 {
		d = aP
		goto a
	}
	goto e
ah:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
ak:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
al:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	w = P
	R = Q
	aJ = e + 4
	aK = 2
	goto ai
aj:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = e
	goto k
}
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, S, bl, v, T, H, U, I, V, bm, bn, J, W, K, X int32
	var w, bo, bp, bq, br, bs, Y, L, N, Z, bt, aa, ab, O, k, l int32
	var bu, bv, bw, bx, ac, h, j, by, bz, ad, bA, P, bB, p, ae, af int32
	var bC, bD, bE, ag, d, bF, ah, bG, ai, bH, bI, f, x, aj, bJ, bK int32
	var Q, R, ak, al, am, an, q, ao, n, ap, e, aq, ar, as, at, bL int32
	var bM, bN, bO, au, av, aw, ax, ay, az, aA, bP, bQ, aB, bR, bS, r int32
	var aC, aD, aE, aF, bT, bU, aG, aH, bV, bW, aI, bX, bY, s, aJ, aK int32
	var aL, aM, bZ, aN, b0, aO, b1, b2, o, aP, aQ, b3, aR, b4, aS, aT int32
	var b5, b6, aU, aV, aW, aX, b7, aY, aZ, b8, b9, g, ca, a0, cb, a1 int32
	var cc, cd, a2, a3, a4, a5, a6, a7, y, z, a8, a9, A, B, c, ba int32
	var i, C, bb, bc, D, bd, be, t, E, ce, cf, cg, F, bf, bg, G int32
	var bh, bi, bj, u int32
	var ch int64
	_, _ = bq, cg
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	ch = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+122397, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	bj = m.G1
	Fn3995(m, bj+24453, 691, bj+2258)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 24563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, E+122397, b+32)
	a = m.M
	goto c
D:
	t = k + 2
	goto b
E:
	t = k + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+87)))
	if bz&1 != 0 {
		goto n
	}
	ad = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	P = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
o:
	bF = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[53])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ai == 0 {
		goto G
	}
	bH = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	f = bH
H:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto I
	}
	if 1073741823 < x {
		goto p
	}
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G43
	if bJ == bK {
		goto J
	}
	q = f
	ao = b + 60
	n = 0
	ap = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	e = Fn3987(m, q, ao, ap)
	a = m.M
	if n == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if e != 0 {
		goto L
	}
	c = 693
a:
	ba = m.G1
	Fn3995(m, ba+24453, c, ba+2258)
	a = m.M
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		u = i
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		u = i
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = i
	goto e
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto M
	}
	L = l2
	N = b + 72 + l2<<2
	Z = Y
N:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if bt == 0 {
		t = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto N
	}
	O = aa
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 72 + O<<2
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if bu == 0 {
		t = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bv != 0 {
		goto P
	}
	t = k + 1
	goto b
A:
	br = m.G1
	bs = Fn4207(m, l3, T, b+56, b+72, l2, v, br+24563)
	a = m.M
	if bs < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bm = m.G1
	bn = Fn4207(m, l3, T, b+56, b+72, l2, v, bm+24563)
	a = m.M
	if bn < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto m
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bw == 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bx == 0 {
		goto E
	}
	ac = k + 4
	if ac != 2 {
		k = ac
		l = l + 16
		goto O
	}
	goto f
h:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = A
	goto a
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		c = y
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		c = y
		goto a
	}
	A = y
	B = z
	goto h
n:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[54])))
	aG = Fn4284(m, j, bU)
	a = m.M
	if 0 <= aG {
		goto U
	}
	c = 695
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto t
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, af, bD)
	a = m.M
	if bE != 0 {
		goto V
	}
	c = 693
	goto a
t:
	ag = Fn3998(m, P)
	a = m.M
	if ag != 0 {
		d = ag
		goto o
	}
	c = 693
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bI = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	f = bI
	goto H
u:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ax != 0 {
		goto n
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	aB = 694
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	r = Fn3987(m, bS, b+60, -2147483647)
	a = m.M
	if r == aA {
		c = aB
		goto a
	}
	aC = 0
	Fn4028(m, r, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		c = aB
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	aF = 694
	if aE == 0 {
		A = aF
		B = r
		goto h
	}
	c = aF
	goto a
I:
	if x <= 1073741823 {
		goto W
	}
	c = 693
	goto a
J:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
X:
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	q = Q
	ao = b + 56
	n = R
	ap = 2
	goto K
L:
	bL = m.G31
	if e == bL {
		goto x
	}
	bM = m.G30
	if e == bM {
		goto x
	}
	bN = m.G5
	if e != bN {
		goto Z
	}
x:
	bO = m.G31
	ax = base.B2i32(e == bO)
	goto u
Z:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= au {
		ax = au
		goto u
	}
	y = 693
	z = e
	goto s
W:
	av = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 693
	if av != 0 {
		c = aw
		goto a
	}
	A = aw
	B = d
	goto h
U:
	if aG == 0 {
		goto aa
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	aI = 696
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	s = Fn3987(m, bY, b+60, -2147483647)
	a = m.M
	if s == aH {
		c = aI
		goto a
	}
	aJ = 0
	Fn4028(m, s, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		c = aI
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	aM = 696
	if aL == 0 {
		A = aM
		B = s
		goto h
	}
	c = aM
	goto a
aa:
	bZ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[57])))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aO == 0 {
		goto ab
	}
	b1 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	o = b1
ac:
	if o != 0 {
		goto ad
	}
	c = 698
	goto a
ab:
	b2 = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	o = b2
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	b3 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != b3 {
		goto ae
	}
	b4 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if aT == 0 {
		goto af
	}
	b5 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, h, aS, j)
	a = m.M
	aU = b5
ag:
	if 0 <= aU {
		goto ah
	}
	c = 699
	goto a
ae:
	b7 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if aZ == 0 {
		goto ai
	}
	b8 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	g = b8
aj:
	if g != 0 {
		goto ak
	}
	c = 702
	goto a
af:
	b6 = m.Env.PyObject_SetAttr(m, h, aS, j)
	a = m.M
	aU = b6
	goto ag
ah:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		i = aV
		goto g
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	i = aX
	goto g
ai:
	b9 = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	g = b9
	goto aj
ak:
	ca = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[60])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if a1 == 0 {
		goto al
	}
	cc = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, a0, j)
	a = m.M
	a2 = cc
am:
	if 0 <= a2 {
		goto an
	}
	y = 702
	z = g
	goto s
al:
	cd = m.Env.PyObject_SetAttr(m, g, a0, j)
	a = m.M
	a2 = cd
	goto am
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		i = a5
		goto g
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	i = a7
	goto g
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bs, b, r, U, V, aj, W, ak, X, al, bt, am, bu, an, bv int32
	var s, ao, j, ap, bw, t, aq, k, ar, bx, u, as, l, at, by, v int32
	var au, n, bz, Y, bA, Z, bB, aa, av, ab, aw, ac, ax, bC, w, ay int32
	var bD, x, az, bE, y, aA, bF, z, aB, A, bG, bH, bI, f, g, h int32
	var i, aC, B, ad, ae, af, aD, bJ, aE, aF, d, bK, bL, aG, aH, aI int32
	var aJ, c, aK, aL, aM, aN, aO, aP, aQ, bM, o, bN, bO, bP, bQ, bR int32
	var C, aR, aS, p, aT, aU, aV, aW, aX, aY, e, D, aZ, a0, E, a1 int32
	var a2, F, a3, a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc int32
	var ag, K, bS, bT, bU, L, bd, be, N, bf, bg, O, bh, bi, P, bj int32
	var bk, Q, bl, bm, R, bn, bo, S, bp, bq, br, q int32
	var ah, bV, bW, bX, bY, T int64
	_, _, _ = bI, bK, bU
	ai = 0
	bs = m.G0
	b = bs - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	r = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == ai {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+122397, b)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	br = m.G1
	Fn5024(m, br+47328, 332, br+2153)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 47362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30144
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, K+122397, b+32)
	a = m.M
	goto e
a:
	aC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	if aD < 1 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bJ != 36 {
		goto x
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[67]))) = aF
	d = *(*int32)(unsafe.Add(a, uint32(aE+924980+aF<<2)+2260))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	bK = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
I:
	bM = m.G2
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	C = Fn5250(m, bN, bM+3175, bO, c, bP, bQ, bR)
	a = m.M
	if C == 0 {
		p = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		e = C
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		aX = C
		aY = c
		goto y
	}
	e = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		q = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		q = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = e
	goto c
t:
	if l2 != 3 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	bC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[65])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	bD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[65])))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	bE = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[65])))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	bF = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	f = w
	g = x
	h = y
	i = z
	goto a
u:
	bt = m.G1
	am = 0
	bu = Fn5240(m, l3, l1+l2<<2, b+64, b+96, l2, U, bt+47362, am)
	a = m.M
	if bu < am {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		j = an
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	j = s
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		k = ap
		goto S
	}
	bw = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	k = t
S:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		l = ar
		goto U
	}
	bx = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	l = u
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		n = at
		goto W
	}
	by = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[65])))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	n = v
W:
	if 2 < uint32(l2) {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto Y
	}
	ag = l2
	goto l
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto v
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto w
Y:
	Y = l2 + 1
	if Y == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bA == 0 {
		ag = Y
		goto l
	}
	Z = l2 + 2
	if Z == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bB == 0 {
		ag = Z
		goto l
	}
	f = j
	g = k
	h = l
	i = n
	goto a
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	goto d
m:
	aT = m.G1
	Fn5024(m, aT+47328, 332, aT+2153)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	aW = 0
	if aV != 0 {
		e = aW
		goto d
	}
	aX = aW
	aY = p
	goto y
x:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto B
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		p = aH
		goto m
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	p = aJ
	goto m
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bs, b, aa, ab, l, ac, bt, G, H, ad, I, ae, af, ag, bu int32
	var bv, ah, J, K, ai, bw, aj, ak, L, o, p, bx, by, bz, bA, al int32
	var N, am, O, an, x, bB, bC, bD, ao, P, Q, bE, R, bF, r, ap int32
	var aq, bG, bH, bI, ar, e, as, bJ, S, bK, s, at, au, bL, bM, bN int32
	var av, c, bO, aw, bP, ax, bQ, bR, d, n, ay, f, az, aA, bS, aB int32
	var bT, bU, T, aC, bV, bW, bX, bY, U, aD, g, aE, aF, aG, aH, aI int32
	var V, bZ, b0, t, aJ, W, aK, aL, aM, b1, b2, X, Y, aN, aO, aP int32
	var aQ, q, aR, aS, u, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, y int32
	var z, a3, h, i, j, k, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, A, B, bf, bg, C, bh, bi, bj, bk, v, D, b3, b4, b5, E int32
	var bl, bm, F, bn, bo, bp, bq, br, w int32
	var b6 int64
	_, _ = bD, b5
	Z = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = 2
	if aa < l2 {
		goto E
	}
	ab = aa
F:
	l = m.Env.PyTuple_FromArray(m, l1+8, ab+-2)
	a = m.M
	if l == 0 {
		w = Z
		goto c
	}
	ac = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto q
	}
	if G == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
G:
	af = 2
	if l2 < af {
		goto K
	}
	ag = af
L:
	bu = m.G1
	bv = Fn6475(m, l3, l1+l2<<2, b+64, b+56, ag, G, bu+55029)
	a = m.M
	if bv < 0 {
		goto q
	}
	if 1 < l2 {
		goto d
	}
	ah = (2 - l2) & 3
	if ah == 0 {
		L = l2
		goto M
	}
	J = b + 56 + l2<<2
	K = l2
	ai = ah
N:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if bw == 0 {
		v = K
		goto e
	}
	aj = K + 1
	ak = ai + -1
	if ak != 0 {
		J = J + 4
		K = aj
		ai = ak
		goto N
	}
	L = aj
M:
	if uint32(l2+1) < 3 {
		goto d
	}
	o = b + 56 + L<<2
	p = L
O:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if bx == 0 {
		v = p
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if by != 0 {
		goto P
	}
	v = p + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, D+122397, b+32)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	br = m.G1
	Fn6319(m, br+54996, 332, br+2662)
	a = m.M
	w = Z
c:
	m.G0 = b + 80
	return w
E:
	ab = l2
	goto F
Q:
	v = p + 2
	goto e
R:
	v = p + 3
	goto e
d:
	ao = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[75])))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if r == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		e = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	e = r
s:
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	S = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[77])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if s == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		c = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	c = s
t:
	bO = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[78])))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if ax == 0 {
		goto U
	}
	bQ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, Q, aw)
	a = m.M
	d = bQ
V:
	if d != 0 {
		goto W
	}
	y = 0
	z = c
h:
	a3 = 0
	h = y
	i = a3
	j = a3
	k = z
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	be = m.G1
	Fn6319(m, be+54996, 347, be+2662)
	a = m.M
	A = 0
X:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bj {
		w = A
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		w = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = A
	goto c
p:
	if l2 < 2 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto d
K:
	ag = l2
	goto L
P:
	bz = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bz == 0 {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bA == 0 {
		goto R
	}
	al = p + 4
	if al != 2 {
		o = o + 16
		p = al
		goto O
	}
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+122397, b)
	a = m.M
	goto f
S:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aq, bH)
	a = m.M
	if bI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ar = Fn6322(m, R)
	a = m.M
	if ar == 0 {
		goto a
	}
	e = ar
	goto s
v:
	a2 = 0
	y = a2
	z = a2
	goto h
T:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ac
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, au, bM)
	a = m.M
	if bN == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	av = Fn6322(m, S)
	a = m.M
	if av == 0 {
		goto v
	}
	c = av
	goto t
U:
	bR = m.Env.PyObject_GetAttr(m, Q, aw)
	a = m.M
	d = bR
	goto V
W:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		y = d
		z = c
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	f = m.Env.PyNumber_Add(m, n, l)
	a = m.M
	if f == 0 {
		h = d
		i = n
		j = 0
		k = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aB == 0 {
		goto ae
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+19140)
	a = m.M
	if bU == 0 {
		goto af
	}
	h = d
	i = 0
	j = f
	k = c
	goto b
x:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ag:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483647), V)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto n
	}
	W = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		aL = W
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK
ah:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if t == 0 {
		y = V
		z = c
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G43
	if b1 == b2 {
		goto ai
	}
	q = 0
	aR = b + 68
	aS = -2147483646
	u = e
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aT = Fn6312(m, u, aR, aS)
	a = m.M
	if q == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if aT != 0 {
		A = aT
		goto X
	}
	goto a
ae:
	U = 0
	aD = m.Env.PyObject_Call(m, d, f, U)
	a = m.M
	if aD == U {
		h = d
		i = U
		j = f
		k = c
		goto b
	}
	g = aD
	goto x
af:
	T = 0
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, f, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		g = aC
		goto x
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		h = d
		i = T
		j = f
		k = c
		goto b
	}
	bW = m.G1
	bX = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+55227)
	a = m.M
	h = d
	i = T
	j = f
	k = c
	goto b
ai:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	q = Y
	aR = b + 64
	aS = 3
	u = X
	goto aj
}
func Fn7928(m *base.Module) int32 {
	a := m.M
	var aq, b, E, c, d, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, F, k, aG, aH, aI, aJ, aK, aL, G, e, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, H, p, aW, aX, aY, aZ, a0, I int32
	var q, a1, a2, a3, a4, a5, J, j, a6, a7, a8, a9, ba, bb, bc, K int32
	var l, bd, be, bf, bg, bh, bi, L, f, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, N, O, v, bs, bt, bu, bv, P, Q, w, bw, bx, by, bz int32
	var R, S, x, bA, bB, bC, bD, T, U, y, bE, bF, bG, bH, V, W int32
	var z, bI, bJ, bK, bL, X, Y, A, bM, bN, bO, bP, Z, n, bQ, bR int32
	var bS, bT, bU, bV, aa, h, bW, bX, bY, ab, bZ, b0, b1, b2, ac, i int32
	var b3, b4, b5, b6, b7, b8, b9, ca, ad, r, cb, cc, cd, ce, cf, ae int32
	var af, B, cg, ch, ci, cj, ag, o, ck, cl, cm, cn, co, cp, ah, s int32
	var cq, cr, cs, ct, cu, ai, t, cv, cw, cx, cy, cz, aj, g, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, ak, al, am, C, an, D, ao, ap, u int32
	var cJ int64
	aq = m.G0
	b = aq - 160
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		u = E
		goto b
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cJ
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	F = Fn7958(m, b+92, b+96, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	G = Fn7958(m, b+88, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	H = Fn7958(m, b+84, b+96, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = H
	if H == 0 {
		goto a
	}
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	I = Fn7958(m, b+80, b+96, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	J = Fn7958(m, b+76, b+96, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	K = Fn7958(m, b+72, b+96, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	L = Fn7958(m, b+68, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))) = L
	if L == 0 {
		goto a
	}
	f = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	N = Fn7958(m, b+64, b+96, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = N
	if N == 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	v = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	P = Fn7958(m, b+60, b+96, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = P
	if P == O {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	w = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	R = Fn7958(m, b+56, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142]))) = R
	if R == Q {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	x = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	T = Fn7958(m, b+52, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145]))) = T
	if T == S {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	y = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	V = Fn7958(m, b+48, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[148]))) = V
	if V == U {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	z = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	X = Fn7958(m, b+44, b+96, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[151]))) = X
	if X == W {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	A = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	Z = Fn7958(m, b+40, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = Z
	if Z == Y {
		goto a
	}
	n = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	aa = Fn7958(m, b+36, b+96, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159]))) = aa
	if aa == 0 {
		goto a
	}
	h = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	ac = Fn7958(m, b+32, b+96, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166]))) = ac
	if ac == 0 {
		goto a
	}
	i = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	ad = Fn7958(m, b+28, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	ae = Fn7958(m, b+24, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173]))) = ae
	if ae == 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	B = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	ag = Fn7958(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175]))) = ag
	if ag == af {
		goto a
	}
	o = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	ah = Fn7958(m, b+16, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179]))) = ah
	if ah == 0 {
		goto a
	}
	s = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	ai = Fn7958(m, b+12, b+96, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	aj = Fn7958(m, b+8, b+96, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186]))) = aj
	if aj == 0 {
		goto a
	}
	g = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	ak = Fn7958(m, b+4, b+96, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))) = ak
	if ak == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		u = 0
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	C = 0
	if am == C {
		ap = C
		goto c
	}
	u = C
b:
	m.G0 = b + 160
	return u
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = ap
	goto b
a:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		u = E
		goto b
	}
	D = -1
	ao = an + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		u = D
		goto b
	}
	ap = D
	goto c
}
func Fn8647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, e, z, af, A, j, B, C, D, E, ag, ah int32
	var F, ai, o, G, H, aj, f, b, ak, d, al, am, an, h, p, q int32
	var I, J, r, s, K, t, ao, u, L, ap, N, v, O, w, x, P int32
	var Q, y, R, aq, c, k, ar, as, S, l, i, T, U, V, at, W int32
	var au, n, X, Y, Z, av, aw, ax, g int32
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	if aa == 0 {
		goto i
	}
	ac = m.G1
	ad = m.G25
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+61410)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
l:
	af = Fn8660(m, e)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if af != 0 {
		goto m
	}
k:
	ag = m.G29
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetNone(m, ah)
	a = m.M
m:
	F = 0
	ai = Fn8644(m, l0, F, l1)
	a = m.M
	switch ai + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = au
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+11817)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	goto j
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G5
	if V != at {
		n = V
		goto p
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	return W
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if H == G {
		g = F
		goto b
	}
	aj = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == d {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if an&64 == 0 {
		goto h
	}
	if f == 0 {
		goto q
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto r
	}
	q = b
s:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if I != f {
		q = I
		goto s
	}
	c = h
a:
	k = c
e:
	S = k
u:
	if S == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	ar = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	S = as
	goto u
q:
	N = 1
	if b == d {
		c = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= O {
		goto w
	}
	k = 0
	goto e
t:
	ao = m.G14
	if f == ao {
		c = h
		goto a
	}
	u = b
x:
	if u == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if L != d {
		u = L
		goto x
	}
	c = h
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= J) {
		k = 0
		goto e
	}
	r = p + 16
	s = J + -1
z:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(K == f) | base.B2i32(K == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto z
	}
	c = t
	goto a
y:
	ap = m.G14
	k = base.B2i32(d == ap)
	goto e
v:
	y = b
A:
	if y == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != d {
		y = R
		goto A
	}
	c = N
	goto a
w:
	w = v + 16
	x = O + -1
C:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(P == d)
	if P == d {
		c = Q
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto C
	}
	c = Q
	goto a
B:
	aq = m.G14
	c = base.B2i32(d == aq)
	goto a
}
func Fn8660(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, x, d, g, y, i, j, k, l, n int32
	var z, h, o, e, f, p, q, c int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	if t == u {
		goto d
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	x = m.Env.PyObject_GetOptionalAttr(m, l0, w, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto e
	}
	g = 0
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == g {
		c = g
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
d:
	n = -1
	z = Fn8647(m, l0, b+4)
	a = m.M
	if z == n {
		goto f
	}
	h = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		c = h
		goto a
	}
	e = o
	f = h
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	j = Fn8626(m, d, b+8|4, -2147483648, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if j != 0 {
		e = j
		f = i
		goto b
	}
	c = -1
	goto a
f:
	h = n
	goto g
}
func Fn9363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, R, bn, S, H, I, T, J, U, K, bo, bp, V, u, W int32
	var L, bq, v, br, bs, bt, w, X, Y, x, Z, N, O, aa, y, ab int32
	var d, c, ac, ad, bu, bv, e, ae, af, p, bw, ag, ah, ai, bx, by int32
	var bz, z, aj, ak, al, bA, bB, bC, bD, am, an, ao, ap, aq, bE, ar int32
	var A, bF, bG, bH, as, q, bI, bJ, k, at, au, bK, bL, P, Q, av int32
	var aw, ax, ay, l, f, az, aA, bM, bN, bO, o, aB, B, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, bP, bQ, g, aO, aP, bR, bS int32
	var bT, bU, aQ, s, aR, aS, n, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, bV, bW, C, a6, a7, a8, a9, ba, bb, bc int32
	var D, E, bd, be, bf, bg, j, bh, r, F, bi, bj, G, bk, bl, t int32
	var bX int64
	_, _, _ = bt, bw, bz
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bX = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto g
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 111673
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ag = p + 6181
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto L
	}
	ah = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto N
	}
	ai = p + 30144
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, p+122397, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	al = m.G1
	Fn8947(m, al+111459, 761, al+918)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		t = r
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		t = r
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = r
	goto e
a:
	bh = m.G1
	Fn8947(m, bh+111459, j, bh+918)
	a = m.M
	r = 0
	goto i
P:
	bA = m.G31
	if e == bA {
		goto p
	}
	bB = m.G30
	if e == bB {
		goto p
	}
	bC = m.G5
	if e != bC {
		goto Q
	}
p:
	bD = m.G31
	an = base.B2i32(e == bD)
R:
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
	if an != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
S:
	bE = m.G1
	ar = 0
	A = m.Env.PyObject_Repr(m, c)
	a = m.M
	if A != 0 {
		goto T
	}
	n = d
	h = 0
	i = ar
b:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aX = 763
	if h == 0 {
		j = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		j = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 763
	if aZ != 0 {
		j = a0
		goto a
	}
	bf = h
	bg = a0
U:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	j = bg
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
V:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e != 0 {
		goto P
	}
	j = 762
	goto a
m:
	switch l2 + -1 {
	case 0:
		N = 0
		goto t
	case 1:
		goto W
	default:
		goto I
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
n:
	K = 0
	bo = m.G1
	bp = Fn9245(m, l3, l1+l2<<2, b+64, K, b+56, l2, H, bo+111673, K)
	a = m.M
	if bp < K {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		L = V
		goto X
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	L = u
X:
	if l2 != 0 {
		d = L
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bq != 0 {
		d = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+122397, b+32)
	a = m.M
	goto g
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto o
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		d = N
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	d = y
	goto f
W:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	N = x
	goto t
J:
	ag = p + 7131
	goto K
L:
	ah = 1
	goto M
N:
	ai = p + 122975
	goto O
u:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		j = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		j = E
		goto a
	}
	bf = D
	bg = E
	goto U
Q:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		an = am
		goto R
	}
	D = e
	E = 762
	goto u
c:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		r = ba
		goto i
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	r = bc
	goto i
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a1 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if C != 0 {
		goto af
	}
	j = 765
	goto a
T:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[197])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = m.G17
	if bG == bH {
		q = A
		goto y
	}
	as = Fn9299(m, A, bF)
	a = m.M
	if as != 0 {
		q = as
		goto y
	}
	n = d
	h = 0
	i = ar
	goto b
y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[198])))
	k = m.Env.PyUnicode_Concat(m, bJ, q)
	a = m.M
	if k == 0 {
		n = d
		h = 0
		i = q
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G43
	if bK == bL {
		goto ag
	}
	l = d
	f = 0
	az = b + 64 | 4
	aA = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bM = m.G71
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[199])))
	if o == 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
aj:
	B = m.Env.PyObject_Vectorcall(m, l, az, aA, o)
	a = m.M
	if f == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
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
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if B != 0 {
		goto ak
	}
	j = 763
	goto a
ag:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	l = P
	f = Q
	az = b + 64
	aA = 3
	goto ah
ai:
	s = 0
	if f == s {
		n = l
		h = k
		i = s
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		n = l
		h = k
		i = s
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		n = l
		h = k
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	h = k
	i = s
	goto b
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
an:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if g == 0 {
		j = 764
		goto a
	}
	bR = m.G31
	if g == bR {
		goto G
	}
	bS = m.G30
	if g == bS {
		goto G
	}
	bT = m.G5
	if g != bT {
		goto ao
	}
G:
	bU = m.G31
	a1 = base.B2i32(g == bU)
	goto v
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		a1 = aQ
		goto v
	}
	D = g
	E = 764
	goto u
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bs, b, s, U, V, ak, W, al, X, am, Y, bt, bu, an, bv int32
	var t, ao, j, ap, bw, u, aq, k, ar, bx, v, as, l, at, by, w int32
	var au, n, bz, Z, bA, aa, bB, ab, av, ac, aw, ad, ax, bC, x, ay int32
	var bD, y, az, bE, z, aA, bF, A, aB, B, bG, bH, bI, f, g, h int32
	var i, aC, C, ae, af, ag, aD, bJ, aE, aF, d, bK, bL, aG, aH, aI int32
	var aJ, c, aK, aL, aM, aN, aO, aP, aQ, bM, o, bN, bO, bP, bQ, bR int32
	var D, aR, aS, p, aT, aU, aV, aW, aX, aY, e, E, aZ, a0, F, a1 int32
	var a2, G, a3, a4, H, a5, a6, I, a7, a8, J, a9, ba, K, bb, bc int32
	var ah, L, bS, bT, bU, N, bd, be, O, bf, bg, P, bh, bi, Q, bj int32
	var bk, R, bl, bm, S, bn, bo, T, bp, bq, br, q int32
	var ai, bV, bW, bX, bY, r int64
	_, _, _ = bI, bK, bU
	aj = 0
	bs = m.G0
	b = bs - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	s = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == aj {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+122397, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	br = m.G1
	Fn8947(m, br+47282, 934, br+918)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 47362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, L+122397, b+32)
	a = m.M
	goto e
a:
	aC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[208])))
	if aD < 1 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bJ != 40 {
		goto x
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[208]))) = aF
	d = *(*int32)(unsafe.Add(a, uint32(aE+952004+aF<<2)+uint32(_consts[214])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	bK = m.Env.PyObject_Init(m, d, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
I:
	bM = m.G2
	o = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	D = Fn9271(m, bN, bM+5614, bO, c, bP, bQ, bR)
	a = m.M
	if D == 0 {
		p = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		e = D
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		aX = D
		aY = c
		goto y
	}
	e = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		q = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		q = e
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = e
	goto c
t:
	if l2 != 3 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[206])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	bD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[206])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	bE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[206])))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bF = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[206])))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	f = x
	g = y
	h = z
	i = A
	goto a
u:
	Y = 0
	bt = m.G1
	bu = Fn9245(m, l3, l1+l2<<2, b+64, Y, b+96, l2, U, bt+47362, Y)
	a = m.M
	if bu < Y {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		j = an
		goto Q
	}
	bv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[206])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	j = t
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		k = ap
		goto S
	}
	bw = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[206])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = u
S:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		l = ar
		goto U
	}
	bx = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[206])))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	l = v
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		n = at
		goto W
	}
	by = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[206])))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	n = w
W:
	if 2 < uint32(l2) {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bz != 0 {
		goto Y
	}
	ah = l2
	goto l
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto v
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto w
Y:
	Z = l2 + 1
	if Z == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bA == 0 {
		ah = Z
		goto l
	}
	aa = l2 + 2
	if aa == 3 {
		f = j
		g = k
		h = l
		i = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if bB == 0 {
		ah = aa
		goto l
	}
	f = j
	g = k
	h = l
	i = n
	goto a
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	goto d
m:
	aT = m.G1
	Fn8947(m, aT+47282, 934, aT+918)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = 0
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	aW = 0
	if aV != 0 {
		e = aW
		goto d
	}
	aX = aW
	aY = p
	goto y
x:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto B
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		p = aH
		goto m
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	p = aJ
	goto m
}
func Fn10441(m *base.Module) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	H = Fn10460(m, b+108, b+112, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	I = Fn10460(m, b+104, b+112, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221])))
	J = Fn10460(m, b+100, b+112, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	K = Fn10460(m, b+96, b+112, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	L = Fn10460(m, b+92, b+112, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241])))
	N = Fn10460(m, b+88, b+112, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	O = Fn10460(m, b+84, b+112, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	cE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = base.I64_rotl(cE, int64(32))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	P = Fn10460(m, b+80, b+112, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[251]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	Q = Fn10460(m, b+76, b+112, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219])))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258])))
	R = Fn10460(m, b+72, b+112, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259]))) = R
	if R == 0 {
		goto a
	}
	w = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	cF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(cF, int64(32))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	S = Fn10460(m, b+68, b+112, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267])))
	T = Fn10460(m, b+64, b+112, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	U = Fn10460(m, b+60, b+112, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271]))) = U
	if U == 0 {
		goto a
	}
	z = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273])))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[274])))
	V = Fn10460(m, b+56, b+112, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[275]))) = V
	if V == 0 {
		goto a
	}
	A = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[277])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	W = Fn10460(m, b+52, b+112, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[279]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	X = Fn10460(m, b+48, b+112, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[285])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	Y = Fn10460(m, b+44, b+112, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287]))) = Y
	if Y == 0 {
		goto a
	}
	B = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[289])))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[290])))
	Z = Fn10460(m, b+40, b+112, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[291]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	aa = Fn10460(m, b+36, b+112, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298])))
	ab = Fn10460(m, b+32, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299]))) = ab
	if ab == 0 {
		goto a
	}
	f = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	ac = Fn10460(m, b+28, b+112, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	ad = Fn10460(m, b+24, b+112, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307]))) = ad
	if ad == 0 {
		goto a
	}
	q = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	ae = Fn10460(m, b+20, b+112, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[309]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245])))
	af = Fn10460(m, b+16, b+112, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[311]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[240])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	ag = Fn10460(m, b+12, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[314]))) = ag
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
func Fn10958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[315])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, q+122397, b)
	a = m.M
b:
	a3 = m.G1
	Fn10781(m, a3+73438, 100, a3+884)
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
	Fn10781(m, a0+73438, d, a0+884)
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	r = 102
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = Fn10786(m, bn, b+68, -2147483647)
	a = m.M
	if n == T {
		d = r
		goto a
	}
	B = 0
	Fn10831(m, n, B, B, B)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[316])))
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
	a7 = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, z, a6+73654)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+122397, b+32)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[317])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[318])))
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
		m.Env.PyErr_SetString(m, by, bw+54429)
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
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[319])))
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[320])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[322])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[323])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[323])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[322])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[323])))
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
func Fn11040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[315])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+122397, b)
	a = m.M
b:
	be = m.G1
	Fn10781(m, be+63761, 851, be+884)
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
	Fn10781(m, bb+63761, e, bb+884)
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[324])))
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
	bi = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, A, bh+63961)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+122397, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[325])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[326])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[327])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[328])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[326])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[329])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[330])))
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[331])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[332])))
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
	aK = Fn10802(m, F)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	w = Fn10786(m, q, aT, aU)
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
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, br, b, bs, L, N, Y, bt, bu, j, E, bv, bw, bx, F, Z int32
	var i, by, aa, bz, ab, bA, G, bB, bC, bD, ac, ad, bE, d, ae, bF int32
	var O, bG, r, af, ag, bH, bI, bJ, ah, e, bK, ai, bL, aj, bM, bN int32
	var k, ak, al, P, am, an, ao, ap, aq, bO, Q, bP, s, ar, as, bQ int32
	var bR, bS, at, f, bT, au, bU, av, bV, bW, l, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bX, aG, bY, aH, bZ, b0, c, aI, aJ, aK, b1 int32
	var R, b2, t, aL, aM, b3, b4, b5, aN, g, b6, aO, b7, aP, b8, b9 int32
	var h, aQ, aR, aS, ca, cb, S, T, aT, aU, aV, aW, p, u, aX, aY int32
	var cc, cd, v, aZ, a0, a1, a2, ce, cf, H, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, U, V, w, x, y, bf, bg, W, z, A int32
	var B, C, bh, bi, n, o, I, bj, bk, bl, bm, J, bn, q, K, bo int32
	var bp, bq, D int32
	var cg int64
	_, _ = bx, bD
	X = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bs = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	if l3 == X {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 5917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+122397, b)
	a = m.M
a:
	bq = m.G1
	Fn11106(m, bq+5888, 633, bq+2201)
	a = m.M
	D = 0
b:
	m.G0 = b + 64
	return D
n:
	if d != 0 {
		goto M
	}
	J = 635
e:
	bn = m.G1
	Fn11106(m, bn+5888, J, bn+2201)
	a = m.M
	q = 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		D = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = q
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = q
	goto b
N:
	bE = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	d = bE
	goto n
O:
	if j == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	by = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[335])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ab == 0 {
		goto N
	}
	bA = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	d = bA
	goto n
l:
	if l2 != 1 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	i = F
	goto f
m:
	bt = m.G1
	bu = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, L, bt+5917)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto O
	}
	if l2 != 0 {
		i = j
		goto f
	}
	if j != 0 {
		i = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122975
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+122397, b+32)
	a = m.M
	goto a
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto m
M:
	ae = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[336])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[337])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if r == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
p:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[338])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto S
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bM
T:
	if k != 0 {
		goto U
	}
	U = e
	V = 636
q:
	w = 0
	x = U
	y = V
g:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	W = 0
	if x == W {
		n = W
		o = w
		I = y
		goto h
	}
	z = W
	A = w
	B = x
	C = y
s:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		n = z
		o = A
		I = C
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		n = z
		o = A
		I = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = z
	o = A
	I = C
h:
	if o == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	J = I
	goto e
t:
	U = 0
	V = 636
	goto q
R:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto V
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ag, bI)
	a = m.M
	if bJ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ah = Fn11122(m, O)
	a = m.M
	if ah == 0 {
		goto t
	}
	e = ah
	goto p
S:
	bN = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bN
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	P = 0
	am = 635
	an = Fn11229(m, d, k)
	a = m.M
	if an < P {
		w = k
		x = P
		y = am
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if an != 0 {
		goto W
	}
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[336])))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[337])))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, Q, bP)
	a = m.M
	if s == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		f = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	f = s
w:
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[339])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if av == 0 {
		goto Y
	}
	bV = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	l = bV
Z:
	if l != 0 {
		goto aa
	}
	w = f
	x = P
	y = 637
	goto g
x:
	U = 0
	V = 637
	goto q
y:
	z = 0
	A = c
	B = c
	C = be
	goto s
z:
	be = 641
	goto y
c:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		q = bb
		goto o
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	q = bd
	goto o
d:
	bX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[340])))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aH == 0 {
		goto ab
	}
	bZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, i, aG)
	a = m.M
	c = bZ
ac:
	aI = 640
	if c == 0 {
		J = aI
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ad:
	aK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[336])))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[341])))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, R, b2)
	a = m.M
	if t == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		g = t
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
	g = t
A:
	b6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[342])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aP == 0 {
		goto af
	}
	b8 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	h = b8
ag:
	aQ = 641
	if h != 0 {
		goto ah
	}
	z = g
	A = c
	B = c
	C = aQ
	goto s
W:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
X:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ai
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	at = Fn11122(m, Q)
	a = m.M
	if at == 0 {
		goto x
	}
	f = at
	goto w
Y:
	bW = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	l = bW
	goto Z
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ay = 0
	az = Fn11229(m, d, l)
	a = m.M
	if !(ay <= az) {
		w = ay
		x = l
		y = am
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if az != 0 {
		goto d
	}
	goto c
ab:
	b0 = m.Env.PyObject_GetAttr(m, i, aG)
	a = m.M
	c = b0
	goto ac
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aM, b4)
	a = m.M
	if b5 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn11122(m, R)
	a = m.M
	if aN == 0 {
		goto z
	}
	g = aN
	goto A
af:
	b9 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	h = b9
	goto ag
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cb = m.G43
	if ca == cb {
		goto ak
	}
	p = 0
	u = h
	aX = b + 60
	aY = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	v = Fn11117(m, u, aX, aY)
	a = m.M
	if p == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		be = aQ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if H == 0 {
		J = aI
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
ak:
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	p = T
	u = S
	aX = b + 56
	aY = 2
	goto al
}
func Fn11502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bF, b, d, L, ag, N, O, ah, P, ai, Q, aj, R, ak, S int32
	var al, bG, bH, am, bI, an, bJ, ao, T, ap, bK, aq, bL, ar, U, as int32
	var bM, at, bN, au, V, av, r, aw, W, bO, s, bP, bQ, bR, t, ax int32
	var ay, e, u, az, aA, v, aB, aC, aD, w, aE, aF, aG, aH, x, aI int32
	var X, Y, Z, aa, ab, aJ, bS, aK, bT, aL, ac, bU, aM, bV, aN, ad int32
	var bW, aO, bX, aP, ae, y, aQ, h, i, j, k, aR, z, af, aS, bY int32
	var aT, aU, f, bZ, l, b0, aV, aW, aX, b1, b2, b3, b4, aY, aZ, a0 int32
	var a1, c, a2, a3, a4, a5, a6, a7, b5, A, b6, b7, a8, b8, B, a9 int32
	var ba, o, bb, bc, bd, be, bf, bg, g, C, bh, bi, D, bj, bk, E int32
	var bl, bm, F, bn, bo, G, bp, bq, br, bs, H, bt, bu, I, bv, bw int32
	var J, bx, by, K, bz, bA, bB, bC, bD, p int32
	var bE, b9, ca, cb, n int64
	_, _, _, _ = bR, bZ, b0, b3
	q = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == q {
		p = q
		goto b
	}
	L = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54295
	b0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	aV = l + 6181
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto H
	}
	aW = 5
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto J
	}
	aX = l + 30144
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, l+122397, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bB {
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bD = m.G1
	Fn11333(m, bD+54276, 206, bD+1070)
	a = m.M
	p = q
b:
	m.G0 = b + 128
	return p
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= br {
		p = g
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		p = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto b
w:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	g = bg
	goto a
o:
	bb = m.G1
	Fn11333(m, bb+54276, 206, bb+1070)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		g = 0
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	be = 0
	if bd != 0 {
		g = be
		goto a
	}
	bf = o
	bg = be
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
Q:
	b5 = m.G2
	A = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[350])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[352])))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[353])))
	B = Fn11482(m, b6, b5+7020, b7, c, a8, a8, b8)
	a = m.M
	if B == 0 {
		o = c
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		g = B
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba == 0 {
		bf = c
		bg = B
		goto w
	}
	g = B
	goto a
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aY = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aY != 0 {
		c = aY
		goto x
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		o = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	o = a1
	goto o
d:
	aR = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[348])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[349])))
	if aS < 1 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bY != 48 {
		goto y
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[349]))) = aU
	f = *(*int32)(unsafe.Add(a, uint32(aT+971876+aU<<2)+1224))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	bZ = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto x
p:
	e = 0
	switch l2 + -1 {
	case 0:
		X = e
		Y = e
		Z = e
		aa = e
		goto z
	case 1:
		aF = e
		aG = e
		aH = e
		goto A
	case 2:
		aC = e
		aD = e
		goto B
	case 3:
		aA = e
		goto C
	case 4:
		goto R
	default:
		goto E
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
q:
	bG = m.G1
	bH = Fn11460(m, l3, l1+l2<<2, b+64, d, b+96, l2, N, bG+54295, 1)
	a = m.M
	if bH < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am != 0 {
		T = am
		goto S
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
T:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	T = ao
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		U = ap
		goto U
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	U = ar
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		V = as
		goto W
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto X
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	V = au
W:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		W = av
		goto Y
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	W = r
Y:
	if l2 != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bO != 0 {
		h = U
		i = W
		j = T
		k = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, s+122397, b+32)
	a = m.M
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto t
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto u
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if Z != 0 {
		ac = Z
		goto ag
	}
	bS = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aK {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aK + 1
ah:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	ac = aL
ag:
	if X != 0 {
		ad = X
		goto ai
	}
	bU = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aM {
		goto aj
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aM + 1
aj:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ad = aN
ai:
	if aa != 0 {
		ae = aa
		goto ak
	}
	bW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aO {
		goto al
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aO + 1
al:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	ae = aP
ak:
	if Y != 0 {
		h = ad
		i = Y
		j = ac
		k = ae
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	h = ad
	i = y
	j = ac
	k = ae
	goto d
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	X = aH
	Y = aF
	Z = x
	aa = aG
	goto z
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aF = aC
	aG = aD
	aH = w
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto B
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto C
F:
	aV = l + 7131
	goto G
H:
	aW = 1
	goto I
J:
	aX = l + 122975
	goto K
}
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a7, c, a8, x, y, E, z, a9, ba, o, s, bb, bc, bd, t int32
	var F, b, be, G, bf, H, bg, u, bh, bi, bj, I, J, bk, e, bl int32
	var bm, bn, bo, K, L, N, O, P, bp, Q, R, bq, br, bs, bt, S int32
	var T, U, bu, V, W, bv, bw, f, X, bx, by, bz, bA, Y, Z, aa int32
	var ab, bB, ac, bC, ad, bD, bE, g, bF, bG, bH, bI, ae, af, ag, ah int32
	var ai, aj, bJ, ak, bK, al, bL, bM, h, bN, bO, bP, bQ, am, an, ao int32
	var ap, aq, ar, bR, bS, v, as, at, au, av, bT, aw, bU, ax, bV, bW int32
	var i, ay, bX, bY, bZ, b0, az, aA, aB, aC, b1, aD, b2, aE, b3, b4 int32
	var j, b5, b6, b7, b8, aF, aG, aH, aI, b9, aJ, ca, aK, cb, cc, cd int32
	var ce, aL, cf, aM, cg, aN, ch, ci, k, aO, aP, aQ, cj, ck, w, aR int32
	var A, aS, aT, aU, aV, aW, aX, aY, B, aZ, l, n, a0, a1, d, a2 int32
	var C, a3, p, q, a4, a5, a6, r int32
	var cl int64
	_, _ = bd, bj
	D = 0
	a7 = m.G0
	c = a7 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	a8 = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cl
	if l3 == D {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 55850
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 122975
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+122397, c)
	a = m.M
b:
	a6 = m.G1
	Fn11527(m, a6+55649, 309, a6+1191)
	a = m.M
	r = 0
e:
	m.G0 = c + 64
	return r
l:
	if e != 0 {
		goto D
	}
	d = 325
a:
	a2 = m.G1
	Fn11527(m, a2+55649, d, a2+1191)
	a = m.M
	C = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a3 == C {
		r = C
		goto e
	}
	p = a3
	q = C
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		r = q
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = q
	goto e
E:
	bk = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	e = bk
	goto l
F:
	if o == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[355])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if H == 0 {
		goto E
	}
	bg = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	e = bg
	goto l
j:
	if l2 != 1 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	b = t
	goto g
k:
	z = 0
	a9 = m.G1
	ba = Fn11628(m, l3, l1+l2<<2, c+56, z, c+52, l2, x, a9+55850, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ba < z {
		goto F
	}
	if l2 != 0 {
		b = o
		goto g
	}
	if o != 0 {
		b = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 55850
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+122397, c+32)
	a = m.M
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto k
D:
	bl = m.G31
	if e == bl {
		goto m
	}
	bm = m.G30
	if e == bm {
		goto m
	}
	bn = m.G5
	if e != bn {
		goto I
	}
m:
	bo = m.G31
	L = base.B2i32(e == bo)
J:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L != 0 {
		goto K
	}
	bp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[358])))
	R = *(*int32)(unsafe.Add(a, uint32(P)+76))
	if R == 0 {
		goto L
	}
	bq = m.G31
	br = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, b, Q, bq)
	a = m.M
	S = br
M:
	if 0 <= S {
		goto N
	}
	d = 326
	goto a
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		d = n
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
I:
	K = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= K {
		L = K
		goto J
	}
	l = e
	n = 325
	goto c
h:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = B + 1
	p = b
	q = aZ
	goto f
K:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[356])))
	W = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if W == 0 {
		goto O
	}
	bv = m.T0[W].(func(*base.Module, int32, int32) int32)(m, b, V)
	a = m.M
	f = bv
P:
	X = 328
	if f == 0 {
		d = X
		goto a
	}
	bx = m.G31
	if f == bx {
		goto o
	}
	by = m.G30
	if f == by {
		goto o
	}
	bz = m.G5
	if f != bz {
		goto Q
	}
o:
	bA = m.G31
	Z = base.B2i32(f == bA)
R:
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
	if Z == 0 {
		goto q
	}
	bB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[359])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ad == 0 {
		goto S
	}
	bD = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bD
T:
	if g == 0 {
		d = X
		goto a
	}
	bF = m.G31
	if g == bF {
		goto r
	}
	bG = m.G30
	if g == bG {
		goto r
	}
	bH = m.G5
	if g != bH {
		goto U
	}
r:
	bI = m.G31
	af = base.B2i32(g == bI)
V:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if af != 0 {
		goto q
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj < 1073741824 {
		B = aj
		goto h
	}
	p = b
	q = ai
	goto f
L:
	bs = m.G31
	bt = m.Env.PyObject_SetAttr(m, b, Q, bs)
	a = m.M
	S = bt
	goto M
N:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 1073741824 {
		B = U
		goto h
	}
	p = b
	q = T
	goto f
O:
	bw = m.Env.PyObject_GetAttr(m, b, V)
	a = m.M
	f = bw
	goto P
Q:
	Y = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto R
	}
	l = f
	n = 328
	goto c
q:
	bJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[357])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if al == 0 {
		goto W
	}
	bL = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b, ak)
	a = m.M
	h = bL
X:
	if h != 0 {
		goto Y
	}
	d = 330
	goto a
S:
	bE = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = bE
	goto T
U:
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ae {
		af = ae
		goto V
	}
	l = g
	n = 328
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, b, ak)
	a = m.M
	h = bM
	goto X
Y:
	bN = m.G31
	if h == bN {
		goto t
	}
	bO = m.G30
	if h == bO {
		goto t
	}
	bP = m.G5
	if h != bP {
		goto Z
	}
t:
	bQ = m.G31
	an = base.B2i32(h == bQ)
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if an != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
ab:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, bS, c+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if v != 0 {
		goto ac
	}
	d = 331
	goto a
Z:
	am = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	l = h
	n = 330
	goto c
d:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= aY {
		p = b
		q = aX
		goto f
	}
	B = aY
	goto h
ac:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[361])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ax == 0 {
		goto ad
	}
	bV = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	i = bV
ae:
	ay = 332
	if i == 0 {
		d = ay
		goto a
	}
	bX = m.G31
	if i == bX {
		goto x
	}
	bY = m.G30
	if i == bY {
		goto x
	}
	bZ = m.G5
	if i != bZ {
		goto af
	}
x:
	b0 = m.G31
	aA = base.B2i32(i == b0)
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aA == 0 {
		goto d
	}
	b1 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[362])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aE == 0 {
		goto ah
	}
	b3 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	j = b3
ai:
	if j == 0 {
		d = ay
		goto a
	}
	b5 = m.G31
	if j == b5 {
		goto z
	}
	b6 = m.G30
	if j == b6 {
		goto z
	}
	b7 = m.G5
	if j != b7 {
		goto aj
	}
z:
	b8 = m.G31
	aG = base.B2i32(j == b8)
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aG != 0 {
		goto d
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[362])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aK == 0 {
		goto al
	}
	cb = m.G31
	cc = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, cb)
	a = m.M
	aL = cc
am:
	if 0 <= aL {
		goto an
	}
	d = 333
	goto a
ad:
	bW = m.Env.PyObject_GetAttr(m, b, aw)
	a = m.M
	i = bW
	goto ae
af:
	az = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= az {
		aA = az
		goto ag
	}
	l = i
	n = 332
	goto c
ah:
	b4 = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	j = b4
	goto ai
aj:
	aF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto ak
	}
	l = j
	n = 332
	goto c
al:
	cd = m.G31
	ce = m.Env.PyObject_SetAttr(m, b, aJ, cd)
	a = m.M
	aL = ce
	goto am
an:
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[361])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aN == 0 {
		goto ao
	}
	ch = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	k = ch
ap:
	aO = 334
	if k == 0 {
		d = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aQ
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	w = m.Env.PyObject_VectorcallMethod(m, ck, c+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	A = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		aT = A
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS
ar:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if w == 0 {
		d = aO
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
ao:
	ci = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	k = ci
	goto ap
}
func Fn11940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, G, H, aa, I, bt, bu, ab, bv, ac, bw, ad, J int32
	var bx, u, by, bz, bA, v, ae, af, K, ag, bB, ah, bC, ai, L, aj int32
	var N, bD, O, bE, l, ak, w, bF, bG, bH, x, al, am, an, ao, bI int32
	var bJ, bK, ap, f, bL, aq, bM, ar, bN, bO, g, as, at, bP, bQ, P int32
	var Q, au, av, aw, ax, j, n, ay, az, aA, e, aB, aC, aD, aE, aF int32
	var bR, bS, bT, bU, aG, aH, aI, aJ, bV, aK, R, bW, aL, bX, bY, d int32
	var aM, S, bZ, aN, aO, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var y, T, z, U, aP, i, cb, cc, o, aQ, aR, aS, cd, ce, p, aT int32
	var aU, aV, V, aW, aX, aY, aZ, cf, W, cg, q, a0, a1, ch, ci, cj int32
	var a2, a3, a4, a5, a6, a7, h, ck, cl, X, Y, a8, a9, ba, bb, k int32
	var bc, r, bd, be, bf, bg, bh, bi, bj, A, B, bk, bl, C, D, c int32
	var bm, s, E, bn, bo, F, bp, bq, t int32
	var cm int64
	_, _ = bA, bH
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cm = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 87677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, w+122397, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	an = m.G1
	Fn11698(m, an+87625, 642, an+1643)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = s
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		t = s
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = s
	goto c
a:
	bm = m.G1
	Fn11698(m, bm+87625, c, bm+1643)
	a = m.M
	s = 0
	goto p
g:
	bL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[368])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ar == 0 {
		goto F
	}
	bN = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	g = bN
G:
	if g != 0 {
		goto H
	}
	A = 690
	B = f
I:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		c = A
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		c = A
		goto a
	}
	C = A
	D = B
h:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = C
	goto a
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto q
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK != 0 {
		goto K
	}
	c = 690
	goto a
i:
	aj = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[366])))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[367])))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bD, O, bE)
	a = m.M
	if l == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	f = l
	goto g
n:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bB = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ah {
		goto M
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah + 1
M:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	L = ai
	goto i
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	I = 0
	bt = m.G1
	bu = Fn11866(m, l3, l1+l2<<2, b+64, I, b+56, l2, G, bt+87677, I)
	a = m.M
	if bu < I {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		J = ab
		goto N
	}
	bv = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ac {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ac + 1
O:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	J = ad
N:
	if l2 != 0 {
		L = J
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		L = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, u+122397, b+32)
	a = m.M
	goto d
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	goto o
q:
	ap = Fn11701(m, O)
	a = m.M
	if ap != 0 {
		f = ap
		goto g
	}
	c = 690
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
F:
	bO = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	g = bO
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G43
	if bP == bQ {
		goto Q
	}
	j = 0
	n = g
	ay = b + 68
	az = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aA = 0
	e = Fn11686(m, n, ay, az, aA)
	a = m.M
	if j == aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aF = 690
	if e == 0 {
		c = aF
		goto a
	}
	bR = m.G31
	if e == bR {
		goto t
	}
	bS = m.G30
	if e == bS {
		goto t
	}
	bT = m.G5
	if e != bT {
		goto S
	}
t:
	bU = m.G31
	aH = base.B2i32(e == bU)
T:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aH == 0 {
		goto U
	}
	bV = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[370])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aL == 0 {
		goto V
	}
	bX = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, R, aK)
	a = m.M
	d = bX
W:
	aM = 692
	if d == 0 {
		c = aM
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G17
	if S != bZ {
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 1073741823 {
		goto Y
	}
	i = d
k:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[371])))
	o = m.Env.PyUnicode_Concat(m, cc, i)
	a = m.M
	if o != 0 {
		goto Z
	}
	A = 692
	B = i
	goto I
Q:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	j = Q
	n = P
	ay = b + 64
	az = 2
	goto R
l:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G43
	if ck == cl {
		goto ac
	}
	k = 0
	bc = b + 68
	r = h
	bd = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	be = 0
	bf = Fn11686(m, r, bc, bd, be)
	a = m.M
	if k == be {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if bf != 0 {
		s = bf
		goto p
	}
	c = 695
	goto a
ae:
	if 1073741823 < T {
		c = aM
		goto a
	}
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = 692
	if a6 != 0 {
		c = a7
		goto a
	}
	C = a7
	D = d
	goto h
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		c = aF
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 690
	if a4 == 0 {
		C = a5
		D = e
		goto h
	}
	c = a5
	goto a
S:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aG < 0 {
		goto af
	}
	aH = aG
	goto T
U:
	aZ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[366])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[369])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, W, cg)
	a = m.M
	if q == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		h = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
	h = q
	goto l
V:
	bY = m.Env.PyObject_GetAttr(m, R, aK)
	a = m.M
	d = bY
	goto W
x:
	if 1073741823 < U {
		i = z
		goto k
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = z
	goto k
X:
	b0 = m.G36
	if S != b0 {
		goto ah
	}
	b1 = m.G36
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = b3
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		goto ae
	}
	z = y
	U = T
	goto x
Y:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	z = d
	U = aO
	goto x
ah:
	b4 = m.G35
	if S == b4 {
		b5 = m.G35
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
		b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		y = b7
		goto y
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[372])))
	ca = m.Env.PyObject_Format(m, d, b9)
	a = m.M
	y = ca
	goto y
Z:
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
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	p = Fn11686(m, ce, b+68, -2147483647, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aV = 691
	if p == 0 {
		c = aV
		goto a
	}
	V = 0
	Fn11732(m, p, V, V, V)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		c = aV
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	aY = 691
	if aX == 0 {
		C = aY
		D = p
		goto h
	}
	c = aY
	goto a
ag:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto B
	}
	ch = m.G11
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a1, ci)
	a = m.M
	if cj != 0 {
		goto ai
	}
	c = 695
	goto a
B:
	a2 = Fn11701(m, W)
	a = m.M
	if a2 != 0 {
		h = a2
		goto l
	}
	c = 695
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	k = Y
	bc = b + 64
	r = X
	bd = 3
	goto ad
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[373])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 59831
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+122397, b+64)
	a = m.M
c:
	a0 = m.G1
	Fn11698(m, a0+59810, 990, a0+1643)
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
	Fn11698(m, aV+59810, f, aV+1643)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[374])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 36187
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, R+76502, b)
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
	a4 = Fn11866(m, l3, l1+l2<<2, b+120, F, b+116, l2, D, a3+59831, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u + 59831
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 122975
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+122397, b+96)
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[374])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 36187
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, am+76502, b+48)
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[375])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[378])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 36187
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, av+76502, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 36187
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, aB+76502, b+16)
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[379])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[376])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[377])))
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
func Fn11958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a1, b, a2, q, N, C, O, D, a3, a4, E, a5, a6, a7, r int32
	var a8, a9, ba, F, P, g, j, Q, bb, bc, bd, s, be, bf, bg, R int32
	var S, bh, bi, d, T, U, t, bj, bk, bl, bm, V, W, X, Y, h int32
	var Z, bn, bo, bp, aa, bq, ab, br, bs, u, ac, ad, ae, af, ag, ah int32
	var bt, bu, bv, bw, i, ai, bx, by, bz, aj, bA, ak, bB, bC, v, al int32
	var am, an, ao, ap, bD, G, bE, n, aq, ar, bF, bG, bH, as, at, au int32
	var f, bI, av, bJ, aw, bK, bL, e, w, ax, bM, bN, bO, bP, bQ, bR int32
	var H, I, ay, az, aA, aB, aC, o, k, aD, aE, x, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, J, aO, aP, bS, bT, bU, bV, K, aQ, aR, y int32
	var aS, z, bW, bX, bY, bZ, aT, aU, c, aV, l, A, aW, aX, B, aY int32
	var aZ, a0, p int32
	var b0, b1 int64
	_, _, _, _, _, _, _, _ = ba, bd, bg, bp, bv, bz, bV, bZ
	L = 0
	a1 = m.G0
	b = a1 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	a2 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	if l3 == L {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s + 59789
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 122975
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, s+122397, b+96)
	a = m.M
b:
	a0 = m.G1
	Fn11698(m, a0+59768, 1003, a0+1643)
	a = m.M
	p = 0
d:
	m.G0 = b + 176
	return p
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if B == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A == 0 {
		p = l
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		p = l
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = l
	goto d
a:
	aV = m.G1
	Fn11698(m, aV+59768, c, aV+1643)
	a = m.M
	l = 0
	goto e
A:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
B:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+160, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	t = 1004
	if d == 0 {
		c = t
		goto a
	}
	bj = m.G31
	if d == bj {
		goto l
	}
	bk = m.G30
	if d == bk {
		goto l
	}
	bl = m.G5
	if d != bl {
		goto C
	}
l:
	bm = m.G31
	W = base.B2i32(d == bm)
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if W != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto E
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 38947
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, Z+76502, b+16)
	a = m.M
	c = 1005
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto A
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 38947
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, Q+76502, b)
	a = m.M
	c = 1004
	goto a
i:
	if l2 != 1 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	goto f
x:
	E = 0
	a5 = m.G1
	a6 = Fn11866(m, l3, N, b+160, E, b+156, l2, q, a5+59789, E)
	a = m.M
	if a6 < E {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a7 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r + 59789
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r + 122975
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+122397, b+128)
	a = m.M
	goto b
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	D = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, N, b+160, D, b+156, l2, q, a3+59789, D)
	a = m.M
	if D <= a4 {
		goto f
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	bW = m.G1
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, bW+76502, b+32)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		c = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bS = m.G1
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+76502, b+80)
	a = m.M
	K = 1008
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		c = K
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = K
	goto a
H:
	J = 1008
	if 1073741823 < w {
		c = J
		goto a
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = J
	goto a
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto e
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto e
g:
	bI = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[383])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aw == 0 {
		goto I
	}
	bK = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bK
J:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto H
	}
	if 1073741823 < w {
		goto p
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bN != 0 {
		goto K
	}
	aP = bM + 38947
	goto o
L:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		c = t
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
C:
	V = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if V < 0 {
		goto L
	}
	W = V
	goto D
E:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
M:
	bq = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab == 0 {
		y = 1005
		aS = bq + 59831
		z = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	u = m.Env.PyObject_VectorcallMethod(m, bs, b+160, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if u == 0 {
		c = 1005
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ag == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 57332
		bt = m.G15
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		bv = m.Env.PyErr_Format(m, bu, ah+76502, b+48)
		a = m.M
		c = 1006
		goto a
	}
	bw = m.G5
	if ag == bw {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 38947
		bx = m.G15
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		bz = m.Env.PyErr_Format(m, by, ai+76502, b+64)
		a = m.M
		c = 1007
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
N:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak == 0 {
		y = 1007
		aS = bA + 59430
		z = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+160, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if v == 0 {
		c = 1007
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	ap = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[366])))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[384])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bD, G, bE)
	a = m.M
	if n == 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		f = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	f = n
	goto g
O:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ar, bG)
	a = m.M
	if bH != 0 {
		goto P
	}
	c = 1008
	goto a
u:
	as = Fn11701(m, G)
	a = m.M
	if as != 0 {
		f = as
		goto g
	}
	c = 1008
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bL = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bL
	goto J
K:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bP == 0 {
		aP = bO + 57332
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G43
	if bQ == bR {
		goto Q
	}
	aC = b + 164
	o = e
	k = 0
	aD = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	b1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(b1, int64(32))
	aE = 0
	x = Fn11686(m, o, aC, aD, aE)
	a = m.M
	if k == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if x != 0 {
		goto S
	}
	c = 1008
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aC = b + 160
	o = H
	k = I
	aD = 3
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
}
func Fn12592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	cc = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[386])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 56314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, A+122397, b)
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
	Fn12445(m, bj+56271, 178, bj+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+122397, b+32)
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[387])))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bD = m.G17
	if bC == bD {
		g = B
		goto F
	}
	ao = Fn12577(m, B, bB)
	a = m.M
	if ao == 0 {
		c = q
		goto a
	}
	g = ao
F:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[388])))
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
	s = Fn12434(m, bH, b+60, -2147483647, aq)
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
	Fn12435(m, s, W, W, W)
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
	Fn12445(m, ba+56271, c, ba+854)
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
	bs = Fn12564(m, l3, ae, b+56, S, b+72, l2, z, br+56314, S)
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
	bn = Fn12564(m, l3, ae, b+56, P, b+72, l2, z, bm+56314, P)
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
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[389])))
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
	h = Fn12434(m, u, aK, aJ, aa)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[390])))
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
	w = Fn12434(m, b8, b+60, -2147483647, a1)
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
	Fn12435(m, w, ac, ac, ac)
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
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[391])))
	X = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[392])))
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
	az = Fn12448(m, X)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[387])))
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
func Fn12647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ca = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[393])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, u+122397, b)
	a = m.M
b:
	bg = m.G1
	Fn12445(m, bg+63871, 566, bg+854)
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
	Fn12445(m, bd+63871, e, bd+854)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[394])))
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
	bk = Fn12564(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, bj+63961, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, s+122397, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[395])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[396])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[397])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[398])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[396])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[399])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[391])))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[400])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[401])))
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
	aL = Fn12448(m, G)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	aW = 0
	w = Fn12434(m, q, aU, aV, aW)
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
func Fn12971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bp, b, N, O, P, af, Q, ag, R, ah, S, ai, T, bq, br int32
	var aj, bs, ak, bt, al, k, am, bu, s, an, l, bv, U, bw, V, bx int32
	var t, ao, W, X, ap, Y, aq, Z, ar, by, as, bz, at, au, bA, u int32
	var av, n, bB, aw, ax, bC, bD, bE, c, d, bF, bG, bH, ay, bI, bJ int32
	var bK, bL, az, aA, aB, bM, aa, bN, o, aC, aD, bO, bP, bQ, aE, g int32
	var h, v, aF, aG, aH, aI, bR, ab, bS, p, aJ, aK, bT, bU, bV, aL int32
	var i, w, x, aM, aN, aO, j, aP, aQ, y, ac, bW, bX, bY, aR, aS int32
	var bZ, b0, ad, aT, aU, aV, aW, aX, aY, aZ, e, f, a0, z, q, a1 int32
	var a2, A, a3, a4, B, a5, a6, C, a7, a8, D, a9, ba, E, bb, bc int32
	var ae, F, b1, b2, b3, G, bd, be, H, bf, bg, I, bh, bi, J, bj int32
	var bk, K, bl, bm, bn, r int32
	var bo, b4, b5, b6 int64
	_, _, _ = bB, bE, b3
	L = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	N = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == L {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79246
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	bB = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto I
	}
	aw = n + 6181
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 3 {
		goto K
	}
	ax = 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, n+122397, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bn = m.G1
	Fn12914(m, bn+79239, 77, bn+2184)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 79246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, F+122397, b+32)
	a = m.M
	goto e
b:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
M:
	bI = m.G31
	if d == bI {
		goto v
	}
	bJ = m.G30
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto N
	}
v:
	bL = m.G31
	aA = base.B2i32(d == bL)
O:
	if aA == 0 {
		j = c
		goto k
	}
	aB = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[409])))
	aa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[410])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if o == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		g = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
	g = o
w:
	h = Fn12972(m, c, g, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < v {
		goto x
	}
	aF = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[409])))
	ab = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[411])))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bR, ab, bS)
	a = m.M
	if p == 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		i = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	i = p
z:
	w = Fn12972(m, h, i, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto S
	}
	if 1073741823 < x {
		goto A
	}
	aM = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		j = w
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		j = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = b + 64 | 4
	aQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[407])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[408])))
	if ac != bW {
		goto T
	}
	aR = 24
U:
	aS = *(*int32)(unsafe.Add(a, uint32(y+aR)))
	if aS == 0 {
		goto B
	}
	bZ = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aP, -2147483644, 0)
	a = m.M
	ad = bZ
V:
	if ad != 0 {
		z = j
		q = ad
		goto W
	}
	e = j
	f = 81
a:
	a0 = m.G1
	Fn12914(m, a0+79239, f, a0+2184)
	a = m.M
	z = e
	q = 0
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		r = q
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		r = q
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = q
	goto d
q:
	switch l2 + -3 {
	case 0:
		W = L
		goto D
	case 1:
		goto X
	default:
		goto H
	}
r:
	T = 0
	bq = m.G1
	br = Fn12956(m, l3, l1+l2<<2, b+64, T, b+96, l2, O, bq+79246, T)
	a = m.M
	if br < T {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		k = aj
		goto Y
	}
	bs = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto Z
	}
	bt = m.G31
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
Z:
	al = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	k = al
Y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		l = am
		goto aa
	}
	bu = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[406])))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	l = s
aa:
	if 2 < uint32(l2) {
		c = l
		d = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bv != 0 {
		goto ac
	}
	ae = l2
	goto j
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto s
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto t
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto u
ac:
	U = l2 + 1
	if U == 3 {
		c = l
		d = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bw == 0 {
		ae = U
		goto j
	}
	V = l2 + 2
	if V == 3 {
		c = l
		d = k
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bx == 0 {
		ae = V
		goto j
	}
	c = l
	d = k
	goto b
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if W != 0 {
		au = W
		goto ak
	}
	by = m.G31
	as = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < as {
		goto al
	}
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(bz))) = as + 1
al:
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
ak:
	bA = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[406])))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	c = u
	d = au
	goto b
X:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	W = t
	goto D
I:
	aw = n + 7131
	goto J
K:
	ax = 3
	goto L
N:
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= az {
		aA = az
		goto O
	}
	e = c
	f = 78
	goto a
p:
	e = h
	f = 80
	goto a
E:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = aX
	f = aZ
	goto a
S:
	if 1073741823 < x {
		goto p
	}
	aV = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	aW = 80
	if aV != 0 {
		e = h
		f = aW
		goto a
	}
	aX = h
	aY = i
	aZ = aW
	goto E
Q:
	if v <= 1073741823 {
		goto ao
	}
	e = c
	f = 79
	goto a
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto F
	}
	bO = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aD, bP)
	a = m.M
	if bQ != 0 {
		goto ap
	}
	e = c
	f = 79
	goto a
F:
	aE = Fn12913(m, aa)
	a = m.M
	if aE != 0 {
		g = aE
		goto w
	}
	e = c
	f = 79
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
R:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto aq
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aK, bU)
	a = m.M
	if bV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aL = Fn12913(m, ab)
	a = m.M
	if aL == 0 {
		goto p
	}
	i = aL
	goto z
B:
	b0 = m.Env.PyObject_VectorcallDict(m, y, aP, int32(-2147483644), int32(0))
	a = m.M
	ad = b0
	goto V
T:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if bX&8 == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	aR = bY
	goto U
ao:
	aT = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 79
	if aT == 0 {
		aX = c
		aY = g
		aZ = aU
		goto E
	}
	e = c
	f = aU
	goto a
}
