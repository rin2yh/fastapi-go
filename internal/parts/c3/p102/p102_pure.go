//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p101"
	"unsafe"
)

func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bH, b, bI, V, W, ai, X, bJ, bK, t, E, bL, bM, bN, F int32
	var aj, g, Y, i, G, bO, bP, bQ, ak, al, am, bR, an, bS, ao, bT int32
	var bU, c, H, I, bV, ap, bW, bX, bY, aq, bZ, b0, ar, b1, as, at int32
	var au, av, u, aw, ax, b2, b3, Z, aa, ay, az, b4, J, K, z, ab int32
	var ac, y, aA, aB, aC, aD, L, e, f, b5, d, aE, aF, aG, p, aH int32
	var aI, aJ, b6, N, b7, A, aK, aL, b8, b9, ca, cb, cc, cd, aM, ce int32
	var cf, cg, ch, ci, aN, aO, aP, aQ, aR, aS, v, q, aT, aU, aV, cj int32
	var aW, ck, aX, cl, cm, w, aY, aZ, a0, a1, cn, a2, co, a3, cp, cq int32
	var j, a4, a5, a6, a7, cr, cs, ct, cu, k, a8, a9, cv, ba, cw, bb int32
	var cx, cy, n, bc, bd, cz, be, cA, bf, cB, cC, h, bg, bh, cD, cE int32
	var cF, cG, bi, bj, bk, bl, bm, o, bn, bo, cH, ad, cI, cJ, bp, bq int32
	var l, ae, af, ag, O, P, Q, br, bs, x, R, bt, bu, r, s, bv int32
	var bw, bx, by, S, bz, bA, T, bB, bC, B, bD, C, U, bE, bF, bG int32
	var D int32
	var cK int64
	_, _, _, _, _ = bN, bQ, bY, cd, ci
	ah = 0
	bH = m.G0
	b = bH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	bI = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	if l3 == ah {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 84632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 104833
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+104287, b+32)
	a = m.M
b:
	bG = m.G1
	Fn269(m, bG+84605, 934, bG+2151)
	a = m.M
	D = 0
d:
	m.G0 = b + 112
	return D
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		D = C
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		D = C
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		D = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = C
	goto d
c:
	bD = m.G1
	Fn269(m, bD+84605, B, bD+2151)
	a = m.M
	C = Y
	goto s
M:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	bR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ao == am {
		goto N
	}
	bT = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	c = bT
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	H = 0
	I = 937
	if c == H {
		r = H
		s = I
		goto e
	}
	bV = m.G5
	if c != bV {
		goto P
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 16426
	bW = m.G4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, ap+104538, b)
	a = m.M
	r = H
	s = I
e:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if r == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		B = s
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		B = s
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		B = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	B = s
	goto c
Q:
	if t == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	i = m.Env.PyList_New(m, Y)
	a = m.M
	if i != 0 {
		goto M
	}
	B = 935
	goto c
q:
	if l2 != 1 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	g = F
	goto i
r:
	X = 0
	bJ = m.G1
	bK = Fn401(m, l3, l1+l2<<2, b+88, X, b+96, l2, V, bJ+84632, X)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK < X {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + 84632
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E + 104833
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+104287, b+64)
	a = m.M
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	goto r
N:
	bU = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	c = bU
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G11
	b0 = m.G1
	if aq == bZ {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	b1 = m.G33
	if aq != b1 {
		goto U
	}
T:
	as = m.Env.PyDict_Size(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at <= 1073741823 {
		goto V
	}
	z = c
	ab = 1
	ac = as
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	if z == 0 {
		r = H
		s = I
		goto e
	}
	y = z
	aA = ab
	aB = ac
W:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	e = L
	f = L
j:
	b5 = Fn413(m, y, aB, b+108, b+100, b+104, aA)
	a = m.M
	switch b5 + 1 {
	case 0:
		ae = e
		af = f
		ag = 937
		goto X
	case 1:
		goto Y
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == aG {
		goto l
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
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aJ = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b6, N, b7)
	a = m.M
	if A == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	v = A
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	q = 938
	aT = m.Env.PySequence_Contains(m, v, d)
	a = m.M
	if aT < 0 {
		l = q
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aT != 0 {
		e = d
		f = p
		goto j
	}
	cj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aX == 0 {
		goto aa
	}
	cl = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	w = cl
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	if w == 0 {
		l = q
		goto a
	}
	aY = m.Env.PySequence_Contains(m, w, d)
	a = m.M
	if aY < 0 {
		l = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if aY == a1 {
		goto ac
	}
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[5])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a3 == 0 {
		goto ad
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	j = cp
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		l = q
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if a7 == 0 {
		goto z
	}
	cr = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, d)
	a = m.M
	k = cr
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k == 0 {
		l = q
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bb == 0 {
		goto af
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, k, ba)
	a = m.M
	n = cx
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == 0 {
		l = q
		goto a
	}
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
	cz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[7])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bf == 0 {
		goto ah
	}
	cB = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	h = cB
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	if h == 0 {
		l = q
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cD = m.G9
	if h == cD {
		goto E
	}
	cE = m.G10
	if h == cE {
		goto E
	}
	cF = m.G5
	if h != cF {
		goto aj
	}
E:
	cG = m.G9
	bj = base.B2i32(h == cG)
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	if bj == bm {
		e = d
		f = p
		goto j
	}
ac:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o != 0 {
		goto al
	}
	l = 936
a:
	ae = d
	af = p
	ag = l
X:
	if ae == 0 {
		x = af
		R = ag
		goto m
	}
	O = ae
	P = af
	Q = ag
am:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		x = P
		R = Q
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		x = P
		R = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = P
	R = Q
m:
	if x == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	r = y
	s = R
	goto e
G:
	y = u
	aA = av
	aB = 0
	goto W
U:
	if ar == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	av = 0
	u = m.Env.PyObject_VectorcallMethod(m, ar, b+88, int32(-2147483647), av)
	a = m.M
	if u != 0 {
		goto ao
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	r = aw
	s = I
	goto e
V:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + au
	z = c
	ab = au
	ac = as
	goto u
f:
	z = J
	ab = 0
	ac = K
	goto u
an:
	b4 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	J = b4
	K = 0
	goto f
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b2 = m.G31
	if ax == b2 {
		goto G
	}
	b3 = m.G32
	if ax == b3 {
		goto G
	}
	Z = m.Env.PyObject_GetIter(m, u)
	a = m.M
	aa = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		J = Z
		K = aa
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		J = Z
		K = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	J = Z
	K = aa
	goto f
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto H
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if e == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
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
	C = i
	goto s
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ap
	}
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aL, b9)
	a = m.M
	if ca == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[8])))
	cd = m.Env.PyObject_GetOptionalAttr(m, cc, N, b+88)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		v = aM
		goto w
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	cf = m.G1
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, cf+67487, b+16)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = 938
	goto a
aa:
	cm = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	w = cm
	goto ab
ad:
	cq = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	j = cq
	goto ae
z:
	if a5 == 0 {
		goto aq
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if cs != 0 {
		ct = Fn459(m, j, d)
		a = m.M
		k = ct
		goto A
	}
aq:
	cu = Fn460(m, j, d)
	a = m.M
	k = cu
	goto A
af:
	cy = m.Env.PyObject_GetAttr(m, k, ba)
	a = m.M
	n = cy
	goto ag
ah:
	cC = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	h = cC
	goto ai
aj:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bi < 0 {
		l = q
		goto a
	}
	bj = bi
	goto ak
al:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	cH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cH <= ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad + 1
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(cI+ad<<2))) = o
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = d
	f = p
	goto j
at:
	cJ = m.Env.PyList_Append(m, i, o)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if cJ == 0 {
		goto au
	}
	O = d
	P = p
	Q = 935
	goto am
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 27875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+27852, 366, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+27852, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 367
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 367
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+27875)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 27875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 367
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 371
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+27852, 371, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[13])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 373
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 373
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 373
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 27828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+27805, 376, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+27805, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 377
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 377
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+27828)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 27828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 377
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 381
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+27805, 381, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[15])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 383
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 383
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 383
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 28932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+28909, 386, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+28909, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 393
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 393
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[16])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+28932)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 28932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 393
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 397
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+28909, 397, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[17])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 399
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 399
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 399
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 28885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+28862, 402, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+28862, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 409
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 409
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+28885)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 28885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 409
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 413
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+28862, 413, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[19])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 415
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 415
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 415
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 30070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+30047, 418, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+30047, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 419
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 419
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+30070)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 30070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 419
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 423
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+30047, 423, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[21])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 425
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 425
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 425
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 30021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+29998, 428, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+29998, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 429
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 429
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+30021)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 30021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 429
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G22
	U = 433
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+29998, 433, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[23])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 435
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 435
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 435
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bV, b, bW, ad, ae, ax, bX, bY, s, L, bZ, b0, b1, N, ay int32
	var k, af, az, b2, ag, b3, z, aA, O, b4, b5, b6, aB, aC, aD, b7 int32
	var b8, b9, aE, ah, aF, A, aG, aH, aI, aJ, aK, aL, B, ca, ai, t int32
	var cb, aM, aj, aN, ak, aO, cc, al, f, g, aP, aQ, cd, am, ce, C int32
	var aR, aS, cf, cg, ch, an, l, ci, cj, P, Q, aT, aU, aV, aW, D int32
	var w, aX, aY, x, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, n, T, bc, bd, ao, be, ck, U, u, o, cl, bf, cm int32
	var cn, co, cp, cq, ap, bg, bh, aq, cr, bi, ar, bj, cs, ct, as, V int32
	var cu, at, cv, E, bk, bl, cw, cx, cy, bm, h, cz, bn, cA, bo, cB int32
	var cC, i, F, bp, bq, cD, cE, G, H, br, bs, au, av, bt, bu, p int32
	var v, W, X, bv, I, bw, bx, by, bz, J, bA, bB, bC, c, d, bD int32
	var Y, bE, bF, bG, bH, bI, bJ, q, r, Z, bK, bL, j, y, aa, bM int32
	var bN, ab, bO, bP, bQ, bR, bS, e, ac, bT, bU, K int32
	var cF int64
	_, _ = b1, b6
	aw = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	bW = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == aw {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 29249
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, O+104287, b)
	a = m.M
c:
	aF = m.G1
	Fn2089(m, aF+29226, 438, aF+1200)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		K = e
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		K = e
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		K = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = e
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bS = m.G1
	Fn2089(m, bS+29226, y, bS+1200)
	a = m.M
	e = 0
	goto b
x:
	aG = m.Env.PyObject_IsInstance(m, k, A)
	a = m.M
	if aG != -1 {
		goto J
	}
	q = 0
	r = 439
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		j = q
		y = r
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		j = q
		y = r
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		j = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = q
	y = r
	goto d
K:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto y
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aD, b8)
	a = m.M
	if b9 != 0 {
		goto L
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	j = aE
	y = 439
	goto d
M:
	if s == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	az = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	ag = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ag, b3)
	a = m.M
	if z == af {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = z
	goto x
v:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	k = N
	goto l
w:
	bX = m.G1
	bY = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, ad, bX+29249)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto M
	}
	if l2 != 0 {
		k = s
		goto l
	}
	if s != 0 {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 29249
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, L+104287, b+32)
	a = m.M
	goto c
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto w
y:
	ah = Fn2092(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah != 0 {
		A = ah
		goto x
	}
	j = 0
	y = 439
	goto d
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if aG == aJ {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aK + 1
	e = k
	goto b
Q:
	aL = b + 60
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ai = ca
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto S
	}
	cb = m.G5
	if t != cb {
		goto T
	}
S:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM != 0 {
		ai = aM
		goto R
	}
	aj = 0
	al = aj
	f = aj
	g = aj
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cd, am, ce)
	a = m.M
	if C == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	l = C
X:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cj = m.G21
	if ci == cj {
		goto Y
	}
	D = l
	w = 0
	aX = aL
	aY = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn2085(m, D, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if w == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if x == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	if R == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		e = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		e = x
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = x
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
ac:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	al = t
	f = ak
	g = cc
	goto U
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == n {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	be = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ck = m.G12
	U = 443
	if be == ao {
		c = n
		d = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bf&67108864 == 0 {
		goto ad
	}
	cm = Fn2230(m, u, o)
	a = m.M
	as = cm
B:
	if as == 0 {
		c = n
		d = U
		goto a
	}
q:
	V = m.G1
	Fn2089(m, V+29226, 443, V+1200)
	a = m.M
	Fn2227(m, B, b+76, b+68, b+72)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cu, at, cv)
	a = m.M
	if E == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		h = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
	h = E
C:
	cz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[25])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bo == 0 {
		goto af
	}
	cB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, h, bn)
	a = m.M
	i = cB
ag:
	F = 445
	if i != 0 {
		goto ah
	}
	c = h
	d = F
a:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	if Y == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		q = c
		r = d
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		q = c
		r = d
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		q = c
		r = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = c
	r = d
	goto g
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ai
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aS, cg)
	a = m.M
	if ch == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	an = Fn2092(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		goto e
	}
	l = an
	goto X
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	D = Q
	w = P
	aX = b + 56
	aY = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bf {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ap == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bg < 1 {
		c = n
		d = U
		goto a
	}
	bh = bg
	aq = ap + 16
am:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cr == o {
		goto q
	}
	bi = bh + -1
	if bi == 0 {
		c = n
		d = U
		goto a
	}
	bh = bi
	aq = aq + 4
	goto am
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	as = ct
	goto B
al:
	ar = u
an:
	if ar == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bj != o {
		ar = bj
		goto an
	}
	goto q
ao:
	cs = m.G18
	as = base.B2i32(o == cs)
	goto B
ae:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto E
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, bl, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	c = n
	d = 445
	goto a
E:
	bm = Fn2092(m, at)
	a = m.M
	if bm != 0 {
		h = bm
		goto C
	}
	c = n
	d = 445
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	cC = m.Env.PyObject_GetAttr(m, h, bn)
	a = m.M
	i = cC
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD == cE {
		goto aq
	}
	p = 0
	v = i
	W = -2147483648
	X = aL
t:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	I = Fn2085(m, v, X, W)
	a = m.M
	if p == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	J = 0
	if I == J {
		c = J
		d = F
		goto a
	}
	bA = 0
	Fn2126(m, I, bA, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = J
		d = F
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		c = J
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	d = F
	goto a
aq:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = br + 1
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
as:
	au = 1
	av = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		p = H
		v = G
		W = au
		X = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = H
	v = G
	W = au
	X = av
	goto t
}
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, w, aO, x, n, aP, aQ, h, aR, I, aS, J, y, K, aT int32
	var L, aU, N, z, O, aV, P, aW, Q, A, R, aX, S, aY, T, aZ int32
	var e, a0, U, a1, V, a2, W, a3, i, o, a4, a5, a6, X, Y, p int32
	var Z, aa, q, ab, ac, r, ad, ae, af, B, C, D, E, ag, a7, F int32
	var a8, j, ah, ai, a9, ba, bb, aj, d, bc, bd, G, H, ak, al, am int32
	var an, c, f, ao, ap, aq, be, g, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, k, s, aE, aF, t, aG, aH, u, aI, aJ, v int32
	var aK, aL, l int32
	var aM, bf, bg int64
	_ = a6
	aN = m.G0
	b = aN - 80
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	w = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bf = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto a
	}
	if x == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	n = 0
	aP = m.G1
	aQ = Fn2754(m, l3, l1+l2<<2, b+48, n, b+32, n, x, aP+69802, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ < n {
		goto t
	}
	if h != 0 {
		y = h
		goto u
	}
	aR = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < I {
		goto v
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	y = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		z = K
		goto w
	}
	aT = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < L {
		goto x
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = L + 1
x:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	z = N
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		A = O
		goto y
	}
	aV = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < P {
		goto z
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = P + 1
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	A = Q
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		B = y
		C = R
		D = z
		E = A
		goto n
	}
	aX = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < S {
		goto A
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = S + 1
A:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	B = y
	C = T
	D = z
	E = A
n:
	ag = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if j == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	d = j
o:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G21
	if bc == bd {
		goto C
	}
	c = 0
	f = d
	ao = b + 48 | 4
	ap = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aq = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	g = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	if g == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
F:
	as = m.Env.PyObject_Vectorcall(m, f, ao, ap, g)
	a = m.M
	if c == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto b
	}
	k = as
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		l = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		l = k
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = k
c:
	m.G0 = b + 80
	return l
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	af = m.G1
	Fn2648(m, af+69776, 913, af+2613)
	a = m.M
	l = 0
	goto c
t:
	if h == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+104287, b)
	a = m.M
	goto a
l:
	if l2 != 0 {
		goto m
	}
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto H
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
I:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
J:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
r:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	B = i
	C = i
	D = i
	E = i
	goto n
K:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if e == 1073741821 {
		goto r
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = e + 4
	goto r
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if e < 1073741822 {
		goto K
	}
	goto J
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	if e != 1073741823 {
		goto L
	}
	goto I
b:
	aD = m.G1
	Fn2648(m, aD+69776, 938, aD+2613)
	a = m.M
	k = 0
	goto G
B:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ai, ba)
	a = m.M
	if bb == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn2664(m, F)
	a = m.M
	if aj == 0 {
		goto b
	}
	d = aj
	goto o
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
O:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	c = H
	f = G
	ao = b + 48
	ap = 1
	goto D
E:
	if c == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, e, b9, w, P, Q, am, R, an, S, ca, cb, ao, cc, ap int32
	var cd, aq, x, ar, ce, as, cf, at, y, au, cg, av, ch, aw, z, ax int32
	var ci, ay, cj, az, A, aA, ck, aB, cl, aC, B, aD, cm, aE, cn, aF int32
	var C, aG, co, aH, cp, aI, D, aJ, cq, aK, cr, aL, E, aM, cs, aN int32
	var ct, aO, F, aP, cu, aQ, cv, aR, G, aS, cw, aT, cx, aU, H, aV int32
	var cy, aW, cz, aX, I, cA, T, cB, U, aY, V, aZ, a0, cC, a1, cD int32
	var a2, W, a3, cE, a4, cF, a5, X, a6, cG, a7, cH, a8, Y, a9, cI int32
	var ba, cJ, bb, Z, bc, cK, bd, cL, be, aa, bf, cM, bg, cN, bh, ab int32
	var bi, cO, bj, cP, bk, ac, bl, cQ, bm, cR, bn, ad, bo, cS, bp, cT int32
	var bq, ae, br, cU, bs, cV, bt, af, bu, cW, bv, cX, bw, ag, bx, cY int32
	var by, cZ, bz, J, c0, c1, c2, i, j, k, l, n, o, p, q, r int32
	var s, t, u, bA, c3, c4, c5, ah, c6, v, bB, bC, c7, c8, c9, bD int32
	var d, da, db, ai, aj, bE, bF, bG, bH, c, f, bI, bJ, bK, dc, g int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, ak, K int32
	var bZ, b0, b1, b2, L, dd, de, df, N, al, O, b3, b4, b5, b6, b7 int32
	var h, dg, dh, di, dj, dk, dl, dm int64
	_, _ = c2, df
	b8 = m.G0
	b = b8 - 192
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	dg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == 0 {
		goto h
	}
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < w {
		N = w
		goto c
	}
	if P == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 72059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	c0 = m.G12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, J+104287, b)
	a = m.M
	N = 0
c:
	al = N
r:
	O = *(*int32)(unsafe.Add(a, uint32(b+64+al)))
	if O == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
d:
	b5 = al + 4
	if b5 != 56 {
		al = b5
		goto r
	}
	b6 = m.G1
	Fn2648(m, b6+72001, 3745, b6+2613)
	a = m.M
	b7 = 0
s:
	m.G0 = b + 192
	return b7
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 72059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21920
	dd = m.G12
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, L+104287, b+32)
	a = m.M
	N = w
	goto c
b:
	bA = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[29])))
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[30])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c5, ah, c6)
	a = m.M
	if v == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		d = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
	d = v
l:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G21
	if da == db {
		goto u
	}
	c = 0
	f = d
	bI = b + 128 | 4
	bJ = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c4
	bK = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	g = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[42])))
	if g == 0 {
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bL + 1
x:
	bM = m.Env.PyObject_Vectorcall(m, f, bI, bJ, g)
	a = m.M
	if c == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if bM == 0 {
		goto a
	}
	bY = bM
y:
	ak = 0
z:
	K = *(*int32)(unsafe.Add(a, uint32(b+64+ak)))
	if K == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	b1 = ak + 4
	if b1 != 56 {
		ak = b1
		goto z
	}
	b7 = bY
	goto s
h:
	if l2 != 2 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 != 0 {
		W = a0
		goto C
	}
	cC = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < a1 {
		goto D
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = a1 + 1
D:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	W = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 != 0 {
		X = a3
		goto E
	}
	cE = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a4 {
		goto F
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a4 + 1
F:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	X = a5
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 != 0 {
		Y = a6
		goto G
	}
	cG = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < a7 {
		goto H
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = a7 + 1
H:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	Y = a8
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		Z = a9
		goto I
	}
	cI = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ba {
		goto J
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ba + 1
J:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Z = bb
I:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc != 0 {
		aa = bc
		goto K
	}
	cK = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bd {
		goto L
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = bd + 1
L:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	aa = be
K:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf != 0 {
		ab = bf
		goto M
	}
	cM = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bg {
		goto N
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bg + 1
N:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	ab = bh
M:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi != 0 {
		ac = bi
		goto O
	}
	cO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bj {
		goto P
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bj + 1
P:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	ac = bk
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bl != 0 {
		ad = bl
		goto Q
	}
	cQ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < bm {
		goto R
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = bm + 1
R:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	ad = bn
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		ae = bo
		goto S
	}
	cS = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bp {
		goto T
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bp + 1
T:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	ae = bq
S:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		af = br
		goto U
	}
	cU = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bs {
		goto V
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = bs + 1
V:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	af = bt
U:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu != 0 {
		ag = bu
		goto W
	}
	cW = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bv {
		goto X
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bv + 1
X:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bw
	ag = bw
W:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx != 0 {
		i = W
		j = X
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = ad
		r = ae
		s = af
		t = ag
		u = bx
		goto b
	}
	cY = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < by {
		goto Y
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = by + 1
Y:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	i = W
	j = X
	k = Y
	l = Z
	n = aa
	o = ab
	p = ac
	q = ad
	r = ae
	s = af
	t = ag
	u = bz
	goto b
i:
	S = 0
	ca = m.G1
	cb = Fn2754(m, l3, l1+l2<<2, b+128, S, b+64, l2, P, ca+72059, S)
	a = m.M
	if cb < S {
		N = w
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		x = ao
		goto Z
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aa
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	x = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		y = ar
		goto ab
	}
	ce = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < as {
		goto ac
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	y = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		z = au
		goto ad
	}
	cg = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < av {
		goto ae
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	z = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax != 0 {
		A = ax
		goto af
	}
	ci = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ay {
		goto ag
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	A = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA != 0 {
		B = aA
		goto ah
	}
	ck = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aB {
		goto ai
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	B = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		C = aD
		goto aj
	}
	cm = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aE {
		goto ak
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	C = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		D = aG
		goto al
	}
	co = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto am
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	D = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		E = aJ
		goto an
	}
	cq = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aK {
		goto ao
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	E = aL
an:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		F = aM
		goto ap
	}
	cs = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aN {
		goto aq
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aN + 1
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	F = aO
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		G = aP
		goto ar
	}
	cu = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aQ {
		goto as
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aQ + 1
as:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	G = aR
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS != 0 {
		H = aS
		goto at
	}
	cw = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aT {
		goto au
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aT + 1
au:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	H = aU
at:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		I = aV
		goto av
	}
	cy = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aW {
		goto aw
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aW + 1
aw:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	I = aX
av:
	if 1 < uint32(l2) {
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cA == 0 {
		b2 = l2
		goto k
	}
	T = l2 + 1
	if T == 2 {
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if cB == 0 {
		b2 = T
		goto k
	}
	i = x
	j = y
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	goto b
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto i
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto j
a:
	bX = m.G1
	Fn2648(m, bX+72001, 3811, bX+2613)
	a = m.M
	bY = 0
	goto y
t:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto az
	}
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bC, c8)
	a = m.M
	if c9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bD = Fn2664(m, ah)
	a = m.M
	if bD == 0 {
		goto a
	}
	d = bD
	goto l
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bE {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bE + 1
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	c = aj
	f = ai
	bI = b + 128
	bJ = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, e, b5, G, N, O, an, P, ao, Q, ap, R, b6, b7, aq int32
	var b8, ar, b9, as, u, at, ca, au, cb, av, v, aw, cc, ax, cd, ay int32
	var w, az, ce, aA, cf, aB, x, aC, cg, aD, ch, aE, y, aF, ci, aG int32
	var cj, aH, z, aI, ck, aJ, cl, aK, A, aL, cm, aM, cn, aN, B, aO int32
	var co, aP, cp, aQ, C, aR, cq, aS, cr, aT, D, aU, cs, aV, ct, aW int32
	var E, cu, S, cv, T, cw, U, aX, V, aY, W, aZ, a0, cx, a1, cy int32
	var a2, X, a3, cz, a4, cA, a5, Y, a6, cB, a7, cC, a8, Z, a9, cD int32
	var ba, cE, bb, aa, bc, cF, bd, cG, be, ab, bf, cH, bg, cI, bh, ac int32
	var bi, cJ, bj, cK, bk, ad, bl, cL, bm, cM, bn, ae, bo, cN, bp, cO int32
	var bq, af, br, cP, bs, cQ, bt, ag, bu, cR, bv, cS, bw, H, cT, cU int32
	var cV, i, j, k, l, n, o, p, q, r, s, t, bx, cW, cX, cY int32
	var cZ, ah, c0, F, by, bz, c1, c2, c3, bA, d, c4, c5, ai, aj, bB int32
	var bC, bD, bE, c, f, bF, bG, bH, c6, g, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, ak, I, bW, bX, bY, al, J, c7 int32
	var c8, c9, K, am, L, bZ, b0, b1, b2, b3 int32
	var h, da, db, dc, dd, de, df, dg int64
	_, _ = cV, c9
	b4 = m.G0
	b = b4 - 192
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	da = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
	if l3 == 0 {
		goto i
	}
	G = 0
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < G {
		K = G
		goto c
	}
	if N == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 70514
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21920
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, H+104287, b)
	a = m.M
	K = 0
c:
	am = K
s:
	L = *(*int32)(unsafe.Add(a, uint32(b+64+am)))
	if L == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
d:
	b1 = am + 4
	if b1 != 56 {
		am = b1
		goto s
	}
	b2 = m.G1
	Fn2648(m, b2+70488, 3983, b2+2613)
	a = m.M
	b3 = 0
t:
	m.G0 = b + 192
	return b3
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 70514
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21920
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+104287, b+32)
	a = m.M
	K = G
	goto c
a:
	bx = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[29])))
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ah, c0)
	a = m.M
	if F == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		d = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	d = F
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G21
	if c4 == c5 {
		goto v
	}
	c = 0
	f = d
	bF = b + 128 | 4
	bG = -2147483648
w:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	bH = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	g = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[52])))
	if g == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
y:
	bJ = m.Env.PyObject_Vectorcall(m, f, bF, bG, g)
	a = m.M
	if c == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto n
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if bJ == 0 {
		goto b
	}
	bV = bJ
z:
	ak = 0
A:
	I = *(*int32)(unsafe.Add(a, uint32(b+64+ak)))
	if I == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	bY = ak + 4
	if bY != 56 {
		ak = bY
		goto A
	}
	b3 = bV
	goto t
i:
	if l2 != 3 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aY + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 != 0 {
		X = a0
		goto E
	}
	cx = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < a1 {
		goto F
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1 + 1
F:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	X = a2
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 != 0 {
		Y = a3
		goto G
	}
	cz = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < a4 {
		goto H
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4 + 1
H:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	Y = a5
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 != 0 {
		Z = a6
		goto I
	}
	cB = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a7 {
		goto J
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a7 + 1
J:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	Z = a8
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 != 0 {
		aa = a9
		goto K
	}
	cD = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ba {
		goto L
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = ba + 1
L:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	aa = bb
K:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc != 0 {
		ab = bc
		goto M
	}
	cF = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bd {
		goto N
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd + 1
N:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	ab = be
M:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		ac = bf
		goto O
	}
	cH = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < bg {
		goto P
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = bg + 1
P:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	ac = bh
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi != 0 {
		ad = bi
		goto Q
	}
	cJ = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bj {
		goto R
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = bj + 1
R:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	ad = bk
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl != 0 {
		ae = bl
		goto S
	}
	cL = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bm {
		goto T
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = bm + 1
T:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	ae = bn
S:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		af = bo
		goto U
	}
	cN = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bp {
		goto V
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = bp + 1
V:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	af = bq
U:
	br = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if br != 0 {
		ag = br
		goto W
	}
	cP = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bs {
		goto X
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bs + 1
X:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	ag = bt
W:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bu != 0 {
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = af
		s = ag
		t = bu
		goto a
	}
	cR = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bv {
		goto Y
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = bv + 1
Y:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	i = X
	j = Y
	k = Z
	l = aa
	n = ab
	o = ac
	p = ad
	q = ae
	r = af
	s = ag
	t = bw
	goto a
j:
	R = 0
	b6 = m.G1
	b7 = Fn2754(m, l3, l1+l2<<2, b+128, R, b+64, l2, N, b6+70514, R)
	a = m.M
	if b7 < R {
		K = G
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq != 0 {
		u = aq
		goto Z
	}
	b8 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ar {
		goto aa
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	u = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		v = at
		goto ab
	}
	ca = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < au {
		goto ac
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	v = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw != 0 {
		w = aw
		goto ad
	}
	cc = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ax {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ax + 1
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	w = ay
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az != 0 {
		x = az
		goto af
	}
	ce = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aA {
		goto ag
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA + 1
ag:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	x = aB
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC != 0 {
		y = aC
		goto ah
	}
	cg = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aD {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	y = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF != 0 {
		z = aF
		goto aj
	}
	ci = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aG {
		goto ak
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	z = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI != 0 {
		A = aI
		goto al
	}
	ck = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aJ {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	A = aK
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		B = aL
		goto an
	}
	cm = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aM {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	B = aN
an:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO != 0 {
		C = aO
		goto ap
	}
	co = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aP {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aP + 1
aq:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	C = aQ
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aR != 0 {
		D = aR
		goto ar
	}
	cq = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
as:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	D = aT
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU != 0 {
		E = aU
		goto at
	}
	cs = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aV {
		goto au
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aV + 1
au:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	E = aW
at:
	if 2 < uint32(l2) {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu != 0 {
		goto av
	}
	al = l2
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto k
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	goto l
av:
	S = l2 + 1
	if S == 3 {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if cv == 0 {
		al = S
		goto e
	}
	T = l2 + 2
	if T == 3 {
		i = u
		j = v
		k = w
		l = x
		n = y
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if cw == 0 {
		al = T
		goto e
	}
	i = u
	j = v
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = D
	t = E
	goto a
b:
	bU = m.G1
	Fn2648(m, bU+70488, 4023, bU+2613)
	a = m.M
	bV = 0
	goto z
u:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto az
	}
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bz, c2)
	a = m.M
	if c3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bA = Fn2664(m, ah)
	a = m.M
	if bA == 0 {
		goto b
	}
	d = bA
	goto m
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	c = aj
	f = ai
	bF = b + 128
	bG = 1
	goto w
x:
	if c == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, ag, bE, B, ah, P, ai, Q, aj, bF, bG, R, ak, S, al int32
	var C, bH, bI, bJ, bK, bL, am, T, U, an, bM, ao, ap, V, q, r int32
	var bN, bO, bP, bQ, aq, ar, d, as, D, bR, W, k, bS, at, X, au int32
	var Y, av, bT, s, f, g, bU, aw, bV, ax, bW, bX, c, ay, az, bY int32
	var bZ, t, aA, aB, b0, b1, e, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, x, aP, Z, aQ, aR, aS, u, E, aT, aU, aV, aW int32
	var b2, F, l, i, b3, aX, b4, b5, b6, b7, b8, aa, aY, ab, aZ, b9 int32
	var a0, ac, a1, ca, cb, ad, ae, v, a2, cc, cd, j, a3, a4, a5, a6 int32
	var ce, cf, a7, cg, ch, ci, cj, a8, ck, cl, y, a9, ba, cm, bb, bc int32
	var h, w, bd, G, be, bf, bg, bh, bi, bj, H, bk, bl, I, bm, bn int32
	var J, bo, bp, bq, br, bs, af, bt, n, o, bu, bv, p, K, bw, bx int32
	var z, L, cn, co, cp, N, by, bz, O, bA, bB, bC, A int32
	var cq int64
	_, _, _ = bJ, cj, cp
	bD = m.G0
	b = bD - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	if l3 == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto y
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto z
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 21920
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, C+104287, b+16)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bC = m.G1
	Fn4053(m, bC+31385, 251, bC+1180)
	a = m.M
	A = 0
g:
	m.G0 = b + 112
	return A
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21920
	cn = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, L+104287, b+48)
	a = m.M
	goto e
N:
	z = q + 2
	goto a
O:
	z = q + 3
	goto a
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)+92))
	W = bR
P:
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	if k == 0 {
		goto Q
	}
	bS = m.G5
	if k != bS {
		goto R
	}
Q:
	at = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if at != 0 {
		W = at
		goto P
	}
	X = 0
	s = X
	f = X
	g = X
S:
	bU = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[55])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ax == 0 {
		goto T
	}
	bW = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	c = bW
U:
	if c == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bZ, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if t == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e = m.Env.PyObject_VectorcallMethod(m, b1, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto E
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if e == aI {
		goto A
	}
	if f == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= x {
		n = e
		o = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	if x == 1073741823 {
		n = e
		o = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		n = e
		o = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = e
	o = d
i:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		p = n
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		p = n
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		A = p
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		A = p
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		A = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = p
	goto g
F:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 88 + l2<<2
	an = am
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if bM == 0 {
		z = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto Z
	}
	V = ao
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 88 + V<<2
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if bN == 0 {
		z = q
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bO != 0 {
		goto ab
	}
	z = q + 1
	goto a
K:
	bK = m.G1
	bL = Fn4093(m, l3, ah, b+72, b+88, l2, B, bK+31413)
	a = m.M
	if bL < 0 {
		goto e
	}
	goto F
y:
	if l2 != 2 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	goto h
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bF = m.G1
	bG = Fn4093(m, l3, ah, b+72, b+88, l2, B, bF+31413)
	a = m.M
	if bG < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	goto z
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bP == 0 {
		goto N
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bQ == 0 {
		goto O
	}
	aq = q + 4
	if aq != 2 {
		q = aq
		r = r + 16
		goto aa
	}
	goto h
R:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ah:
	bT = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	s = k
	f = Y
	g = bT
	goto S
T:
	bX = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	c = bX
	goto U
b:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == u {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(D)+88))
	b2 = m.G34
	F = 253
	if aW == aV {
		h = u
		w = F
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	if l == i {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if aX&67108864 == 0 {
		goto ai
	}
	b4 = Fn4094(m, l, i)
	a = m.M
	ad = b4
G:
	if ad == 0 {
		h = u
		w = F
		goto c
	}
q:
	ae = m.G1
	Fn4053(m, ae+31385, 253, ae+1180)
	a = m.M
	Fn4096(m, D, b+108, b+104, b+100)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	j = m.Env.PyObject_VectorcallMethod(m, cd, b+72, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	a5 = 255
	if j == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = m.G27
	if a6 == ce {
		goto I
	}
	cf = m.G5
	if j == cf {
		goto I
	}
	a7 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, a7+21685, b)
	a = m.M
	h = j
	w = a5
c:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = s
	if G == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bs = m.G1
	Fn4053(m, bs+31385, w, bs+1180)
	a = m.M
	af = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == af {
		p = af
		goto o
	}
	n = af
	o = bt
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto b
	}
	Z = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		aR = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ
ak:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < b6 {
		goto j
	}
	if -1 < aX {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if b7&1073741824 == 0 {
		goto j
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if b8&64 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aa == 0 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aY < 1 {
		h = u
		w = F
		goto c
	}
	ab = aa + 16
	aZ = aY
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b9 == i {
		goto q
	}
	a0 = aZ + -1
	if a0 == 0 {
		h = u
		w = F
		goto c
	}
	ab = ab + 4
	aZ = a0
	goto am
j:
	cb = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	ad = cb
	goto G
al:
	ac = l
an:
	if ac == 0 {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a1 != i {
		ac = a1
		goto an
	}
	goto q
ao:
	ca = m.G18
	ad = base.B2i32(i == ca)
	goto G
d:
	h = 0
	w = a5
	goto c
I:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ck = m.G34
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	y = Fn4046(m, cl, b+76, -2147483647, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if y == 0 {
		goto d
	}
	cm = m.G5
	Fn4097(m, y, cm)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
}
func Fn4614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b3, b, b4, ad, ae, ao, b5, ap, b6, v, X, b7, b8, b9, Y int32
	var aq, af, ar, ca, ag, cb, I, as, Z, cc, cd, ce, at, au, av, cf int32
	var cg, ch, aw, e, ci, ax, cj, ay, ck, cl, f, aa, az, cm, cn, ah int32
	var ai, aA, aB, aC, aD, A, J, aE, aF, aG, c, aH, aI, aJ, aK, co int32
	var aL, cp, aM, cq, cr, h, aj, cs, aN, ct, aO, cu, cv, w, aP, aQ int32
	var aR, d, aS, aT, aU, aV, cw, aW, cx, aX, cy, cz, i, aY, cA, aZ int32
	var cB, a0, cC, cD, x, a1, a2, j, a3, a4, a5, a6, cE, a7, cF, a8 int32
	var cG, cH, k, cI, a9, cJ, ba, cK, cL, y, bb, B, bc, bd, be, bf int32
	var cM, bg, cN, bh, cO, cP, z, ab, bi, bj, bk, bl, bm, cQ, ak, cR int32
	var K, bn, bo, cS, cT, cU, bp, bq, br, bs, g, cV, cW, al, am, bt int32
	var bu, bv, bw, L, C, bx, by, bz, bA, bB, bC, bD, bE, bF, N, O int32
	var P, Q, bG, bH, D, E, F, G, H, bI, bJ, bK, bL, bM, bN, bO int32
	var l, n, o, p, R, bP, bQ, q, r, s, t, bR, S, T, U, V int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, u, ac, b0, b1, b2, W int32
	var cX int64
	_, _ = b9, ce
	an = 0
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b4 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 62142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 104833
	cc = m.G12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, Z+104287, b)
	a = m.M
b:
	b2 = m.G1
	Fn4346(m, b2+62135, 1439, b2+2225)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		W = u
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		W = u
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		W = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	W = u
	goto e
s:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if V == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	if T == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if S == 0 {
		u = U
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		u = U
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		u = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = U
	goto c
a:
	bR = m.G1
	Fn4346(m, bR+62135, s, bR+2225)
	a = m.M
	S = q
	T = r
	U = 0
	V = t
	goto s
d:
	R = 0
	if l == R {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		q = R
		r = n
		s = o
		t = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = R
	r = n
	s = o
	t = p
	goto a
u:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	l = bL
	n = bM
	o = bN
	p = bO
	goto d
f:
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		l = E
		n = F
		o = G
		p = H
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		l = E
		n = F
		o = G
		p = H
		goto d
	}
	bK = D
	bL = E
	bM = F
	bN = G
	bO = H
	goto u
i:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		l = O
		n = P
		o = Q
		p = d
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		l = O
		n = P
		o = Q
		p = d
		goto d
	}
	bK = N
	bL = O
	bM = P
	bN = Q
	bO = d
	goto u
v:
	N = B
	O = bF
	P = j
	Q = 1448
	goto i
j:
	q = ab
	r = j
	s = 1449
	t = d
	goto a
k:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G21
	if cV == cW {
		goto N
	}
	L = g
	C = 0
	bx = b + 64 | 4
	by = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bz = 0
	bA = Fn4371(m, L, bx, by, bz)
	a = m.M
	if C == bz {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto w
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if bA == 0 {
		goto j
	}
	S = ab
	T = j
	U = bA
	V = d
	goto s
x:
	u = 0
	goto c
m:
	bs = m.G1
	Fn4346(m, bs+62135, 1445, bs+2225)
	a = m.M
	goto x
n:
	ci = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto P
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	f = ck
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto R
	}
	if 1073741823 < aa {
		goto y
	}
	az = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = m.G21
	if cm == cn {
		goto S
	}
	A = 0
	J = f
	aE = b + 68
	aF = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aG = 0
	c = Fn4371(m, J, aE, aF, aG)
	a = m.M
	if A == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if c == 0 {
		goto m
	}
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[64])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto U
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cq
V:
	if h != 0 {
		goto W
	}
	aj = 0
	q = aj
	r = aj
	s = 1446
	t = aj
	goto a
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto Y
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, av, cg)
	a = m.M
	if ch == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aw = Fn4370(m, ag)
	a = m.M
	if aw == 0 {
		goto m
	}
	e = aw
	goto n
Z:
	if v == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	ar = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	ag = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ag, cb)
	a = m.M
	if I == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		e = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	e = I
	goto n
q:
	if l2 != 1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	af = Y
	goto p
r:
	b5 = m.G1
	ap = 0
	b6 = Fn4490(m, l3, l1+l2<<2, b+64, b+60, l2, ad, b5+62142, ap)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b6 < ap {
		goto Z
	}
	if l2 != 0 {
		af = v
		goto p
	}
	if v != 0 {
		af = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 62142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 104833
	b7 = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, X+104287, b+32)
	a = m.M
	goto b
L:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto r
P:
	cl = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	f = cl
	goto Q
R:
	if 1073741823 < aa {
		goto A
	}
	bq = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = m.G1
	Fn4346(m, br+62135, 1445, br+2225)
	a = m.M
	goto x
S:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + 1
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	A = ai
	J = ah
	aE = b + 64
	aF = 2
	goto T
U:
	cr = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cr
	goto V
W:
	cs = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aO == 0 {
		goto ae
	}
	cu = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	w = cu
af:
	aP = 1446
	aQ = 0
	if w != 0 {
		goto ag
	}
	aR = 0
	D = h
	E = aR
	F = aQ
	G = aP
	H = aR
	goto f
ae:
	cv = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	w = cv
	goto af
ag:
	d = Fn4615(m, h, w)
	a = m.M
	if d == 0 {
		D = h
		E = w
		F = aQ
		G = aP
		H = 0
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[66])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aX == 0 {
		goto ah
	}
	cy = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	i = cy
ai:
	if i != 0 {
		goto aj
	}
	aY = 0
	q = aY
	r = aY
	s = 1447
	t = d
	goto a
ah:
	cz = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	i = cz
	goto ai
aj:
	cA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[65])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a0 == 0 {
		goto ak
	}
	cC = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	x = cC
al:
	a1 = 1447
	if x != 0 {
		goto am
	}
	a2 = 0
	N = i
	O = a2
	P = a2
	Q = a1
	goto i
ak:
	cD = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	x = cD
	goto al
am:
	j = Fn4615(m, i, x)
	a = m.M
	if j == 0 {
		N = i
		O = x
		P = 0
		Q = a1
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	cE = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[66])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a8 == 0 {
		goto an
	}
	cG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	k = cG
ao:
	if k != 0 {
		goto ap
	}
	q = 0
	r = j
	s = 1448
	t = d
	goto a
an:
	cH = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	k = cH
	goto ao
ap:
	cI = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if ba == 0 {
		goto aq
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	y = cK
ar:
	bb = 1448
	if y != 0 {
		goto as
	}
	D = k
	E = 0
	F = j
	G = bb
	H = d
	goto f
aq:
	cL = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	y = cL
	goto ar
as:
	B = Fn4616(m, k, y)
	a = m.M
	if B == 0 {
		D = k
		E = y
		F = j
		G = bb
		H = d
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[65])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto at
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	z = cO
au:
	if z != 0 {
		goto av
	}
	bF = 0
	goto v
at:
	cP = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	z = cP
	goto au
av:
	ab = Fn4615(m, B, z)
	a = m.M
	if ab == 0 {
		bF = z
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	bm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[68])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if K == 0 {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		g = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	g = K
	goto k
aw:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto ax
	}
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bo, cT)
	a = m.M
	if cU == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bp = Fn4370(m, ak)
	a = m.M
	if bp != 0 {
		g = bp
		goto k
	}
	goto j
N:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
az:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	L = al
	C = am
	bx = b + 64
	by = 4
	goto O
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, U, bV, V, W, ap, X, aq, Y, ar, Z, as, bW, bX, at int32
	var bY, E, au, F, av, bZ, aw, b0, ax, G, b1, aa, b2, ab, H, ay int32
	var az, I, aA, ac, ad, ae, aB, af, aC, b3, J, aD, ag, b4, aE, b5 int32
	var aF, j, b6, aG, aH, b7, b8, b9, k, l, c, aI, ca, aJ, cb, ah int32
	var cc, n, aK, aL, cd, ce, cf, aM, d, aN, cg, ai, ch, o, aO, aP int32
	var ci, cj, ck, aQ, e, cl, aR, cm, aS, cn, co, f, aj, aT, aU, aV int32
	var ak, cp, cq, p, aW, aX, cr, cs, al, am, aY, aZ, a0, a1, q, a2 int32
	var g, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ct, an int32
	var cu, r, bf, bg, cv, cw, cx, bh, i, cy, cz, bi, bj, bk, bl, bm int32
	var bn, bo, bp, ao, s, t, u, v, w, x, y, z, A, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, B, bA, C, K, bB, bC, L, bD, bE int32
	var N, bF, bG, O, bH, bI, bJ, P, cA, cB, cC, Q, bK, bL, R, bM int32
	var bN, S, bO, bP, T, bQ, bR, bS, D int32
	var bT, cD, cE int64
	_, _, _ = b6, b9, cC
	bU = m.G0
	b = bU - 112
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	U = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	cD = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	if l3 == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59959
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aG = j + 5130
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto S
	}
	aH = 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	b7 = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, j+104287, b)
	a = m.M
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bS = m.G1
	Fn4766(m, bS+59945, 423, bS+922)
	a = m.M
	D = 0
c:
	m.G0 = b + 112
	return D
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 59959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 21920
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, P+104287, b+32)
	a = m.M
	goto f
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
U:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[73])))
	ah = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[74])))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ah, cc)
	a = m.M
	if n == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		d = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	d = n
w:
	aN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	ai = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if o == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		e = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
	e = o
x:
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[76])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto X
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	f = cn
Y:
	aj = 425
	if f != 0 {
		goto Z
	}
	s = e
	t = d
	u = 0
	v = aj
d:
	w = s
	x = 0
	y = t
	z = u
	A = v
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if z == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		B = A
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		B = A
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		B = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	B = A
e:
	bA = m.G1
	Fn4766(m, bA+59945, B, bA+922)
	a = m.M
	C = 0
ab:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		D = C
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		D = C
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		D = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = C
	goto c
q:
	ab = 0
	switch l2 + -2 {
	case 0:
		ac = ab
		ad = ab
		goto z
	case 1:
		az = ab
		goto A
	case 2:
		goto ac
	default:
		goto P
	}
r:
	bW = m.G1
	bX = Fn4845(m, l3, l1+l2<<2, b+80, b+64, l2, V, bW+59959)
	a = m.M
	if bX < 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto ad
	}
	bY = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[72])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
ad:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av != 0 {
		G = av
		goto af
	}
	bZ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aw {
		goto ag
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	G = ax
af:
	if 1 < uint32(l2) {
		k = F
		l = G
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if b1 == 0 {
		bJ = l2
		goto v
	}
	aa = l2 + 1
	if aa == 2 {
		k = F
		l = G
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if b2 == 0 {
		bJ = aa
		goto v
	}
	k = F
	l = G
	goto a
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	goto r
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	goto s
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	goto t
O:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto u
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if ac != 0 {
		ag = ac
		goto an
	}
	b3 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	ag = J
an:
	if ad != 0 {
		k = ag
		l = ad
		goto a
	}
	b4 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aE {
		goto ap
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aE + 1
ap:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	k = ag
	l = aF
	goto a
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ac = I
	ad = az
	goto z
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	az = H
	goto A
Q:
	aG = j + 5883
	goto R
S:
	aH = 2
	goto T
B:
	ao = 0
	s = ao
	t = ao
	u = ao
	v = 425
	goto d
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto as
	}
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aL, ce)
	a = m.M
	if cf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aM = Fn4790(m, ah)
	a = m.M
	if aM == 0 {
		goto B
	}
	d = aM
	goto w
C:
	bp = 0
	s = bp
	t = d
	u = bp
	v = 425
	goto d
W:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto at
	}
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aP, cj)
	a = m.M
	if ck == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aQ = Fn4790(m, ai)
	a = m.M
	if aQ == 0 {
		goto C
	}
	e = aQ
	goto x
X:
	co = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	f = co
	goto Y
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
au:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483647), ak)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if p == 0 {
		w = 0
		x = f
		y = d
		z = ak
		A = aj
		goto aa
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G21
	if cr == cs {
		goto av
	}
	q = d
	a2 = b + 84
	g = 0
	a3 = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = Fn4772(m, q, a2, a3)
	a = m.M
	if g == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	bc = 0
	if h != 0 {
		goto ax
	}
	bd = 0
	s = bd
	t = bc
	u = bd
	v = aj
	goto d
av:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aY + 1
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aZ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	q = al
	a2 = b + 80
	g = am
	a3 = 3
	goto aw
ax:
	be = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[73])))
	an = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ct, an, cu)
	a = m.M
	if r == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		i = r
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
	i = r
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bi = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483642), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if bi != 0 {
		C = bi
		goto ab
	}
	B = 424
	goto e
N:
	s = 0
	t = bc
	u = h
	v = 426
	goto d
aA:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aB
	}
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, bg, cw)
	a = m.M
	if cx == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bh = Fn4790(m, an)
	a = m.M
	if bh == 0 {
		goto N
	}
	i = bh
	goto J
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bK, b, I, J, K, ai, L, aj, N, ak, O, al, P, am, bL int32
	var bM, bN, bO, Q, an, bP, bQ, ao, bR, bS, bT, R, bU, S, bV, T int32
	var U, ap, aq, V, ar, as, at, W, au, X, av, Y, aw, bW, Z, ax int32
	var bX, ay, bY, bZ, q, b0, az, aA, b1, b2, b3, b4, b5, b6, d, aa int32
	var b7, c, aB, aC, aD, b8, ab, b9, r, aE, aF, ca, cb, cc, aG, e int32
	var cd, aH, ce, aI, cf, cg, n, ac, aJ, aK, aL, aM, aN, ch, ad, ci int32
	var s, aO, aP, cj, ck, cl, aQ, f, cm, aR, cn, aS, co, cp, t, aT int32
	var aU, aV, aW, cq, cr, ae, aX, aY, o, p, af, cs, ct, cu, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, g, h, i, j, k, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, u, bl, w, bm, bn, l, x int32
	var bo, bp, y, bq, br, z, bs, bt, A, bu, bv, B, bw, bx, ag, C int32
	var cv, cw, cx, D, by, bz, E, bA, bB, F, bC, bD, G, bE, bF, H int32
	var bG, bH, bI, v int32
	var bJ, cy, cz, cA int64
	_, _, _ = b0, b3, cx
	ah = 0
	bK = m.G0
	b = bK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	I = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == ah {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 21164
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	b0 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto O
	}
	az = q + 5130
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 3 {
		goto Q
	}
	aA = 5
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, q+104287, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bI = m.G1
	Fn4766(m, bI+21157, 567, bI+922)
	a = m.M
	v = 0
c:
	m.G0 = b + 128
	return v
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 21164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21920
	cv = m.G12
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, C+104287, b+32)
	a = m.M
	goto f
a:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[83])))
	c = Fn4761(m, b7, aa, aa)
	a = m.M
	if c != 0 {
		goto S
	}
	aB = m.G1
	Fn4766(m, aB+21157, 572, aB+922)
	a = m.M
	l = aa
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		v = l
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		v = l
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = l
	goto c
t:
	T = 1
	switch l2 + -3 {
	case 0:
		as = T
		at = T
		goto z
	case 1:
		aq = T
		goto A
	case 2:
		goto T
	default:
		goto N
	}
u:
	bL = m.G1
	bM = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, J, bL+21164)
	a = m.M
	if bM < 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto U
	}
	bO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[72])))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
U:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bP != 0 {
		goto W
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto X
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
X:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
W:
	if 2 < uint32(l2) {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT != 0 {
		goto Y
	}
	ag = l2
	goto k
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto x
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto y
Y:
	R = l2 + 1
	if R == 3 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bU == 0 {
		ag = R
		goto k
	}
	S = l2 + 2
	if S == 3 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bV == 0 {
		ag = S
		goto k
	}
	goto a
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if at == 0 {
		goto ah
	}
	bW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[72])))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
ah:
	if as == 0 {
		goto a
	}
	bX = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ay {
		goto aj
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ay + 1
aj:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	goto a
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	as = aq
	at = 0
	goto z
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aq = 0
	goto A
O:
	az = q + 5883
	goto P
Q:
	aA = 3
	goto R
S:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
am:
	aD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73])))
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[84])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ab, b9)
	a = m.M
	if r == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		e = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	e = r
B:
	cd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aI == 0 {
		goto ao
	}
	cf = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	n = cf
ap:
	ac = 574
	aJ = 0
	if n != 0 {
		goto aq
	}
	aK = 0
	g = e
	h = aK
	i = aK
	j = ac
	k = aJ
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if g == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		u = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		u = j
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		u = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = j
e:
	bl = m.G1
	Fn4766(m, bl+21157, u, bl+922)
	a = m.M
	w = 0
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		l = w
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		l = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = w
	goto l
D:
	ba = 0
	g = a7
	h = ba
	i = a8
	j = a9
	k = ba
	goto d
E:
	a6 = 0
	a7 = a6
	a8 = a6
	a9 = 574
	goto D
an:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto as
	}
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aF, cb)
	a = m.M
	if cc == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aG = Fn4790(m, ab)
	a = m.M
	if aG == 0 {
		goto E
	}
	e = aG
	goto B
ao:
	cg = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	n = cg
	goto ap
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ad, ci)
	a = m.M
	if s == 0 {
		goto at
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
G:
	cm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[86])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aS == 0 {
		goto au
	}
	co = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	t = co
av:
	if t == 0 {
		a4 = f
		a5 = aJ
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	aW = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483645), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if ae != 0 {
		goto ay
	}
	a4 = 0
	a5 = t
aw:
	g = a4
	h = 0
	i = n
	j = 575
	k = a5
	goto d
J:
	a7 = 0
	a8 = n
	a9 = 575
	goto D
at:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto az
	}
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aP, ck)
	a = m.M
	if cl == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aQ = Fn4790(m, ad)
	a = m.M
	if aQ == 0 {
		goto J
	}
	f = aQ
	goto G
au:
	cp = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	t = cp
	goto av
ay:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o == 0 {
		g = ae
		h = 0
		i = n
		j = ac
		k = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	p = m.Env.PyList_New(m, int32(1))
	a = m.M
	if p == 0 {
		af = 0
		g = af
		h = o
		i = af
		j = ac
		k = af
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(cs))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aZ = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if aZ != 0 {
		w = aZ
		goto ar
	}
	u = 574
	goto e
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, n, bY, O, P, al, Q, am, R, an, S, ao, T, ap, U int32
	var aq, bZ, b0, ar, b1, as, b2, at, V, au, b3, o, av, W, aw, b4 int32
	var ax, b5, ay, X, az, b6, aA, b7, aB, Y, aC, b8, aD, b9, aE, Z int32
	var ca, p, cb, cc, cd, q, aF, aG, d, r, aH, aI, s, aJ, aK, aL int32
	var t, aM, aN, aO, aP, u, aQ, aR, aS, aT, aU, v, aV, aa, ab, ac int32
	var ad, ae, af, aW, ce, aX, cf, aY, ag, cg, w, aZ, ah, ch, a0, ci int32
	var a1, ai, cj, a2, ck, a3, aj, cl, a4, cm, a5, x, j, g, k, y int32
	var cn, a6, c, co, a7, cp, h, cq, a8, a9, ba, cr, cs, ct, z, bb int32
	var bc, A, bd, be, B, bf, bg, C, bh, bi, D, bj, bk, bl, cu, bm int32
	var bn, cv, cw, bo, cx, bp, cy, cz, bq, cA, br, cB, bs, cC, cD, bt int32
	var bu, cE, cF, e, bv, bw, E, cG, bx, cH, by, cI, cJ, bz, F, bA int32
	var bB, cK, cL, G, bC, bD, bE, bF, bG, bH, bI, bJ, f, bK, i, H int32
	var bL, bM, I, bN, bO, J, bP, bQ, K, bR, bS, L, bT, bU, N, bV int32
	var bW, l int32
	var ak, cM, cN, cO int64
	_, _, _ = cd, cq, ct
	bX = m.G0
	b = bX - 128
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	n = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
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
		goto v
	case 6:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 80351
	cq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	a8 = h + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	if l2 < 1 {
		goto L
	}
	a9 = 6
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	if l2 < 1 {
		goto N
	}
	ba = h + 21920
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	cr = m.G12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, h+104287, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bl = m.G1
	Fn8105(m, bl+78545, 34, bl+1715)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
w:
	bn = 0
	if bn <= bm {
		goto P
	}
	f = 42
a:
	bK = m.G1
	Fn8105(m, bK+78545, f, bK+1715)
	a = m.M
	i = bn
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		l = i
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		l = i
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = i
	goto c
Q:
	cu = m.Env.PyObject_SetAttr(m, c, a6, j)
	a = m.M
	bm = cu
	goto w
d:
	cn = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[94])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a7 == 0 {
		goto Q
	}
	cp = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, j)
	a = m.M
	bm = cp
	goto w
p:
	d = 0
	switch l2 + -1 {
	case 0:
		aa = d
		ab = d
		ac = d
		ad = d
		ae = d
		goto y
	case 1:
		aR = d
		aS = d
		aT = d
		aU = d
		goto z
	case 2:
		aN = d
		aO = d
		aP = d
		goto A
	case 3:
		aK = d
		aL = d
		goto B
	case 4:
		aI = d
		goto C
	case 5:
		goto R
	default:
		goto I
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	bZ = m.G1
	b0 = Fn8316(m, l3, l1+l2<<2, b+64, b+96, l2, O, bZ+80351)
	a = m.M
	if b0 < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		V = ar
		goto S
	}
	b1 = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto T
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
T:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	V = at
S:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au != 0 {
		W = au
		goto U
	}
	b3 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[93])))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	W = o
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		X = aw
		goto W
	}
	b4 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ax {
		goto X
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax + 1
X:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	X = ay
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az != 0 {
		Y = az
		goto Y
	}
	b6 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aA {
		goto Z
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aA + 1
Z:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	Y = aB
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC != 0 {
		Z = aC
		goto aa
	}
	b8 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aD {
		goto ab
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aD + 1
ab:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	Z = aE
aa:
	if l2 != 0 {
		x = V
		j = W
		g = Y
		k = Z
		y = X
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ca != 0 {
		x = V
		j = W
		g = Y
		k = Z
		y = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	cb = m.G12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, p+104287, b+32)
	a = m.M
	goto e
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto q
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto u
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto v
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aW + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if aa != 0 {
		ag = aa
		goto aj
	}
	ce = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aX {
		goto ak
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aX + 1
ak:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	ag = aY
aj:
	if ab != 0 {
		ah = ab
		goto al
	}
	cg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ah = w
al:
	if ae != 0 {
		ai = ae
		goto an
	}
	ch = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a0 {
		goto ao
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = a0 + 1
ao:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	ai = a1
an:
	if ac != 0 {
		aj = ac
		goto ap
	}
	cj = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < a2 {
		goto aq
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	aj = a3
ap:
	if ad != 0 {
		x = ag
		j = ah
		g = aj
		k = ad
		y = ai
		goto d
	}
	cl = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < a4 {
		goto ar
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = a4 + 1
ar:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	x = ag
	j = ah
	g = aj
	k = a5
	y = ai
	goto d
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	aa = v
	ab = aU
	ac = aS
	ad = aR
	ae = aT
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	aR = aN
	aS = aO
	aT = aP
	aU = u
	goto z
B:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	aN = aK
	aO = aL
	aP = t
	goto A
C:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aK = aI
	aL = s
	goto B
R:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	aI = r
	goto C
J:
	a8 = h + 5883
	goto K
L:
	a9 = 1
	goto M
N:
	ba = h + 104833
	goto O
P:
	cv = m.G5
	if g == cv {
		goto ax
	}
	cw = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[98])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if bp == 0 {
		goto ay
	}
	cy = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, g)
	a = m.M
	bq = cy
az:
	if !(0 <= bq) {
		f = 44
		goto a
	}
ax:
	cA = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[95])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if bs == 0 {
		goto aA
	}
	cC = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, k)
	a = m.M
	bt = cC
aB:
	if 0 <= bt {
		goto aC
	}
	f = 45
	goto a
ay:
	cz = m.Env.PyObject_SetAttr(m, c, bo, g)
	a = m.M
	bq = cz
	goto az
aA:
	cD = m.Env.PyObject_SetAttr(m, c, br, k)
	a = m.M
	bt = cD
	goto aB
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	E = 46
	if e == 0 {
		f = E
		goto a
	}
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[97])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if by == 0 {
		goto aE
	}
	cI = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, e)
	a = m.M
	bz = cI
aF:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz < 0 {
		goto aG
	}
	if 1073741823 < F {
		goto E
	}
	bA = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if G != 0 {
		goto aI
	}
	f = 47
	goto a
aE:
	cJ = m.Env.PyObject_SetAttr(m, c, bx, e)
	a = m.M
	bz = cJ
	goto aF
aG:
	if 1073741823 < F {
		f = E
		goto a
	}
	bJ = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		f = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = E
	goto a
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		i = bG
		goto x
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	i = bI
	goto x
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cx, g, d, cy, cz, aI, cA, cB, cC, p, aJ, cD, cE, cF, Z, cG int32
	var cH, aK, aL, aa, cI, aM, ab, ac, aN, aO, aP, aQ, cJ, aq, k, q int32
	var cK, aR, cL, ar, aS, as, aT, at, aU, au, F, aV, av, aW, aX, cM int32
	var cN, cO, aw, G, aY, aZ, a0, a1, a2, b, i, a3, a4, a5, cP, cQ int32
	var a6, a7, ad, a8, cR, a9, ax, ba, bb, L, cS, cT, cU, cV, ay, bc int32
	var bd, be, cW, cX, cY, ae, bf, az, bg, bh, aA, bi, N, O, bj, bk int32
	var aB, h, bl, bm, cZ, aC, r, P, bn, c0, c1, bo, bp, bq, br, bs int32
	var Q, R, af, bt, bu, ag, bv, bw, H, c2, c3, bx, by, aD, s, S int32
	var bz, bA, bB, l, bC, c4, c5, bD, aE, c6, bE, bF, c7, c8, c9, da int32
	var db, dc, dd, de, bG, bH, df, e, t, dg, dh, bI, bJ, bK, di, aF int32
	var ah, bL, n, bM, bN, bO, u, dj, bP, bQ, dk, dl, dm, c, bR, bS int32
	var bT, dn, do, f, dp, dq, dr, bU, ds, bV, bW, bX, dt, bY, bZ, du int32
	var dv, b0, dw, b1, b2, dx, dy, dz, dA, j, aG, b3, b4, b5, b6, ai int32
	var b7, b8, b9, ca, cb, cc, cd, dB, ce, cf, dC, dD, dE, v, w, x int32
	var y, z, cg, ch, I, J, K, ci, T, U, V, W, X, Y, aj, ak int32
	var al, am, an, ao, cj, ck, A, B, C, D, E, cl, cm, cn, co, cp int32
	var cq, cr, cs, o, dF, ct, cu, ap, aH int32
	var dG, dH, cv, cw int64
	var dI float64
	_, _, _, _, _ = cF, cV, cY, dm, dE
	cx = m.G0
	g = cx - 80
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cy {
	case 0:
		goto T
	case 1:
		goto U
	default:
		aH = 0
	}
t:
	m.G0 = g + 80
	return aH
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8118(m, l0)
	a = m.M
	aH = ap
	goto t
a:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dF != 0 {
		goto V
	}
	ap = 0
	goto f
g:
	if A == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if E == 0 {
		o = C
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		o = C
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		o = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = C
	goto a
u:
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		A = aj
		B = ak
		C = al
		D = an
		E = ao
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ck
	if ck != 0 {
		A = aj
		B = ak
		C = al
		D = an
		E = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	A = aj
	B = ak
	C = al
	D = an
	E = ao
	goto g
h:
	if W == 0 {
		A = T
		B = U
		C = V
		D = X
		E = Y
		goto g
	}
	aj = T
	ak = U
	al = V
	am = W
	an = X
	ao = Y
	goto u
d:
	ci = 0
	T = I
	U = ci
	V = J
	W = i
	X = ci
	Y = K
	goto h
v:
	I = cg
	J = ch
	K = 0
	goto d
c:
	T = 0
	U = v
	V = w
	W = x
	X = y
	Y = z
	goto h
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G31
	if a5 == cP {
		goto W
	}
	cQ = m.G32
	if a5 != cQ {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 != 2 {
		L = a6
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a8 {
		a9 = a7
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8 + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = cR
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ba <= 1073741823 {
		bh = ad
		aA = ax
		bi = ba
		goto y
	}
	N = ad
	O = ax
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		Q = N
		R = O
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk == 0 {
		bq = b
		br = N
		bs = O
		goto A
	}
	Q = N
	R = O
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	if af == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	if ag == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c3 = m.G27
	if c2 != c3 {
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		s = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	s = H
B:
	S = 639
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bz == -1 {
		cg = s
		ch = S
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c4 = m.G28
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[100])))
	if bC != c4 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aE&1 == 0 {
		goto ab
	}
	c6 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = c6
e:
	t = 0
	if e == t {
		goto D
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dh = m.G27
	if dg != dh {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI <= 1073741823 {
		goto ad
	}
	n = e
p:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bM == -1 {
		b9 = n
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	u = m.Env.PyLong_FromSsize_t(m, bM+bz)
	a = m.M
	if u == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if bP != 0 {
		goto ae
	}
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bQ + 41352
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bQ+57119, g+16)
	a = m.M
	v = 0
	w = S
	x = i
	y = u
	z = t
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		ap = a0
		goto f
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	ap = a2
	goto f
H:
	aW = m.T0[av].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aW != 0 {
		b = aW
		i = F
		a3 = aV
		a4 = av
		goto w
	}
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		G = F
		goto j
	}
	cM = m.G23
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = Fn8142(m, aX, cN)
	a = m.M
	if cO != 0 {
		goto af
	}
	aw = 0
	v = aw
	w = 641
	x = F
	y = aw
	z = aw
	goto c
q:
	cK = m.G32
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aq != cK {
		goto ag
	}
	if aR <= q {
		G = k
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cL+q<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aS < 1073741824 {
		at = ar
		aU = aS
		goto I
	}
	au = ar
J:
	b = au
	i = k
	a3 = q + 1
	a4 = 0
	goto w
U:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	if l2 != 0 {
		goto ah
	}
	aO = 0
	v = aO
	w = 640
	x = ac
	y = aO
	z = aN
	goto c
T:
	cz = m.G5
	if l2 == cz {
		goto ai
	}
	aI = 640
	if l2 == 0 {
		o = aI
		goto a
	}
	cA = m.G1
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+27013)
	a = m.M
	o = aI
	goto a
ai:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		aJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 97487
		cD = m.G38
		cE = *(*int32)(unsafe.Add(a, uint32(cD)))
		cF = m.Env.PyErr_Format(m, cE, aJ+7505, g)
		a = m.M
		o = 641
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cG = m.G32
	if Z == cG {
		goto aj
	}
	cH = m.G31
	if Z != cH {
		goto ak
	}
aj:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		aq = Z
		k = p
		q = aK
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	aq = Z
	k = p
	q = aK
	goto q
ak:
	aa = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aa == 0 {
		o = 641
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	if aM != 0 {
		F = aa
		aV = -1
		av = aM
		goto H
	}
	ab = 0
	aj = ab
	ak = ab
	al = 641
	am = aa
	an = ab
	ao = ab
	goto u
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aQ != 0 {
		F = ac
		aV = aP
		av = aQ
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aq = cJ
	k = ac
	q = aP
	goto q
I:
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
	au = at
	goto J
ag:
	if aR <= q {
		G = k
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k+q<<2+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		au = as
		goto J
	}
	at = as
	aU = aT
	goto I
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	G = F
	goto j
K:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dB = Fn8323(m)
	a = m.M
	if dB != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cb
	ce = m.G1
	if r != 0 {
		goto am
	}
	cf = 21920
an:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ce + cf
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ce+45284, g+64)
	a = m.M
al:
	v = r
	w = aB
	x = i
	y = 0
	z = 0
	goto c
A:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	Q = br
	R = bs
	goto i
X:
	aB = 641
	h = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if h == 0 {
		cg = b
		ch = aB
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	r = m.T0[aC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if r != 0 {
		goto ao
	}
	cb = 0
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bi + 1
	N = bh
	O = aA
	goto z
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf + 1
aq:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bg {
		N = ae
		O = az
		goto z
	}
	bh = ae
	aA = az
	bi = bg
	goto y
x:
	if L < 3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 2
	cS = m.G1
	cT = m.G22
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+104371, g+32)
	a = m.M
	I = b
	J = 641
	K = 0
	goto d
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb == 2 {
		goto ap
	}
	L = bb
	goto x
ar:
	ay = 0
	bc = 641
	if L < ay {
		I = b
		J = bc
		K = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	bd = m.G1
	if L == 1 {
		goto as
	}
	be = 21920
at:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = bd + be
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, bd+45284, g+48)
	a = m.M
	I = b
	J = bc
	K = ay
	goto d
as:
	be = 104833
	goto at
ao:
	P = m.T0[aC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		cb = 1
		goto K
	}
	bn = 0
	c0 = m.T0[aC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c1 = Fn8334(m, c0)
	a = m.M
	if c1 < bn {
		T = bn
		U = r
		V = aB
		W = i
		X = P
		Y = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		Q = r
		R = P
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		Q = r
		R = P
		goto i
	}
	bq = h
	br = r
	bs = P
	goto A
Z:
	by = m.Env.PyObject_Str(m, H)
	a = m.M
	if by != 0 {
		s = by
		goto B
	}
	aD = 0
	v = aD
	w = 639
	x = i
	y = aD
	z = aD
	goto c
au:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bE != 0 {
		goto av
	}
	bH = bG
aw:
	df = m.Env.PyLong_FromLong(m, bH+-1)
	a = m.M
	e = df
	goto e
aa:
	dc = m.G29
	if bC != dc {
		goto ax
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l)+8))
	dd = m.Env.PyFloat_FromDouble(m, base.F64_add(dI, float64(-1)))
	a = m.M
	e = dd
	goto e
ab:
	bE = aE & 2
	bF = int32(uint32(aE) >> 3)
	if bF == 1 {
		goto au
	}
	if bF != 2 {
		goto ay
	}
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	cv = dG<<30 | dH
	if bE != 0 {
		goto az
	}
	cw = cv
aA:
	c7 = m.Env.PyLong_FromLongLong(m, cw+-1)
	a = m.M
	e = c7
	goto e
ay:
	c8 = m.G28
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+48))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	db = m.T0[da].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	e = db
	goto e
az:
	cw = 0 - cv
	goto aA
ax:
	de = m.Env.PyNumber_Subtract(m, l, bD)
	a = m.M
	e = de
	goto e
av:
	bH = 0 - bG
	goto aw
D:
	ca = 0
	v = ca
	w = S
	x = i
	y = ca
	z = t
	goto c
N:
	if 1073741823 < aF {
		n = ah
		goto p
	}
	bL = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		n = ah
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = ah
	goto p
ac:
	bK = m.Env.PyObject_Str(m, e)
	a = m.M
	if bK == 0 {
		I = e
		J = S
		K = t
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = di
	ah = bK
	goto N
ad:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	aF = bJ
	ah = e
	goto N
E:
	v = 0
	w = S
	x = i
	y = b9
	z = t
	goto c
ae:
	c = Fn8434(m, u, bP)
	a = m.M
	if c == 0 {
		b9 = u
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bT = 640
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	do = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = Fn8395(m, dn, do)
	a = m.M
	if f == 0 {
		I = c
		J = bT
		K = t
		goto d
	}
	dp = m.G5
	if c == dp {
		goto aB
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = m.G28
	if dq != dr {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bU) {
		goto aC
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = ds * (1 - bU&3)
	if bV != 0 {
		goto aD
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		aG = f
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
	aG = f
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a3
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aH = aG
	goto t
b:
	if j != 0 {
		aG = j
		goto P
	}
	T = c
	U = 0
	V = bT
	W = i
	X = f
	Y = t
	goto h
aB:
	dz = m.G5
	dA = m.Env.PyNumber_Add(m, dz, f)
	a = m.M
	j = dA
	goto b
r:
	dy = Fn8330(m, c, f, 0)
	a = m.M
	j = dy
	goto b
S:
	dw = m.G28
	b1 = *(*int32)(unsafe.Add(a, uint32(dw)+48))
	if b1 == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == 0 {
		goto r
	}
	dx = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	j = dx
	goto b
aC:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dv&1 == 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
	j = c
	goto b
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bX) {
		goto S
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = dt * (1 - bX&3)
	if bY != 0 {
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
	j = c
	goto b
aE:
	du = m.Env.PyLong_FromSsize_t(m, bY+bV)
	a = m.M
	j = du
	goto b
am:
	cf = 104833
	goto an
V:
	ct = 0
	Fn8346(m, ct)
	a = m.M
	cu = m.G1
	Fn8105(m, cu+26603, o, cu+1715)
	a = m.M
	ap = ct
	goto f
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, N, bT, y, ag, O, ah, P, ai, Q, aj, R, ak, S, bU int32
	var bV, T, al, U, am, V, an, W, ao, z, bW, bX, bY, X, bZ, b0 int32
	var ap, aq, Y, ar, Z, b1, as, at, aa, i, j, b2, b3, b4, b5, au int32
	var av, aw, ax, b6, d, ab, k, ay, az, b7, b8, aA, c, aB, aC, aD int32
	var b9, ca, aE, aF, A, aG, cb, aH, ac, aI, aJ, n, cc, cd, ce, cf int32
	var aK, aL, cg, ch, ci, B, aM, ad, aN, aO, ae, aP, o, p, aQ, aR int32
	var e, aS, aT, cj, af, f, q, ck, cl, aU, aV, aW, aX, aY, g, l int32
	var aZ, cm, cn, C, a0, a1, a2, a3, a4, a5, a6, a7, a8, co, a9, ba int32
	var cp, cq, cr, bb, bc, r, s, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, t, u, v, bu, bv, bw, bx, by int32
	var bz, h, D, bA, bB, E, bC, bD, F, bE, bF, G, bG, bH, w, H int32
	var cs, ct, cu, I, bI, bJ, J, bK, bL, K, bM, bN, L, bO, bP, bQ int32
	var x int32
	var bR, cv, cw int64
	_, _, _, _, _ = bY, cf, ci, cr, cu
	bS = m.G0
	b = bS - 160
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	N = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	cv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	if l3 == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto s
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 11459
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 21920
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, z+104287, b+48)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bQ = m.G1
	Fn9364(m, bQ+11442, 212, bQ+2775)
	a = m.M
	x = 0
d:
	m.G0 = b + 160
	return x
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 11459
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 21920
	cs = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, H+104287, b+80)
	a = m.M
	goto b
O:
	w = j + 2
	goto a
P:
	w = j + 3
	goto a
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ab = 0
	k = m.Env.PySet_New(m, ab)
	a = m.M
	if k == ab {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b6
	az = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aA = 0
	c = m.Env.PyObject_VectorcallMethod(m, b8, b+128, int32(-2147483642), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c != 0 {
		goto S
	}
	bo = 214
	bp = 0
	bq = aA
T:
	br = m.G1
	Fn9364(m, br+11442, bo, br+2775)
	a = m.M
	bs = bp
	bt = bq
U:
	t = bs
	u = 0
	v = bt
V:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if t == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if v == 0 {
		h = u
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		h = u
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		x = h
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		x = h
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = h
	goto d
y:
	ap = 0
	aq = (ap - l2) & 3
	if aq == ap {
		aa = l2
		goto W
	}
	Y = b + 112 + l2<<2
	ar = aq
	Z = l2
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b1 == 0 {
		w = Z
		goto a
	}
	as = Z + 1
	at = ar + -1
	if at != 0 {
		Y = Y + 4
		ar = at
		Z = as
		goto X
	}
	aa = as
W:
	if uint32(l2+-1) < 3 {
		goto e
	}
	i = b + 112 + aa<<2
	j = aa
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b2 == 0 {
		w = j
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b3 != 0 {
		goto Z
	}
	w = j + 1
	goto a
L:
	X = 0
	bZ = m.G1
	b0 = Fn9426(m, l3, ag, b+128, X, b+112, l2, y, bZ+11459, X)
	a = m.M
	if b0 < X {
		goto b
	}
	goto y
s:
	if l2 != 4 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	goto e
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = 0
	bU = m.G1
	bV = Fn9426(m, l3, ag, b+128, S, b+112, l2, y, bU+11459, S)
	a = m.M
	if bV < S {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto u
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto v
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if b4 == 0 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if b5 == 0 {
		goto P
	}
	au = 4
	av = j + au
	if av != au {
		i = i + 16
		j = av
		goto Y
	}
	goto e
p:
	bn = 0
	bs = bn
	bt = bn
	goto U
g:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bm = m.G1
	Fn9364(m, bm+11442, 214, bm+2775)
	a = m.M
	goto p
A:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if r == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bj = m.G1
	Fn9364(m, bj+11442, 214, bj+2775)
	a = m.M
	goto p
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	co = Fn9462(m)
	a = m.M
	if co != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto aj
	}
	ba = 21920
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, a9+45284, b+32)
	a = m.M
ai:
	bb = 0
	if f != 0 {
		r = bb
		s = bb
		goto A
	}
	bc = m.G1
	Fn9364(m, bc+11442, 214, bc+2775)
	a = m.M
	goto p
Q:
	a5 = m.G1
	Fn9364(m, a5+11442, 213, a5+2775)
	a = m.M
	h = ab
	goto f
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G31
	if aD == b9 {
		goto al
	}
	ca = m.G32
	if aD != ca {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 2 {
		n = aE
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		aH = aF
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = cb
an:
	ac = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aI <= 1073741823 {
		aO = A
		ae = ac
		aP = aI
		goto F
	}
	o = A
	p = ac
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		g = o
		l = p
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = o
		aX = c
		aY = p
		goto H
	}
	g = o
	l = p
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	C = m.Env.PyObject_VectorcallMethod(m, cn, b+128, int32(-2147483644), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if C != 0 {
		goto ap
	}
	bo = 215
	bp = g
	bq = l
	goto T
H:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	g = aW
	l = aY
	goto h
am:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto J
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	f = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if f != 0 {
		goto aq
	}
	a6 = 0
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	o = aO
	p = ae
	goto G
ar:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
as:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aN {
		o = B
		p = ad
		goto G
	}
	aO = B
	ae = ad
	aP = aN
	goto F
E:
	if n < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cc = m.G1
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+104371, b)
	a = m.M
	goto g
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 2 {
		goto ar
	}
	n = aJ
	goto E
at:
	if n < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aK = m.G1
	if n == 1 {
		goto au
	}
	aL = 21920
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + aL
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aK+45284, b+16)
	a = m.M
	goto g
au:
	aL = 104833
	goto av
aq:
	q = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if q == 0 {
		a6 = 1
		goto C
	}
	ck = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cl = Fn9461(m, ck, 2)
	a = m.M
	if cl < 0 {
		r = q
		s = e
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		g = f
		l = q
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		g = f
		l = q
		goto h
	}
	aW = f
	aX = e
	aY = q
	goto H
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aw:
	t = g
	u = g
	v = l
	goto V
aj:
	ba = 104833
	goto ak
}
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bU, b, P, Q, R, am, S, an, T, ao, U, ap, V, aq, bV int32
	var bW, ar, bX, as, bY, at, t, au, bZ, av, b0, aw, u, b1, W, b2 int32
	var X, b3, z, ax, ay, A, az, Y, Z, aa, aA, ab, aB, ac, aC, b4 int32
	var aD, b5, aE, ad, b6, aF, b7, aG, v, b8, aH, aI, b9, ca, cb, l int32
	var n, cc, aJ, ae, af, e, cd, aK, ce, cf, aL, aM, cg, aN, ch, aO int32
	var ci, cj, aP, aQ, ck, ag, cl, w, aR, aS, cm, cn, co, aT, c, cp int32
	var ah, ai, B, cq, cr, cs, aU, o, ct, cu, p, aV, aW, cv, cw, aj int32
	var ak, aX, aY, aZ, a0, q, a1, f, a2, cx, h, a3, g, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, cy, bd, cz, be, cA, cB, bf, C, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, r, i, j, k, bp, bq, br, bs, bt int32
	var bu, bv, bw, d, bx, s, D, by, bz, E, bA, bB, F, bC, bD, G int32
	var bE, bF, H, bG, bH, al, I, cC, cD, cE, J, bI, bJ, K, bK, bL int32
	var L, bM, bN, N, bO, bP, O, bQ, bR, bS, x int32
	var bT, cF, cG, cH int64
	_, _, _ = b8, cb, cE
	y = 0
	bU = m.G0
	b = bU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	P = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	if l3 == y {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	b8 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto N
	}
	aH = v + 5130
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 3 {
		goto P
	}
	aI = 5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, v+104287, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bS = m.G1
	Fn9652(m, bS+76423, 549, bS+2501)
	a = m.M
	x = 0
d:
	m.G0 = b + 128
	return x
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21920
	cC = m.G12
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, I+104287, b+32)
	a = m.M
	goto e
b:
	cc = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[110])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aK == 0 {
		goto R
	}
	ce = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, e, aJ, af)
	a = m.M
	aL = ce
S:
	aM = 0
	if aM <= aL {
		goto T
	}
	d = 550
a:
	bx = m.G1
	Fn9652(m, bx+76423, d, bx+2501)
	a = m.M
	s = aM
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		x = s
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		x = s
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		x = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = s
	goto d
s:
	switch l2 + -3 {
	case 0:
		Y = y
		Z = 0
		goto z
	case 1:
		ay = y
		goto A
	case 2:
		goto U
	default:
		goto M
	}
t:
	bV = m.G1
	bW = Fn9778(m, l3, l1+l2<<2, b+96, b+64, l2, Q, bV+80351)
	a = m.M
	if bW < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		t = ar
		goto V
	}
	bX = m.G9
	as = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < as {
		goto W
	}
	bY = m.G9
	*(*int32)(unsafe.Add(a, uint32(bY))) = as + 1
W:
	at = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	t = at
V:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		u = au
		goto X
	}
	bZ = m.G9
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto Y
	}
	b0 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
Y:
	aw = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	u = aw
X:
	if 2 < uint32(l2) {
		l = u
		n = t
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if b1 != 0 {
		goto Z
	}
	al = l2
	goto j
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto v
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto w
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	goto x
Z:
	W = l2 + 1
	if W == 3 {
		l = u
		n = t
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if b2 == 0 {
		al = W
		goto j
	}
	X = l2 + 2
	if X == 3 {
		l = u
		n = t
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if b3 == 0 {
		al = X
		goto j
	}
	l = u
	n = t
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if Z != 0 {
		ad = Z
		goto ai
	}
	b4 = m.G9
	aD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aD {
		goto aj
	}
	b5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b5))) = aD + 1
aj:
	aE = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	ad = aE
ai:
	if Y != 0 {
		l = Y
		n = ad
		goto b
	}
	b6 = m.G9
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aF {
		goto ak
	}
	b7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
ak:
	aG = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	l = aG
	n = ad
	goto b
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	Y = ay
	Z = A
	goto z
U:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	ay = z
	goto A
N:
	aH = v + 5883
	goto O
P:
	aI = 3
	goto Q
R:
	cf = m.Env.PyObject_SetAttr(m, e, aJ, af)
	a = m.M
	aL = cf
	goto S
T:
	cg = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[111])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aO == 0 {
		goto an
	}
	ci = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, e, aN, ae)
	a = m.M
	aP = ci
ao:
	if 0 <= aP {
		goto ap
	}
	d = 551
	goto a
an:
	cj = m.Env.PyObject_SetAttr(m, e, aN, ae)
	a = m.M
	aP = cj
	goto ao
ap:
	aQ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[112])))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if w == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		c = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	c = w
B:
	cp = m.G1
	ah = 0
	ai = 557
	B = m.Env.PyObject_Repr(m, e)
	a = m.M
	if B != 0 {
		goto ar
	}
	r = c
	i = ai
	j = ah
	k = 0
o:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if k == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		d = i
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		d = i
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		d = i
		goto a
	}
	bv = i
	bw = j
as:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto D
	}
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aS, cn)
	a = m.M
	if co != 0 {
		goto at
	}
	d = 552
	goto a
D:
	aT = Fn9665(m, ag)
	a = m.M
	if aT != 0 {
		c = aT
		goto B
	}
	d = 552
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cs = m.G27
	if cr == cs {
		o = B
		goto E
	}
	aU = Fn9828(m, B, cq)
	a = m.M
	if aU != 0 {
		o = aU
		goto E
	}
	r = c
	i = ai
	j = ah
	k = 0
	goto o
E:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[115])))
	p = m.Env.PyUnicode_Concat(m, cu, o)
	a = m.M
	if p == 0 {
		r = c
		i = ai
		j = ah
		k = o
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G21
	if cv == cw {
		goto au
	}
	q = c
	a1 = b + 96 | 4
	f = 0
	a2 = -2147483644
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cx = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[116])))
	if h == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
ax:
	g = m.Env.PyObject_Vectorcall(m, q, a1, a2, h)
	a = m.M
	if f == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	bc = 552
	if g == 0 {
		d = bc
		goto a
	}
	cy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[117])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if be == 0 {
		goto ay
	}
	cA = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, e, bd, g)
	a = m.M
	bf = cA
az:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf < 0 {
		goto aA
	}
	if 1073741823 < C {
		goto J
	}
	bg = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		s = bh
		goto y
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	s = bj
	goto y
au:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	q = aj
	a1 = b + 96
	f = ak
	a2 = 5
	goto av
aw:
	bm = 0
	if f == bm {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	r = q
	i = 552
	j = p
	k = bm
	goto o
ay:
	cB = m.Env.PyObject_SetAttr(m, e, bd, g)
	a = m.M
	bf = cB
	goto az
aA:
	if 1073741823 < C {
		d = bc
		goto a
	}
	bk = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	bl = 552
	if bk == 0 {
		bv = bl
		bw = g
		goto as
	}
	d = bl
	goto a
}
func Fn10949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bS, b, au, aa, ab, av, ac, aw, ad, ax, ae, bT, bU, ay, bV int32
	var H, az, af, aA, bW, I, aB, ag, bX, J, bY, bZ, b0, K, aC, aD int32
	var L, aE, aF, N, aG, ah, ai, aj, aH, b1, O, aI, ak, b2, P, aJ int32
	var c, d, j, aK, aL, b3, b4, aM, b5, al, b6, x, aN, r, b7, aO int32
	var aP, aQ, b8, b9, ca, Q, aR, aS, R, aT, aU, aV, aW, cb, cc, cd int32
	var aX, ce, cf, aY, cg, aZ, ch, a0, ci, cj, y, a1, a2, a3, ck, cl int32
	var am, a4, cm, cn, S, co, a5, cp, a6, cq, e, cr, cs, an, a7, ct int32
	var cu, T, cv, a8, cw, a9, cx, f, ba, cy, ao, cz, z, bb, bc, cA int32
	var cB, cC, bd, l, cD, cE, ap, aq, be, bf, bg, bh, A, s, bi, bj int32
	var o, bk, bl, bm, bn, U, cF, cG, V, W, bo, bp, n, cH, cI, ar int32
	var as, bq, br, bs, bt, B, bu, t, bv, k, bw, bx, by, bz, bA, bB int32
	var cJ, cK, bC, bD, at, bE, bF, bG, g, h, i, bH, C, D, E, u int32
	var v, w, bI, bJ, p, q, bK, bL, X, bM, bN, Y, bO, bP, Z, bQ int32
	var bR, F int32
	var cL, cM int64
	_, _, _ = b0, b7, ca
	G = 0
	bS = m.G0
	b = bS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == G {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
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
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50498
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	aO = r + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto L
	}
	aP = 3
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto N
	}
	aQ = r + 21920
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	b8 = m.G12
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, r+104287, b)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	aV = m.G1
	Fn10711(m, aV+50485, 836, aV+2414)
	a = m.M
	F = 0
c:
	m.G0 = b + 96
	return F
d:
	if q == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		F = p
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		F = p
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR
	if bR != 0 {
		F = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = p
	goto c
e:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		p = u
		q = w
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		p = u
		q = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = u
	q = w
	goto d
f:
	if D == 0 {
		p = C
		q = E
		goto d
	}
	u = C
	v = D
	w = E
	goto e
a:
	bH = m.G1
	Fn10711(m, bH+50485, g, bH+2414)
	a = m.M
	C = 0
	D = h
	E = i
	goto f
n:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = m.G21
	if cH == cI {
		goto P
	}
	B = n
	bu = b + 84
	t = 0
	bv = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	k = Fn10701(m, B, bu, bv)
	a = m.M
	if t == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bA = 847
	if k == 0 {
		g = bA
		h = c
		i = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bC = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483645), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto p
	}
	at = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		bF = at
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE
S:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if bC != 0 {
		u = bC
		v = c
		w = d
		goto e
	}
	g = bA
	h = c
	i = d
	goto a
T:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[122])))
	aY = m.Env.PySequence_Contains(m, j, cf)
	a = m.M
	if 0 <= aY {
		goto U
	}
	g = 848
	h = c
	i = d
	goto a
V:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto y
	}
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aW, cc)
	a = m.M
	if cd != 0 {
		goto W
	}
	g = 847
	h = c
	i = d
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
X:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&8 == 0 {
		goto T
	}
	aM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	al = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, al, b6)
	a = m.M
	if x == 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		n = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
	n = x
	goto n
t:
	switch l2 + -1 {
	case 0:
		ah = 0
		ai = G
		goto z
	case 1:
		aF = G
		goto A
	case 2:
		goto Z
	default:
		goto I
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
u:
	ae = 0
	bT = m.G1
	bU = Fn10842(m, l3, l1+l2<<2, b+80, ae, b+64, l2, aa, bT+50498, ae)
	a = m.M
	if bU < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		af = ay
		goto aa
	}
	bV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[120])))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	af = H
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ag = aA
		goto ac
	}
	bW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[121])))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ag = I
ac:
	if l2 != 0 {
		c = af
		d = ag
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX != 0 {
		c = af
		d = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 50498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 104833
	bY = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, J+104287, b+32)
	a = m.M
	goto h
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto v
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto w
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if ah != 0 {
		ak = ah
		goto ai
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[120])))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ak = O
ai:
	if ai != 0 {
		c = ak
		d = ai
		goto g
	}
	b2 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[121])))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	c = ak
	d = P
	goto g
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ah = N
	ai = aF
	goto z
Z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aF = L
	goto A
J:
	aO = r + 5883
	goto K
L:
	aP = 1
	goto M
N:
	aQ = r + 104833
	goto O
y:
	aX = Fn10718(m, al)
	a = m.M
	if aX != 0 {
		n = aX
		goto n
	}
	g = 847
	h = c
	i = d
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
U:
	if aY != 0 {
		goto an
	}
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[128])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto ao
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	y = ci
ap:
	if y != 0 {
		goto aq
	}
	g = 850
	h = c
	i = d
	goto a
an:
	ck = m.G5
	if c != ck {
		e = c
		goto q
	}
	cl = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[120])))
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a4 {
		S = am
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a4 + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[120])))
	S = cn
ar:
	co = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < a5 {
		e = S
		goto q
	}
	cp = m.G5
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = a6
	if a6 != 0 {
		e = S
		goto q
	}
	cq = m.G5
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	e = S
q:
	cr = m.G5
	if d != cr {
		f = d
		goto r
	}
	cs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		T = an
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[121])))
	T = cu
as:
	cv = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < a8 {
		f = T
		goto r
	}
	cw = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = a9
	if a9 != 0 {
		f = T
		goto r
	}
	cx = m.G5
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	f = T
r:
	ba = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[124])))
	cz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ao, cz)
	a = m.M
	if z == 0 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
	l = z
B:
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cE = m.G21
	if cD == cE {
		goto au
	}
	A = l
	s = 0
	bi = b + 80 | 4
	bj = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	o = Fn10701(m, A, bi, bj)
	a = m.M
	if s == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	U = 856
	if o == 0 {
		g = U
		h = e
		i = f
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[125])))
	V = m.Env.PyUnicode_Join(m, cG, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == 0 {
		goto aw
	}
	if 1073741823 < W {
		C = V
		D = e
		E = f
		goto f
	}
	bo = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		C = V
		D = e
		E = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	C = V
	D = e
	E = f
	goto f
ao:
	cj = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	y = cj
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		u = j
		v = c
		w = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
	u = j
	v = c
	w = d
	goto e
at:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, bc, cB)
	a = m.M
	if cC != 0 {
		goto ax
	}
	g = 856
	h = e
	i = f
	goto a
E:
	bd = Fn10718(m, ao)
	a = m.M
	if bd != 0 {
		l = bd
		goto B
	}
	g = 856
	h = e
	i = f
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
au:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = be + 1
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	A = ap
	s = aq
	bi = b + 80
	bj = 4
	goto av
aw:
	if 1073741823 < W {
		g = U
		h = e
		i = f
		goto a
	}
	bp = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		g = U
		h = e
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = U
	h = e
	i = f
	goto a
P:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	B = ar
	bu = b + 80
	t = as
	bv = 2
	goto Q
}
func Fn11975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, P, bN, Q, R, ah, S, ai, T, aj, U, ak, bO, bP, al int32
	var bQ, am, bR, an, v, ao, bS, ap, bT, aq, w, bU, V, bV, W, x int32
	var ar, as, y, at, X, Y, Z, au, aa, av, bW, aw, bX, ax, ab, bY int32
	var ay, bZ, az, p, b0, aA, aB, b1, b2, b3, c, q, b4, l, aC, b5 int32
	var aD, b6, z, b7, d, aE, aF, b8, b9, ca, cb, cc, aG, aH, aI, cd int32
	var ce, cf, aJ, e, cg, aK, ch, aL, ci, cj, g, A, aM, ck, cl, ac int32
	var ad, aN, aO, aP, aQ, aR, r, n, aS, B, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, f, cm, a1, cn, a2, co, cp, h, C, a3, cq, cr, ae, af int32
	var a4, a5, a6, a7, a8, s, o, a9, ba, D, bb, bc, bd, be, cs, ct int32
	var bf, cu, bg, bh, i, bi, cv, cw, bj, bk, bl, cx, bm, cy, bn, bo int32
	var bp, ag, j, k, bq, E, t, br, bs, F, bt, bu, G, bv, bw, H int32
	var bx, by, I, bz, bA, bB, J, cz, cA, cB, K, bC, bD, L, bE, bF int32
	var N, bG, bH, O, bI, bJ, bK, u int32
	var bL, cC, cD int64
	_, _, _ = b0, b3, cB
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	P = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cC = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11316
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto N
	}
	aA = p + 5130
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 2 {
		goto P
	}
	aB = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+104287, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bK = m.G1
	Fn11626(m, bK+11300, 1871, bK+2932)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21920
	cz = m.G12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, J+104287, b+32)
	a = m.M
	goto g
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
R:
	b5 = m.G5
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[133])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, b6, z, b7)
	a = m.M
	if c != b5 {
		goto S
	}
	if d == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		f = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
	f = d
w:
	cm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[135])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a2 == 0 {
		goto U
	}
	co = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = co
V:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto W
	}
	if 1073741823 < C {
		goto x
	}
	a3 = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = m.G21
	if cq == cr {
		goto X
	}
	a8 = b + 68
	s = h
	o = 0
	a9 = -2147483648
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	D = Fn11635(m, s, a8, a9)
	a = m.M
	if o == ba {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cs = m.G5
	if D != 0 {
		goto Z
	}
	j = 1879
	k = cs
a:
	bq = m.G1
	Fn11626(m, bq+11300, j, bq+2932)
	a = m.M
	E = k
	t = 0
aa:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		u = t
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		u = t
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = t
	goto e
q:
	W = 0
	switch l2 + -2 {
	case 0:
		X = W
		Y = W
		goto A
	case 1:
		as = W
		goto B
	case 2:
		goto ab
	default:
		goto M
	}
r:
	bO = m.G1
	bP = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bO+11316)
	a = m.M
	if bP < 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		v = al
		goto ac
	}
	bQ = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < am {
		goto ad
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = am + 1
ad:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	v = an
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		w = ao
		goto ae
	}
	bS = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ap {
		goto af
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap + 1
af:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	w = aq
ae:
	if 1 < uint32(l2) {
		c = v
		q = w
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto v
	}
	V = l2 + 1
	if V == 2 {
		c = v
		q = w
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bV == 0 {
		bB = V
		goto v
	}
	c = v
	q = w
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		ab = X
		goto am
	}
	bW = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aw {
		goto an
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aw + 1
an:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ab = ax
am:
	if Y != 0 {
		c = ab
		q = Y
		goto b
	}
	bY = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ay {
		goto ao
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay + 1
ao:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	c = ab
	q = az
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	X = y
	Y = as
	goto A
ab:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	as = x
	goto B
N:
	aA = p + 5883
	goto O
P:
	aB = 2
	goto Q
o:
	j = ag
	k = c
	goto a
C:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ag = bo
	goto o
W:
	cx = m.G5
	if C <= 1073741823 {
		goto ar
	}
	j = 1879
	k = cx
	goto a
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bj = m.Env.PyObject_VectorcallMethod(m, cw, b+64, int32(-2147483644), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if bj == 0 {
		goto at
	}
	E = i
	t = bj
	goto aa
E:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = bh
	goto c
S:
	if d == 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
	e = d
F:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto av
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	g = ci
aw:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto ax
	}
	if 1073741823 < A {
		goto G
	}
	aM = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = m.G21
	if ck == cl {
		goto ay
	}
	aR = b + 68
	r = g
	n = 0
	aS = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	B = Fn11635(m, r, aR, aS)
	a = m.M
	if n == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		i = B
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		i = B
		goto c
	}
	bh = B
	goto E
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto I
	}
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.G5
	cb = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if cb != 0 {
		goto aA
	}
	j = 1879
	k = ca
	goto a
I:
	cc = m.G5
	aG = Fn11645(m, z)
	a = m.M
	if aG != 0 {
		f = aG
		goto w
	}
	j = 1879
	k = cc
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
f:
	ag = 1881
	goto o
au:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto aB
	}
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aJ = Fn11645(m, z)
	a = m.M
	if aJ == 0 {
		goto f
	}
	e = aJ
	goto F
av:
	cj = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	g = cj
	goto aw
ax:
	if 1073741823 < A {
		goto f
	}
	aZ = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = 1881
	if aZ == 0 {
		bo = a0
		bp = e
		goto C
	}
	ag = a0
	goto o
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	aR = b + 64
	r = ac
	n = ad
	aS = 2
	goto az
U:
	cp = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = cp
	goto V
X:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	a8 = b + 64
	s = ae
	o = af
	a9 = 1
	goto Y
Z:
	ct = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bf {
		i = D
		goto c
	}
	cu = m.G5
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = bg
	if bg != 0 {
		i = D
		goto c
	}
	bh = D
	goto E
at:
	j = 1883
	k = i
	goto a
ar:
	bm = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	cy = m.G5
	bn = 1879
	if bm != 0 {
		j = bn
		k = cy
		goto a
	}
	bo = bn
	bp = f
	goto C
}
