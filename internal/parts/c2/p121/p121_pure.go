//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p120"
	"unsafe"
)

func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, b, c, bt, bu, bv, bw, bx, h, ai, by, bz, bA, w, bB, bC int32
	var aj, ak, x, bD, al, y, J, am, an, bE, i, K, g, bF, ao, bG int32
	var L, ap, N, aq, ar, O, P, as, k, Q, at, au, bH, bI, bJ, l int32
	var av, aw, ax, ay, az, aA, n, aB, aC, z, aD, aE, aF, bK, R, bL int32
	var r, aG, aH, bM, bN, bO, aI, f, bP, bQ, aJ, bR, bS, bT, bU, bV int32
	var S, T, aK, aL, aM, aN, aO, s, o, aP, bW, bX, bY, aQ, aR, aS int32
	var aT, aU, A, aV, aW, B, C, D, E, F, aX, aY, j, aZ, a0, bZ int32
	var a1, a2, b0, d, b1, e, b2, b3, b4, b5, a3, b6, a4, U, a5, V int32
	var W, a6, a7, X, a8, b7, t, a9, Y, Z, ba, b8, bb, aa, p, b9 int32
	var ca, cb, G, ab, bc, ac, bd, cc, be, ad, bf, cd, bg, u, ae, ce int32
	var af, H, bh, bi, I, bj, bk, bl, cf, cg, q, v, bm, bn, ch, ci int32
	var bo, bp, bq, br, ag, ah int32
	_, _ = bA, bT
	bs = m.G0
	b = bs - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bt {
	case 0:
		goto F
	case 1:
		goto G
	default:
		ah = 0
	}
r:
	m.G0 = b + 64
	return ah
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn774(m, l0)
	a = m.M
	ah = ag
	goto r
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto H
	}
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if a2 != 0 {
		goto I
	}
	d = 0
J:
	b1 = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	if d == e {
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < a3 {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if b6&64 == 0 {
		goto s
	}
	a4 = 1
	if d == e {
		t = a4
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if U == 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 1 <= a5 {
		goto M
	}
	a9 = 0
N:
	af = a9
t:
	if af == 0 {
		goto b
	}
K:
	Fn867(m, a1, b+44, b+60, b+56)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 48525
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	q = m.Env.PyObject_CallFunction(m, cg, bl+27538, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto O
	}
	if v == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn == 0 {
		bq = v
		goto u
	}
b:
	br = m.G1
	Fn761(m, br+35791, 67, br+3916)
	a = m.M
H:
	ag = 0
	goto i
f:
	if j == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
v:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		j = F
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		j = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = F
	goto f
m:
	if C == 0 {
		j = D
		goto f
	}
	E = C
	F = D
	goto v
g:
	C = B
	D = 0
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	if z == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aF = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if r == 0 {
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		f = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
	f = r
x:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if bQ != 0 {
		goto Q
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 53025
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aJ+62460, b+32)
	a = m.M
	C = n
	D = f
	goto m
h:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		ag = ax
		goto i
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	ag = az
	goto i
z:
	at = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if at != 0 {
		aA = as
		n = k
		aB = at
		aC = Q
		goto w
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		l = k
		goto h
	}
	bH = m.G25
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn785(m, au, bI)
	a = m.M
	if bJ == 0 {
		B = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto h
o:
	bF = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != bF {
		goto R
	}
	if ao <= i {
		l = g
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bG+i<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap < 1073741824 {
		ar = ap
		O = L
		goto A
	}
	P = L
B:
	aA = i + 1
	n = g
	aB = P
	aC = 0
	goto w
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	if l2 == J {
		C = y
		D = J
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		as = am
		k = y
		Q = an
		goto z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = am
	K = bE
	g = y
	goto o
F:
	bu = m.G5
	if l2 == bu {
		goto S
	}
	if l2 == 0 {
		goto a
	}
	bv = m.G1
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+36494)
	a = m.M
	goto a
S:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 117058
		by = m.G41
		bz = *(*int32)(unsafe.Add(a, uint32(by)))
		bA = m.Env.PyErr_Format(m, bz, ai+9011, b+16)
		a = m.M
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = m.G14
	if w == bB {
		goto T
	}
	bC = m.G13
	if w != bC {
		goto U
	}
T:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		i = aj
		K = w
		g = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
	i = aj
	K = w
	g = h
	goto o
U:
	x = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if x == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	if al != 0 {
		as = -1
		k = x
		Q = al
		goto z
	}
	E = x
	F = 0
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	P = O
	goto B
R:
	if ao <= i {
		l = g
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+i<<2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		P = N
		goto B
	}
	ar = aq
	O = N
	goto A
P:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto V
	}
	bM = m.G22
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aH, bN)
	a = m.M
	if bO == 0 {
		B = n
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aI = Fn764(m, R)
	a = m.M
	if aI == 0 {
		B = n
		goto g
	}
	f = aI
	goto x
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G12
	if bU == bV {
		goto W
	}
	aO = b + 48
	s = f
	o = 0
	aP = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	aQ = Fn754(m, s, aO, aP)
	a = m.M
	if o == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if aQ == 0 {
		B = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = aQ
	goto r
W:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aO = b + 44
	s = S
	o = T
	aP = 3
	goto X
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	d = b0
	goto J
j:
	ce = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	af = ce
	goto t
s:
	if a3&67108864 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= Y {
		goto aa
	}
	ae = 0
E:
	af = ae
	goto t
c:
	a9 = t
	goto N
L:
	X = d
ab:
	if X == 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if a8 != e {
		X = a8
		goto ab
	}
	t = a4
	goto c
M:
	V = U + 16
	W = a5 + -1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	a7 = base.B2i32(a6 == e)
	if a6 == e {
		t = a7
		goto c
	}
	if W != 0 {
		V = V + 4
		W = W + -1
		goto ad
	}
	t = a7
	goto c
ac:
	b7 = m.G24
	t = base.B2i32(e == b7)
	goto c
aa:
	Z = e + 16
	ba = Y
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d == b8 {
		goto af
	}
	bb = ba + -1
	if bb != 0 {
		Z = Z + 4
		ba = bb
		goto ae
	}
	aa = 0
ag:
	p = *(*int32)(unsafe.Add(a, uint32(e+16+aa<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if -1 < ca {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cb&64 == 0 {
		goto d
	}
	G = 1
	if d == p {
		u = G
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ab == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bc < 1 {
		goto d
	}
	ac = ab + 16
	bd = bc
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cc == p {
		u = G
		goto e
	}
	be = bd + -1
	if be == 0 {
		goto d
	}
	ac = ac + 4
	bd = be
	goto ai
af:
	ae = 1
	goto E
e:
	ae = u
	goto E
aj:
	u = 0
	goto e
d:
	bg = aa + 1
	if bg != Y {
		aa = bg
		goto ag
	}
	goto aj
ah:
	ad = d
ak:
	if ad == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bf != p {
		ad = bf
		goto ak
	}
	u = G
	goto e
al:
	cd = m.G24
	if p == cd {
		u = G
		goto e
	}
	goto d
u:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto b
O:
	m.Env.PyException_SetCause(m, q, v)
	a = m.M
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetObject(m, ci, q)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto b
	}
	bq = q
	goto u
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aJ, b, w, x, y, N, z, O, A, P, B, Q, C, R, aK int32
	var aL, S, aM, g, T, h, aN, aO, D, U, aP, aQ, V, aR, aS, aT int32
	var E, aU, d, F, W, X, G, Y, Z, aa, i, ab, ac, H, ad, I int32
	var ae, J, af, aV, j, ag, K, aW, L, ah, aX, ai, aY, aZ, e, a0 int32
	var aj, ak, a1, a2, a3, c, a4, al, a5, k, am, an, l, ao, ap, aq int32
	var ar, n, as, at, a6, o, au, a7, av, a8, a9, aw, p, ba, bb, bc int32
	var q, ax, ay, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG, aH int32
	var f int32
	var aI, bd, be, bf int64
	_, _, _ = a0, a3, bc
	v = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	w = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == v {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27538
	a0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	aj = e + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto A
	}
	ak = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, e+124398, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = m.G1
	Fn1610(m, aH+92166, 427, aH+1428)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, p+124398, b+32)
	a = m.M
	goto d
a:
	a4 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < al {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = al + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a6 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		f = a6
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = m.G5
	if 1073741823 < au {
		f = a7
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	a8 = m.G5
	if av != 0 {
		f = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a9 = m.G5
	f = a9
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		ac = d
		H = v
		ad = d
		goto t
	case 1:
		Z = d
		aa = d
		goto u
	case 2:
		X = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aK = m.G1
	aL = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, x, aK+93776)
	a = m.M
	if aL < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		h = S
		goto E
	}
	aM = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	h = g
E:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		goto G
	}
	aO = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
G:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP != 0 {
		goto I
	}
	aQ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < V {
		goto J
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = V + 1
J:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
I:
	if 1 < uint32(l2) {
		c = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		aw = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		c = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aU == 0 {
		aw = E
		goto r
	}
	c = h
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto p
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto q
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if H != 0 {
		K = H
		goto R
	}
	aV = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	K = j
R:
	if ad == 0 {
		goto T
	}
	aW = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
T:
	if ac == 0 {
		c = K
		goto a
	}
	aX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ai {
		goto V
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	c = K
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ac = Z
	H = i
	ad = aa
	goto t
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	Z = X
	aa = 0
	goto u
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	X = 0
	goto v
y:
	aj = e + 7192
	goto z
A:
	ak = 2
	goto B
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, O, o, P, x, Q, y, R, z, S, aG, aH, A, T int32
	var B, U, C, V, p, aI, aJ, aK, aL, aM, W, X, D, E, aN, F int32
	var G, h, i, aO, aP, aQ, aR, Y, j, d, Z, aS, aT, aU, c, aa int32
	var ab, aV, ac, ad, ae, af, ag, aW, H, aX, k, ah, ai, aY, aZ, a0 int32
	var aj, ak, e, al, q, am, a1, a2, an, I, ao, a3, J, ap, g, aq int32
	var K, a4, r, L, ar, f, s, as, at, au, av, aw, ax, l, t, a5 int32
	var a6, a7, u, ay, az, v, aA, aB, w, aC, aD, aE, n int32
	var a8, a9 int64
	_, _ = aK, a7
	N = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == N {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aE = m.G1
	Fn1992(m, aE+11621, 64, aE+2914)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+124398, b+32)
	a = m.M
	goto c
y:
	l = i + 2
	goto b
z:
	l = i + 3
	goto b
A:
	l = l2 + E
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto C
	}
	aV = m.G5
	if c != aV {
		goto D
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto g
	}
	ae = m.G5
	af = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	r = ae
	L = af
E:
	if 1073741823 < L {
		f = r
		goto g
	}
	ar = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		n = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		n = f
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
r:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto F
	}
	D = b + 80 + l2<<2
	E = 0
G:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto A
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto G
	}
	G = l2 + F
F:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + G<<2
	i = G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto I
	}
	l = i + 1
	goto b
v:
	aL = m.G1
	aM = Fn2043(m, l3, P, b+64, b+80, l2, o, aL+11846)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn2043(m, l3, P, b+64, b+80, l2, o, aG+11846)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto H
	}
	goto f
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = K
	L = a4
	goto E
a:
	aq = m.G1
	Fn1992(m, aq+11621, g, aq+2914)
	a = m.M
	K = 0
	goto k
l:
	al = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == -1 {
		goto P
	}
	if 1073741823 < q {
		goto s
	}
	am = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto t
	}
	an = m.Env.PySequence_List(m, c)
	a = m.M
	if an != 0 {
		K = an
		goto k
	}
	g = 77
	goto a
C:
	ak = m.G1
	Fn1992(m, ak+11621, 73, ak+2914)
	a = m.M
	f = 0
	goto g
D:
	ag = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	e = k
	goto l
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ai, aZ)
	a = m.M
	if a0 != 0 {
		goto R
	}
	g = 76
	goto a
u:
	aj = Fn1994(m, H)
	a = m.M
	if aj != 0 {
		e = aj
		goto l
	}
	g = 76
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	J = 76
	if 1073741823 < q {
		g = J
		goto a
	}
	ap = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = J
	goto a
t:
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	if I == 0 {
		g = 78
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	K = I
	goto k
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, I, x, y, J, z, K, A, L, B, aI, aJ, N, aK int32
	var O, aL, P, i, aM, C, aN, j, Q, D, E, R, F, S, aO, T int32
	var aP, U, g, aQ, V, W, aR, aS, aT, e, d, aU, aV, aW, k, X int32
	var aX, Y, Z, l, G, aY, aZ, a0, aa, ab, a1, a2, c, ac, ad, ae int32
	var af, a3, a4, n, ag, H, ah, ai, aj, ak, al, a5, am, a6, an, a7 int32
	var a8, ao, ap, aq, ar, o, as, f, p, at, au, q, av, aw, r, ax int32
	var ay, az, s, a9, ba, bb, t, aA, aB, u, aC, aD, v, aE, aF, aG int32
	var h int32
	var bc, bd int64
	_, _, _ = aQ, aT, bb
	w = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	V = g + 6718
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto y
	}
	W = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, g+124398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn2087(m, aG+92346, 130, aG+4378)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+124398, b+32)
	a = m.M
	goto d
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto A
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+51173)
	a = m.M
	o = 135
g:
	as = m.G1
	Fn2087(m, as+92346, o, as+4378)
	a = m.M
	f = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		h = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		h = f
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = f
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = w
		goto q
	case 1:
		goto B
	default:
		goto v
	}
l:
	B = 0
	aI = m.G1
	aJ = Fn2189(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aI+93776, B)
	a = m.M
	if aJ < B {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto C
	}
	aK = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < O {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = O + 1
D:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
C:
	if 1 < uint32(l2) {
		e = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		az = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		e = i
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aN == 0 {
		az = C
		goto o
	}
	e = i
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		e = D
		goto a
	}
	aO = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < T {
		goto J
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = T + 1
J:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	D = j
	goto q
w:
	V = g + 7192
	goto x
y:
	W = 2
	goto z
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	if G != aY {
		goto M
	}
	aa = 24
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l+aa)))
	if ab == 0 {
		goto r
	}
	a1 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Y, -2147483646, 0)
	a = m.M
	c = a1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ae = 135
	if c == 0 {
		o = ae
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ai = H
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
Q:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if n == 0 {
		o = ae
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if an == 0 {
		goto R
	}
	a7 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, k, am, e)
	a = m.M
	ao = a7
S:
	if 0 <= ao {
		goto T
	}
	o = 136
	goto g
r:
	a2 = m.Env.PyObject_VectorcallDict(m, l, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto O
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aZ&8 == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aa = a0
	goto N
R:
	a8 = m.Env.PyObject_SetAttr(m, k, am, e)
	a = m.M
	ao = a8
	goto S
T:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto p
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto p
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, I, aK, y, z, J, A, K, aL, aM, L, aN, N, aO, O int32
	var B, aP, r, aQ, aR, aS, s, P, Q, t, R, C, D, S, aT, T int32
	var aU, U, u, V, aV, aW, E, aX, n, W, l, aY, X, Y, Z, aZ int32
	var a0, a1, v, aa, ab, ac, ad, a2, a3, a4, ae, c, af, a5, F, a6 int32
	var o, ag, ah, a7, a8, a9, ai, d, ba, bb, G, H, aj, ak, al, am int32
	var f, e, an, ao, bc, k, ap, g, aq, ar, as, at, au, av, aw, ax int32
	var p, ay, az, h, i, aA, aB, aC, aD, aE, j, w, aF, aG, x, aH int32
	var aI, q int32
	var bd int64
	_, _, _ = aS, aY, a1
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto g
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6113
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	X = l + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 1 {
		goto A
	}
	Y = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l2 < 1 {
		goto C
	}
	Z = l + 27538
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ac = m.G1
	Fn2242(m, ac+6081, 12, ac+4109)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = j
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		q = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = j
	goto e
a:
	aE = m.G1
	Fn2242(m, aE+6081, 20, aE+4109)
	a = m.M
	j = 0
	goto c
j:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, F, a6)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	d = o
o:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G12
	if ba == bb {
		goto F
	}
	f = c
	e = 0
	an = b + 64 | 4
	ao = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bc = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	if k == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
I:
	g = m.Env.PyObject_Vectorcall(m, f, an, ao, k)
	a = m.M
	if e == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= p {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = g
	goto c
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ad, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn2244(m, E)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto j
f:
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if n == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	c = n
	goto j
l:
	switch l2 + -1 {
	case 0:
		C = 0
		goto s
	case 1:
		goto L
	default:
		goto x
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aL = m.G1
	aM = Fn2282(m, l3, l1+l2<<2, b+64, b+56, l2, y, aL+6113)
	a = m.M
	if aM < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto M
	}
	aN = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < N {
		goto N
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = N + 1
N:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	B = O
M:
	if l2 != 0 {
		u = B
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		u = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 6113
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+124398, b+32)
	a = m.M
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		u = C
		goto f
	}
	aT = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < T {
		goto R
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = T + 1
R:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	u = U
	goto f
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	C = t
	goto s
y:
	X = l + 7192
	goto z
A:
	Y = 1
	goto B
C:
	Z = l + 124857
	goto D
b:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto u
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = 0
	i = c
	goto b
u:
	ai = Fn2244(m, F)
	a = m.M
	if ai != 0 {
		d = ai
		goto o
	}
	h = 0
	i = c
	goto b
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	f = G
	e = H
	an = b + 64
	ao = 3
	goto G
H:
	if e == 0 {
		h = d
		i = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		h = d
		i = f
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		h = d
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = d
	i = f
	goto b
}
func Fn2538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aF, b, G, u, v, H, w, I, x, J, aG, aH, aI, aJ, K int32
	var aK, aL, aM, y, aN, z, L, N, A, O, B, P, aO, Q, aP, aQ int32
	var g, aR, R, S, aS, aT, aU, T, aV, C, aW, h, U, V, aX, aY int32
	var aZ, W, c, a0, X, a1, Y, a2, a3, d, k, Z, a4, a5, D, E int32
	var aa, ab, ac, ad, i, e, ae, af, a6, a7, l, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, f, n, ar, as, o, at, au, p, av, aw int32
	var ax, q, a8, a9, ba, r, ay, az, s, aA, aB, t, aC, aD, aE, j int32
	var bb, bc int64
	_, _, _ = aR, aU, ba
	F = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52626
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	R = g + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto A
	}
	S = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, g+124398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aE = m.G1
	Fn2443(m, aE+52596, 122, aE+3187)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 52626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, q+124398, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aV, C, aW)
	a = m.M
	if h == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
p:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[27])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto D
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a2
E:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G12
	if a4 == a5 {
		goto G
	}
	i = d
	e = 0
	ae = b + 68
	af = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	l = Fn2432(m, i, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if l == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		f = am
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	f = ao
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		j = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		j = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	aG = m.G1
	aH = Fn2528(m, l3, l1+l2<<2, b+64, b+80, l2, u, aG+52626)
	a = m.M
	if aH < 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		goto J
	}
	aJ = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < K {
		goto K
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = K + 1
K:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
J:
	if 1 < uint32(l2) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		ax = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aN == 0 {
		ax = y
		goto o
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if N == 0 {
		goto b
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto Q
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
Q:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	goto b
I:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	N = 0
	goto u
y:
	R = g + 7192
	goto z
A:
	S = 2
	goto B
a:
	aq = m.G1
	Fn2443(m, aq+52596, 138, aq+3187)
	a = m.M
	f = 0
	goto t
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto S
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, V, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	W = Fn2446(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
D:
	a3 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a3
	goto E
F:
	if 1073741823 < k {
		goto a
	}
	ap = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	i = D
	e = E
	ae = b + 64
	af = 2
	goto H
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27538
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+124398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn2443(m, aF+47456, 171, aF+3187)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+124398, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn2528(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47486)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G17
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 7192
	goto z
A:
	ai = 2
	goto B
}
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27538
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+124398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn2443(m, aF+47397, 572, aF+3187)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+124398, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn2528(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47486)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G17
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 7192
	goto z
A:
	ai = 2
	goto B
}
func Fn3430(m *base.Module) int32 {
	a := m.M
	var ax, b, r, ay, s, t, u, az, v, w, x, y, z, aA, A, B int32
	var aB, C, D, E, aC, F, G, aD, H, I, J, aE, K, h, aF, aG int32
	var L, i, aH, aI, N, j, aJ, O, d, aK, aL, aM, aN, P, Q, aO int32
	var R, k, aP, aQ, S, T, aR, U, e, aS, aT, aU, aV, V, l, aW int32
	var aX, W, n, aY, aZ, X, Y, a0, Z, aa, ab, a1, ac, ad, a2, ae int32
	var f, a3, a4, a5, a6, af, c, a7, a8, a9, ba, bb, bc, bd, be, ag int32
	var g, bf, bg, bh, bi, ah, bj, bk, ai, bl, bm, aj, ak, bn, al, o int32
	var p, bo, bp, am, q, bq, an, br, bs, ao, bt, ap, bu, aq, ar, as int32
	var bv, at, au, av, aw int32
	var bw, bx, by, bz int64
	ax = m.G0
	b = ax - 32
	m.G0 = b
	r = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	s = m.G5
	t = m.Env.PySlice_New(m, s, ay, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	v = m.G5
	w = m.Env.PySlice_New(m, az, v, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, H, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bx = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, a0, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[76]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	ag = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	ah = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))) = ah
	if ah == 0 {
		goto a
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93]))) = ai
	if ai == 0 {
		goto a
	}
	bl = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[96]))) = al
	if al == 0 {
		goto a
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98]))) = am
	if am == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	by = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	an = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101]))) = an
	if an == 0 {
		goto a
	}
	br = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = m.G1
	ao = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[102]))) = ao
	if ao == 0 {
		goto a
	}
	bt = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	at = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[106]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[108]))) = av
	if av != 0 {
		aw = 0
		goto b
	}
a:
	aw = -1
b:
	m.G0 = b + 32
	return aw
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, I, aJ, s, J, y, K, z, L, A, aK, aL, B, N, C int32
	var O, t, aM, aN, aO, D, aP, aQ, P, E, F, Q, aR, R, S, G int32
	var j, k, aS, aT, aU, aV, T, aW, U, d, c, aX, V, aY, aZ, W int32
	var H, a0, X, a1, Y, a2, a3, e, a4, Z, a5, aa, a6, a7, ab, ac int32
	var ad, a8, ae, a9, af, ba, bb, f, bc, ag, bd, ah, be, bf, ai, aj int32
	var ak, bg, al, bh, am, bi, bj, g, bk, an, bl, ao, bm, bn, ap, aq int32
	var ar, as, at, au, l, n, av, aw, h, ax, ay, o, p, az, aA, i int32
	var u, aB, aC, q, v, bo, bp, bq, w, aD, aE, x, aF, aG, aH, r int32
	var br int64
	_, _ = aO, bq
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	br = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+124398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aH = m.G1
	Fn3445(m, aH+88052, 57, aH+4445)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+124398, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto b
u:
	q = j + 3
	goto b
f:
	aW = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[77])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if V == 0 {
		goto v
	}
	aY = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aY
w:
	H = 0
	if H <= W {
		goto x
	}
	h = 58
a:
	ax = m.G1
	Fn3445(m, ax+88052, h, ax+4445)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		i = H
		goto h
	}
	o = H
	p = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		i = o
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		r = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = i
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
		q = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto z
	}
	G = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 72 + G<<2
A:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS == 0 {
		q = j
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aT != 0 {
		goto B
	}
	q = j + 1
	goto b
q:
	D = 0
	aP = m.G1
	aQ = Fn3571(m, l3, J, b+56, D, b+72, l2, s, aP+93776, D)
	a = m.M
	if aQ < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aK = m.G1
	aL = Fn3571(m, l3, J, b+56, A, b+72, l2, s, aK+93776, A)
	a = m.M
	if aL < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aU == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aV == 0 {
		goto u
	}
	T = j + 4
	if T != 2 {
		j = T
		k = k + 16
		goto A
	}
	goto f
v:
	aZ = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aZ
	goto w
x:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[111])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto G
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a2
H:
	if e != 0 {
		goto I
	}
	h = 59
	goto a
G:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a3
	goto H
I:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[78])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto J
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = a6
K:
	if 0 <= ab {
		goto L
	}
	l = e
	n = 59
m:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		h = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto a
J:
	a7 = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = a7
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto M
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = ba
N:
	if f != 0 {
		goto O
	}
	h = 60
	goto a
M:
	bb = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = bb
	goto N
O:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ah == 0 {
		goto P
	}
	be = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = be
Q:
	if 0 <= ai {
		goto R
	}
	l = f
	n = 60
	goto m
P:
	bf = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bf
	goto Q
R:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[80])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto S
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bi
T:
	if g != 0 {
		goto U
	}
	h = 61
	goto a
S:
	bj = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bj
	goto T
U:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto V
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = bm
W:
	if 0 <= ap {
		goto X
	}
	l = g
	n = 61
	goto m
V:
	bn = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = bn
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		o = as
		p = c
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	o = au
	p = c
	goto k
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, al, b, am, s, t, y, u, an, ao, f, p, ap, aq, ar, q int32
	var z, c, as, d, A, at, B, au, C, av, r, aw, ax, ay, D, E int32
	var az, e, F, aA, G, aB, H, aC, aD, g, I, J, K, v, aE, aF int32
	var k, L, N, aG, aH, h, O, P, Q, R, S, T, U, aI, V, W int32
	var aJ, aK, aL, aM, X, Y, i, j, Z, aa, ab, ac, ad, ae, af, ag int32
	var w, ah, l, n, ai, aj, ak, o int32
	var aN int64
	_, _, _ = ar, ay, aM
	x = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	am = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	if l3 == x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 124857
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+124398, b+16)
	a = m.M
a:
	ak = m.G1
	Fn3445(m, ak+98552, 190, ak+4445)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
h:
	F = 0
	if e != 0 {
		goto s
	}
	i = F
	j = 0
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if i == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto b
	}
	af = i
t:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b:
	ag = m.G1
	Fn3445(m, ag+98552, 191, ag+4445)
	a = m.M
	w = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == w {
		o = w
		goto c
	}
	l = w
	n = ah
k:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		o = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto c
u:
	az = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	e = az
	goto h
v:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	as = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
w:
	at = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[115])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if C == 0 {
		goto u
	}
	av = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	e = av
	goto h
f:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto e
g:
	u = 0
	an = m.G1
	ao = Fn3571(m, l3, l1+l2<<2, b+80, u, b+76, l2, s, an+99176, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < u {
		goto v
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+124398, b+48)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
s:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[116])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if H == 0 {
		goto z
	}
	aC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	g = aC
A:
	if g == 0 {
		i = F
		j = e
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
B:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483647), v)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k != 0 {
		goto C
	}
	i = g
	j = v
	goto i
z:
	aD = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	g = aD
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483645), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = m.G27
	if U == aI {
		l = h
		n = c
		goto k
	}
	V = m.G5
	if h == V {
		l = V
		n = c
		goto k
	}
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, W+27439, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto b
	}
	af = h
	goto t
}
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, aP, C, D, Q, E, aQ, aR, k, u, aS, aT, aU, v int32
	var R, c, S, l, aV, F, n, aW, T, G, w, aX, aY, aZ, U, V int32
	var W, H, X, a0, r, d, e, a1, Y, a2, Z, a3, a4, q, aa, a5 int32
	var a6, a7, ab, x, ac, ad, ae, af, ag, ah, I, ai, a8, aj, a9, ba int32
	var o, J, y, ak, al, am, p, bb, an, bc, ao, bd, be, ap, aq, ar int32
	var bf, as, bg, at, bh, bi, K, f, g, z, au, av, h, s, A, aw int32
	var ax, B, ay, az, aA, aB, aC, aD, aE, L, aF, aG, N, aH, aI, O int32
	var aJ, aK, i, j, aL, aM, aN, t int32
	var bj int64
	_, _ = aU, aZ
	P = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aP = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == P {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 104743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+124398, b)
	a = m.M
a:
	aN = m.G1
	Fn3445(m, aN+104567, 210, aN+4445)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
n:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[87])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Z == 0 {
		goto v
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	q = a3
w:
	if q != 0 {
		goto x
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn3444(m, l, a6)
	a = m.M
	if a7 != 0 {
		goto y
	}
	Fn3447(m, l, d, r, e)
	a = m.M
	h = aa
	s = 212
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aC = m.G1
	Fn3445(m, aC+104567, s, aC+4445)
	a = m.M
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE != 0 {
		i = aE
		j = aD
		goto b
	}
	t = aD
	goto c
z:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
B:
	a0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	r = n
	d = H
	e = a0
	goto n
C:
	if k == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = aV
D:
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	if n == 0 {
		goto E
	}
	aW = m.G5
	if n != aW {
		goto z
	}
E:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto D
	}
	G = 0
	r = G
	d = G
	e = G
	goto n
l:
	if l2 != 1 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	c = v
	goto i
m:
	E = 0
	aQ = m.G1
	aR = Fn3571(m, l3, l1+l2<<2, b+56, E, b+68, l2, C, aQ+104743, E)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR < E {
		goto C
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 104743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+124398, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto m
v:
	a4 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	q = a4
	goto w
b:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		t = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = j
	goto c
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	Fn3447(m, l, d, r, e)
	a = m.M
	i = c
	j = K
	goto b
y:
	I = m.G1
	Fn3445(m, I+104567, 212, I+4445)
	a = m.M
	Fn3446(m, l, b+56, b+76, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto I
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = a9
J:
	J = 0
	y = 214
	if o == J {
		f = J
		g = y
		goto e
	}
	ak = m.Env.PyObject_Hash(m, o)
	a = m.M
	if ak != -1 {
		goto K
	}
	f = o
	g = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3447(m, l, d, r, e)
	a = m.M
	if z == 0 {
		h = f
		s = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		h = f
		s = g
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		h = f
		s = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = f
	s = g
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if x == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		i = c
		j = q
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		i = c
		j = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		i = c
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = q
	goto b
I:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = ba
	goto J
K:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = m.Env.PyLong_FromSsize_t(m, ak)
	a = m.M
	if p == 0 {
		f = J
		g = y
		goto e
	}
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[87])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ao == 0 {
		goto L
	}
	bd = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, p)
	a = m.M
	ap = bd
M:
	if 0 <= ap {
		goto N
	}
	f = p
	g = y
	goto e
L:
	be = m.Env.PyObject_SetAttr(m, c, an, p)
	a = m.M
	ap = be
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto O
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	K = bh
P:
	if K != 0 {
		goto H
	}
	f = 0
	g = 215
	goto e
O:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	K = bi
	goto P
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aQ, b, aR, F, G, N, H, aS, aT, l, u, aU, aV, aW, v int32
	var O, c, aX, P, aY, Q, aZ, w, a0, a1, a2, R, S, a3, f, x int32
	var T, a4, a5, a6, a7, U, V, W, X, Y, a8, Z, a9, aa, ba, bb int32
	var g, bc, bd, be, bf, ab, ac, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var j, n, bk, ai, bl, aj, bm, bn, o, I, ak, al, am, an, h, bo int32
	var ao, bp, ap, bq, br, d, bs, bt, aq, ar, as, bu, J, y, at, k int32
	var z, au, av, aw, ax, bv, ay, bw, az, bx, by, e, aA, bz, bA, aB int32
	var aC, aD, bB, aE, K, aF, aG, aH, aI, A, B, C, D, aJ, aK, aL int32
	var p, q, r, s, aM, i, E, aN, aO, aP, t int32
	var bC int64
	_, _ = aW, a2
	L = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aR = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == L {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 14386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+124398, b)
	a = m.M
a:
	aP = m.G1
	Fn3445(m, aP+14335, 375, aP+4445)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = 379
	T = 0
	if f == T {
		D = x
		goto d
	}
	a4 = m.G18
	if f == a4 {
		goto l
	}
	a5 = m.G17
	if f == a5 {
		goto l
	}
	a6 = m.G5
	if f != a6 {
		goto z
	}
l:
	a7 = m.G18
	W = base.B2i32(f == a7)
A:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if W != 0 {
		goto B
	}
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto C
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = ba
D:
	if g == 0 {
		D = x
		goto d
	}
	bc = m.G18
	if g == bc {
		goto n
	}
	bd = m.G17
	if g == bd {
		goto n
	}
	be = m.G5
	if g != be {
		goto E
	}
n:
	bf = m.G18
	ad = base.B2i32(g == bf)
F:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ad == 0 {
		goto G
	}
B:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[111])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = bi
I:
	n = 380
	if j == 0 {
		D = n
		goto d
	}
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto J
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	A = 0
	B = j
	C = n
f:
	p = A
	q = B
	r = 0
	s = C
e:
	Fn3426(m, q)
	a = m.M
	Fn3426(m, p)
	a = m.M
	Fn3426(m, r)
	a = m.M
	aM = m.G1
	Fn3445(m, aM+14335, s, aM+4445)
	a = m.M
	i = T
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		t = i
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto c
M:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto k
N:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[111])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto M
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aZ
	goto k
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
j:
	H = 0
	aS = m.G1
	aT = Fn3571(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aS+14386, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < H {
		goto N
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 14386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+124398, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	aL = 0
	p = aJ
	q = aL
	r = aL
	s = aK
	goto e
d:
	aJ = 0
	aK = D
	goto p
z:
	U = 0
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V < U {
		A = U
		B = f
		C = x
		goto f
	}
	W = V
	goto A
q:
	aI = 0
	p = aI
	q = aI
	r = aG
	s = aH
	goto e
G:
	bv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[80])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if az == 0 {
		goto Q
	}
	bx = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	e = bx
R:
	aA = 382
	if e == 0 {
		D = aA
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G13
	if bz != bA {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB <= 1073741823 {
		goto T
	}
	i = e
	goto b
C:
	bb = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = bb
	goto D
E:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ab <= ac {
		ad = ac
		goto F
	}
	p = 0
	q = g
	r = ab
	s = x
	goto e
H:
	bj = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = bj
	goto I
J:
	bn = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bn
	goto K
L:
	I = Fn3635(m, j, o)
	a = m.M
	if I == 0 {
		A = o
		B = j
		C = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aG = I
		aH = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[80])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto U
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bq
V:
	if d == 0 {
		aJ = h
		aK = n
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G13
	if bs != bt {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= 1073741823 {
		goto X
	}
	k = d
h:
	z = m.Env.PyNumber_Add(m, h, k)
	a = m.M
	if z == 0 {
		A = h
		B = k
		C = n
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw <= 1073741823 {
		goto Y
	}
	i = z
	goto b
U:
	br = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = br
	goto V
u:
	if 1073741823 < J {
		k = y
		goto h
	}
	at = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		k = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = y
	goto h
W:
	as = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if as != 0 {
		goto Z
	}
	p = h
	q = 0
	r = d
	s = n
	goto e
X:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	J = ar
	y = d
	goto u
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bu
	y = as
	goto u
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = z
	goto b
Q:
	by = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	e = by
	goto R
v:
	if 1073741823 < K {
		goto w
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	i = aE
	goto b
S:
	aD = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aD == 0 {
		aG = e
		aH = aA
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = aD
	K = bB
	goto v
T:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	aE = e
	K = aC
	goto v
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, F, aF, y, z, G, A, aG, aH, H, aI, I, aJ, J, i int32
	var aK, o, aL, aM, aN, p, K, L, B, N, aO, O, aP, aQ, aR, q int32
	var aS, aT, aU, r, P, Q, R, S, s, C, aV, aW, T, l, j, U int32
	var aX, t, aY, f, V, W, aZ, a0, a1, X, Y, Z, a2, a3, a4, aa int32
	var g, a5, ab, a6, ac, a7, a8, d, u, ad, ae, a9, ba, af, ag, D int32
	var ah, ai, aj, ak, al, h, bb, am, bc, an, bd, be, e, v, ao, ap int32
	var bf, bg, aq, ar, E, as, at, au, av, aw, ax, ay, c, az, k, w int32
	var aA, aB, x, aC, aD, n int32
	var bh int64
	_, _ = aN, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 14254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+124398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	R = m.G1
	Fn3445(m, R+14241, 862, R+4445)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = k
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		n = k
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = k
	goto d
a:
	az = m.G1
	Fn3445(m, az+14241, c, az+4445)
	a = m.M
	k = 0
	goto g
b:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	t = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aX, t, aY)
	a = m.M
	if l == 0 {
		goto w
	}
	if f == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		h = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	h = f
m:
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if an == 0 {
		goto y
	}
	bd = m.T0[an].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	e = bd
z:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto A
	}
	if 1073741823 < v {
		goto n
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
C:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aq != 0 {
		k = aq
		goto g
	}
	c = 870
	goto a
o:
	S = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = base.B2i32(i == S)
	if i == S {
		l = C
		j = s
		goto b
	}
	aV = m.G17
	if i == aV {
		l = C
		j = s
		goto b
	}
	aW = m.G5
	if i == aW {
		l = C
		j = s
		goto b
	}
	T = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= T {
		l = T
		j = s
		goto b
	}
	c = 869
	goto a
k:
	if l2 != 1 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aO = m.G18
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto E
	}
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
E:
	aQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = 1
	j = aR
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	A = 0
	aG = m.G1
	aH = Fn3571(m, l3, l1+l2<<2, b+56, A, b+72, l2, y, aG+14254, A)
	a = m.M
	if aH < A {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		i = H
		goto F
	}
	aI = m.G18
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < I {
		goto G
	}
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I + 1
G:
	J = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	i = J
F:
	if l2 != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 14254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+124398, b+32)
	a = m.M
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto l
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	c = ax
	goto a
w:
	if f == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		g = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	g = f
q:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto J
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	d = a7
K:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto L
	}
	if 1073741823 < u {
		goto r
	}
	ad = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ai = D
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
N:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if af != 0 {
		k = af
		goto g
	}
	c = 871
	goto a
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto s
	}
	aZ = m.G22
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 870
	goto a
s:
	X = Fn3464(m, t)
	a = m.M
	if X != 0 {
		h = X
		goto m
	}
	c = 870
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto t
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 != 0 {
		goto P
	}
	c = 871
	goto a
t:
	aa = Fn3464(m, t)
	a = m.M
	if aa != 0 {
		g = aa
		goto q
	}
	c = 871
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
J:
	a8 = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	d = a8
	goto K
L:
	if !(u <= 1073741823) {
		c = 871
		goto a
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 871
	if ak == 0 {
		ax = al
		ay = g
		goto p
	}
	c = al
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, h, am)
	a = m.M
	e = be
	goto z
A:
	if !(v <= 1073741823) {
		c = 870
		goto a
	}
	av = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	aw = 870
	if av != 0 {
		c = aw
		goto a
	}
	ax = aw
	ay = h
	goto p
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, w, x, J, y, aO, aP, i, p, aQ, aR, aS, q int32
	var K, z, L, aT, N, A, aU, O, aV, r, aW, aX, aY, P, Q, aZ int32
	var c, R, S, B, a0, T, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, s, U, V, bc, bd, g, C, W, X, Y, Z, be, D, bf, j int32
	var aa, ab, bg, bh, bi, ac, f, E, bj, bk, k, bl, bm, F, G, ad int32
	var ae, af, ag, l, ah, ai, bn, aj, n, t, ak, al, am, an, ao, ap int32
	var o, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA, aB, d, e int32
	var h, u, aC, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var bo int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == I {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+124398, b)
	a = m.M
b:
	aL = m.G1
	Fn3445(m, aL+52523, 1176, aL+4445)
	a = m.M
c:
	m.G0 = b + 80
	return 0
k:
	R = 1180
	S = 0
	if c != 0 {
		goto x
	}
	d = 0
	e = S
	h = R
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aG = m.G1
	Fn3445(m, aG+52523, h, aG+4445)
	a = m.M
	if d == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
y:
	aZ = m.Env.PyObject_GetAttr(m, A, N)
	a = m.M
	c = aZ
	goto k
z:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aT = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[116])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if O == L {
		goto y
	}
	aV = m.T0[O].(func(*base.Module, int32, int32) int32)(m, A, N)
	a = m.M
	c = aV
	goto k
i:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	y = 0
	aO = m.G1
	aP = Fn3571(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, aO+52536, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < y {
		goto z
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+124398, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G27
	if B != a0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
E:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[128])))
	g = Fn3655(m, b+76, bd)
	a = m.M
	if g != 0 {
		goto F
	}
	d = 0
	e = S
	h = R
	goto a
m:
	d = g
	e = 0
	h = 1181
	goto a
n:
	d = aA
	e = 0
	h = aB
	goto a
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = ax
	aB = az
	goto n
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at < 1073741824 {
		goto H
	}
	au = m.G1
	Fn3445(m, au+52523, 1180, au+4445)
	a = m.M
	goto d
C:
	a1 = m.G26
	if B != a1 {
		goto I
	}
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if s == 0 {
		goto G
	}
	goto E
I:
	a5 = m.G10
	if B == a5 {
		a6 = m.G10
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[127])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto p
F:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[129])))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, D, bf)
	a = m.M
	if j == Y {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
r:
	E = 1181
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[130])))
	k = m.Env.PyUnicode_Concat(m, g, bk)
	a = m.M
	if k == 0 {
		d = g
		e = f
		h = E
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G12
	if bl == bm {
		goto K
	}
	l = f
	ah = b + 68
	ai = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	aj = 0
	n = Fn3456(m, l, ah, ai, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		aA = g
		aB = E
		goto n
	}
	o = 0
	Fn3493(m, n, o, o, o)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		d = g
		e = o
		h = E
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 1181
	if ar == 0 {
		ax = g
		ay = n
		az = as
		goto o
	}
	d = g
	e = o
	h = as
	goto a
J:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	bg = m.G22
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ab, bh)
	a = m.M
	if bi == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn3464(m, D)
	a = m.M
	if ac == 0 {
		goto m
	}
	f = ac
	goto r
K:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	l = G
	ah = b + 64
	ai = 2
	goto L
H:
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 1180
	H = 0
	if av != 0 {
		d = H
		e = H
		h = aw
		goto a
	}
	ax = H
	ay = c
	az = aw
	goto o
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aM, b, K, y, z, L, A, N, B, O, C, aN, aO, P, aP int32
	var Q, aQ, R, l, aR, D, aS, n, S, E, F, T, G, U, aT, V int32
	var aU, W, g, aV, X, Y, aW, aX, aY, h, Z, aZ, a0, a1, H, a2 int32
	var i, aa, ab, a3, a4, a5, ac, c, a6, ad, a7, ae, a8, a9, d, o int32
	var af, ba, bb, I, J, ag, ah, ai, aj, j, e, ak, al, am, p, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, f, q, ay, az, r, aA int32
	var aB, s, aC, aD, aE, t, bc, bd, be, u, aF, aG, v, aH, aI, w int32
	var aJ, aK, aL, k int32
	var bf, bg int64
	_, _, _ = aV, aY, be
	x = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45727
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	X = g + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto A
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+124398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn3445(m, aL+45714, 1409, aL+4445)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124398, b+32)
	a = m.M
	goto e
b:
	Z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if i == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		c = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
p:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto D
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = a8
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < o {
		goto q
	}
	af = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G12
	if ba == bb {
		goto G
	}
	j = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	p = Fn3456(m, j, ak, al, am)
	a = m.M
	if e == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if p == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto t
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		k = f
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = f
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		E = x
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	C = 0
	aN = m.G1
	aO = Fn3571(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+45727, C)
	a = m.M
	if aO < C {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		l = P
		goto J
	}
	aP = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Q {
		goto K
	}
	aQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q + 1
K:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	l = R
J:
	if 1 < uint32(l2) {
		h = l
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		h = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aS == 0 {
		aE = D
		goto o
	}
	h = l
	goto b
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto n
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		h = E
		goto b
	}
	aT = m.G17
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < V {
		goto Q
	}
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(aU))) = V + 1
Q:
	W = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	h = W
	goto b
I:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	E = n
	goto u
y:
	X = g + 7192
	goto z
A:
	Y = 2
	goto B
a:
	ax = m.G1
	Fn3445(m, ax+45714, 1414, ax+4445)
	a = m.M
	f = 0
	goto t
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ab, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn3464(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto p
D:
	a9 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a9
	goto E
F:
	if 1073741823 < o {
		goto a
	}
	aw = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
U:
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
	j = I
	e = J
	ak = b + 80
	al = 4
	goto H
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, A, aN, aO, i, t, aP, aQ, aR, u int32
	var K, d, L, aS, B, aT, k, N, v, aU, aV, aW, O, P, Q, aX int32
	var aY, aZ, R, f, a0, S, a1, T, a2, a3, e, w, U, V, W, a4 int32
	var a5, c, X, C, Y, Z, aa, a6, ab, a7, a8, a9, ba, l, D, ac int32
	var ad, bb, ae, bc, bd, be, bf, bg, af, bh, ag, bi, n, bj, ah, E int32
	var bk, bl, ai, bm, bn, o, F, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, bo, bp, G, H, at, au, av, aw, j, ax, p, ay, az, aA, aB int32
	var aC, aD, aE, g, h, aF, q, r, aG, aH, x, aI, aJ, aK, s int32
	var bq int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aM = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == I {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 63216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+124398, b)
	a = m.M
b:
	aK = m.G1
	Fn3445(m, aK+63203, 1456, aK+4445)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
o:
	if q == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		s = r
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = r
	goto c
a:
	aF = m.G1
	Fn3445(m, aF+63203, h, aF+4445)
	a = m.M
	q = g
	r = 0
	goto o
d:
	g = 0
	h = 1460
	goto a
g:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[124])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto v
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	e = a2
w:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto x
	}
	if 1073741823 < w {
		goto p
	}
	U = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
y:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Z = C
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y
z:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if c == 0 {
		goto d
	}
	a6 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[135])))
	if c == ab {
		goto i
	}
	a7 = m.G5
	if c == a7 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G27
	if a8 != a9 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = l & 32
	ac = int32(uint32(l)>>2) & 7
	if ac == 1 {
		goto B
	}
	if ac != 2 {
		goto C
	}
	if D == 0 {
		goto D
	}
	if l&64 != 0 {
		goto E
	}
	ad = 28
F:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad))))
	n = bb
e:
	if n == 126 {
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
G:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = m.G12
	if bo == bp {
		goto H
	}
	j = 0
	ax = b + 60
	p = d
	ay = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	az = 0
	aA = Fn3456(m, p, ax, ay, az)
	a = m.M
	if j == az {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if aA != 0 {
		q = c
		r = aA
		goto o
	}
	g = c
	h = 1463
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto K
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	R = Fn3464(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto g
L:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto g
m:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto l
n:
	A = 0
	aN = m.G1
	aO = Fn3571(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+63216, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < A {
		goto L
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 63216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124398, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto n
v:
	a3 = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	e = a3
	goto w
r:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = ap
	h = aq
	goto a
x:
	if 1073741823 < w {
		goto d
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 1460
	ao = 0
	if am != 0 {
		g = ao
		h = an
		goto a
	}
	ap = ao
	aq = an
	ar = f
	goto r
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	ai = 1462
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = Fn3456(m, bn, b+60, -2147483647, E)
	a = m.M
	if o == E {
		g = c
		h = ai
		goto a
	}
	F = 0
	Fn3493(m, o, F, F, F)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		g = c
		h = ai
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	al = 1462
	if ak == 0 {
		ap = c
		aq = al
		ar = o
		goto r
	}
	g = c
	h = al
	goto a
A:
	bj = m.Env.PyObject_RichCompare(m, c, ab, int32(2))
	a = m.M
	ah = Fn3579(m, bj)
	a = m.M
	if 0 <= ah {
		goto O
	}
	g = c
	h = 1461
	goto a
C:
	if D == 0 {
		goto P
	}
	if l&64 != 0 {
		goto Q
	}
	af = 28
R:
	ag = c + af
S:
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = bi
	goto e
D:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	n = bg
	goto e
B:
	if D == 0 {
		goto T
	}
	if l&64 != 0 {
		goto U
	}
	ae = 28
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	n = bc
	goto e
E:
	ad = 20
	goto F
T:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	n = be
	goto e
U:
	ae = 20
	goto V
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = bh
	goto S
Q:
	af = 20
	goto R
O:
	if ah == 0 {
		goto j
	}
	goto i
H:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
X:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	j = H
	ax = b + 56
	p = G
	ay = 2
	goto I
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5680(m, aD+75189, 548, aD+3791)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[142])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn5667(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5882(m, l3, I, b+56, b+72, l2, p, aL+75240)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5882(m, l3, I, b+56, b+72, l2, p, aG+75240)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn5680(m, au+75189, 549, au+3791)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5683(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5680(m, aD+75693, 563, aD+3791)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[144])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn5667(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5882(m, l3, I, b+56, b+72, l2, p, aL+75744)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5882(m, l3, I, b+56, b+72, l2, p, aG+75744)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn5680(m, au+75693, 564, au+3791)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5683(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75559
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5680(m, aD+75508, 566, aD+3791)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[145])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn5667(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5882(m, l3, I, b+56, b+72, l2, p, aL+75559)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5882(m, l3, I, b+56, b+72, l2, p, aG+75559)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn5680(m, au+75508, 567, au+3791)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5683(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5680(m, aD+82137, 729, aD+3791)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn5667(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5882(m, l3, I, b+56, b+72, l2, p, aL+82188)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5882(m, l3, I, b+56, b+72, l2, p, aG+82188)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn5680(m, au+82137, 730, au+3791)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5683(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, p, K, x, L, y, N, aO, aP, z, O, A, P int32
	var q, aQ, aR, aS, aT, aU, Q, B, C, R, aV, S, T, D, f, g int32
	var aW, aX, aY, aZ, U, V, a0, a1, E, a2, j, W, X, a3, a4, a5 int32
	var Y, c, a6, F, r, a7, a8, a9, Z, e, aa, ba, bb, bc, ab, k int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, bd, be, G, H, ak, al, am int32
	var an, l, i, ao, ap, n, aq, ar, as, at, au, av, aw, I, ax, ay int32
	var az, aA, aB, d, aC, s, aD, aE, t, aF, aG, o, u, bf, bg, bh int32
	var v, aH, aI, w, aJ, aK, aL int32
	var bi int64
	_, _ = aS, bh
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+124398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn5680(m, aL+82884, 790, aL+3791)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+124398, b+32)
	a = m.M
	goto c
y:
	o = f + 2
	goto b
z:
	o = f + 3
	goto b
f:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
l:
	a6 = m.G1
	F = 0
	r = m.Env.PyObject_Repr(m, a0)
	a = m.M
	if r == F {
		h = F
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = m.G27
	if a8 == a9 {
		e = r
		goto B
	}
	Z = Fn6003(m, r, a7)
	a = m.M
	if Z == 0 {
		h = F
		goto m
	}
	e = Z
B:
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn5891(m, b+80, 3, bc+468, ab<<25>>31+int32(uint32(ab)>>2)&7)
	a = m.M
	if k != 0 {
		goto C
	}
	h = e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = 792
	if h == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 792
	if ag == 0 {
		aA = ah
		aB = h
		goto o
	}
	d = ah
a:
	aC = m.G1
	Fn5680(m, aC+82884, d, aC+3791)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 64 + l2<<2
	R = Q
E:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if aV == 0 {
		o = B
		goto b
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto E
	}
	D = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 64 + D<<2
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW == 0 {
		o = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aX != 0 {
		goto G
	}
	o = f + 1
	goto b
v:
	aT = m.G1
	aU = Fn5882(m, l3, K, b+80, b+64, l2, p, aT+82935)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aO = m.G1
	aP = Fn5882(m, l3, K, b+80, b+64, l2, p, aO+82935)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aZ == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto F
	}
	goto f
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, X, a4)
	a = m.M
	if a5 != 0 {
		goto L
	}
	d = 791
	goto a
q:
	Y = Fn5683(m, E)
	a = m.M
	if Y != 0 {
		c = Y
		goto l
	}
	d = 791
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
o:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aA
	goto a
C:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G12
	if bd == be {
		goto M
	}
	l = c
	i = 0
	ao = b + 76
	ap = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	n = Fn5667(m, l, ao, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aw = 791
	if n == 0 {
		d = aw
		goto a
	}
	I = 0
	Fn5715(m, n, I, I, I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		d = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	az = 791
	if ay != 0 {
		d = az
		goto a
	}
	aA = az
	aB = n
	goto o
M:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = G
	i = H
	ao = b + 72
	ap = 2
	goto N
}
func Fn6671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, A, B, O, C, aR, aS, j, u, aT, aU, aV, v int32
	var P, D, Q, aW, E, aX, p, R, w, aY, aZ, a0, S, T, U, a1 int32
	var a2, a3, V, W, g, a4, X, a5, Y, a6, a7, c, Z, aa, ab, a8 int32
	var F, a9, q, ac, ad, ba, bb, bc, ae, d, bd, be, G, H, af, ag int32
	var ah, ai, h, e, aj, ak, I, bf, bg, k, al, x, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, i, bh, bi, bj, J, ax, ay, K, az int32
	var y, L, aA, aB, aC, aD, aE, o, l, aF, aG, aH, r, s, aI, aJ int32
	var aK, aL, f, aM, n, z, aN, aO, t int32
	var bk int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aQ = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 96564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+124398, b)
	a = m.M
b:
	W = m.G1
	Fn6524(m, W+96510, 323, W+2958)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = n
	goto c
a:
	aM = m.G1
	Fn6524(m, aM+96510, f, aM+2958)
	a = m.M
	n = 0
	goto d
f:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[156])))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto x
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	c = a6
y:
	if c != 0 {
		goto z
	}
	o = 0
	l = g
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aH = 328
	if o == 0 {
		f = aH
		goto a
	}
	r = o
	s = aH
l:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		f = s
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		f = s
		goto a
	}
	aK = r
	aL = s
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f = aL
	goto a
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto m
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, U, a2)
	a = m.M
	if a3 != 0 {
		goto C
	}
	f = 328
	goto a
D:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if p == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	g = p
	goto f
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	D = v
	goto g
j:
	C = 0
	aR = m.G1
	aS = Fn6625(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aR+96564, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < C {
		goto D
	}
	if l2 != 0 {
		D = j
		goto g
	}
	if j != 0 {
		D = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+124398, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto j
m:
	V = Fn6527(m, E)
	a = m.M
	if V != 0 {
		g = V
		goto f
	}
	f = 328
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
x:
	a7 = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	c = a7
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154])))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[157])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a8, F, a9)
	a = m.M
	if q == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	d = q
o:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G12
	if bd == be {
		goto H
	}
	h = c
	e = 0
	aj = b + 64 | 4
	ak = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	I = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	k = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	if k == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
K:
	x = m.Env.PyObject_Vectorcall(m, h, aj, ak, k)
	a = m.M
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if x != 0 {
		goto L
	}
	f = 328
	goto a
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto s
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ad, bb)
	a = m.M
	if bc != 0 {
		goto M
	}
	r = c
	s = 330
	goto l
s:
	ae = Fn6527(m, F)
	a = m.M
	if ae != 0 {
		d = ae
		goto o
	}
	r = c
	s = 330
	goto l
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
N:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
O:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	h = G
	e = H
	aj = b + 64
	ak = 3
	goto I
J:
	if e == 0 {
		o = h
		l = d
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		o = h
		l = d
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		o = h
		l = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = h
	l = d
	goto e
L:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aw = 333
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		f = aw
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[161])))
	bj = m.Env.PyObject_GetOptionalAttr(m, D, bi, b+64)
	a = m.M
	if bj != 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		ay = J
		goto Q
	}
	ax = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = ax
Q:
	y = i
	L = ay
R:
	if 1073741823 < L {
		n = y
		goto d
	}
	aA = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		n = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = y
	goto d
S:
	if 1073741823 < K {
		f = aw
		goto a
	}
	aB = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	aC = 333
	if aB == 0 {
		aK = i
		aL = aC
		goto A
	}
	f = aC
	goto a
P:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto S
	}
	y = az
	L = K
	goto R
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, Q, aJ, q, R, B, S, C, T, aK, U, aL, D, V, E int32
	var W, r, aM, aN, aO, aP, X, aQ, Y, F, G, Z, aR, aa, ab, H int32
	var g, h, aS, aT, aU, aV, ac, aW, ad, ae, I, aX, af, aY, aZ, c int32
	var i, J, a0, ag, ah, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var s, ai, bc, K, t, aj, e, bd, be, L, d, N, bf, ak, al, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, u, br, v, O, am, f int32
	var P, bs, bt, bu, an, bv, bw, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, j, k, l, ay, n, w, az, aA, x, aB, aC, o, y, bx, by int32
	var bz, z, aD, aE, A, aF, aG, aH, p int32
	var bA int64
	_, _ = aO, bz
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 100747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+124398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aH = m.G1
	Fn6861(m, aH+100707, 54, aH+2570)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 100747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124398, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	aW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[164])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if af == 0 {
		goto y
	}
	aY = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = aY
z:
	i = 0
	if c == i {
		j = i
		k = i
		l = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G27
	if J != a0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto B
	}
	e = c
h:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	d = Fn6867(m, be, b+68, -2147483647)
	a = m.M
	if d != 0 {
		goto C
	}
	j = 0
	k = e
	l = L
f:
	Fn6840(m, l)
	a = m.M
	Fn6840(m, k)
	a = m.M
	Fn6840(m, j)
	a = m.M
	ay = m.G1
	Fn6861(m, ay+100707, 57, ay+2570)
	a = m.M
	n = i
D:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		p = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto d
m:
	Y = (2 - l2) & 3
	if Y == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 56 + l2<<2
	Z = Y
F:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR == 0 {
		o = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		F = aa
		G = G + 4
		Z = ab
		goto F
	}
	H = aa
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = H
	h = b + 56 + H<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		o = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto H
	}
	o = g + 1
	goto a
t:
	aP = m.G1
	X = 0
	aQ = Fn6966(m, l3, R, b+64, b+56, l2, q, aP+100747, X)
	a = m.M
	if aQ < X {
		goto b
	}
	goto m
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aK = m.G1
	U = 0
	aL = Fn6966(m, l3, R, b+64, b+56, l2, q, aK+100747, U)
	a = m.M
	if aL < U {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
H:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto x
	}
	ac = g + 4
	if ac != 2 {
		g = ac
		h = h + 16
		goto G
	}
	goto e
y:
	aZ = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = aZ
	goto z
n:
	if 1073741823 < K {
		e = t
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto h
A:
	a1 = m.G26
	if J != a1 {
		goto M
	}
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
o:
	if s != 0 {
		goto N
	}
	ai = 0
	j = ai
	k = ai
	l = c
	goto f
B:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	K = ah
	t = c
	goto n
M:
	a5 = m.G10
	if J == a5 {
		a6 = m.G10
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto o
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto o
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bc
	t = s
	goto n
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G27
	if N != bf {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto P
	}
	f = d
j:
	P = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	at = Fn6980(m, b+64, 5, bv+bw+24, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if at == 0 {
		j = f
		k = e
		l = L
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = at
	goto D
r:
	if 1073741823 < O {
		f = v
		goto j
	}
	am = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		f = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = v
	goto j
O:
	bg = m.G26
	if N != bg {
		goto Q
	}
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = bj
s:
	if u != 0 {
		goto R
	}
	j = 0
	k = e
	l = d
	goto f
P:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	v = d
	O = al
	goto r
Q:
	bk = m.G10
	if N == bk {
		bl = m.G10
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = bn
		goto s
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[166])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	u = bq
	goto s
R:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u
	O = br
	goto r
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c, J, aL, b, v, K, L, n, N, aM, w, aN, aO, d, O int32
	var P, aP, Q, aQ, R, aR, q, aS, aT, aU, S, aV, e, x, T, aW int32
	var o, aX, aY, y, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, z, U int32
	var V, p, W, X, Y, Z, a8, a9, k, aa, ab, ba, bb, ac, bc, ad int32
	var bd, be, g, A, bf, ae, bg, af, bh, bi, f, r, ag, ah, bj, bk int32
	var ai, aj, B, ak, al, am, an, bl, ao, bm, ap, bn, bo, C, aq, ar int32
	var as, at, au, D, av, aw, ax, ay, az, aA, h, i, aB, E, F, bp int32
	var G, H, I, aC, s, t, aD, aE, aF, l, aG, aH, aI, aJ, u int32
	_ = aU
	aK = m.G0
	c = aK - 32
	m.G0 = c
	if l3 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto g
	}
	aL = m.G1
	Fn7130(m, aL+103879, l3)
	a = m.M
h:
	S = m.G1
	Fn7079(m, S+102803, 83, S+3565)
	a = m.M
	u = 0
e:
	m.G0 = c + 32
	return u
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		u = l
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
	goto e
v:
	aF = m.G1
	Fn7079(m, aF+102803, 84, aF+3565)
	a = m.M
	l = 0
	goto b
j:
	x = 0
	T = 85
	if e == x {
		h = x
		i = T
		goto a
	}
	aW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[172])))
	aX = m.G5
	if o != aX {
		goto w
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	p = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
y:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a9, c+24, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k != 0 {
		goto z
	}
	h = 0
	i = 86
a:
	aB = m.G1
	Fn7079(m, aB+102803, i, aB+3565)
	a = m.M
	E = 0
	F = h
m:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	H = F
	I = bp
A:
	if 1073741823 < I {
		goto n
	}
	aC = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if H == 0 {
		l = G
		goto b
	}
	s = G
	t = H
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		l = s
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = s
	goto b
C:
	aV = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	e = aV
	goto j
g:
	if l2 != 2 {
		goto D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		L = v
		goto E
	}
	K = v + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		w = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aM
F:
	if 1073741823 < w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if d == 0 {
		goto v
	}
	aP = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[171])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if R == 0 {
		goto C
	}
	aR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	e = aR
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 103879
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+124398, c)
	a = m.M
	goto h
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = az
	i = aA
	goto a
H:
	if 1073741823 < r {
		h = k
		i = A
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 88
	if aw != 0 {
		h = k
		i = ax
		goto a
	}
	ay = g
	az = k
	aA = ax
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = x
		i = T
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	D = 0
	av = 85
	if au == D {
		ay = e
		az = D
		aA = av
		goto p
	}
	h = D
	i = av
	goto a
c:
	j = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if j == 0 {
		goto q
	}
	a3 = m.G18
	if j == a3 {
		goto r
	}
	a4 = m.G17
	if j == a4 {
		goto r
	}
	a5 = m.G5
	if j != a5 {
		goto I
	}
r:
	a6 = m.G18
	z = base.B2i32(j == a6)
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if z < 0 {
		goto q
	}
	p = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G10
	if y == aZ {
		goto c
	}
	a0 = m.G26
	if y != a0 {
		goto K
	}
	if e != o {
		goto c
	}
	p = 1
	goto d
K:
	a1 = m.G27
	if y != a1 {
		goto c
	}
	if e == o {
		p = 1
		goto d
	}
	a2 = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(a2 != 0)
	goto d
I:
	a7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	z = a7
	goto J
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	C = 0
	aq = m.Env.PyObject_VectorcallMethod(m, bo, c+24, int32(-2147483646), C)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if aq != 0 {
		E = aq
		F = C
		goto m
	}
	h = C
	i = 91
	goto a
z:
	ba = m.G5
	if k == ba {
		goto M
	}
	bb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[176])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ad == 0 {
		goto N
	}
	bd = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bd
O:
	A = 88
	if g == 0 {
		h = k
		i = A
		goto a
	}
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[177])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto P
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	f = bh
Q:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto H
	}
	if 1073741823 < r {
		goto u
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, bk, c+24, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto f
	}
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		al = B
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto f
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if ai == 0 {
		h = k
		i = A
		goto a
	}
	E = ai
	F = k
	goto m
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = m.G5
	if an <= 1073741823 {
		goto T
	}
	s = d
	t = bl
	goto B
N:
	be = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = be
	goto O
P:
	bi = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	f = bi
	goto Q
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	bm = m.G5
	G = d
	H = bm
	I = ao
	goto A
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, s, L, B, N, C, O, aQ, aR, D, P, E, Q int32
	var t, aS, aT, aU, aV, aW, R, F, G, S, aX, T, U, H, k, l int32
	var aY, aZ, a0, a1, V, e, c, W, a2, X, a3, Y, a4, a5, d, a6 int32
	var a7, Z, aa, f, a8, a9, u, g, ab, ac, ad, ae, ba, af, I, bb int32
	var ag, h, o, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, n, i, ax, ay, az, aA, aB, aC, aD, J, aE, v int32
	var w, aF, aG, j, x, aH, aI, q, y, bc, bd, be, z, aJ, aK, A int32
	var aL, aM, aN, r int32
	var bf int64
	_, _ = aU, be
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+124398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aN = m.G1
	Fn8194(m, aN+39001, 117, aN+1717)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+124398, b+32)
	a = m.M
	goto b
z:
	q = k + 2
	goto a
A:
	q = k + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	a2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[181])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Y == 0 {
		goto C
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	d = a4
D:
	if d != 0 {
		goto E
	}
	n = c
	i = 0
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if i == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aD = m.G1
	Fn8194(m, aD+39001, 127, aD+1717)
	a = m.M
	J = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == J {
		j = J
		goto j
	}
	v = aE
	w = J
F:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		j = w
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		j = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = j
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		r = j
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = j
	goto d
o:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto G
	}
	F = l2
	G = b + 56 + l2<<2
	S = R
H:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if aX == 0 {
		q = F
		goto a
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto H
	}
	H = T
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = H
	l = b + 56 + H<<2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY == 0 {
		q = k
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aZ != 0 {
		goto J
	}
	q = k + 1
	goto a
w:
	aV = m.G1
	aW = Fn8239(m, l3, L, b+64, b+56, l2, s, aV+39045)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aQ = m.G1
	aR = Fn8239(m, l3, L, b+64, b+56, l2, s, aQ+39045)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a1 == 0 {
		goto A
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	d = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G27
	if a6 != a7 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		f = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	f = e
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 != a9 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ba = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[182])))
	if af == 0 {
		goto S
	}
	h = af
	o = u
	ah = b + 64
	p = g
	ai = 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
U:
	ak = m.Env.PyObject_Vectorcall(m, o, ah, ai, h)
	a = m.M
	if p == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ak == 0 {
		goto f
	}
	v = c
	w = ak
	goto F
O:
	aa = m.Env.PyObject_Str(m, e)
	a = m.M
	if aa != 0 {
		f = aa
		goto p
	}
	n = c
	i = 0
	goto h
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = u
	i = f
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[182])))
	if ag == I {
		n = c
		i = f
		goto h
	}
	h = ag
	o = c
	ah = b + 68
	p = I
	ai = -2147483648
	goto T
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124398, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn8736(m, az+80440, 2255, az+3760)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+124398, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[189])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[190])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[186])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn8873(m, l3, E, b+64, b+56, l2, o, aH+80480)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn8873(m, l3, E, b+64, b+56, l2, o, aC+80480)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn8736(m, ap+80440, 2265, ap+3760)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn8736(m, aj+80440, 2264, aj+3760)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, c, a0, H, I, Q, a1, a2, i, B, a3, a4, a5, C, R int32
	var b, a6, S, a7, T, a8, D, a9, ba, bb, U, V, bc, k, l, bd int32
	var W, be, X, bf, bg, n, Y, Z, bh, bi, aa, bj, ab, bk, bl, e int32
	var bm, bn, ac, ad, ae, bo, J, E, af, ag, ah, ai, f, bp, aj, bq int32
	var ak, br, bs, g, al, bt, am, bu, an, bv, bw, j, bx, ao, by, ap int32
	var bz, bA, o, K, L, N, bB, aq, bC, ar, bD, bE, q, bF, as, bG int32
	var at, bH, bI, F, d, au, av, r, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, p int32
	var s, t, u, v, w, x, y, z, A, aS, aT, aU, G, aV, aW, aX int32
	var aY, O int32
	var bJ int64
	_, _ = a5, bb
	P = 0
	aZ = m.G0
	c = aZ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	a0 = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	if l3 == P {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 104743
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, D+124398, c)
	a = m.M
a:
	aY = m.G1
	Fn9125(m, aY+104099, 124, aY+2093)
	a = m.M
	O = 0
g:
	m.G0 = c + 80
	return O
h:
	if k != 0 {
		goto t
	}
	l = 0
	aw = l
	ax = l
	ay = l
	az = l
	aA = 127
	aB = l
	aC = l
u:
	aD = 0
	s = aw
	t = ax
	u = aD
	v = ay
	w = az
	x = aA
	y = aB
	z = aC
	A = aD
c:
	Fn9103(m, u)
	a = m.M
	Fn9103(m, A)
	a = m.M
	Fn9103(m, s)
	a = m.M
	Fn9103(m, v)
	a = m.M
	Fn9103(m, w)
	a = m.M
	Fn9103(m, y)
	a = m.M
	Fn9103(m, z)
	a = m.M
	Fn9103(m, t)
	a = m.M
	aS = m.G1
	Fn9125(m, aS+104099, x, aS+2093)
	a = m.M
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aU == aT {
		O = 0
		goto g
	}
	G = aU
	aV = aT
v:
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
	O = aV
	goto g
w:
	bc = m.Env.PyObject_GetAttr(m, b, S)
	a = m.M
	k = bc
	goto h
x:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[194])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if T == 0 {
		goto w
	}
	a8 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b, S)
	a = m.M
	k = a8
	goto h
e:
	if l2 != 1 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	b = C
	goto d
f:
	a1 = m.G1
	a2 = Fn9182(m, l3, l1+l2<<2, c+64, c+76, l2, H, a1+104743)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a2 < 0 {
		goto x
	}
	if l2 != 0 {
		b = i
		goto d
	}
	if i != 0 {
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 104743
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+124398, c+32)
	a = m.M
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto f
j:
	p = 0
	s = aR
	t = p
	u = k
	v = p
	w = p
	x = 128
	y = p
	z = p
	A = p
	goto c
k:
	aR = 0
	goto j
l:
	aQ = 0
	s = aL
	t = aQ
	u = k
	v = aM
	w = aN
	x = aO
	y = aP
	z = aQ
	A = f
	goto c
m:
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
	aP = 0
	goto l
A:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	h = 0
	aG = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if aG != 0 {
		G = b
		aV = aG
		goto v
	}
	s = h
	t = h
	u = h
	v = h
	w = h
	x = au
	y = h
	z = h
	A = h
	goto c
t:
	bd = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[195])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if X == 0 {
		goto B
	}
	bf = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b, W)
	a = m.M
	n = bf
C:
	if n == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	if n == bh {
		goto D
	}
	bi = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[195])))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ab == 0 {
		goto E
	}
	bk = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, b, aa)
	a = m.M
	e = bk
F:
	if e == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G13
	if bm != bn {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto H
	}
	f = e
b:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[196])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto I
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b, aj)
	a = m.M
	g = br
J:
	if g != 0 {
		goto K
	}
	al = 0
	K = al
	L = al
	N = 129
p:
	aH = K
	aI = L
	aJ = 0
	aK = N
	goto m
B:
	bg = m.Env.PyObject_GetAttr(m, b, W)
	a = m.M
	n = bg
	goto C
D:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	goto b
E:
	bl = m.Env.PyObject_GetAttr(m, b, aa)
	a = m.M
	e = bl
	goto F
q:
	if 1073741823 < J {
		f = E
		goto b
	}
	af = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		f = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = E
	goto b
G:
	ae = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ae == 0 {
		aR = e
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bo
	E = ae
	goto q
H:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	J = ad
	E = e
	goto q
I:
	bs = m.Env.PyObject_GetAttr(m, b, aj)
	a = m.M
	g = bs
	goto J
L:
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[199])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ar == 0 {
		goto M
	}
	bD = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	q = bD
N:
	if q != 0 {
		goto O
	}
	aH = j
	aI = g
	aJ = o
	aK = 132
	goto m
K:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[197])))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto P
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, am)
	a = m.M
	j = bv
Q:
	if j != 0 {
		goto R
	}
	K = 0
	L = g
	N = 130
	goto p
P:
	bw = m.Env.PyObject_GetAttr(m, b, am)
	a = m.M
	j = bw
	goto Q
R:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[198])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto S
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	o = bz
T:
	if o != 0 {
		goto L
	}
	K = j
	L = g
	N = 131
	goto p
S:
	bA = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	o = bA
	goto T
M:
	bE = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	q = bE
	goto N
O:
	bF = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[200])))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if at == 0 {
		goto U
	}
	bH = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	F = bH
V:
	if F != 0 {
		goto W
	}
	aL = j
	aM = g
	aN = o
	aO = 133
	aP = q
	goto l
U:
	bI = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	F = bI
	goto V
W:
	d = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if d == 0 {
		s = j
		t = 0
		u = k
		v = g
		w = o
		x = 127
		y = q
		z = F
		A = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	au = 125
	av = m.Env.PyObject_Hash(m, d)
	a = m.M
	if av != -1 {
		goto A
	}
	r = 0
	aw = r
	ax = d
	ay = r
	az = r
	aA = au
	aB = r
	aC = r
	goto u
}
func Fn9288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, T, aR, z, U, H, V, I, W, aS, aT, J, X, K, Y int32
	var A, aU, aV, aW, aX, aY, Z, L, N, aa, aZ, ab, ac, O, q, r int32
	var a0, a1, a2, a3, ad, ae, j, c, a4, P, a5, s, af, ag, a6, a7 int32
	var a8, ah, k, ai, aj, ak, al, am, an, Q, a9, ao, ba, ap, bb, bc int32
	var t, u, bd, aq, be, ar, bf, bg, B, as, at, d, bh, au, bi, av int32
	var bj, bk, v, aw, bl, ax, bm, ay, bn, bo, C, f, e, az, aA, aB int32
	var aC, aD, w, aE, R, l, n, o, p, aF, S, aG, g, h, aH, aI int32
	var i, D, aJ, aK, x, E, bp, bq, br, F, aL, aM, G, aN, aO, aP int32
	var y int32
	var bs int64
	_, _ = aW, br
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bs = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, A+124398, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aP = m.G1
	Fn9125(m, aP+100614, 1138, aP+2093)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124398, b+32)
	a = m.M
	goto d
v:
	x = q + 2
	goto c
w:
	x = q + 3
	goto c
g:
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a4, P, a5)
	a = m.M
	if s == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	k = s
l:
	ai = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ai == -1 {
		aE = k
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if ai != 0 {
		goto y
	}
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		Q = al
		goto z
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	Q = an
z:
	if c != 0 {
		g = c
		h = Q
		goto b
	}
	i = Q
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		y = i
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		y = i
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	goto f
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto A
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		x = L
		goto c
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto B
	}
	O = ab
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = O
	r = b + 72 + O<<2
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 0 {
		x = q
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a1 != 0 {
		goto D
	}
	x = q + 1
	goto c
s:
	aX = m.G1
	aY = Fn9182(m, l3, U, b+56, b+72, l2, z, aX+100700)
	a = m.M
	if aY < 0 {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aS = m.G1
	aT = Fn9182(m, l3, U, b+56, b+72, l2, z, aS+100700)
	a = m.M
	if aT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a2 == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a3 == 0 {
		goto w
	}
	ad = q + 4
	if ad != 2 {
		q = ad
		r = r + 16
		goto C
	}
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		i = h
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto h
a:
	Fn9103(m, n)
	a = m.M
	Fn9103(m, l)
	a = m.M
	Fn9103(m, o)
	a = m.M
	Fn9103(m, p)
	a = m.M
	aF = m.G1
	Fn9125(m, aF+100614, 1139, aF+2093)
	a = m.M
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == S {
		i = S
		goto h
	}
	g = aG
	h = S
	goto b
m:
	R = 0
	l = R
	n = aE
	o = R
	p = R
	goto a
p:
	aE = 0
	goto m
x:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto I
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ah = Fn9128(m, P)
	a = m.M
	if ah == 0 {
		goto p
	}
	k = ah
	goto l
y:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[205])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto J
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	t = bb
K:
	u = 0
	if t != 0 {
		goto L
	}
	as = 0
M:
	at = 0
	l = at
	n = as
	o = at
	p = u
	goto a
J:
	bc = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	t = bc
	goto K
N:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto O
	}
	l = B
	n = t
	o = 0
	p = u
	goto a
L:
	bd = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[206])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ar == 0 {
		goto P
	}
	bf = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	B = bf
Q:
	if B != 0 {
		goto N
	}
	as = t
	goto M
P:
	bg = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	B = bg
	goto Q
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto R
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	v = bj
S:
	if v != 0 {
		goto T
	}
	aw = 0
	l = aw
	n = aw
	o = d
	p = u
	goto a
R:
	bk = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	v = bk
	goto S
T:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[206])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto U
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	C = bn
V:
	if C != 0 {
		goto W
	}
	l = v
	n = 0
	o = d
	p = u
	goto a
U:
	bo = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	C = bo
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		l = v
		n = C
		o = d
		p = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	e = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if e == 0 {
		az = 0
		l = az
		n = az
		o = d
		p = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = c
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = e
	goto b
}
func Fn9767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn9626(m, aO+101352, 1522, aO+2429)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124398, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[209])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[210])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn9612(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn9626(m, aF+101352, 1524, aF+2429)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn9730(m, l3, Q, b+56, b+72, l2, v, aW+101596)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn9730(m, l3, Q, b+56, b+72, l2, v, aR+101596)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn9626(m, ay+101352, 1524, ay+2429)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn9629(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn9634(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn9635(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aF, b, H, n, I, u, J, v, K, w, L, aG, aH, x, N int32
	var y, O, z, P, o, aI, aJ, aK, aL, aM, Q, R, A, B, aN, C int32
	var D, f, g, aO, aP, aQ, aR, S, aS, T, d, h, aT, U, aU, aV int32
	var c, V, W, X, aW, aX, i, Y, Z, aY, aZ, e, aa, ab, ac, ad int32
	var ae, af, ag, ah, a0, a1, ai, aj, E, ak, al, am, an, F, ao, ap int32
	var aq, ar, j, as, at, au, av, p, aw, ax, k, q, a2, a3, a4, r int32
	var ay, az, s, aA, aB, t, aC, aD, aE, l int32
	var a5, a6 int64
	_, _ = aK, a4
	G = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == G {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+124398, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aE = m.G1
	Fn9626(m, aE+27934, 2702, aE+2429)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 27960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, q+124398, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
y:
	k = l2 + B
	goto b
f:
	aS = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[213])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if U == 0 {
		goto z
	}
	aU = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	c = aU
A:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if i == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ai = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto i
	}
	E = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		al = E
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
F:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ai == 0 {
		goto a
	}
	j = ai
G:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if d == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		l = j
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		l = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = j
	goto e
s:
	Q = 3
	R = l2 & Q
	if R == Q {
		D = l2
		goto H
	}
	A = b + 80 + l2<<2
	B = 0
I:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if aN == 0 {
		goto y
	}
	C = B + 1
	if R^C != 3 {
		A = A + 4
		B = C
		goto I
	}
	D = l2 + C
H:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + D<<2
	g = D
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		k = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	k = g + 1
	goto b
t:
	aL = m.G1
	aM = Fn9730(m, l3, I, b+64, b+80, l2, n, aL+27960)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	aG = m.G1
	aH = Fn9730(m, l3, I, b+64, b+80, l2, n, aG+27960)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = g + 4
	if S != 3 {
		f = f + 16
		g = S
		goto J
	}
	goto f
z:
	aV = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	c = aV
	goto A
a:
	ar = m.G1
	Fn9626(m, ar+27934, 2711, ar+2429)
	a = m.M
	j = 0
	goto G
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		ap = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao
R:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, aR, C, D, Q, aS, aT, o, v, aU, aV, aW, w, R int32
	var n, E, f, S, aX, aY, T, x, aZ, a0, a1, U, V, W, X, y int32
	var a2, Y, F, d, z, e, g, a3, a4, Z, a5, G, aa, H, ab, I int32
	var ac, J, ad, ae, a6, a7, a8, af, ag, ah, ai, A, c, aj, ak, a9 int32
	var ba, bb, bc, al, am, an, ao, bd, K, be, r, ap, aq, bf, bg, bh int32
	var ar, h, bi, bj, L, N, as, at, au, av, s, q, aw, ax, p, ay int32
	var az, aA, aB, bk, O, bl, bm, aC, aD, i, j, aE, aF, k, l, aG int32
	var aH, aI, aJ, aK, aL, aM, t, B, aN, aO, aP, u int32
	var bn int64
	_, _ = aW, a1
	P = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aR = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == P {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, x+124398, b)
	a = m.M
a:
	aP = m.G1
	Fn10027(m, aP+17348, 281, aP+1596)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		u = t
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = t
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto e
c:
	aM = m.G1
	Fn10027(m, aM+17348, 282, aM+1596)
	a = m.M
	t = E
	goto p
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if k == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
h:
	e = 0
	g = F
i:
	if z != 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != a4 {
		goto E
	}
	if Z <= g {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a5+g<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	A = g + 1
	c = J
F:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a9 = m.G18
	if c == a9 {
		goto t
	}
	ba = m.G17
	if c == ba {
		goto t
	}
	bb = m.G5
	if c != bb {
		goto G
	}
t:
	bc = m.G18
	an = base.B2i32(c == bc)
H:
	if an == 0 {
		e = c
		g = A
		goto i
	}
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[217])))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[218])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if r == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	h = r
u:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = m.G12
	if bi == bj {
		goto J
	}
	s = h
	q = 0
	aw = -2147483647
	ax = b + 60
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	p = Fn10026(m, s, ax, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if p != 0 {
		goto L
	}
	i = c
	j = 0
d:
	if i == 0 {
		k = d
		l = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		k = d
		l = j
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		k = d
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = d
	l = j
	goto b
M:
	X = 0
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto N
	}
	k = 0
	l = X
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	W = 0
	F = W
	d = n
	z = W
	goto h
P:
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	E = 0
	f = m.Env.PyList_New(m, E)
	a = m.M
	if f == E {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = m.G14
	if S == aX {
		goto Q
	}
	aY = m.G13
	if S != aY {
		goto M
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T <= 1073741823 {
		goto O
	}
	F = 0
	d = n
	z = 0
	goto h
n:
	if l2 != 1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	n = w
	goto l
o:
	aS = m.G1
	aT = Fn10147(m, l3, l1+l2<<2, b+56, b+52, l2, C, aS+17377)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto P
	}
	if l2 != 0 {
		n = o
		goto l
	}
	if o != 0 {
		n = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+124398, b+32)
	a = m.M
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto o
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if Y == 0 {
		k = y
		l = X
		goto b
	}
	F = -1
	d = y
	z = Y
	goto h
w:
	i = c
	j = p
	goto d
f:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	t = f
	goto p
D:
	ad = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		A = g
		c = ad
		goto F
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a6 = m.G25
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn10051(m, ae, a7)
	a = m.M
	if a8 != 0 {
		goto T
	}
	i = e
	j = 0
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
E:
	if Z <= g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
G:
	al = 0
	am = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if am < al {
		i = c
		j = al
		goto d
	}
	an = am
	goto H
I:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, aq, bg)
	a = m.M
	if bh != 0 {
		goto U
	}
	i = c
	j = 0
	goto d
y:
	ar = Fn10030(m, K)
	a = m.M
	if ar != 0 {
		h = ar
		goto u
	}
	i = c
	j = 0
	goto d
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
V:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	s = L
	q = N
	aw = 2
	ax = b + 56
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(bk <= O) {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = O + 1
		bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(bl+O<<2))) = p
		e = c
		g = A
		goto i
	}
	bm = m.Env.PyList_Append(m, f, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if bm == 0 {
		e = c
		g = A
		goto i
	}
	goto w
	goto w
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aO, b, aP, y, z, I, A, aQ, aR, f, u, aS, aT, aU, v int32
	var J, l, K, aV, B, aW, n, L, w, aX, aY, aZ, N, O, P, a0 int32
	var a1, a2, Q, c, R, a3, C, a4, o, S, T, a5, a6, a7, U, e int32
	var a8, V, a9, W, ba, bb, d, X, Y, bc, Z, bd, aa, be, bf, g int32
	var bg, bh, D, E, ab, ac, ad, ae, p, h, af, ag, ah, q, ai, aj int32
	var ak, al, am, an, ao, bi, bj, F, G, ap, aq, ar, as, r, i, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, j, k, aE, aF, aG, aH int32
	var aI, aJ, aK, s, x, aL, aM, aN, t int32
	var bk int64
	_, _ = aU, aZ
	H = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == H {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+124398, b)
	a = m.M
b:
	aN = m.G1
	Fn10566(m, aN+86214, 271, aN+2275)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		t = s
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		t = s
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	aK = m.G1
	Fn10566(m, aK+86214, 272, aK+2275)
	a = m.M
	s = 0
	goto k
d:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[220])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[222])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if o == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	e = o
l:
	a8 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[222])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if W == 0 {
		goto A
	}
	ba = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = ba
B:
	if d == 0 {
		aD = e
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[223])))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto C
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = be
D:
	if g != 0 {
		goto E
	}
	j = d
	k = 0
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
	if k == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
F:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, P, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn10572(m, B)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto d
H:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, B, aW)
	a = m.M
	if n == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	A = 0
	aQ = m.G1
	aR = Fn10684(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aQ+86338, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < A {
		goto H
	}
	if l2 != 0 {
		l = f
		goto f
	}
	if f != 0 {
		l = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+124398, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
m:
	j = 0
	k = aD
	goto o
q:
	aD = 0
	goto m
z:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, T, a6)
	a = m.M
	if a7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn10572(m, C)
	a = m.M
	if U == 0 {
		goto q
	}
	e = U
	goto l
A:
	bb = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = bb
	goto B
C:
	bf = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = bf
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G12
	if bg == bh {
		goto L
	}
	p = d
	h = 0
	af = b + 60
	ag = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = 0
	q = Fn10563(m, p, af, ag, ah)
	a = m.M
	if h == ah {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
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
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto N
	}
	ao = 0
	j = ao
	k = ao
	goto o
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = D
	h = E
	af = b + 56
	ag = 2
	goto M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G12
	if bi == bj {
		goto Q
	}
	r = c
	i = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	av = 0
	aw = Fn10563(m, r, at, au, av)
	a = m.M
	if i == av {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aw != 0 {
		s = aw
		goto k
	}
	goto a
Q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	r = F
	i = G
	at = b + 56
	au = 2
	goto R
}
func Fn11729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn11507(m, aS+100313, 1214, aS+2541)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124398, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[226])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1215
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G17
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G17
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn11625(m, l3, Y, b+56, L, b+72, l2, t, a0+100700, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn11625(m, l3, Y, b+56, I, b+72, l2, t, aV+100700, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn11476(m, T)
	a = m.M
	Fn11476(m, S)
	a = m.M
	Fn11476(m, V)
	a = m.M
	Fn11476(m, U)
	a = m.M
	aI = m.G1
	Fn11507(m, aI+100313, W, aI+2541)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[227])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[228])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[227])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1216
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[228])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1217
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
