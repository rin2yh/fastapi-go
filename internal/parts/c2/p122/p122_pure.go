//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p121"
	"unsafe"
)

func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn777(m, l0)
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
	Fn871(m, a1, b+44, b+60, b+56)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 48752
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	q = m.Env.PyObject_CallFunction(m, cg, bl+27635, b)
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
	Fn764(m, br+35888, 67, br+3943)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 53252
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aJ+62705, b+32)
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
	bJ = Fn788(m, au, bI)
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
	m.Env.PyErr_SetString(m, bx, bv+36591)
	a = m.M
	goto a
S:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 117444
		by = m.G41
		bz = *(*int32)(unsafe.Add(a, uint32(by)))
		bA = m.Env.PyErr_Format(m, bz, ai+9038, b+16)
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
	aI = Fn767(m, R)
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
	aQ = Fn757(m, s, aO, aP)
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
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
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
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 6745
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+124861, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn1767(m, aM+92041, 20, aM+3080)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+124861, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 26
q:
	au = m.G1
	Fn1767(m, au+92041, J, au+3080)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn1807(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+94045)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 7219
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 27
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 28
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	aQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	V = g + 6745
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
	aT = m.Env.PyErr_Format(m, aS, g+124861, b)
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
	Fn2093(m, aG+92615, 130, aG+4405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+124861, b+32)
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
	m.Env.PyErr_SetString(m, aW, aU+51400)
	a = m.M
	o = 135
g:
	as = m.G1
	Fn2093(m, as+92615, o, as+4405)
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
	aJ = Fn2196(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aI+94045, B)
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
	V = g + 7219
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
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[12])))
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
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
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
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6140
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	X = l + 6745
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
	Z = l + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+124861, b)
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
	Fn2249(m, ac+6108, 12, ac+4136)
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
	Fn2249(m, aE+6108, 20, aE+4136)
	a = m.M
	j = 0
	goto c
j:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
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
	k = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[19])))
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
	ae = Fn2251(m, E)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto j
f:
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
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
	aM = Fn2289(m, l3, l1+l2<<2, b+64, b+56, l2, y, aL+6140)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 6140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+124861, b+32)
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
	X = l + 7219
	goto z
A:
	Y = 1
	goto B
C:
	Z = l + 125320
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
	ai = Fn2251(m, F)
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
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52853
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	aR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	R = g + 6745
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
	aU = m.Env.PyErr_Format(m, aT, g+124861, b)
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
	Fn2451(m, aE+52823, 122, aE+3214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 52853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, q+124861, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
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
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[24])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	l = Fn2440(m, i, ae, af)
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
	aH = Fn2537(m, l3, l1+l2<<2, b+64, b+80, l2, u, aG+52853)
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
	R = g + 7219
	goto z
A:
	S = 2
	goto B
a:
	aq = m.G1
	Fn2451(m, aq+52823, 138, aq+3214)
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
	W = Fn2454(m, C)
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
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47713
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27635
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6745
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
	a7 = m.Env.PyErr_Format(m, a6, e+124861, b)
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
	Fn2451(m, aF+47624, 572, aF+3214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+124861, b+32)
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
	aJ = Fn2537(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47713)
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
	ah = e + 7219
	goto z
A:
	ai = 2
	goto B
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+124861, b)
	a = m.M
a:
	aN = m.G1
	Fn3457(m, aN+104836, 210, aN+4472)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
n:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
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
	a7 = Fn3456(m, l, a6)
	a = m.M
	if a7 != 0 {
		goto y
	}
	Fn3459(m, l, d, r, e)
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
	Fn3457(m, aC+104836, s, aC+4472)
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
	aR = Fn3584(m, l3, l1+l2<<2, b+56, E, b+68, l2, C, aQ+105012, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+124861, b+32)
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
	Fn3459(m, l, d, r, e)
	a = m.M
	i = c
	j = K
	goto b
y:
	I = m.G1
	Fn3457(m, I+104836, 212, I+4472)
	a = m.M
	Fn3458(m, l, b+56, b+76, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	Fn3459(m, l, d, r, e)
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
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30])))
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
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+124861, b)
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
	Fn3457(m, R+14332, 862, R+4472)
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
	Fn3457(m, az+14332, c, az+4472)
	a = m.M
	k = 0
	goto g
b:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	t = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[38])))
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
	aH = Fn3584(m, l3, l1+l2<<2, b+56, A, b+72, l2, y, aG+14345, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+124861, b+32)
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
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[36])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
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
	X = Fn3476(m, t)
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
	aa = Fn3476(m, t)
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
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aE, b, aF, w, x, G, y, aG, aH, h, r, aI, aJ, aK, s int32
	var H, d, I, aL, z, aM, n, J, t, aN, aO, aP, K, L, N, aQ int32
	var aR, aS, O, e, aT, P, aU, Q, aV, aW, f, u, R, aX, aY, A int32
	var B, S, T, U, V, o, W, j, X, C, i, Y, Z, aa, ab, ac int32
	var aZ, a0, D, E, ad, ae, af, ag, p, ah, k, ai, aj, c, ak, al int32
	var am, an, a1, ao, a2, ap, a3, a4, aq, ar, as, at, au, av, aw, l int32
	var ax, ay, az, aA, g, v, aB, aC, aD, q int32
	var a5 int64
	_, _ = aK, aP
	F = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == F {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+124861, b)
	a = m.M
a:
	aD = m.G1
	Fn3457(m, aD+68766, 1123, aD+4472)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		q = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = g
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = g
	goto c
d:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		g = l
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		g = l
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
m:
	aw = m.G1
	Fn3457(m, aw+68766, av, aw+4472)
	a = m.M
	l = 0
	goto d
n:
	g = 0
	goto b
e:
	au = m.G1
	Fn3457(m, au+68766, 1126, au+4472)
	a = m.M
	goto n
f:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto w
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	f = aV
x:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto o
	}
	R = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G12
	if aX == aY {
		goto z
	}
	o = f
	W = b + 60
	j = 0
	X = -2147483648
A:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = Fn3468(m, o, W, X, C)
	a = m.M
	if j == C {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if i == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G12
	if aZ == a0 {
		goto C
	}
	p = d
	ah = b + 60
	k = 0
	ai = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aj = 0
	c = Fn3468(m, p, ah, ai, aj)
	a = m.M
	if k == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if c != 0 {
		goto E
	}
	av = 1127
	goto m
F:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto G
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	O = Fn3476(m, z)
	a = m.M
	if O == 0 {
		goto e
	}
	e = O
	goto f
H:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
i:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if n == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		e = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	e = n
	goto f
j:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	d = s
	goto i
k:
	y = 0
	aG = m.G1
	aH = Fn3584(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aG+68779, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < y {
		goto H
	}
	if l2 != 0 {
		d = h
		goto i
	}
	if h != 0 {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+124861, b+32)
	a = m.M
	goto a
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto k
w:
	aW = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	f = aW
	goto x
y:
	if 1073741823 < u {
		goto r
	}
	as = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = m.G1
	Fn3457(m, at+68766, 1126, at+4472)
	a = m.M
	goto n
z:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	o = A
	W = b + 56
	j = B
	X = 1
	goto A
C:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
M:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = D
	ah = b + 56
	k = E
	ai = 2
	goto D
E:
	a1 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ap == 0 {
		goto O
	}
	a3 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = a3
P:
	if 0 <= aq {
		goto Q
	}
	av = 1128
	goto m
O:
	a4 = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = a4
	goto P
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		l = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	l = c
	goto d
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, F, aK, w, x, G, y, H, z, aL, aM, I, aN, J, aO int32
	var K, A, aP, o, aQ, aR, aS, p, L, N, q, O, B, C, P, aT int32
	var Q, aU, R, r, d, S, T, aV, D, aW, j, U, i, aX, V, W int32
	var X, aY, aZ, a0, s, Y, Z, aa, ab, a1, a2, a3, ac, e, a4, ad int32
	var a5, ae, a6, a7, c, af, ag, ah, a8, g, ai, a9, ba, k, aj, ak int32
	var al, am, an, ao, ap, l, f, aq, ar, as, at, au, av, aw, ax, bb int32
	var bc, ay, az, aA, aB, aC, aD, E, aE, t, u, aF, aG, h, v, aH int32
	var aI, n int32
	var bd int64
	_, _, _ = aS, aX, a0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58359
	aX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	V = i + 6745
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto D
	}
	W = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto F
	}
	X = i + 27635
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+124861, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aa = m.G1
	Fn3457(m, aa+58346, 1131, aa+4472)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		n = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		h = t
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto d
a:
	aD = m.G1
	Fn3457(m, aD+58346, 1137, aD+4472)
	a = m.M
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == E {
		h = E
		goto d
	}
	t = E
	u = aE
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ay != 0 {
		t = ay
		u = d
		goto o
	}
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if f == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
t:
	l = 0
	f = ap
	goto r
e:
	ap = 0
	goto t
k:
	a4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[36])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ae == 0 {
		goto I
	}
	a6 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a6
J:
	if c != 0 {
		goto K
	}
	l = e
	f = 0
	goto r
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ab, a2)
	a = m.M
	if a3 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn3476(m, D)
	a = m.M
	if ac == 0 {
		goto e
	}
	e = ac
	goto k
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
N:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aV, D, aW)
	a = m.M
	if j == 0 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
	goto k
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto u
	case 1:
		goto O
	default:
		goto A
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aL = m.G1
	aM = Fn3584(m, l3, l1+l2<<2, b+64, z, b+56, l2, w, aL+58359, z)
	a = m.M
	if aM < z {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		A = I
		goto P
	}
	aN = m.G17
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < J {
		goto Q
	}
	aO = m.G17
	*(*int32)(unsafe.Add(a, uint32(aO))) = J + 1
Q:
	K = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	A = K
P:
	if l2 != 0 {
		r = A
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+124861, b+32)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	goto m
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto n
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if B != 0 {
		r = B
		goto f
	}
	aT = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto U
	}
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
U:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	r = R
	goto f
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = q
	goto u
B:
	V = i + 7219
	goto C
D:
	W = 1
	goto E
F:
	X = i + 125320
	goto G
I:
	a7 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = a7
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	if g == 0 {
		ap = c
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
X:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	k = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if k != 0 {
		goto H
	}
	goto e
	goto e
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+124861, b)
	a = m.M
b:
	aL = m.G1
	Fn3457(m, aL+52750, 1176, aL+4472)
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
	Fn3457(m, aG+52750, h, aG+4472)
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
	N = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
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
	aP = Fn3584(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, aO+52763, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+124861, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[49])))
	g = Fn3668(m, b+76, bd)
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
	Fn3457(m, au+52750, 1180, au+4472)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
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
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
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
	n = Fn3468(m, l, ah, ai, aj)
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
	Fn3505(m, n, o, o, o)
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
	ac = Fn3476(m, D)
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
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 63461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+124861, b)
	a = m.M
b:
	aK = m.G1
	Fn3457(m, aK+63448, 1456, aK+4472)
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
	Fn3457(m, aF+63448, h, aF+4472)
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[52])))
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
	aA = Fn3468(m, p, ax, ay, az)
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
	R = Fn3476(m, B)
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
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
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
	aO = Fn3584(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+63461, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 63461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124861, b+32)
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	ai = 1462
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = Fn3468(m, bn, b+60, -2147483647, E)
	a = m.M
	if o == E {
		g = c
		h = ai
		goto a
	}
	F = 0
	Fn3505(m, o, F, F, F)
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
	ah = Fn3592(m, bj)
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
func Fn4046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, q, K, x, L, y, N, z, aI, aJ, A, O, B int32
	var P, r, aK, aL, aM, C, aN, aO, Q, D, E, R, aP, S, T, F int32
	var e, f, aQ, aR, aS, aT, U, c, V, aU, W, aV, G, aW, i, X int32
	var Y, aX, aY, aZ, Z, d, a0, a1, H, I, aa, ab, ac, ad, ae, g int32
	var j, af, ag, h, ah, ai, aj, ak, k, al, am, a2, a3, an, ao, ap int32
	var aq, ar, l, as, at, au, av, aw, n, s, ax, ay, t, az, aA, o int32
	var u, a4, a5, a6, v, aB, aC, w, aD, aE, aF, p int32
	var a7 int64
	_, _ = aM, a6
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn3936(m, aF+53379, 76, aF+2454)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+124861, b+32)
	a = m.M
	goto b
y:
	o = e + 2
	goto a
z:
	o = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	d = i
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G12
	if a0 == a1 {
		goto C
	}
	ae = b + 60
	g = 0
	j = d
	af = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ag = 0
	h = Fn3935(m, j, ae, af, ag)
	a = m.M
	if g == ag {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	k = Fn4047(m, h, aU)
	a = m.M
	if k == 0 {
		l = h
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if an != 0 {
		n = an
		goto E
	}
f:
	aw = m.G1
	Fn3936(m, aw+53379, 78, aw+2454)
	a = m.M
	n = 0
E:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		p = n
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = n
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
G:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = F
	f = b + 72 + F<<2
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		o = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto I
	}
	o = e + 1
	goto a
v:
	C = 0
	aN = m.G1
	aO = Fn4020(m, l3, K, b+56, C, b+72, l2, q, aN+53406, C)
	a = m.M
	if aO < C {
		goto b
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aI = m.G1
	aJ = Fn4020(m, l3, K, b+56, z, b+72, l2, q, aI+53406, z)
	a = m.M
	if aJ < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
I:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto z
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto H
	}
	goto e
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if l == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
i:
	l = 0
	goto o
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn3943(m, G)
	a = m.M
	if Z == 0 {
		goto i
	}
	d = Z
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ae = b + 56
	g = I
	j = H
	af = 2
	goto D
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, b, f, a8, a9, ba, bb, bc, bd, k, X, g, be, Y, Z, w int32
	var s, D, E, bf, n, c, x, F, bg, bh, G, aa, y, ab, ac, o int32
	var ad, ae, bi, bj, h, af, ag, bk, bl, bm, bn, ah, ai, aj, ak, al int32
	var am, an, ao, ap, p, aq, ar, bo, bp, i, as, at, bq, br, bs, bt int32
	var au, av, aw, ax, H, ay, bu, az, z, aA, aB, l, j, aC, aD, aE int32
	var aF, bv, aG, aH, bw, d, bx, e, by, bz, bA, bB, aI, bC, aJ, I int32
	var aK, J, K, aL, aM, L, aN, bD, t, aO, N, O, aP, bE, aQ, P int32
	var q, bF, bG, bH, A, Q, aR, R, aS, bI, aT, S, aU, bJ, aV, u int32
	var T, bK, U, B, aW, aX, C, aY, aZ, a0, bL, bM, r, v, a1, a2 int32
	var bN, bO, a3, a4, a5, a6, V, W int32
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		W = 0
	}
n:
	m.G0 = b + 32
	return W
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4148(m, l0)
	a = m.M
	W = V
	goto n
a:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == 0 {
		goto F
	}
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if aH != 0 {
		goto G
	}
	d = 0
H:
	bx = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d == e {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bA&64 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if -1 < aI {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bC&64 == 0 {
		goto o
	}
	aJ = 1
	if d == e {
		t = aJ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= aK {
		goto K
	}
	aO = 0
L:
	U = aO
p:
	if U == 0 {
		goto b
	}
I:
	Fn4122(m, aG, b+16, b+28, b+24)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 48752
	bL = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = m.Env.PyObject_CallFunction(m, bM, a0+27635, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto M
	}
	if v == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 == 0 {
		a5 = v
		goto q
	}
b:
	a6 = m.G1
	Fn4121(m, a6+35888, 189, a6+3506)
	a = m.M
F:
	V = 0
	goto h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	x = n
	F = n << 2
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= x {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(bh+F)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if y == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	h = m.Env.PyObject_VectorcallMethod(m, bj, b+16, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	bk = m.G18
	if h == bk {
		goto u
	}
	bl = m.G17
	if h == bl {
		goto u
	}
	bm = m.G5
	if h != bm {
		goto R
	}
u:
	bn = m.G18
	an = base.B2i32(h == bn)
S:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
T:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+16, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if i == 0 {
		goto t
	}
	bq = m.G18
	if i == bq {
		goto y
	}
	br = m.G17
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto U
	}
y:
	bt = m.G18
	av = base.B2i32(i == bt)
V:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if av != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		az = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = bu
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = az
	goto n
E:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if l2 == E {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = bf
	c = D
	goto e
D:
	a9 = m.G5
	if l2 == a9 {
		goto Y
	}
	if l2 == 0 {
		goto a
	}
	ba = m.G1
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+36591)
	a = m.M
	goto a
Y:
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[63])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
Z:
	g = m.Env.PyDict_Keys(m, k)
	a = m.M
	if g == 0 {
		l = k
		j = 0
		goto c
	}
	be = m.Env.PyList_Sort(m, g)
	a = m.M
	if be < 0 {
		l = k
		j = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	w = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		n = w
		c = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = w
	c = g
	goto e
X:
	if D == 0 {
		goto a
	}
	l = D
	j = E
	goto c
t:
	l = c
	j = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		V = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	V = am
	goto h
R:
	ah = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ah {
		an = ah
		goto S
	}
	l = c
	j = h
	goto c
w:
	x = x + 1
	F = F + 4
	goto N
U:
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= au {
		av = au
		goto V
	}
	l = c
	j = i
	goto c
G:
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bw
	goto H
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bK
	goto p
o:
	if aI&67108864 == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto aa
	}
	T = 0
C:
	U = T
	goto p
d:
	aO = t
	goto L
J:
	L = d
ab:
	if L == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aN != e {
		L = aN
		goto ab
	}
	t = aJ
	goto d
K:
	J = I + 16
	K = aK + -1
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	aM = base.B2i32(aL == e)
	if aL == e {
		t = aM
		goto d
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto ad
	}
	t = aM
	goto d
ac:
	bD = m.G24
	t = base.B2i32(e == bD)
	goto d
aa:
	O = e + 16
	aP = N
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bE {
		goto af
	}
	aQ = aP + -1
	if aQ != 0 {
		O = O + 4
		aP = aQ
		goto ae
	}
	P = 0
ag:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bH&64 == 0 {
		goto f
	}
	A = 1
	if d == q {
		u = A
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aR < 1 {
		goto f
	}
	R = Q + 16
	aS = aR
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if bI == q {
		u = A
		goto g
	}
	aT = aS + -1
	if aT == 0 {
		goto f
	}
	R = R + 4
	aS = aT
	goto ai
af:
	T = 1
	goto C
g:
	T = u
	goto C
aj:
	u = 0
	goto g
f:
	aV = P + 1
	if aV != N {
		P = aV
		goto ag
	}
	goto aj
ah:
	S = d
ak:
	if S == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aU != q {
		S = aU
		goto ak
	}
	u = A
	goto g
al:
	bJ = m.G24
	if q == bJ {
		u = A
		goto g
	}
	goto f
q:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
M:
	m.Env.PyException_SetCause(m, r, v)
	a = m.M
	bN = m.G6
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetObject(m, bO, r)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto b
	}
	a5 = r
	goto q
}
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, V, aR, v, W, I, X, J, Y, aS, aT, K, Z, L, aa int32
	var w, aU, aV, aW, aX, aY, ab, N, O, ac, aZ, ad, ae, P, h, i int32
	var a0, a1, a2, a3, af, j, k, ag, ah, a4, a5, ai, aj, x, a6, ak int32
	var al, d, Q, e, f, c, a7, a8, am, a9, R, an, S, ao, T, ap int32
	var U, aq, ar, ba, bb, bc, as, at, au, g, y, av, aw, bd, be, bf int32
	var ax, bg, bh, l, ay, az, n, o, p, q, aA, aB, z, A, B, aC int32
	var r, s, C, aD, aE, aF, aG, D, aH, aI, E, aJ, aK, t, F, bi int32
	var bj, bk, G, aL, aM, H, aN, aO, aP, u int32
	var bl int64
	_, _ = aW, bk
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bl = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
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
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, w+124861, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	aP = m.G1
	Fn4121(m, aP+59571, 331, aP+3506)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 59578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+124861, b+32)
	a = m.M
	goto b
y:
	t = h + 2
	goto a
z:
	t = h + 3
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
A:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G14
	if ah == a4 {
		goto B
	}
	a5 = m.G13
	if ah != a5 {
		goto C
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
D:
	al = 0
	d = j
	Q = aj
E:
	e = 0
	f = al
	c = k
h:
	if Q != 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 != a8 {
		goto G
	}
	if am <= f {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(a9+f<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if an < 1073741824 {
		T = R
		ap = an
		goto o
	}
	U = R
p:
	g = U
	y = f + 1
H:
	if e == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+87)))
	if be&16 == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ax == 0 {
		goto q
	}
	bg = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	l = bg
I:
	if l != 0 {
		goto J
	}
	n = g
	o = 333
	p = d
	q = c
r:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		z = n
		A = o
		B = q
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		z = n
		A = o
		B = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = n
	A = o
	B = q
j:
	aC = m.G1
	Fn4121(m, aC+59571, A, aC+3506)
	a = m.M
	r = 0
	s = z
	C = B
K:
	if s == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = r
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		u = r
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = r
	goto d
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto L
	}
	N = l2
	O = b + 72 + l2<<2
	ac = ab
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aZ == 0 {
		t = N
		goto a
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto M
	}
	P = ad
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = P
	i = b + 72 + P<<2
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		t = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto O
	}
	t = h + 1
	goto a
v:
	aX = m.G1
	aY = Fn4214(m, l3, W, b+56, b+72, l2, v, aX+59578)
	a = m.M
	if aY < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aS = m.G1
	aT = Fn4214(m, l3, W, b+56, b+72, l2, v, aS+59578)
	a = m.M
	if aT < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto z
	}
	af = h + 4
	if af != 2 {
		h = af
		i = i + 16
		goto N
	}
	goto e
C:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x == 0 {
		z = 0
		A = 332
		B = k
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ak != 0 {
		al = -1
		d = x
		Q = ak
		goto E
	}
	n = 0
	o = 332
	p = x
	q = k
	goto r
f:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
T:
	r = c
	s = e
	C = c
	goto K
F:
	aq = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aq != 0 {
		g = aq
		y = f
		goto H
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto f
	}
	ba = m.G25
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn4159(m, ar, bb)
	a = m.M
	if bc != 0 {
		goto U
	}
	n = e
	o = 332
	p = d
	q = c
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
	U = T
	goto p
G:
	if am <= f {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		U = S
		goto p
	}
	T = S
	ap = ao
	goto o
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	bh = m.Env.PyObject_GetAttr(m, c, g)
	a = m.M
	l = bh
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		e = g
		f = y
		c = l
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = g
		f = y
		c = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	f = y
	c = l
	goto h
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aJ, b, aK, D, E, K, aL, aM, i, u, aN, aO, aP, v, L int32
	var l, N, w, O, aQ, P, Q, n, aR, x, aS, aT, aU, R, S, aV int32
	var T, U, V, W, X, Y, c, aW, Z, aX, aa, aY, aZ, e, o, ab int32
	var ac, a0, a1, d, ad, F, ae, af, ag, a2, a3, a4, ah, ai, aj, G int32
	var H, y, ak, j, al, z, am, a5, an, ao, k, a6, a7, ap, aq, ar int32
	var as, at, h, au, av, a8, p, a9, ba, bb, bc, bd, q, aw, ax, be int32
	var bf, ay, az, aA, r, A, aB, aC, aD, f, g, aE, s, B, aF, aG int32
	var C, aH, aI, t int32
	var bg, I int64
	_, _, _, _ = aP, aR, aU, a6
	J = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aK = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == J {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+124861, b)
	a = m.M
b:
	Y = m.G1
	Fn5020(m, Y+20282, 872, Y+1555)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
j:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		t = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		t = s
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto c
a:
	aE = m.G1
	Fn5020(m, aE+20282, g, aE+1555)
	a = m.M
	s = 0
	B = f
	goto j
l:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[69])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto u
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	e = aY
v:
	o = 882
	if e == 0 {
		f = c
		g = o
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
w:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto d
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		af = F
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto d
	}
	af = ae
x:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if d == 0 {
		f = c
		g = o
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G14
	if a2 != a3 {
		goto m
	}
	a4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if a4 == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto y
	}
	j = d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	al = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	if am < 1 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 28 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[72]))) = ao
	k = *(*int32)(unsafe.Add(a, uint32(an+993572+ao<<2)+2000))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	a6 = m.Env.PyObject_Init(m, k, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	h = k
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
B:
	a8 = m.G2
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	q = Fn5143(m, a9, a8+2665, ba, h, bb, bc, bd)
	a = m.M
	if q == 0 {
		r = h
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ay = Fn5014(m, bf, b+60, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if ay != 0 {
		s = ay
		B = c
		goto j
	}
	f = c
	g = 883
	goto a
q:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+152))
	T = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if T != 0 {
		c = T
		goto l
	}
	U = 872
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		g = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	g = U
	goto a
C:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	N = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	if O < 1 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aQ != 12 {
		goto q
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+993572+Q<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	aR = m.Env.PyObject_Init(m, n, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto l
h:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto g
i:
	aL = m.G1
	aM = Fn5123(m, l3, l1+l2<<2, b+56, b+52, l2, D, aL+20313)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto C
	}
	if l2 != 0 {
		l = i
		goto g
	}
	if i != 0 {
		l = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+124861, b+32)
	a = m.M
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
u:
	aZ = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	e = aZ
	goto v
f:
	A = 884
	aB = m.G1
	Fn5020(m, aB+33195, A, aB+1555)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		f = c
		g = A
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		f = c
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = c
	g = A
	goto a
F:
	if 1073741823 < G {
		f = c
		g = o
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = c
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = o
	goto a
r:
	if 1073741823 < H {
		j = y
		goto e
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		j = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = y
	goto e
m:
	aj = m.Env.PySequence_List(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto F
	}
	H = G
	y = aj
	goto r
y:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	H = ai
	y = d
	goto r
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ap = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ap != 0 {
		h = ap
		goto z
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		r = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	r = as
	goto f
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, i, t, aI, aJ, aK, u, I int32
	var f, J, aL, A, aM, o, K, v, aN, aO, aP, L, N, O, aQ, aR int32
	var aS, P, Q, g, aT, aU, B, C, R, S, T, U, p, V, l, W int32
	var c, X, Y, Z, aa, j, aV, aW, aX, aY, ab, ac, ad, ae, af, aZ int32
	var D, a0, q, ag, ah, a1, a2, a3, ai, h, a4, a5, E, F, aj, ak int32
	var al, am, an, r, n, ao, d, ap, aq, ar, as, a6, a7, a8, a9, at int32
	var au, av, aw, ax, ba, bb, ay, w, az, aA, e, aB, k, x, aC, aD int32
	var s int32
	var bc int64
	_, _ = aK, aP
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == G {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+124861, b)
	a = m.M
b:
	Q = m.G1
	Fn5020(m, Q+71, 894, Q+1555)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = k
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		s = k
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = k
	goto c
a:
	aB = m.G1
	Fn5020(m, aB+71, e, aB+1555)
	a = m.M
	k = 0
	goto d
e:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G12
	if aT == aU {
		goto x
	}
	p = g
	V = b + 60
	l = 0
	W = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn5014(m, p, V, W)
	a = m.M
	if l == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	j = 903
	if c == 0 {
		e = j
		goto a
	}
	aV = m.G18
	if c == aV {
		goto l
	}
	aW = m.G17
	if c == aW {
		goto l
	}
	aX = m.G5
	if c != aX {
		goto z
	}
l:
	aY = m.G18
	ac = base.B2i32(c == aY)
A:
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
	if ac != 0 {
		goto B
	}
	af = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if q == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	h = q
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = m.G12
	if a4 == a5 {
		goto D
	}
	an = b + 60
	r = h
	n = 0
	ao = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn5014(m, r, an, ao)
	a = m.M
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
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
	if d == 0 {
		e = j
		goto a
	}
	a6 = m.G18
	if d == a6 {
		goto p
	}
	a7 = m.G17
	if d == a7 {
		goto p
	}
	a8 = m.G5
	if d != a8 {
		goto F
	}
p:
	a9 = m.G18
	au = base.B2i32(d == a9)
G:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if au == 0 {
		goto H
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	k = f
	goto d
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto r
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, O, aR)
	a = m.M
	if aS != 0 {
		goto J
	}
	e = 903
	goto a
K:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aL, A, aM)
	a = m.M
	if o == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		g = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	g = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto h
j:
	aG = m.G1
	aH = Fn5123(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+102)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto K
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+124861, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
r:
	P = Fn5023(m, A)
	a = m.M
	if P != 0 {
		g = P
		goto e
	}
	e = 903
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
x:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	p = B
	V = b + 56
	l = C
	W = 2
	goto y
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		e = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = j
	goto a
z:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ab < 0 {
		w = c
		goto t
	}
	ac = ab
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[83])))
	ay = Fn5014(m, bb, b+60, -2147483647)
	a = m.M
	if ay != 0 {
		k = ay
		goto d
	}
	e = 906
	goto a
C:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ah, a2)
	a = m.M
	if a3 == 0 {
		e = j
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn5023(m, D)
	a = m.M
	if ai == 0 {
		e = j
		goto a
	}
	h = ai
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	an = b + 56
	r = E
	n = F
	ao = 2
	goto E
F:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if at < 0 {
		w = d
		goto t
	}
	au = at
	goto G
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, e, b, V, W, u, X, Y, Z, f, v, aa, ab, ac, w, x int32
	var y, z, n, ad, i, c, o, p, ae, af, q, A, j, B, C, ag int32
	var d, D, ah, ai, aj, E, ak, F, G, H, I, r, J, al, K, k int32
	var L, N, O, P, Q, R, S, g, h, s, am, T, l, t int32
	_, _ = ac, aj
	U = m.G0
	e = U - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch V {
	case 0:
		goto j
	case 1:
		goto k
	default:
		t = 0
	}
f:
	m.G0 = e + 32
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5421(m, l0)
	a = m.M
	t = l
	goto f
a:
	Fn5387(m, h)
	a = m.M
	Fn5387(m, g)
	a = m.M
	s = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if am == s {
		l = s
		goto b
	}
	T = m.G1
	Fn5553(m)
	a = m.M
	Fn5410(m, T+35888, 411, T+2478)
	a = m.M
	l = s
	goto b
c:
	o = i
	p = i << 2
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae <= o {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(af+p)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if j == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if d != 0 {
		goto o
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D + 27774
	ah = m.G11
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, D+62705, e+16)
	a = m.M
	g = 0
	h = c
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if l2 == n {
		g = n
		h = z
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = ad
	c = z
	goto c
j:
	W = m.G5
	if l2 == W {
		goto p
	}
	u = 0
	if l2 == u {
		goto q
	}
	X = m.G1
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+36591)
	a = m.M
q:
	g = u
	h = 0
	goto a
p:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 117444
		aa = m.G41
		ab = *(*int32)(unsafe.Add(a, uint32(aa)))
		ac = m.Env.PyErr_Format(m, ab, v+9038, e)
		a = m.M
		w = 0
		g = w
		h = w
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		i = x
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	i = x
	c = f
	goto c
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		l = Q
		goto b
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	l = S
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		K = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = al
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	t = K
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = m.Env.PyObject_IsInstance(m, ak, d)
	a = m.M
	if F == -1 {
		g = d
		h = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	I = o + 1
	if F == 0 {
		o = I
		p = p + 4
		goto l
	}
	goto h
	goto h
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, G, aF, p, H, x, I, y, J, aG, aH, z, K, A, L int32
	var q, aI, aJ, aK, aL, aM, N, B, C, O, aN, P, Q, D, g, h int32
	var aO, aP, aQ, aR, R, c, S, aS, T, aT, E, aU, i, U, V, aV int32
	var aW, aX, W, d, aY, X, aZ, Y, a0, a1, e, Z, aa, ab, a2, a3 int32
	var ac, j, ad, ae, a4, a5, af, ag, ah, ai, aj, ak, al, am, k, l int32
	var an, ao, ap, aq, ar, as, at, F, au, r, s, av, aw, f, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 110414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn5700(m, aD+110363, 504, aD+3818)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 110414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto C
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto D
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a0
E:
	if e == 0 {
		am = d
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = 0
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483646), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		k = ac
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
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
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if af != 0 {
		r = af
		s = c
		goto G
	}
f:
	at = m.G1
	Fn5700(m, at+110363, 504, at+3818)
	a = m.M
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == F {
		f = F
		goto h
	}
	r = F
	s = au
G:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = r
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
t:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto I
	}
	D = P
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 56 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		n = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	n = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn5903(m, l3, H, b+64, b+56, l2, p, aL+110414)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aG = m.G1
	aH = Fn5903(m, l3, H, b+64, b+56, l2, p, aG+110414)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto e
p:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
m:
	k = am
	l = 0
	goto p
v:
	am = 0
	goto m
C:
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
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5703(m, E)
	a = m.M
	if W == 0 {
		goto v
	}
	d = W
	goto l
D:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a1
	goto E
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 113880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn5700(m, aF+113829, 509, aF+3818)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 113880
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124861, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
		goto m
	}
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 509
f:
	av = m.G1
	Fn5700(m, av+113829, n, av+3818)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn5903(m, l3, J, b+64, b+56, l2, q, aN+113880)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn5903(m, l3, J, b+64, b+56, l2, q, aI+113880)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 510
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn5703(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 112992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124861, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn5700(m, aF+112941, 512, aF+3818)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 112992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124861, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
		goto m
	}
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 512
f:
	av = m.G1
	Fn5700(m, av+112941, n, av+3818)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn5903(m, l3, J, b+64, b+56, l2, q, aN+112992)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn5903(m, l3, J, b+64, b+56, l2, q, aI+112992)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 513
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn5703(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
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
	Fn5700(m, aD+75434, 548, aD+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[97])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[98])))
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
	aj = Fn5687(m, k, ah, ai)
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
	aM = Fn5903(m, l3, I, b+56, b+72, l2, p, aL+75485)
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
	aH = Fn5903(m, l3, I, b+56, b+72, l2, p, aG+75485)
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
	Fn5700(m, au+75434, 549, au+3818)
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
	W = Fn5703(m, E)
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
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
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
	Fn5700(m, aD+75938, 563, aD+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[98])))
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
	aj = Fn5687(m, k, ah, ai)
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
	aM = Fn5903(m, l3, I, b+56, b+72, l2, p, aL+75989)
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
	aH = Fn5903(m, l3, I, b+56, b+72, l2, p, aG+75989)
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
	Fn5700(m, au+75938, 564, au+3818)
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
	W = Fn5703(m, E)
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
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 75804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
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
	Fn5700(m, aD+75753, 566, aD+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 75804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[100])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[98])))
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
	aj = Fn5687(m, k, ah, ai)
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
	aM = Fn5903(m, l3, I, b+56, b+72, l2, p, aL+75804)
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
	aH = Fn5903(m, l3, I, b+56, b+72, l2, p, aG+75804)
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
	Fn5700(m, au+75753, 567, au+3818)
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
	W = Fn5703(m, E)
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
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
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
	Fn5700(m, aD+82382, 729, aD+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[101])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[98])))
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
	aj = Fn5687(m, k, ah, ai)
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
	aM = Fn5903(m, l3, I, b+56, b+72, l2, p, aL+82433)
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
	aH = Fn5903(m, l3, I, b+56, b+72, l2, p, aG+82433)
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
	Fn5700(m, au+82382, 730, au+3818)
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
	W = Fn5703(m, E)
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
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aL, b, aM, x, H, aN, aO, l, aP, y, I, aQ, z, J, r int32
	var aR, aS, aT, K, L, N, A, O, s, P, h, Q, t, R, aU, aV int32
	var aW, S, T, aX, e, U, aY, aZ, a0, B, C, V, W, X, Y, f int32
	var g, Z, aa, a1, a2, a3, a4, i, ab, o, ac, ad, ae, af, ag, ah int32
	var ai, aj, a5, u, ak, a6, a7, a8, al, a9, c, ba, bb, bc, bd, D int32
	var E, am, an, ao, ap, aq, ar, p, n, be, bf, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, bg, bh, bi, aD, bj, bk, bl, v, aE, aF int32
	var j, F, aG, aH, d, aI, k, w, aJ, aK, q int32
	var bm int64
	_, _, _, _, _ = aT, aW, a8, bi, bl
	G = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aM = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	if l3 == G {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto b
	}
	if x == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	H = 0
	aN = m.G1
	aO = Fn6483(m, l3, l1+l2<<2, b+96, b+92, H, x, aN+42771)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < H {
		goto q
	}
	if l != 0 {
		P = l
		goto r
	}
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= I {
		s = y
		goto j
	}
	A = y
	O = I
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	s = A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	P = s
r:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if t != 0 {
		goto t
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 16483
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, R+62705, b)
	a = m.M
	d = 219
a:
	aI = m.G1
	Fn6399(m, aI+42540, d, aI+2793)
	a = m.M
	k = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		q = k
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = k
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
d:
	m.G0 = b + 112
	return q
b:
	N = m.G1
	Fn6399(m, N+42540, 218, N+2793)
	a = m.M
	q = 0
	goto d
q:
	if l == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 42771
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+124861, b+64)
	a = m.M
	goto b
h:
	if l2 != 0 {
		goto i
	}
	aQ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[103])))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if J < 1073741824 {
		A = z
		O = J
		goto s
	}
	s = z
	goto j
t:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		e = t
		U = Q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e = aX
	U = T
u:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G12
	if aZ == a0 {
		goto w
	}
	f = 0
	g = e
	Z = b + 96 | 4
	aa = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a4 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[104])))
	if i == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
z:
	o = m.Env.PyObject_Vectorcall(m, g, Z, aa, i)
	a = m.M
	if f == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	d = 219
	goto a
c:
	F = 219
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		d = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = F
	goto a
B:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 20971
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aD+62705, b+48)
	a = m.M
	v = 220
	if c == 0 {
		d = v
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		d = v
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto a
v:
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 20971
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aC+62705, b+16)
	a = m.M
	if e != 0 {
		j = e
		goto c
	}
	d = 219
	goto a
w:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
D:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	f = C
	g = B
	Z = b + 96
	aa = 2
	goto x
y:
	if f == 0 {
		j = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		j = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
A:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a5 = m.G17
	if o == a5 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 49472
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+62705, b+32)
	a = m.M
	d = 220
	goto a
E:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = ax
		goto e
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = az
	goto e
F:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = a9
G:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G12
	if bc == bd {
		goto H
	}
	aq = -2147483647
	ar = b + 100
	p = c
	n = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	as = Fn6392(m, p, ar, aq)
	a = m.M
	if n == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if as != 0 {
		k = as
		goto e
	}
	d = 220
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
J:
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aq = 2
	ar = b + 96
	p = D
	n = E
	goto I
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 96833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+124861, b)
	a = m.M
b:
	W = m.G1
	Fn6546(m, W+96779, 323, W+2985)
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
	Fn6546(m, aM+96779, f, aM+2985)
	a = m.M
	n = 0
	goto d
f:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[108])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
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
	aS = Fn6648(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aR+96833, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+124861, b+32)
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
	V = Fn6549(m, E)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	k = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112])))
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
	ae = Fn6549(m, F)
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[113])))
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
func Fn7427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, y, z, I, A, aG, aH, g, t, aI, aJ, aK, u int32
	var J, v, K, aL, B, aM, n, L, w, aN, aO, aP, N, O, P, aQ int32
	var aR, aS, Q, d, aT, aU, C, D, R, S, T, U, V, j, o, W int32
	var X, k, Y, Z, aa, ab, ac, aV, E, aW, p, ad, ae, aX, aY, aZ int32
	var af, e, a0, a1, F, G, ag, ah, ai, aj, q, ak, l, al, c, am int32
	var an, ao, ap, a2, a3, a4, a5, aq, ar, h, as, a6, a7, r, at, au int32
	var av, aw, ax, ay, f, az, aA, i, x, aB, aC, aD, s int32
	var a8 int64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == H {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 16725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+124861, b)
	a = m.M
b:
	aD = m.G1
	Fn7353(m, aD+16699, 111, aD+2057)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		s = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		i = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = f
	goto d
m:
	f = 0
	goto a
e:
	ay = m.G1
	Fn7353(m, ay+16699, 117, ay+2057)
	a = m.M
	goto m
f:
	ax = m.G1
	Fn7353(m, ax+16699, 115, ax+2057)
	a = m.M
	i = 0
	goto d
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G12
	if aT == aU {
		goto x
	}
	V = b + 68
	j = 0
	o = d
	W = -2147483648
y:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = Fn7346(m, o, V, W)
	a = m.M
	if j == X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	ac = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if p == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		e = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	e = p
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G12
	if a0 == a1 {
		goto A
	}
	q = e
	ak = b + 68
	l = 0
	al = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = Fn7346(m, q, ak, al)
	a = m.M
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	a2 = m.G18
	if c == a2 {
		goto q
	}
	a3 = m.G17
	if c == a3 {
		goto q
	}
	a4 = m.G5
	if c != a4 {
		goto C
	}
q:
	a5 = m.G18
	ar = base.B2i32(c == a5)
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto E
	}
	if 1073741823 < h {
		goto r
	}
	as = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a6 = m.G18
	a7 = m.G17
	if v == k {
		goto F
	}
	r = a6
G:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto a
H:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto I
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	Q = Fn7355(m, B)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
J:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[115])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if n == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
	goto g
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto j
l:
	A = 0
	aG = m.G1
	aH = Fn7404(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aG+16725, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < A {
		goto J
	}
	if l2 != 0 {
		v = g
		goto j
	}
	if g != 0 {
		v = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+124861, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
x:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	V = b + 64
	j = D
	o = C
	W = 1
	goto y
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ae, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn7355(m, E)
	a = m.M
	if af == 0 {
		goto e
	}
	e = af
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	q = F
	ak = b + 64
	l = G
	al = 3
	goto B
R:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = m.G1
	Fn7353(m, aw+16699, 117, aw+2057)
	a = m.M
	goto m
C:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto R
	}
	ar = aq
	goto D
E:
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
F:
	r = a7
	goto G
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, F, aB, G, w, x, H, y, I, aC, aD, J, l, K, z int32
	var aE, n, aF, aG, aH, o, L, N, p, O, A, B, P, q, Q, e int32
	var aI, R, S, aJ, aK, g, aL, T, U, V, aM, aN, aO, r, W, X int32
	var Y, C, D, Z, aa, ab, ac, h, ad, i, ae, d, af, ag, ah, ai int32
	var aP, aQ, aR, aS, aT, aU, aV, s, aj, ak, al, aW, t, am, an, ao int32
	var c, E, ap, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, aq, ar, j, as, at, au, av, f, u, aw, ax int32
	var v, ay, az, k int32
	var bf int64
	_, _, _, _, _ = aH, aL, aO, aZ, be
	aA = m.G0
	b = aA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72915
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = g + 6745
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto y
	}
	U = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto A
	}
	V = g + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+124861, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Y = m.G1
	Fn8765(m, Y+72860, 534, Y+3787)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn8758(m, i, ad, ae)
	a = m.M
	if h == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aP = m.G5
	if d != aP {
		goto C
	}
	aQ = m.G1
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+62604)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	au = d
D:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a:
	av = m.G1
	Fn8765(m, av+72860, 538, av+3787)
	a = m.M
	f = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		k = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = f
	goto d
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
F:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = D
	ad = b + 88
	i = C
	ae = 2
	goto o
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = m.G12
	if aJ == aK {
		goto E
	}
	h = 0
	ad = b + 92
	i = e
	ae = -2147483647
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto I
	default:
		goto v
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
m:
	aC = m.G1
	aD = Fn8903(m, l3, l1+l2<<2, b+88, b+104, l2, w, aC+72915)
	a = m.M
	if aD < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		z = J
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	z = l
J:
	if l2 != 0 {
		e = z
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		e = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 72915
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 125320
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+124861, b+64)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if A != 0 {
		e = A
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	e = q
	goto f
I:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	A = p
	goto s
w:
	T = g + 7219
	goto x
y:
	U = 1
	goto z
A:
	V = g + 125320
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G16
	if aT != aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto R
	}
	c = d
b:
	E = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if E != 0 {
		goto S
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 23950
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, ap+62705, b+32)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	au = c
	goto D
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = ao
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	aW = m.G16
	t = Fn8758(m, aW, b+92, -2147483647)
	a = m.M
	if t == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		c = t
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = t
		goto b
	}
	ao = t
	goto t
R:
	s = m.Env.PyDict_Copy(m, d)
	a = m.M
	if s == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = s
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ao = s
		goto t
	}
	c = s
	goto b
T:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= j {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto e
S:
	a0 = m.G5
	if E == a0 {
		a1 = m.G1
		a2 = m.G15
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+62604)
		a = m.M
		goto k
	}
	a4 = m.Env.PyDict_Update(m, c, E)
	a = m.M
	if -1 < a4 {
		goto T
	}
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_ExceptionMatches(m, a6)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = m.G1
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, bb+55495, b+48)
	a = m.M
	goto k
}
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, y, J, z, K, aC, aD, A, L, B, N int32
	var p, aE, aF, aG, aH, aI, O, C, D, P, aJ, Q, R, E, f, g int32
	var aK, aL, aM, aN, S, q, e, T, U, aO, aP, V, aQ, aR, aS, c int32
	var W, F, aT, X, Y, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var r, a5, s, G, Z, d, aa, a6, a7, a8, ab, ac, j, ad, ae, a9 int32
	var ba, af, ag, ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, k int32
	var t, ar, as, u, at, au, l, v, bb, bc, bd, w, av, aw, x, ax int32
	var ay, az, n int32
	var be int64
	_, _ = aG, bd
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 84287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn8765(m, az+84247, 1002, az+3787)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 84287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27635
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+124861, b+32)
	a = m.M
	goto b
x:
	l = f + 2
	goto a
y:
	l = f + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = m.G16
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[122])))
	if U == aO {
		goto A
	}
	aQ = m.G35
	if U != aQ {
		goto B
	}
A:
	aR = Fn8924(m, q, V)
	a = m.M
	c = aR
C:
	W = 0
	if c != 0 {
		goto D
	}
	h = 0
	i = W
m:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aq = m.G1
	Fn8765(m, aq+84247, 1013, aq+3787)
	a = m.M
	k = 0
E:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		n = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		n = k
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = k
	goto d
o:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 56 + l2<<2
	P = O
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		l = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto G
	}
	E = Q
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		l = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 0 {
		goto I
	}
	l = f + 1
	goto a
u:
	aH = m.G1
	aI = Fn8903(m, l3, I, b+80, b+56, l2, o, aH+84287)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto o
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	aD = Fn8903(m, l3, I, b+80, b+56, l2, o, aC+84287)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
I:
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aN == 0 {
		goto y
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto H
	}
	goto e
B:
	aS = m.Env.PyObject_GetItem(m, q, V)
	a = m.M
	c = aS
	goto C
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G27
	if F != aT {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= 1073741823 {
		goto O
	}
	d = c
j:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 31
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn8938(m, b+80, 3, a8+ab, ac<<25>>(uint(ab)%32)+int32(uint32(ac)>>2)&7)
	a = m.M
	if j == 0 {
		h = d
		i = W
		goto m
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+68, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if af != 0 {
		k = af
		goto E
	}
	goto f
s:
	if 1073741823 < G {
		d = s
		goto j
	}
	Z = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = s
	goto j
N:
	aU = m.G26
	if F != aU {
		goto P
	}
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = aX
t:
	if r != 0 {
		goto Q
	}
	h = 0
	i = c
	goto m
O:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	s = c
	G = Y
	goto s
P:
	aY = m.G10
	if F == aY {
		aZ = m.G10
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a1
		goto t
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
	a4 = m.Env.PyObject_Format(m, c, a3)
	a = m.M
	r = a4
	goto t
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r
	G = a5
	goto s
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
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
	Fn8765(m, az+80685, 2255, az+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+124861, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[133])))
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
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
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
	aI = Fn8903(m, l3, E, b+64, b+56, l2, o, aH+80725)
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
	aD = Fn8903(m, l3, E, b+64, b+56, l2, o, aC+80725)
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
	Fn8765(m, ap+80685, 2265, ap+3787)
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
	Fn8765(m, aj+80685, 2264, aj+3787)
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
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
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
	Fn8765(m, az+80623, 2268, az+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+124861, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[133])))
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
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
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
	aI = Fn8903(m, l3, E, b+64, b+56, l2, o, aH+80663)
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
	aD = Fn8903(m, l3, E, b+64, b+56, l2, o, aC+80663)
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
	Fn8765(m, ap+80623, 2279, ap+3787)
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
	Fn8765(m, aj+80623, 2278, aj+3787)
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
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 105012
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 125320
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, D+124861, c)
	a = m.M
a:
	aY = m.G1
	Fn9155(m, aY+104368, 124, aY+2093)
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
	Fn9133(m, u)
	a = m.M
	Fn9133(m, A)
	a = m.M
	Fn9133(m, s)
	a = m.M
	Fn9133(m, v)
	a = m.M
	Fn9133(m, w)
	a = m.M
	Fn9133(m, y)
	a = m.M
	Fn9133(m, z)
	a = m.M
	Fn9133(m, t)
	a = m.M
	aS = m.G1
	Fn9155(m, aS+104368, x, aS+2093)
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
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[137])))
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
	a2 = Fn9212(m, l3, l1+l2<<2, c+64, c+76, l2, H, a1+105012)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 105012
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 125320
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+124861, c+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[138])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[138])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[139])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[142])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[140])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[141])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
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
func Fn10727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, W, b, c, l, n, t, o, X, Y, Z, aa, u, ab, ac, ad int32
	var ae, v, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq int32
	var y, ar, as, at, au, z, av, aw, ax, ay, A, az, aA, aB, aC, B int32
	var aD, aE, aF, aG, C, aH, aI, aJ, aK, D, aL, aM, aN, h, aO, aP int32
	var aQ, p, E, aR, d, aS, F, aT, G, aU, aV, aW, e, aX, H, aY int32
	var I, aZ, a0, a1, f, a2, J, a3, K, a4, a5, a6, L, a7, a8, a9 int32
	var N, ba, q, i, O, P, bb, Q, j, bc, bd, be, r, k, R, S int32
	var T, U, V int32
	var g, bf, bg, bh, bi, bj, bk int64
	_, _ = aQ, be
	s = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == s {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+124861, b)
	a = m.M
a:
	r = 0
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+r)))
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
b:
	T = r + 4
	if T != 44 {
		r = T
		goto m
	}
	U = m.G1
	Fn10601(m, U+16607, 121, U+2275)
	a = m.M
	V = 0
n:
	m.G0 = b + 160
	return V
c:
	a9 = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < N {
		goto o
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = N + 1
o:
	q = 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+q)))
	if i == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	bb = m.G5
	Q = q + 4
	if Q != 44 {
		q = Q
		goto p
	}
	V = bb
	goto n
e:
	if l2 != 1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aR = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d < 1073741824 {
		goto r
	}
	aS = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
s:
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
g:
	aV = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	aW = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e < 1073741824 {
		goto t
	}
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
u:
	aY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
h:
	a0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	if f < 1073741824 {
		goto v
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
i:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
j:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = m.G52
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < L {
		goto w
	}
	a7 = m.G52
	*(*int32)(unsafe.Add(a, uint32(a7))) = L + 1
w:
	a8 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	goto c
f:
	o = 0
	X = m.G1
	Y = Fn10720(m, l3, l1+l2<<2, b+64, o, b+112, l2, l, X+16631, o)
	a = m.M
	if Y < o {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto x
	}
	aa = m.G18
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u {
		goto y
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
y:
	ac = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto z
	}
	ae = m.G18
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v {
		goto A
	}
	af = m.G18
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
A:
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto B
	}
	ai = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w {
		goto C
	}
	aj = m.G18
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
C:
	ak = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto D
	}
	am = m.G17
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < x {
		goto E
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = x + 1
E:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
D:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto F
	}
	aq = m.G17
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < y {
		goto G
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(ar))) = y + 1
G:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto H
	}
	au = m.G17
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < z {
		goto I
	}
	av = m.G17
	*(*int32)(unsafe.Add(a, uint32(av))) = z + 1
I:
	aw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto J
	}
	ay = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < A {
		goto K
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = A + 1
K:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto L
	}
	aC = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < B {
		goto M
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = B + 1
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
L:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto N
	}
	aG = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < C {
		goto O
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = C + 1
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		goto P
	}
	aK = m.G52
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < D {
		goto Q
	}
	aL = m.G52
	*(*int32)(unsafe.Add(a, uint32(aL))) = D + 1
Q:
	aM = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
P:
	if l2 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125320
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+124861, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto f
S:
	G = m.G18
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aU = m.G18
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 3
	goto g
r:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto S
	}
	goto s
T:
	I = m.G17
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + 3
	goto h
t:
	H = m.G17
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto T
	}
	goto u
U:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto U
	}
	goto i
	goto i
}
func Fn11770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, R, aZ, S, D, E, T, F, a0, a1, g, s, U, t, V int32
	var a2, W, a3, G, X, H, Y, I, Z, j, a4, aa, a5, h, a6, ab int32
	var ac, a7, a8, a9, ad, ae, u, af, ag, ah, v, ai, w, x, aj, ba int32
	var J, bb, k, ak, al, am, bc, bd, be, K, bf, L, i, an, y, bg int32
	var N, bh, bi, ao, bj, bk, l, O, ap, aq, ar, as, bl, P, bm, n int32
	var at, au, bn, bo, bp, av, d, bq, br, z, e, aw, ax, ay, az, bs int32
	var aA, Q, bt, aB, o, p, f, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, A, aO, aP, aQ, aR, aS, c, aT, q, B, aU, aV, C int32
	var aW, aX, r int32
	var bu int64
	_ = a9
	aY = m.G0
	b = aY - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27838
	a6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if -1 < l2 {
		goto z
	}
	ab = h + 7219
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if -1 < l2 {
		goto B
	}
	ac = h + 27635
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, h+124861, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ah = m.G1
	Fn11546(m, ah+27819, 1221, ah+2541)
	a = m.M
	r = 0
c:
	m.G0 = b + 48
	return r
l:
	aj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	J = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[153])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if k == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		y = k
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	L = al
	i = k
E:
	if 1073741823 < L {
		y = i
		goto f
	}
	an = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = i
f:
	bg = m.G5
	if x == bg {
		goto m
	}
	if w == y {
		goto m
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	ao = 1238
	bj = m.G9
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = Fn11533(m, bk, b+36, -2147483647, N)
	a = m.M
	if l == N {
		c = ao
		goto a
	}
	O = 0
	Fn11581(m, l, O, O, O)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		c = ao
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	ar = 1238
	if aq == 0 {
		aR = ar
		aS = l
		goto n
	}
	c = ar
a:
	aT = m.G1
	Fn11546(m, aT+27819, c, aT+2541)
	a = m.M
	q = 0
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		r = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		r = q
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
d:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	w = v
	x = ai
	goto l
G:
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto y
	}
k:
	F = 0
	a0 = m.G1
	a1 = Fn11665(m, l3, l1+l2<<2, b+32, F, b+24, l2, D, a0+27838, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 < F {
		goto G
	}
	if g != 0 {
		t = g
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = s
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		w = t
		x = V
		goto l
	}
	a2 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < W {
		v = t
		goto d
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = W + 1
	v = t
	goto d
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		v = j
		goto d
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
	v = j
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	j = I
	goto h
H:
	H = *(*int32)(unsafe.Add(a, uint32(S)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		j = H
		goto h
	}
	I = H
	Z = Y
	goto o
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X < 1073741824 {
		I = G
		Z = X
		goto o
	}
	j = G
	goto h
z:
	ab = h + 6745
	goto A
B:
	ac = h + 125320
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be != 0 {
		goto M
	}
	c = 1237
	goto a
p:
	K = Fn11549(m, J)
	a = m.M
	if K != 0 {
		goto N
	}
	c = 1237
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
N:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bf
	i = K
	goto E
n:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
m:
	as = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[154])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if n == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		d = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	d = n
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G12
	if bq != br {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
R:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bs = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[155])))
	if aA == 0 {
		goto S
	}
	o = z
	p = e
	f = aA
	aC = b + 32
	aD = 2
T:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
U:
	aF = m.Env.PyObject_Vectorcall(m, o, aC, aD, f)
	a = m.M
	if p == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if aF != 0 {
		q = aF
		goto F
	}
	c = 1240
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, au, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	c = 1240
	goto a
u:
	av = Fn11549(m, P)
	a = m.M
	if av != 0 {
		d = av
		goto q
	}
	c = 1240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO <= 1073741823 {
		goto W
	}
	c = 1240
	goto a
S:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	A = z
	goto v
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[155])))
	if aB == Q {
		A = d
		goto v
	}
	o = d
	p = Q
	f = aB
	aC = b + 36
	aD = -2147483647
	goto T
W:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	aQ = 1240
	if aP != 0 {
		c = aQ
		goto a
	}
	aR = aQ
	aS = A
	goto n
}
